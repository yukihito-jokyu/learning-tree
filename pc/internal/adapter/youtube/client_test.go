package youtube

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeGoogle は、Google の鍵の窓口・取り消しの窓口・YouTube Data API の代わり。
type fakeGoogle struct {
	exchangeStatus int
	exchangeBody   string
	channelStatus  int
	channelBody    string
	revokeStatus   int

	exchange url.Values // 鍵の窓口に届いた本文
	revoke   url.Values // 取り消しの窓口に届いた本文
	query    string     // 取り消しの窓口に届いた URL の問い合わせ
	bearer   string     // channels.list に届いた Authorization
}

func (g *fakeGoogle) serve(t *testing.T) Endpoints {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		g.exchange = readForm(t, r)
		reply(t, w, g.exchangeStatus, g.exchangeBody)
	})
	mux.HandleFunc("POST /revoke", func(w http.ResponseWriter, r *http.Request) {
		g.revoke = readForm(t, r)
		g.query = r.URL.RawQuery
		reply(t, w, g.revokeStatus, "")
	})
	mux.HandleFunc("GET /youtube/v3/channels", func(w http.ResponseWriter, r *http.Request) {
		g.bearer = r.Header.Get("Authorization")
		reply(t, w, g.channelStatus, g.channelBody)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return Endpoints{
		Auth:     "https://accounts.example.test/auth",
		Exchange: srv.URL + "/token",
		Revoke:   srv.URL + "/revoke",
		API:      srv.URL + "/youtube/v3",
	}
}

// browser は、学習者のブラウザーの代わり。開かれた同意の画面の住所を残し、answer の問い合わせで受け口に戻る。
// answer は state を受けて、受け口に付ける問い合わせを返す。nil なら戻らない（学習者がブラウザーを閉じた）。
type browser struct {
	t      *testing.T
	answer func(state string) url.Values
	opened *url.URL
	failed error
}

func (b *browser) open(raw string) error {
	if b.failed != nil {
		return b.failed
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse auth url: %w", err)
	}

	b.opened = u
	if b.answer == nil {
		return nil
	}

	q := u.Query()
	back := q.Get("redirect_uri") + "/?" + b.answer(q.Get("state")).Encode()

	res, err := http.Get(back) //nolint:gosec,noctx // テストの中で手元の受け口に戻るだけ
	if err != nil {
		b.t.Errorf("back to loopback: %v", err)

		return nil
	}

	_ = res.Body.Close()

	return nil
}

const grantedBody = `{"access_token":"access","refresh_token":"refresh","expires_in":3599,"token_type":"Bearer",` +
	`"scope":"https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube"}`

func TestClient_Authorize(t *testing.T) {
	t.Parallel()

	code := func(state string) url.Values { return url.Values{"state": {state}, "code": {"the-code"}} }

	tests := []struct {
		name        string
		google      fakeGoogle
		answer      func(state string) url.Values
		openErr     error
		cancel      bool
		limit       time.Duration
		want        *usecase.YouTubeGrant
		wantErr     error
		wantReason  string
		wantNoToken bool
	}{
		{
			name:   "許可の答えを鍵に換える",
			google: fakeGoogle{exchangeStatus: http.StatusOK, exchangeBody: grantedBody},
			answer: code,
			want: &usecase.YouTubeGrant{
				RefreshToken: "refresh",
				AccessToken:  "access",
				Scopes:       []string{youtubeaccount.ScopeUpload, youtubeaccount.ScopeManage},
			},
		},
		{
			name:        "学習者が拒否したら ErrYouTubeDenied で、鍵の窓口を呼ばない",
			answer:      deniedWith("access_denied"),
			wantErr:     usecase.ErrYouTubeDenied,
			wantNoToken: true,
		},
		{
			name:        "state が合わなければ失敗にし、鍵の窓口を呼ばない",
			google:      fakeGoogle{exchangeStatus: http.StatusOK, exchangeBody: grantedBody},
			answer:      func(string) url.Values { return url.Values{"state": {"other"}, "code": {"the-code"}} },
			wantReason:  "state mismatch",
			wantNoToken: true,
		},
		{
			name:        "ほかの誤りは名前を付けて失敗にする",
			answer:      deniedWith("invalid_scope"),
			wantReason:  "authorization: invalid_scope",
			wantNoToken: true,
		},
		{
			name:        "画面でやめたら（ctx が止まったら）ErrYouTubeCanceled",
			cancel:      true,
			wantErr:     usecase.ErrYouTubeCanceled,
			wantNoToken: true,
		},
		{
			name:        "待つ長さを過ぎたら ErrYouTubeCanceled",
			limit:       50 * time.Millisecond,
			wantErr:     usecase.ErrYouTubeCanceled,
			wantNoToken: true,
		},
		{
			name:        "ブラウザーを開けなければ失敗にする",
			openErr:     errors.New("no browser"),
			wantReason:  "open browser: no browser",
			wantNoToken: true,
		},
		{
			name: "鍵の窓口が断ったら、誤りの名前だけを付けて失敗にする",
			google: fakeGoogle{
				exchangeStatus: http.StatusBadRequest,
				exchangeBody:   `{"error":"invalid_grant","error_description":"Bad Request"}`,
			},
			answer:     code,
			wantReason: "token exchange: status 400 (invalid_grant)",
		},
		{
			name: "更新用の鍵が無ければ失敗にする",
			google: fakeGoogle{
				exchangeStatus: http.StatusOK,
				exchangeBody:   `{"access_token":"access","scope":"x"}`,
			},
			answer:     code,
			wantReason: "token exchange: no refresh token",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			google := tt.google
			b := &browser{t: t, answer: tt.answer, failed: tt.openErr}
			c := NewClient(http.DefaultClient, google.serve(t), b.open)
			c.waitLimit = cmp.Or(tt.limit, c.waitLimit)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			if tt.cancel {
				time.AfterFunc(50*time.Millisecond, cancel)
			}

			got, err := c.Authorize(ctx, youtubeaccount.ReconstructClient("client-id", "client-secret"))

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			if tt.wantNoToken && google.exchange != nil {
				t.Errorf("token endpoint called: %v", google.exchange)
			}

			if tt.want != nil {
				assertGrant(t, got, tt.want)
				assertAuthRequest(t, b.opened, google.exchange)
			}
		})
	}
}

