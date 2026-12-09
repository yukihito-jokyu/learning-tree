// Package youtube は、Google の OAuth 2.0（インストールするアプリの手順）と YouTube Data API とのつなぎ。
// 外の部品を使わず、標準ライブラリの net/http で書く。
package youtube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// maxClientFileSize は、読む OAuth クライアントの JSON の大きさの上限。Google の管理画面が書き出すものは 1KiB に満たない。
	maxClientFileSize = 64 << 10
	// maxResponseSize は、Google の答えとして読む本文の大きさの上限。
	maxResponseSize = 1 << 20
	// waitLimit は、ブラウザーで許可を待つ長さ。過ぎたら学習者がやめたものとする（ブラウザーを閉じても受け口には届かないため）。
	waitLimit = 10 * time.Minute
)

var (
	_ usecase.YouTubeClient       = (*Client)(nil)
	_ usecase.YouTubeUploadClient = (*Client)(nil)
)

// Endpoints は、Google の窓口の住所。テストでは手元の受け口に差し替える。
type Endpoints struct {
	// Auth は、学習者がブラウザーで許可する画面。
	Auth string
	// Exchange は、許可の答えを鍵に換える窓口。
	Exchange string
	// Revoke は、鍵を取り消す窓口（設計書の https://oauth2.googleapis.com/revoke）。
	Revoke string
	// API は、YouTube Data API の根。
	API string
	// Upload は、YouTube Data API の動画を送る窓口の根（再開できる送信の videos.insert）。
	Upload string
}

// channelList は、channels.list の答えのうち読む項目。
type channelList struct {
	Items []channelItem `json:"items"`
}

// channelItem は、channels.list の答えの1つのチャンネル。
type channelItem struct {
	ID      string         `json:"id"`
	Snippet channelSnippet `json:"snippet"`
}

// channelSnippet は、チャンネルの名前を持つ部分。
type channelSnippet struct {
	Title string `json:"title"`
}

// Client は、Google の OAuth 2.0 と YouTube Data API を呼ぶ。
type Client struct {
	http      *http.Client
	endpoints Endpoints
	openURL   func(url string) error
	waitLimit time.Duration
}

// GoogleEndpoints は、本物の Google の窓口を返す。
func GoogleEndpoints() Endpoints {
	return Endpoints{
		Auth:     "https://accounts.google.com/o/oauth2/v2/auth",
		Exchange: "https://oauth2.googleapis.com/token",
		Revoke:   "https://oauth2.googleapis.com/revoke",
		API:      "https://www.googleapis.com/youtube/v3",
		Upload:   "https://www.googleapis.com/upload/youtube/v3",
	}
}

// NewClient は Client を作る。openURL は学習者の既定のブラウザーで住所を開く（main.go から Wails の Browser.OpenURL を渡す）。
func NewClient(httpClient *http.Client, endpoints Endpoints, openURL func(url string) error) *Client {
	return &Client{http: httpClient, endpoints: endpoints, openURL: openURL, waitLimit: waitLimit}
}

// ReadClientFile は、Google の管理画面で書き出したデスクトップアプリの OAuth クライアントの JSON
// （{"installed": {"client_id": …, "client_secret": …}}）を読む。読めないか形が違えば youtubeaccount.ErrClientMissing を返す。
func (*Client) ReadClientFile(_ context.Context, path string) (*youtubeaccount.Client, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open client file: %w: %w", youtubeaccount.ErrClientMissing, err)
	}
	defer f.Close()

	var file struct {
		Installed map[string]any `json:"installed"`
	}
	if err := json.NewDecoder(io.LimitReader(f, maxClientFileSize)).Decode(&file); err != nil {
		return nil, fmt.Errorf("decode client file: %w: %w", youtubeaccount.ErrClientMissing, err)
	}

	id, _ := file.Installed["client_id"].(string)
	secret, _ := file.Installed["client_secret"].(string)

	return youtubeaccount.NewClient(id, secret)
}

