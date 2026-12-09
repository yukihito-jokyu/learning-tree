package wrangler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// notLoggedIn は、wrangler auth token がログインしていないときに出す文の頭。
const notLoggedIn = "Not logged in."

// authToken は、wrangler auth token --json の答え。
type authToken struct {
	kind  string
	token string
	key   string
	email string
}

// HasZone は、wrangler のログインの鍵で Cloudflare の API のゾーンの一覧を引き、host かその上の住所のゾーンがあるかを返す。
// 鍵は命令の引数・誤り・ログに入れない。
func (c *Client) HasZone(ctx context.Context, host relaycredential.Host) (bool, error) {
	if err := c.install(ctx); err != nil {
		return false, err
	}

	out, err := c.run(ctx, nil, "auth", "token", "--json")
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			return false, err
		}

		// ログインしていないときだけ「Not logged in.」で終わる。ほかの理由は誤りのまま返す（鍵は出力に出ない）
		if bytes.Contains(out, []byte(notLoggedIn)) {
			return false, usecase.ErrWranglerLogin
		}

		return false, fmt.Errorf("%w: auth token: %s", errWranglerFailed, lastLines(out, 1))
	}

	token, err := parseAuthToken(out)
	if err != nil {
		return false, err
	}

	for _, name := range zoneCandidates(host) {
		found, err := c.findZone(ctx, token, name)
		if err != nil {
			return false, err
		}

		if found {
			return true, nil
		}
	}

	return false, nil
}

// findZone は、Cloudflare の API の GET /zones?name= で、name のゾーンがあるかを返す。
func (c *Client) findZone(ctx context.Context, token authToken, name string) (bool, error) {
	u := c.apiBase + "/zones?" + url.Values{keyName: {name}}.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return false, fmt.Errorf("build zones request: %w", err)
	}

	if token.kind == tokenAPIKey {
		req.Header.Set("X-Auth-Key", token.key)
		req.Header.Set("X-Auth-Email", token.email)
	} else {
		req.Header.Set("Authorization", "Bearer "+token.token)
	}

	res, err := c.hc.Do(req)
	if err != nil {
		return false, fmt.Errorf("get zones: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("%w: status %d", errZoneLookup, res.StatusCode)
	}

	var body struct {
		Result []json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return false, fmt.Errorf("%w: decode: %w", errZoneLookup, err)
	}

	return len(body.Result) > 0, nil
}

// zoneCandidates は、host とその上の住所を、長い順に返す（study.yukihi.tokyo なら study.yukihi.tokyo と yukihi.tokyo）。
func zoneCandidates(host relaycredential.Host) []string {
	labels := strings.Split(host.String(), ".")

	names := make([]string, 0, len(labels))
	for i := 0; len(labels)-i >= minZoneLabels; i++ {
		names = append(names, strings.Join(labels[i:], "."))
	}

	return names
}

// parseAuthToken は、wrangler auth token --json の答えを読む。値は誤りの文に入れない。
func parseAuthToken(out []byte) (authToken, error) {
	var values map[string]string

	start := bytes.IndexByte(out, '{')
	if start < 0 {
		return authToken{}, errAuthToken
	}

	if err := json.Unmarshal(out[start:], &values); err != nil {
		return authToken{}, errAuthToken
	}

	t := authToken{kind: values["type"], token: values["token"], key: values["key"], email: values["email"]}
	if (t.kind == tokenAPIKey && (t.key == "" || t.email == "")) || (t.kind != tokenAPIKey && t.token == "") {
		return authToken{}, errAuthToken
	}

	return t, nil
}
