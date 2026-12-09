package youtube

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// readHeaderTimeout は、ループバックの受け口が要求の頭を待つ長さ。
	readHeaderTimeout = 10 * time.Second
	// errorAccessDenied は、学習者が同意の画面で許可しなかったときの error の値（RFC 6749 の 4.1.2.1）。
	errorAccessDenied = "access_denied"
)

// ブラウザーに見せる文。学習者はこの後アプリに戻る。
const (
	pageDone   = "学習ツリーに戻ってください。このタブは閉じてかまいません。"
	pageFailed = "許可を受け取れませんでした。学習ツリーに戻って、もう一度つないでください。"
)

// callback は、ループバックの受け口に届いた答え。code か googleErr のどちらかが入る。
type callback struct {
	code      string
	googleErr string
	failed    string
}

// Authorize は、インストールするアプリの手順（ループバックの受け口と PKCE）で学習者に許可を求め、答えを鍵に換える。
// 受け口は 127.0.0.1 の空いた番号で開き、答えを1つ受けたら閉じる。検査は設計書の検査順のとおり、受け口の state の一致を先に、
// 許可の範囲を後（usecase が domain で）に確かめる。ctx が止まるか waitLimit を過ぎたら usecase.ErrYouTubeCanceled を返す。
func (c *Client) Authorize(ctx context.Context, client *youtubeaccount.Client) (*usecase.YouTubeGrant, error) {
	ctx, cancel := context.WithTimeout(ctx, c.waitLimit)
	defer cancel()

	// state は 128 ビットの乱数。PKCE の code_verifier は2つつないで 52 文字にする（RFC 7636 の 43〜128 文字に入る）
	state := rand.Text()
	verifier := rand.Text() + rand.Text()

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, &usecase.YouTubeError{Reason: "listen loopback: " + err.Error()}
	}

	redirectURI := "http://" + ln.Addr().String()
	results := make(chan callback, 1)
	srv := &http.Server{Handler: callbackHandler(state, results), ReadHeaderTimeout: readHeaderTimeout}

	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			deliver(results, callback{failed: "serve loopback: " + err.Error()})
		}
	}()

	defer srv.Close()

	if err := c.openURL(c.authURL(client, redirectURI, state, verifier)); err != nil {
		return nil, &usecase.YouTubeError{Reason: "open browser: " + err.Error()}
	}

	var got callback
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for authorization: %w", usecase.ErrYouTubeCanceled)
	case got = <-results:
	}

	switch {
	case got.failed != "":
		return nil, &usecase.YouTubeError{Reason: got.failed}
	case got.googleErr == errorAccessDenied:
		return nil, usecase.ErrYouTubeDenied
	case got.googleErr != "":
		return nil, &usecase.YouTubeError{Reason: "authorization: " + got.googleErr}
	}

	return c.exchange(ctx, client, redirectURI, got.code, verifier)
}

// authURL は、学習者がブラウザーで開く同意の画面の住所を作る。prompt=consent は、つなぎ直しでも更新用の鍵を返させるため
// （Google は2回目以降の許可で更新用の鍵を省くことがある）。
func (c *Client) authURL(client *youtubeaccount.Client, redirectURI, state, verifier string) string {
	challenge := sha256.Sum256([]byte(verifier))
	q := url.Values{
		formClientID:            {client.ID()},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {youtubeaccount.ScopeUpload + " " + youtubeaccount.ScopeManage},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent"},
	}

	return c.endpoints.Auth + "?" + q.Encode()
}

// exchange は、許可の答えの code を鍵に換える。秘密の値と code は本文で送る。
func (c *Client) exchange(
	ctx context.Context, client *youtubeaccount.Client, redirectURI, code, verifier string,
) (*usecase.YouTubeGrant, error) {
	req, err := newFormRequest(ctx, c.endpoints.Exchange, url.Values{
		"code":          {code},
		formClientID:    {client.ID()},
		"client_secret": {client.Secret()},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
		"code_verifier": {verifier},
	})
	if err != nil {
		return nil, err
	}

	// 答えの項目は snake_case なので、adapter の JSON の決まり（camelCase のタグ）に当たらないよう map で読む
	var body map[string]any
	if err := c.do(req, "token exchange", &body); err != nil {
		return nil, err
	}

	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)
	scope, _ := body["scope"].(string)

	if access == "" || refresh == "" {
		return nil, &usecase.YouTubeError{Reason: "token exchange: no refresh token"}
	}

	return &usecase.YouTubeGrant{RefreshToken: refresh, AccessToken: access, Scopes: strings.Fields(scope)}, nil
}

// callbackHandler は、ループバックの受け口。根の住所に来た答えだけを受け、state が合わなければ失敗として返す。
// 2つ目からの答えは捨てる（results は容量1で、受けるのは1つだけ）。
func callbackHandler(state string, results chan<- callback) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)

			return
		}

		q := r.URL.Query()

		var got callback

		switch {
		case q.Get("state") != state:
			got.failed = "state mismatch"
		case q.Get("error") != "":
			got.googleErr = q.Get("error")
		case q.Get("code") == "":
			got.failed = "no code"
		default:
			got.code = q.Get("code")
		}

		// 結果を渡すのは、ブラウザーへ文を書き切ってから。渡すと Authorize はすぐ返って受け口を閉じるので、
		// 先に渡すと文が届く前に接続が切れることがある。文を見せられなくても、結果は渡す
		defer deliver(results, got)

		writePage(w, got.failed == "")
	})
}

// writePage は、ブラウザーに見せる文を、長さを付けて書き、送り出すまで待つ。
func writePage(w http.ResponseWriter, ok bool) {
	page, status := pageDone, http.StatusOK
	if !ok {
		page, status = pageFailed, http.StatusBadRequest
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(page)))
	w.Header().Set("Connection", "close")
	w.WriteHeader(status)

	if _, err := w.Write([]byte(page)); err != nil {
		return
	}

	if err := http.NewResponseController(w).Flush(); err != nil {
		return
	}
}

// deliver は、答えを1つだけ渡す。2つ目からは捨てる。
func deliver(results chan<- callback, got callback) {
	select {
	case results <- got:
	default:
	}
}
