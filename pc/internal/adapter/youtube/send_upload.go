package youtube

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// statusResumeIncomplete は、再開できる送信で、まだ全部が届いていないことを表す答え（308 Resume Incomplete）。
const statusResumeIncomplete = http.StatusPermanentRedirect

// SendUpload は、送信先の場所 uploadURL に、送信がどこまで届いたかを問い合わせ（Content-Range: bytes */<大きさ>）、
// 届いていない続きから MP4 の file を送って、YouTube が返した動画の ID を返す（設計書の「YouTubeに動画を上げる」の再送・重複）。
// 問い合わせで届き終えていれば、送らずに ID を返す。本体を送った後に答えが届かないか、YouTube が 5xx を返したら
// usecase.ErrYouTubeResultUnknown を返す（もう一度試すと、この問い合わせで終わっていたかを確かめる）。
func (c *Client) SendUpload(ctx context.Context, accessToken, uploadURL, file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", &usecase.YouTubeError{Reason: "open mp4: " + err.Error()}
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", &usecase.YouTubeError{Reason: "stat mp4: " + err.Error()}
	}

	size := info.Size()

	offset, id, err := c.queryUpload(ctx, accessToken, uploadURL, size)
	if err != nil || id != "" {
		return id, err
	}

	if _, err = f.Seek(offset, io.SeekStart); err != nil {
		return "", &usecase.YouTubeError{Reason: "seek mp4: " + err.Error()}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, io.NopCloser(f))
	if err != nil {
		return "", fmt.Errorf("new upload request: %w", err)
	}

	req.ContentLength = size - offset
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", mp4Type)
	req.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, size-1, size))

	// 本体の送信は動画の大きさしだいで長くかかるので、1回の答えを待つ上限（http.Client の Timeout）を外す。
	// 止めるのは、学習者の取り消しと PC アプリの終了（ctx）だけにする
	res, err := c.uploadClient(false).Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("upload: %w: %w", usecase.ErrYouTubeCanceled, ctx.Err())
		}

		return "", fmt.Errorf("upload: %s: %w", err.Error(), usecase.ErrYouTubeResultUnknown)
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusOK || res.StatusCode == http.StatusCreated:
		return videoID(res.Body)
	case res.StatusCode == statusResumeIncomplete:
		return "", &usecase.YouTubeError{Reason: "upload: ended before the whole file arrived"}
	case res.StatusCode >= http.StatusInternalServerError:
		return "", fmt.Errorf("upload: status %d: %w", res.StatusCode, usecase.ErrYouTubeResultUnknown)
	}

	return "", apiError("upload", res)
}

// UploadStatus は、送信先の場所 uploadURL に、大きさ size の MP4 の送信が届き終えたかを1回だけ問い合わせる。終えていれば
// YouTube が返した動画の ID を、まだなら空を返す。404 なら usecase.ErrYouTubeUploadExpired を返す。
func (c *Client) UploadStatus(ctx context.Context, accessToken, uploadURL string, size int64) (string, error) {
	_, id, err := c.queryUpload(ctx, accessToken, uploadURL, size)

	return id, err
}

// queryUpload は、送信先の場所に送信がどこまで届いたかを問い合わせる。届き終えていれば YouTube の動画の ID を、
// まだなら次に送るバイトの位置を返す。
func (c *Client) queryUpload(ctx context.Context, accessToken, uploadURL string, size int64) (int64, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, http.NoBody)
	if err != nil {
		return 0, "", fmt.Errorf("new upload status request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Range", "bytes */"+strconv.FormatInt(size, 10))

	res, err := send(c.uploadClient(true), req, "upload status")
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		id, err := videoID(res.Body)

		return 0, id, err

	case statusResumeIncomplete:
		return receivedBytes(res.Header.Get("Range")), "", nil
	}

	return 0, "", apiError("upload status", res)
}

// uploadClient は、送信に使う http.Client を返す。308 を転送と取り違えて追わないようにし、withTimeout が false なら
// 1回の答えを待つ上限を外す。
func (c *Client) uploadClient(withTimeout bool) *http.Client {
	hc := *c.http
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	if !withTimeout {
		hc.Timeout = 0
	}

	return &hc
}

// receivedBytes は、308 の Range（「bytes=0-<最後に届いたバイト>」）から、次に送るバイトの位置を返す。無いか読めなければ 0 にする。
func receivedBytes(header string) int64 {
	_, last, ok := strings.Cut(strings.TrimPrefix(header, "bytes="), "-")
	if !ok {
		return 0
	}

	n, err := strconv.ParseInt(last, 10, 64)
	if err != nil || n < 0 {
		return 0
	}

	return n + 1
}

// videoID は、送り終えた答えの本文（videos のリソース）から動画の ID を読む。
func videoID(body io.Reader) (string, error) {
	var parsed struct {
		ID string `json:"id"`
	}

	if err := decode(io.LimitReader(body, maxResponseSize), &parsed); err != nil || parsed.ID == "" {
		return "", &usecase.YouTubeError{Reason: "upload: no video id in response"}
	}

	return parsed.ID, nil
}
