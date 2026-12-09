package relay

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	mapsPath   = "/pc/maps/"
	imagesPath = "/pc/images/"
	// maxAnswerBytes は、取り次ぎ役の答えの本文を読む上限（答えは {"revision":1} や {"code":"FAILED","field":"map"} の形で短い）。
	maxAnswerBytes = 4096
)

var _ usecase.PublicMapClient = (*PublicMapClient)(nil)

// errPublicMapFailed は、取り次ぎ役が公開の情報か画像を置けなかったか消せなかったこと（設計書の failed と、思わない答え）。
var errPublicMapFailed = errors.New("relay: public map failed")

// PublicMapClient は、取り次ぎ役の公開の情報と画像を HTTPS で置き、消す（設計書の「公開の情報を置く・消す」）。
type PublicMapClient struct {
	httpClient *http.Client
}

// NewPublicMapClient は PublicMapClient を作る。
func NewPublicMapClient(httpClient *http.Client) *PublicMapClient {
	return &PublicMapClient{httpClient: httpClient}
}

// outgoing は、取り次ぎ役に送る1回の要求。本文が無ければ contentType を空にする。
type outgoing struct {
	method, target, contentType string
	body                        []byte
}

// putMapBody は PUT /pc/maps/{slug} の本文（設計書の要求の項目。名前は snake_case のまま）。
type putMapBody struct {
	Revision   int64           `json:"revision"`
	Viewer     string          `json:"viewer"`
	Passphrase *passphraseBody `json:"passphrase"`
	Map        mapBody         `json:"map"`
}

// passphraseBody は、合言葉の塩付きのハッシュ。塩とハッシュは16進の小文字で送る。
type passphraseBody struct {
	Salt       string `json:"salt"`
	Iterations int    `json:"iterations"`
	Hash       string `json:"hash"`
}

type mapBody struct {
	Name   string         `json:"name"`
	Videos []mapVideoBody `json:"videos"`
}

// mapVideoBody は、公開の情報の動画1本。元の動画の切り出し元・切り出し点・用語と、まだ撮っていない画像は null にする。
type mapVideoBody struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	ParentVideoID  *string `json:"parent_video_id"`
	CutTimeMs      *int64  `json:"cut_time_ms"`
	Term           *string `json:"term"`
	DurationMs     int64   `json:"duration_ms"`
	YouTubeVideoID string  `json:"youtube_video_id"`
	StartImageHash *string `json:"start_image_hash"`
	CutImageHash   *string `json:"cut_image_hash"`
}

// PutImage は、画像を PUT /pc/images/{slug}/{image_hash} で置く。住所のハッシュは本体の SHA-256。
func (c *PublicMapClient) PutImage(
	ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, jpeg []byte,
) error {
	sum := sha256.Sum256(jpeg)
	target := cred.RelayURL() + imagesPath + url.PathEscape(slug.String()) + "/" + hex.EncodeToString(sum[:])

	return c.send(ctx, cred, outgoing{method: http.MethodPut, target: target, contentType: "image/jpeg", body: jpeg})
}

// PutMap は、公開の情報の全体を PUT /pc/maps/{slug} で置き換える。
func (c *PublicMapClient) PutMap(
	ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, m usecase.PublicMap,
) error {
	body, err := json.Marshal(newPutMapBody(m))
	if err != nil {
		return fmt.Errorf("encode public map: %w", err)
	}

	return c.send(ctx, cred, outgoing{
		method:      http.MethodPut,
		target:      cred.RelayURL() + mapsPath + url.PathEscape(slug.String()),
		contentType: "application/json",
		body:        body,
	})
}

// DeleteMap は、公開の情報と画像を DELETE /pc/maps/{slug}?revision=<revision> で消す。
func (c *PublicMapClient) DeleteMap(
	ctx context.Context, cred *relaycredential.Credential, slug publication.Slug, revision int64,
) error {
	target := cred.RelayURL() + mapsPath + url.PathEscape(
		slug.String(),
	) + "?revision=" + strconv.FormatInt(
		revision,
		10,
	)

	return c.send(ctx, cred, outgoing{method: http.MethodDelete, target: target})
}

// send は、PC の鍵を付けて1回送る。200 なら成功、409（STALE）なら取り次ぎ役の今の revision を持つ
// *usecase.PublicMapStaleError、401（UNAUTHORIZED）なら usecase.ErrPublicMapUnauthorized、ほかは失敗にする。
// 答えが届かなければ（結果が分からない）送れなかった誤りのまま返し、呼び手が同じ revision で送り直す。
func (c *PublicMapClient) send(ctx context.Context, cred *relaycredential.Credential, out outgoing) error {
	req, err := http.NewRequestWithContext(ctx, out.method, out.target, bytes.NewReader(out.body))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cred.PCKey())

	if out.contentType != "" {
		req.Header.Set("Content-Type", out.contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send %s: %w", out.method, err)
	}

	answer, readErr := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))
	if err := errors.Join(readErr, resp.Body.Close()); err != nil {
		return fmt.Errorf("read answer: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusConflict:
		return staleError(answer)
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: status %d: %s", usecase.ErrPublicMapUnauthorized, resp.StatusCode, answer)
	default:
		return fmt.Errorf("%w: status %d: %s", errPublicMapFailed, resp.StatusCode, answer)
	}
}

func newPutMapBody(m usecase.PublicMap) putMapBody {
	videos := make([]mapVideoBody, 0, len(m.Videos))

	for _, v := range m.Videos {
		item := mapVideoBody{
			ID:             v.ID.String(),
			Title:          v.Title,
			DurationMs:     v.DurationMs,
			YouTubeVideoID: v.YouTubeVideoID.String(),
			StartImageHash: nullIfEmpty(v.StartImageHash),
			CutImageHash:   nullIfEmpty(v.CutImageHash),
		}

		if v.ParentVideoID != "" {
			parent, at, term := v.ParentVideoID.String(), v.CutTimeMs, v.Term
			item.ParentVideoID, item.CutTimeMs, item.Term = &parent, &at, &term
		}

		videos = append(videos, item)
	}

	body := putMapBody{Revision: m.Revision, Viewer: string(m.Viewer), Map: mapBody{Name: m.Name, Videos: videos}}

	if m.Passphrase != nil {
		body.Passphrase = &passphraseBody{
			Salt:       hex.EncodeToString(m.Passphrase.Salt()),
			Iterations: m.Passphrase.Iterations(),
			Hash:       hex.EncodeToString(m.Passphrase.Hash()),
		}
	}

	return body
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

// staleError は、STALE の答え answer から取り次ぎ役の今の revision を読む。読めなければ revision を持たない
// usecase.ErrPublicMapStale を返す（呼び手は置き直す版を決められない）。
func staleError(answer []byte) error {
	var body struct {
		Revision *int64 `json:"revision"`
	}

	if err := json.Unmarshal(answer, &body); err != nil || body.Revision == nil {
		return usecase.ErrPublicMapStale
	}

	return &usecase.PublicMapStaleError{Revision: *body.Revision}
}
