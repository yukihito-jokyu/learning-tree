package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.YouTubeUpdateClient = (*Client)(nil)

// videoList は、videos.list の答えのうち読む項目。
type videoList struct {
	Items []videoResource `json:"items"`
}

// videoResource は、YouTube の動画1本の、id と snippet と status。snippet と status は、読んだ項目のうち読むだけの項目
// （readOnlySnippet・readOnlyStatus）を除いて送り返す（videos.update は、送った部分のうち送らなかった項目を消すため。設計書の
// 「YouTubeの設定を変える」の要求の欠落と未知項目）。
type videoResource struct {
	ID      string                     `json:"id"`
	Snippet map[string]json.RawMessage `json:"snippet,omitempty"`
	Status  map[string]json.RawMessage `json:"status,omitempty"`
}

// readOnlySnippet と readOnlyStatus は、Video のリソースの資料で「Output only.」の項目（videos.update の資料では「can't be
// set」）。送り返さない。
var (
	readOnlySnippet = []string{
		"publishedAt", "channelId", "thumbnails", "channelTitle", "liveBroadcastContent", "localized",
	}
	readOnlyStatus = []string{"uploadStatus", "failureReason", "rejectionReason", "madeForKids"}
)

// UpdateVideo は、videos.list で今の snippet か status を読み、変える項目だけを置き換えて videos.update で送る（設計書の
// 「YouTubeに上げる・YouTubeの設定を変える」の4）。公開の設定を変えるときは status を、題を変えるときは snippet を送り、両方なら
// part=snippet,status で一度に送る。status を送るときは selfDeclaredMadeForKids=false を必ず送り、公開の予約（publishAt）は
// 消す。変えた後の公開の設定を返す（status を送らなかったときは空）。動画が無ければ usecase.ErrYouTubeVideoNotFound、
// videos.update を送った後に答えが届かなければ usecase.ErrYouTubeResultUnknown を返す。
func (c *Client) UpdateVideo(
	ctx context.Context,
	accessToken string,
	change usecase.YouTubeVideoChange,
) (string, error) {
	parts := updateParts(change)
	if len(parts) == 0 {
		return "", &usecase.YouTubeError{Reason: "videos.update: nothing to change"}
	}

	part := strings.Join(parts, ",")

	current, err := c.readVideo(ctx, accessToken, change.ID, part)
	if err != nil {
		return "", err
	}

	body, err := changedVideo(current, change)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		c.endpoints.API+"/videos?"+url.Values{"part": {part}}.Encode(),
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("new videos.update request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	res, err := send(c.http, req, "videos.update")
	if err != nil {
		if errors.Is(err, usecase.ErrYouTubeCanceled) {
			return "", err
		}

		// 送った後に答えが届かなかった。同じ値を送り直しても結果は同じなので、もう一度試すと送り直す
		return "", fmt.Errorf("videos.update: %w: %w", usecase.ErrYouTubeResultUnknown, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", updateError("videos.update", res)
	}

	if change.Privacy == "" {
		return "", nil
	}

	var updated videoResource
	if err := decode(io.LimitReader(res.Body, maxResponseSize), &updated); err != nil {
		return "", fmt.Errorf("videos.update: %w: %w", usecase.ErrYouTubeResultUnknown, err)
	}

	var privacy string
	if err := json.Unmarshal(updated.Status["privacyStatus"], &privacy); err != nil {
		return "", fmt.Errorf("videos.update: no privacy status: %w: %w", usecase.ErrYouTubeResultUnknown, err)
	}

	return privacy, nil
}

// readVideo は、videos.list で動画 id の part の部分を読む。動画が無ければ usecase.ErrYouTubeVideoNotFound を返す。
func (c *Client) readVideo(ctx context.Context, accessToken, id, part string) (videoResource, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.endpoints.API+"/videos?"+url.Values{"part": {part}, "id": {id}}.Encode(),
		http.NoBody,
	)
	if err != nil {
		return videoResource{}, fmt.Errorf("new videos.list request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	res, err := send(c.http, req, "videos.list")
	if err != nil {
		return videoResource{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return videoResource{}, updateError("videos.list", res)
	}

	var list videoList
	if err := decode(io.LimitReader(res.Body, maxResponseSize), &list); err != nil {
		return videoResource{}, &usecase.YouTubeError{Reason: "videos.list: decode response"}
	}

	// 無い動画（消された、別のアカウントの動画）は、200 で items が空になる
	if len(list.Items) == 0 {
		return videoResource{}, fmt.Errorf("videos.list %s: %w", id, usecase.ErrYouTubeVideoNotFound)
	}

	return list.Items[0], nil
}

// updateParts は、change で送る部分（snippet・status）を返す。
func updateParts(change usecase.YouTubeVideoChange) []string {
	var parts []string

	if change.Title != "" {
		parts = append(parts, "snippet")
	}

	if change.Privacy != "" {
		parts = append(parts, "status")
	}

	return parts
}

// changedVideo は、読んだ今の値 current の、change で変える項目だけを置き換えた videos.update の本文を作る。
func changedVideo(current videoResource, change usecase.YouTubeVideoChange) ([]byte, error) {
	out := videoResource{ID: current.ID}

	var err error

	if change.Title != "" {
		snippet := writable(current.Snippet, readOnlySnippet)
		if out.Snippet, err = withField(snippet, "title", change.Title); err != nil {
			return nil, err
		}
	}

	if change.Privacy != "" {
		// 公開の予約（publishAt）は送らずに消す。送るのは unlisted か private だけで、予約が残ると非公開にしても予約の時刻に
		// 公開されるため
		status := writable(current.Status, readOnlyStatus)
		delete(status, "publishAt")

		if out.Status, err = withField(status, "privacyStatus", change.Privacy); err != nil {
			return nil, err
		}

		if out.Status, err = withField(out.Status, "selfDeclaredMadeForKids", false); err != nil {
			return nil, err
		}
	}

	body, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encode videos.update: %w", err)
	}

	return body, nil
}

// writable は、part の写しから、読むだけの項目 readOnly を除いたものを返す（part は変えない）。
func writable(part map[string]json.RawMessage, readOnly []string) map[string]json.RawMessage {
	out := maps.Clone(part)
	for _, name := range readOnly {
		delete(out, name)
	}

	return out
}

// withField は、part の写しの name を value にしたものを返す（part は変えない）。
func withField(part map[string]json.RawMessage, name string, value any) (map[string]json.RawMessage, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", name, err)
	}

	out := maps.Clone(part)
	if out == nil {
		out = map[string]json.RawMessage{}
	}

	out[name] = b

	return out, nil
}

// updateError は、videos.list と videos.update の 2xx でない答えを、設計書の「YouTubeの設定を変える」の区別に変える。
// 404 は動画が無い（NOT_FOUND）、videos.update の 403 forbidden は持ち主でない（公式の errors の資料の「The request isn't
// properly authorized to update this video.」）、ほかは apiError と同じ（401 は許可の失効、quotaExceeded は上限、invalidTitle は
// 題の誤り）。
func updateError(name string, res *http.Response) error {
	if res.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s: status 404: %w", name, usecase.ErrYouTubeVideoNotFound)
	}

	reason := apiReason(io.LimitReader(res.Body, maxResponseSize))
	if name == "videos.update" && res.StatusCode == http.StatusForbidden && reason == "forbidden" {
		return fmt.Errorf("%s: status 403 (forbidden): %w", name, usecase.ErrYouTubeNotOwner)
	}

	return reasonError(name, res.StatusCode, reason)
}
