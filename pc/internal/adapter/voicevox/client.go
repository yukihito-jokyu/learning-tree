// Package voicevox は、学習者がこの PC で起動した VOICEVOX ENGINE に HTTP で話者を聞く。
package voicevox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// speakersPath は、VOICEVOX ENGINE の話者の一覧の窓口。
	speakersPath = "/speakers"
	// versionPath は、VOICEVOX ENGINE の版の窓口。
	versionPath = "/version"
	// talkType は、話し声のスタイルの種類。種類の無いスタイル（古い VOICEVOX ENGINE）も話し声として扱う（設計書の判断「VOICEVOXは…」）。
	talkType = "talk"
	// maxBodyBytes は、話者の一覧の答えを読む上限。声の画面の値の上限（1MiB）に合わせる。
	maxBodyBytes = 1 << 20
)

var _ usecase.VoicevoxClient = (*Client)(nil)

var errStatus = errors.New("voicevox: unexpected status")

// Client は usecase.VoicevoxClient の HTTP での実装。
type Client struct {
	http *http.Client
}

// speaker は、/speakers の答えの1人のキャラクター。
type speaker struct {
	Name   string  `json:"name"`
	Styles []style `json:"styles"`
}

// style は、キャラクターの声の型の1つ。
type style struct {
	Name string `json:"name"`
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

// NewClient は Client を作る。httpClient は待つ上限を決めたものを main.go から渡す。
// 転送（3xx）にはついていかない。場所を自分の PC の中に絞っても、転送で外へ出ないようにするため。
// 渡された httpClient は変えず、写しに付ける。
func NewClient(httpClient *http.Client) *Client {
	c := *httpClient
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return &Client{http: &c}
}

// Speakers は、baseURL の /speakers を読み、話し声のスタイルをキャラクターとスタイルの組にして、答えの順で返す。
func (c *Client) Speakers(ctx context.Context, baseURL string) ([]usecase.VoicevoxSpeaker, error) {
	endpoint := strings.TrimSuffix(baseURL, "/") + speakersPath

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("new speakers request: %w", err)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get speakers: %w", err)
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %d", errStatus, res.StatusCode)
	}

	var body []speaker
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBodyBytes)).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode speakers: %w", err)
	}

	out := []usecase.VoicevoxSpeaker{}

	for _, sp := range body {
		for _, st := range sp.Styles {
			if st.Type != "" && st.Type != talkType {
				continue
			}

			out = append(out, usecase.VoicevoxSpeaker{ID: st.ID, Name: sp.Name, Style: st.Name})
		}
	}

	return out, nil
}

// Version は、baseURL の /version を読み、VOICEVOX ENGINE の版の文字列を返す（設計書の「VOICEVOX ENGINEの版と話者を読む」）。
// /version は版を JSON の文字列（"0.25.0" など）で返す。
func (c *Client) Version(ctx context.Context, baseURL string) (string, error) {
	endpoint := strings.TrimSuffix(baseURL, "/") + versionPath

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("new version request: %w", err)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("get version: %w", err)
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: %d", errStatus, res.StatusCode)
	}

	var version string
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBodyBytes)).Decode(&version); err != nil {
		return "", fmt.Errorf("decode version: %w", err)
	}

	return version, nil
}