func TestClient_FindChannel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		google     fakeGoogle
		want       *usecase.YouTubeChannel
		wantErr    error
		wantReason string
	}{
		{
			name: "最初のチャンネルの ID と名前を返す",
			google: fakeGoogle{
				channelStatus: http.StatusOK,
				channelBody:   `{"items":[{"id":"UC1","snippet":{"title":"学習チャンネル"}}]}`,
			},
			want: &usecase.YouTubeChannel{ID: "UC1", Title: "学習チャンネル"},
		},
		{
			name:    "チャンネルが無ければ ErrYouTubeNoChannel",
			google:  fakeGoogle{channelStatus: http.StatusOK, channelBody: `{"items":[]}`},
			wantErr: usecase.ErrYouTubeNoChannel,
		},
		{
			name:       "断られたら状態の番号を付けて失敗にする",
			google:     fakeGoogle{channelStatus: http.StatusUnauthorized, channelBody: `{"error":{"code":401}}`},
			wantReason: "channels.list: status 401",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			google := tt.google
			c := NewClient(http.DefaultClient, google.serve(t), nil)

			got, err := c.FindChannel(t.Context(), "access")

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			if google.bearer != "Bearer access" {
				t.Errorf("Authorization = %q", google.bearer)
			}

			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestClient_Authorize_PageBeforeClose は、本物のブラウザーのように openURL がすぐ返り、別の流れで受け口に戻るとき、
// 拒否や state の不一致ですぐ受け口を閉じても、ブラウザーに文が届き切ることを確かめる（閉じる時との競り合いを何度も試す）。
func TestClient_Authorize_PageBeforeClose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		answer   func(state string) url.Values
		wantPage string
	}{
		{name: "拒否", answer: deniedWith(errorAccessDenied), wantPage: pageDone},
		{
			name:     "state の不一致",
			answer:   func(string) url.Values { return url.Values{"state": {"other"}, "code": {"c"}} },
			wantPage: pageFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for range 200 {
				assertPageArrives(t, tt.answer, tt.wantPage)
			}
		})
	}
}

func TestClient_Revoke(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		wantReason string
	}{
		{name: "取り消せたら成功", status: http.StatusOK},
		{name: "断られたら失敗にする", status: http.StatusBadRequest, wantReason: "revoke: status 400"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			google := fakeGoogle{revokeStatus: tt.status}
			c := NewClient(http.DefaultClient, google.serve(t), nil)

			err := c.Revoke(t.Context(), "refresh")

			assertYouTubeErr(t, err, nil, tt.wantReason)

			if google.revoke.Get("token") != "refresh" || google.query != "" {
				t.Errorf(
					"revoke body = %v, query = %q; the token must be sent in the body only",
					google.revoke,
					google.query,
				)
			}
		})
	}
}

