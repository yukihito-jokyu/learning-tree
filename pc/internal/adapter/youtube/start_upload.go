package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// mp4Type は、送る動画の種類。
const mp4Type = "video/mp4"

// insertBody は、videos.insert の snippet と status のうち送る項目（設計書の「YouTubeに動画を上げる」の要求の項目）。
type insertBody struct {
	Snippet insertSnippet `json:"snippet"`
	Status  insertStatus  `json:"status"`
}

type insertSnippet struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type insertStatus struct {
	PrivacyStatus           string `json:"privacyStatus"`
	SelfDeclaredMadeForKids bool   `json:"selfDeclaredMadeForKids"`
}

// StartUpload は、videos.insert の再開できる送信を、限定公開（unlisted）で子ども向けではない（selfDeclaredMadeForKids=false）
// 設定で始め、答えの Location の送信先の場所を返す（設計書の「YouTubeに上げる・YouTubeの設定を変える」の2）。
func (c *Client) StartUpload(
	ctx context.Context,
	accessToken string,
	upload usecase.YouTubeUploadStart,
) (string, error) {
	info, err := os.Stat(upload.File)
	if err != nil {
		return "", &usecase.YouTubeError{Reason: "stat mp4: " + err.Error()}
	}

	body, err := json.Marshal(insertBody{
		Snippet: insertSnippet{Title: upload.Metadata.Title(), Description: upload.Metadata.Description()},
		Status:  insertStatus{PrivacyStatus: "unlisted", SelfDeclaredMadeForKids: false},
	})
	if err != nil {
		return "", fmt.Errorf("encode videos.insert: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoints.Upload+"/videos?uploadType=resumable&part=snippet,status",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("new videos.insert request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("X-Upload-Content-Type", mp4Type)
	req.Header.Set("X-Upload-Content-Length", strconv.FormatInt(info.Size(), 10))

	res, err := send(c.http, req, "videos.insert")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", apiError("videos.insert", res)
	}

	location := res.Header.Get("Location")
	if location == "" {
		return "", &usecase.YouTubeError{Reason: "videos.insert: no upload location"}
	}

	return location, nil
}