// FindChannel は、channels.list（mine=true）で許可したアカウントのチャンネルの ID と名前を読む。
func (c *Client) FindChannel(ctx context.Context, accessToken string) (*usecase.YouTubeChannel, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.endpoints.API+"/channels?part=snippet&mine=true",
		http.NoBody,
	)
	if err != nil {
		return nil, fmt.Errorf("new channels request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	var body channelList
	if err := c.do(req, "channels.list", &body); err != nil {
		return nil, err
	}

	if len(body.Items) == 0 {
		return nil, usecase.ErrYouTubeNoChannel
	}

	return &usecase.YouTubeChannel{ID: body.Items[0].ID, Title: body.Items[0].Snippet.Title}, nil
}

// Revoke は、Google の取り消しの窓口に更新用の鍵を送る。鍵は URL に入れず、本文で送る（ログに URL が残っても鍵が出ないように）。
func (c *Client) Revoke(ctx context.Context, refreshToken string) error {
	req, err := newFormRequest(ctx, c.endpoints.Revoke, url.Values{"token": {refreshToken}})
	if err != nil {
		return err
	}

	return c.do(req, "revoke", nil)
}

// do は要求を送り、200 なら本文を out に読む（out が nil なら読まない）。失敗は *usecase.YouTubeError にし、鍵と本文を入れない。
func (c *Client) do(req *http.Request, name string, out any) error {
	res, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("%s: %w", name, usecase.ErrYouTubeCanceled)
		}

		return &usecase.YouTubeError{Reason: name + ": " + err.Error()}
	}
	defer res.Body.Close()

	body := io.LimitReader(res.Body, maxResponseSize)
	if res.StatusCode != http.StatusOK {
		return &usecase.YouTubeError{Reason: fmt.Sprintf("%s: status %d%s", name, res.StatusCode, googleError(body))}
	}

	if out == nil {
		return nil
	}

	if err := json.NewDecoder(body).Decode(out); err != nil {
		return &usecase.YouTubeError{Reason: name + ": decode response"}
	}

	return nil
}

// send は要求を hc で送る。学習者が取り消したか PC アプリを止めたら usecase.ErrYouTubeCanceled を包んで、
// 送れなかったら *usecase.YouTubeError を返す（どちらも答えは届いていない）。
func send(hc *http.Client, req *http.Request, name string) (*http.Response, error) {
	res, err := hc.Do(req)
	if err != nil {
		if req.Context().Err() != nil {
			return nil, fmt.Errorf("%s: %w: %w", name, usecase.ErrYouTubeCanceled, req.Context().Err())
		}

		return nil, &usecase.YouTubeError{Reason: name + ": " + err.Error()}
	}

	return res, nil
}

// apiError は、YouTube Data API の 2xx でない答えを、設計書の「YouTubeに動画を上げる」の区別に変える。
// 401 は許可の失効、403 の quotaExceeded と 400 の uploadLimitExceeded は1日の上限、400 の invalidTitle と invalidDescription は
// 題か説明文の誤り、404 は送信先の場所の失効、ほかは *usecase.YouTubeError にする。
func apiError(name string, res *http.Response) error {
	return reasonError(name, res.StatusCode, apiReason(io.LimitReader(res.Body, maxResponseSize)))
}

// reasonError は、apiError の区別を、答えの status と、本文から取り出した reason で行う。
func reasonError(name string, status int, reason string) error {
	detail := fmt.Sprintf("%s: status %d", name, status)

	if reason != "" {
		detail += " (" + reason + ")"
	}

	switch {
	case status == http.StatusUnauthorized:
		return fmt.Errorf("%s: %w", detail, usecase.ErrYouTubeAuthRequired)
	case reason == "quotaExceeded" || reason == "uploadLimitExceeded":
		return fmt.Errorf("%s: %w", detail, usecase.ErrYouTubeQuotaExceeded)
	case reason == "invalidTitle" || reason == "invalidDescription":
		return fmt.Errorf("%s: %w", detail, usecase.ErrYouTubeInvalidMetadata)
	case status == http.StatusNotFound:
		return fmt.Errorf("%s: %w", detail, usecase.ErrYouTubeUploadExpired)
	}

	return &usecase.YouTubeError{Reason: detail}
}

// apiErrorBody・apiErrorList・apiErrorItem は、YouTube Data API の誤りの答えの形。
type apiErrorBody struct {
	Error apiErrorList `json:"error"`
}

type apiErrorList struct {
	Errors []apiErrorItem `json:"errors"`
}

type apiErrorItem struct {
	Reason string `json:"reason"`
}

// apiReason は、YouTube Data API の誤りの答え（{"error": {"errors": [{"reason": …}]}}）から、最初の reason を取り出す。
// 読めなければ空にする。
func apiReason(body io.Reader) string {
	var parsed apiErrorBody

	if decode(body, &parsed) != nil || len(parsed.Error.Errors) == 0 {
		return ""
	}

	return parsed.Error.Errors[0].Reason
}

// decode は、答えの本文の JSON を out に読む。
func decode(body io.Reader, out any) error {
	if err := json.NewDecoder(body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func newFormRequest(ctx context.Context, endpoint string, form url.Values) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("new form request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return req, nil
}

// googleError は、Google の誤りの答え（{"error": "invalid_grant", …} か {"error": {"message": …}}）から、
// 鍵を含まない error の名前だけを取り出して「 (invalid_grant)」の形で返す。読めなければ空にする。
func googleError(body io.Reader) string {
	var parsed map[string]any
	if json.NewDecoder(body).Decode(&parsed) != nil {
		return ""
	}

	if name, ok := parsed["error"].(string); ok && name != "" {
		return " (" + name + ")"
	}

	return ""
}