func TestClient_ReadClientFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		content    string // 空ならファイルを作らない
		wantID     string
		wantSecret string
		wantErr    error
	}{
		{
			name: "デスクトップアプリの JSON を読む",
			content: `{"installed":{"client_id":"id.apps.googleusercontent.com","project_id":"p",` +
				`"auth_uri":"https://accounts.google.com/o/oauth2/auth","client_secret":"secret",` +
				`"redirect_uris":["http://localhost"]}}`,
			wantID:     "id.apps.googleusercontent.com",
			wantSecret: "secret",
		},
		{
			name:    "ウェブアプリの種類なら ErrClientMissing",
			content: `{"web":{"client_id":"id","client_secret":"secret"}}`,
			wantErr: youtubeaccount.ErrClientMissing,
		},
		{name: "JSON でなければ ErrClientMissing", content: "not json", wantErr: youtubeaccount.ErrClientMissing},
		{name: "ファイルが無ければ ErrClientMissing", wantErr: youtubeaccount.ErrClientMissing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := writeClientFile(t, tt.content)

			got, err := NewClient(http.DefaultClient, Endpoints{}, nil).ReadClientFile(t.Context(), path)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID() != tt.wantID || got.Secret() != tt.wantSecret {
				t.Errorf("got (%q, %q), want (%q, %q)", got.ID(), got.Secret(), tt.wantID, tt.wantSecret)
			}
		})
	}
}

// assertYouTubeErr は、err が wantErr か、理由が wantReason の *usecase.YouTubeError であることを確かめる。
func assertYouTubeErr(t *testing.T, err, wantErr error, wantReason string) {
	t.Helper()

	if wantReason == "" {
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}

		return
	}

	failed, ok := errors.AsType[*usecase.YouTubeError](err)
	if !ok || failed.Reason != wantReason {
		t.Fatalf("err = %v, want YouTubeError(%q)", err, wantReason)
	}
}

// assertAuthRequest は、同意の画面の住所と鍵の窓口への本文が、インストールするアプリの手順（PKCE）に合うかを確かめる。
func assertAuthRequest(t *testing.T, opened *url.URL, token url.Values) {
	t.Helper()

	q := opened.Query()

	want := map[string]string{
		"client_id":             "client-id",
		"response_type":         "code",
		"scope":                 youtubeaccount.ScopeUpload + " " + youtubeaccount.ScopeManage,
		"code_challenge_method": "S256",
		"access_type":           "offline",
		"prompt":                "consent",
	}
	for k, v := range want {
		if q.Get(k) != v {
			t.Errorf("auth %s = %q, want %q", k, q.Get(k), v)
		}
	}

	if q.Has("client_secret") {
		t.Error("client_secret must not be in the auth URL")
	}

	sum := sha256.Sum256([]byte(token.Get("code_verifier")))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != q.Get("code_challenge") {
		t.Error("code_verifier does not match code_challenge")
	}

	if token.Get("code") != "the-code" || token.Get("client_secret") != "client-secret" ||
		token.Get("grant_type") != "authorization_code" || token.Get("redirect_uri") != q.Get("redirect_uri") {
		t.Errorf("token request = %v", token)
	}
}

func assertGrant(t *testing.T, got, want *usecase.YouTubeGrant) {
	t.Helper()

	if got.RefreshToken != want.RefreshToken || got.AccessToken != want.AccessToken ||
		!slices.Equal(got.Scopes, want.Scopes) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// deniedWith は、学習者のブラウザーが Google の誤り（error）を持って受け口に戻る答えを作る。
func deniedWith(name string) func(state string) url.Values {
	return func(state string) url.Values { return url.Values{"state": {state}, "error": {name}} }
}

func readForm(t *testing.T, r *http.Request) url.Values {
	t.Helper()

	if err := r.ParseForm(); err != nil {
		t.Error(err)
	}

	return r.PostForm
}

func reply(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()

	w.WriteHeader(status)

	if _, err := w.Write([]byte(body)); err != nil {
		t.Error(err)
	}
}

// writeClientFile は、content を一時のフォルダの JSON に書き、そのパスを返す。content が空なら書かない。
func writeClientFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "client_secret.json")
	if content == "" {
		return path
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

// assertPageArrives は、すぐ返る openURL で1回つなぎ、Authorize が返った後にブラウザーが受け取った文を確かめる。
func assertPageArrives(t *testing.T, answer func(state string) url.Values, wantPage string) {
	t.Helper()

	pages := make(chan string, 1)
	open := func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil {
			return fmt.Errorf("parse auth url: %w", err)
		}

		q := u.Query()
		back := q.Get("redirect_uri") + "/?" + answer(q.Get("state")).Encode()

		go func() {
			res, err := http.Get(back) //nolint:gosec,noctx // テストの中で手元の受け口に戻るだけ
			if err != nil {
				pages <- "error: " + err.Error()

				return
			}
			defer res.Body.Close()

			body, err := io.ReadAll(res.Body)
			if err != nil {
				pages <- "error: " + err.Error()

				return
			}

			pages <- string(body)
		}()

		return nil
	}

	c := NewClient(http.DefaultClient, Endpoints{Auth: "https://accounts.example.test/auth"}, open)
	if _, err := c.Authorize(t.Context(), youtubeaccount.ReconstructClient("id", "secret")); err == nil {
		t.Fatal("Authorize succeeded, want an error")
	}

	if got := <-pages; got != wantPage {
		t.Fatalf("page = %q, want %q", got, wantPage)
	}
}
