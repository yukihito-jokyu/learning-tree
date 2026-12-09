package youtube

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// formClientID は、Google の OAuth の要求の、OAuth クライアントの ID の欄の名前。
const formClientID = "client_id"

// Refresh は、更新用の鍵を Google の鍵の窓口でアクセスの鍵に換える。鍵が失効したか取り消された（invalid_grant）か、
// OAuth クライアントが消された（invalid_client）ときは usecase.ErrYouTubeAuthRequired を返す（設定でつなぎ直す）。
func (c *Client) Refresh(ctx context.Context, client *youtubeaccount.Client, refreshToken string) (string, error) {
	req, err := newFormRequest(ctx, c.endpoints.Exchange, url.Values{
		formClientID:    {client.ID()},
		"client_secret": {client.Secret()},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
	})
	if err != nil {
		return "", err
	}

	res, err := send(c.http, req, "token refresh")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	body := io.LimitReader(res.Body, maxResponseSize)
	if res.StatusCode != http.StatusOK {
		name := googleError(body)
		if name == " (invalid_grant)" || name == " (invalid_client)" {
			return "", fmt.Errorf(
				"token refresh: status %d%s: %w",
				res.StatusCode,
				name,
				usecase.ErrYouTubeAuthRequired,
			)
		}

		return "", &usecase.YouTubeError{Reason: fmt.Sprintf("token refresh: status %d%s", res.StatusCode, name)}
	}

	// 答えの項目は snake_case なので、adapter の JSON の決まり（camelCase のタグ）に当たらないよう map で読む
	var parsed map[string]any
	if err := decode(body, &parsed); err != nil {
		return "", &usecase.YouTubeError{Reason: "token refresh: decode response"}
	}

	access, _ := parsed["access_token"].(string)
	if access == "" {
		return "", &usecase.YouTubeError{Reason: "token refresh: no access token"}
	}

	return access, nil
}
