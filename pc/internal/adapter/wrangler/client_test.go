//go:build !windows

package wrangler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeNPM は、npm ci の代わりに wrangler の入口だけを置き、呼ばれたことを log に残す。
const fakeNPM = `#!/bin/sh
echo "npm $*" >> "$FAKE_LOG"
mkdir -p node_modules/wrangler/bin
: > node_modules/wrangler/bin/wrangler.js
`

// coloredError は、wrangler が色の符号を付けて出す ERROR の行（printf の %b で読む形）。
const coloredError = `\033[31m✘ \033[41;31m[\033[41;97mERROR\033[41;31m]\033[0m \033[1mfetch failed\033[0m\n`

// fakeNode は、node <wrangler の入口> <引数> の代わりに、引数を log に残し、FAKE_<命令> の振る舞いをする。
// deploy では、秘密の値のファイルの中身と、書かれた設定を log に残す。
const fakeNode = `#!/bin/sh
shift
echo "wrangler $*" >> "$FAKE_LOG"
case "$1" in
whoami)
  printf '%b\n' "$FAKE_WHOAMI_OUT"
  # wrangler 4.158.0 は誤りで止まると、最後にログのファイルの場所の行を出す
  [ "${FAKE_WHOAMI_EXIT:-0}" = 0 ] || printf '\360\237\252\265  Logs were written to "/tmp/wrangler.log"\n'
  exit "${FAKE_WHOAMI_EXIT:-0}" ;;
auth)
  printf '%b' "$FAKE_TOKEN"
  [ "${FAKE_TOKEN_EXIT:-0}" = 0 ] || printf '\n\360\237\252\265  Logs were written to "/tmp/wrangler.log"\n'
  exit "${FAKE_TOKEN_EXIT:-0}" ;;
secret)
  printf '%b' "$FAKE_SECRET_OUT"
  exit "${FAKE_SECRET_EXIT:-0}" ;;
deploy)
  prev=""
  for a in "$@"; do
    if [ "$prev" = "--secrets-file" ]; then
      mode=$(ls -l "$a" | cut -c1-10)
      echo "secrets $(cat "$a") $mode" >> "$FAKE_LOG"
    fi
    prev="$a"
  done
  test -f worker/index.js && test -f assets/_headers && echo "bundle ok" >> "$FAKE_LOG"
  if [ -n "$FAKE_DEPLOY_SLEEP" ]; then exec sleep 10; fi
  if [ -n "$FAKE_DEPLOY_FAIL" ]; then i=0; while [ $i -lt 30 ]; do echo "line $i"; i=$((i+1)); done; exit 1; fi
  echo '{"type":"wrangler-session","version":1}' >> "$WRANGLER_OUTPUT_FILE_PATH"
  echo '{"type":"deploy","version":1,"version_id":"v-123"}' >> "$WRANGLER_OUTPUT_FILE_PATH"
  ;;
esac
`

func TestClient_CheckLogin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		env     []string
		wantErr error
		wantMsg string // 誤りの文の終わり（理由の行）
	}{
		{name: "whoami が 0 で終われば、ログインしている"},
		{
			name:    "whoami が 0 以外で終われば WRANGLER_LOGIN",
			env:     []string{"FAKE_WHOAMI_EXIT=1", `FAKE_WHOAMI_OUT={"loggedIn":false}`},
			wantErr: usecase.ErrWranglerLogin,
		},
		{
			name: "通信の失敗で 0 以外なら WRANGLER_LOGIN にせず、ERROR の行を理由に出す",
			env: []string{
				"FAKE_WHOAMI_EXIT=1",
				"FAKE_WHOAMI_OUT=" + coloredError,
			},
			wantErr: errWranglerFailed,
			wantMsg: "whoami: ✘ [ERROR] fetch failed",
		},
		{
			name: "ERROR の行が無ければ、ログの場所の行の前の最後の行を理由に出す",
			env: []string{
				"FAKE_WHOAMI_EXIT=1",
				"FAKE_WHOAMI_OUT=A request to the Cloudflare API (/user/tokens/verify) failed.\n",
			},
			wantErr: errWranglerFailed,
			wantMsg: "whoami: A request to the Cloudflare API (/user/tokens/verify) failed.",
		},
		{
			name: "期限切れで新しくできなければ DEPLOY_FAILED にし、理由を出す",
			env: []string{
				"FAKE_WHOAMI_EXIT=1",
				"FAKE_WHOAMI_OUT=✘ [ERROR] Not logged in. Your auth token has expired and could not be refreshed.",
			},
			wantErr: errWranglerFailed,
			wantMsg: "whoami: ✘ [ERROR] Not logged in. Your auth token has expired and could not be refreshed.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, log := newFakeClient(t, tt.env, nil)

			err := c.CheckLogin(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			checkReason(t, err, tt.wantMsg)

			want := "npm ci --ignore-scripts --no-audit --no-fund\nwrangler whoami --json\n"
			if got := readLog(t, log); got != want {
				t.Errorf("log = %q, want %q", got, want)
			}
		})
	}
}

func TestClient_Install(t *testing.T) {
	t.Parallel()

	c, log := newFakeClient(t, nil, nil)

	for range 2 {
		if err := c.CheckLogin(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	// 同じ版を取り込んであれば、2回目は npm ci を呼ばない
	if got := strings.Count(readLog(t, log), "npm ci"); got != 1 {
		t.Errorf("npm ci called %d times, want 1", got)
	}

	noNode := NewClient(t.TempDir(), "", nil, http.DefaultClient, "")
	if err := noNode.CheckLogin(t.Context()); !errors.Is(err, errNodeNotFound) {
		t.Errorf("err = %v, want %v", err, errNodeNotFound)
	}
}

func TestClient_HasZone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		authJSON  string
		tokenExit string
		zones     map[string]int // 名前ごとに返すゾーンの数
		status    int
		wantAuth  string
		wantNames []string
		want      bool
		wantErr   error
		wantMsg   string // 誤りの文の終わり（理由の行）
	}{
		{
			name:      "上の住所のゾーンがあれば true",
			authJSON:  `{"type":"oauth","token":"tok-secret"}`,
			zones:     map[string]int{"yukihi.tokyo": 1},
			wantAuth:  "Bearer tok-secret",
			wantNames: []string{"study.yukihi.tokyo", "yukihi.tokyo"},
			want:      true,
		},
		{
			name:      "どのゾーンも無ければ false",
			authJSON:  `{"type":"api_token","token":"tok-secret"}`,
			wantAuth:  "Bearer tok-secret",
			wantNames: []string{"study.yukihi.tokyo", "yukihi.tokyo"},
		},
		{
			name:      "API の鍵とメールなら X-Auth-Key で引く",
			authJSON:  `{"type":"api_key","key":"k","email":"e@example.com"}`,
			zones:     map[string]int{"study.yukihi.tokyo": 1},
			wantAuth:  "k e@example.com",
			wantNames: []string{"study.yukihi.tokyo"},
			want:      true,
		},
		{
			name:      "API が 200 以外なら誤りで、DOMAIN_NOT_FOUND にしない",
			authJSON:  `{"type":"oauth","token":"tok-secret"}`,
			status:    http.StatusForbidden,
			wantAuth:  "Bearer tok-secret",
			wantNames: []string{"study.yukihi.tokyo"},
			wantErr:   errZoneLookup,
		},
		{
			name:      "ログインしていなくて鍵を出せなければ WRANGLER_LOGIN",
			authJSON:  "Not logged in. Please run `wrangler login` to authenticate.",
			tokenExit: "1",
			wantErr:   usecase.ErrWranglerLogin,
		},
		{
			name:      "ほかの理由で鍵を出せなければ WRANGLER_LOGIN にせず、ログの場所ではなく理由を出す",
			authJSON:  "✘ [ERROR] A fetch request failed, likely due to a connectivity issue.",
			tokenExit: "1",
			wantErr:   errWranglerFailed,
			wantMsg:   "auth token: ✘ [ERROR] A fetch request failed, likely due to a connectivity issue.",
		},
		{name: "鍵の形が違えば誤り", authJSON: `{"type":"oauth"}`, wantErr: errAuthToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv, seen := newZoneServer(t, tt.zones, tt.status)
			env := []string{"FAKE_TOKEN=" + tt.authJSON, "FAKE_TOKEN_EXIT=" + tt.tokenExit}
			c, _ := newFakeClient(t, env, srv.Client())
			c.apiBase = srv.URL

			got, err := c.HasZone(t.Context(), mustHost(t, "study.yukihi.tokyo"))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			checkReason(t, err, tt.wantMsg)

			checkNoToken(t, err)

			if got != tt.want || strings.Join(seen.names, ",") != strings.Join(tt.wantNames, ",") {
				t.Errorf("got %v names %v, want %v names %v", got, seen.names, tt.want, tt.wantNames)
			}

			if tt.wantAuth != "" && seen.auth != tt.wantAuth {
				t.Errorf("auth = %q, want %q", seen.auth, tt.wantAuth)
			}
		})
	}
}

func TestClient_Deploy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		env         []string
		input       usecase.WranglerDeployment
		wantVersion string
		wantLog     []string // log に含まれるはずの行
		wantErr     error
	}{
		{
			name:        "秘密の値を 0600 のファイルで渡して配備し、版の ID を返す",
			input:       usecase.WranglerDeployment{Secrets: map[string]string{"PC_ID": "id"}},
			wantVersion: "v-123",
			wantLog: []string{
				`^wrangler deploy --config wrangler.json --secrets-file /.+/secrets-[0-9]+\.json$`,
				`^secrets {"PC_ID":"id"} -rw-------$`,
				`^bundle ok$`,
			},
		},
		{
			// FCM_SERVICE_ACCOUNT を足して送ると、Worker にある FCM の鍵を上書きする（本体の表 relay_secrets）
			name: "秘密の値のファイルには渡された名前だけを書き、FCM_SERVICE_ACCOUNT を足さない",
			input: usecase.WranglerDeployment{
				Secrets: map[string]string{relaycredential.NamePCID: "id", relaycredential.NamePCKeySHA256: "hash"},
			},
			wantVersion: "v-123",
			wantLog:     []string{`^secrets {"PC_ID":"id","PC_KEY_SHA256":"hash"} -rw-------$`},
		},
		{
			name:        "秘密の値が無ければ --secrets-file を付けない",
			input:       usecase.WranglerDeployment{},
			wantVersion: "v-123",
			wantLog:     []string{`^wrangler deploy --config wrangler.json$`},
		},
		{
			name:    "dry-run は --dry-run を付け、版の ID は空",
			input:   usecase.WranglerDeployment{DryRun: true},
			wantLog: []string{`^wrangler deploy --config wrangler.json --dry-run$`},
		},
		{
			name:    "配備が失敗したら最後の20行を DeployError で返す",
			env:     []string{"FAKE_DEPLOY_FAIL=1"},
			input:   usecase.WranglerDeployment{},
			wantErr: &usecase.DeployError{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, log := newFakeClient(t, tt.env, nil)
			tt.input.Host = mustHost(t, "study.yukihi.tokyo")
			leaveTempFiles(t, c.dir)

			got, err := c.Deploy(t.Context(), tt.input)
			if tt.wantErr != nil {
				checkDeployFailed(t, err)

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got != tt.wantVersion {
				t.Errorf("version = %q, want %q", got, tt.wantVersion)
			}

			checkLog(t, readLog(t, log), tt.wantLog)
			checkNoTempLeft(t, c.dir)
			checkConfig(t, c.dir)
		})
	}
}

// TestClient_Deploy_Canceled は、配備の途中で ctx が止まったら、wrangler の失敗（DeployError）ではなく
// 止めたことを返すことを確かめる（Cloudflare が新しい版になったかは分からないため）。
func TestClient_Deploy_Canceled(t *testing.T) {
	t.Parallel()

	c, _ := newFakeClient(t, []string{"FAKE_DEPLOY_SLEEP=1"}, nil)

	// 取り込みを先に済ませ、止めるのを wrangler deploy の途中にする
	if err := c.install(t.Context()); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(time.Second, cancel)

	_, err := c.Deploy(ctx, usecase.WranglerDeployment{Host: mustHost(t, "study.yukihi.tokyo")})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want %v", err, context.Canceled)
	}

	if _, ok := errors.AsType[*usecase.DeployError](err); ok {
		t.Errorf("err = %v, want not a DeployError", err)
	}

	checkNoTempLeft(t, c.dir)
}

// TestClient_HasZone_NoRedirect は、Cloudflare の API が転送を返しても、鍵を転送先に送らずに誤りにすることを確かめる。
func TestClient_HasZone_NoRedirect(t *testing.T) {
	t.Parallel()

	var leaked atomic.Bool

	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked.Store(true) }))
	t.Cleanup(target.Close)

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/zones", http.StatusFound)
	}))
	t.Cleanup(redirect.Close)

	env := []string{`FAKE_TOKEN={"type":"api_key","key":"k","email":"e@example.com"}`}
	c, _ := newFakeClient(t, env, &http.Client{})
	c.apiBase = redirect.URL

	if _, err := c.HasZone(t.Context(), mustHost(t, "study.yukihi.tokyo")); !errors.Is(err, errZoneLookup) {
		t.Fatalf("err = %v, want %v", err, errZoneLookup)
	}

	if leaked.Load() {
		t.Error("the redirect target received the request")
	}
}

// TestConfig_MatchesRelay は、書く設定が relay/wrangler.jsonc と同じ値か（住所と同梱の場所のほか）を確かめる。
func TestConfig_MatchesRelay(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "relay", "wrangler.jsonc"))
	if err != nil {
		t.Fatal(err)
	}

	var relay map[string]any
	if err := json.Unmarshal(jsonc(raw), &relay); err != nil {
		t.Fatal(err)
	}

	ours := roundTrip(t, config(mustHost(t, "study.yukihi.tokyo")))

	delete(relay, "$schema")
	delete(relay, "main")

	relayAssets, _ := relay["assets"].(map[string]any)
	oursAssets, _ := ours["assets"].(map[string]any)

	delete(relayAssets, "directory")
	delete(oursAssets, "directory")

	for _, key := range []string{"main", "routes", "no_bundle"} {
		delete(ours, key)
	}

	a, errA := json.Marshal(relay)
	b, errB := json.Marshal(ours)

	if errA != nil || errB != nil || string(a) != string(b) {
		t.Errorf("config differs from relay/wrangler.jsonc:\nrelay %s\nours  %s", a, b)
	}
}

// zoneRequests は、手元の Cloudflare の API が受けたゾーンの名前と認証の見出し。
type zoneRequests struct {
	names []string
	auth  string
}

// newZoneServer は、名前ごとに zones の数のゾーンを返す手元の Cloudflare の API を立てる。status が 0 でなければその状態を返す。
func newZoneServer(t *testing.T, zones map[string]int, status int) (*httptest.Server, *zoneRequests) {
	t.Helper()

	seen := &zoneRequests{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		seen.names = append(seen.names, name)

		seen.auth = r.Header.Get("Authorization") + r.Header.Get("X-Auth-Key")
		if email := r.Header.Get("X-Auth-Email"); email != "" {
			seen.auth += " " + email
		}

		if status != 0 {
			w.WriteHeader(status)

			return
		}

		result := make([]map[string]string, zones[name])
		for i := range result {
			result[i] = map[string]string{"name": name}
		}

		if err := json.NewEncoder(w).Encode(map[string]any{"success": true, "result": result}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)

	return srv, seen
}

// checkNoToken は、誤りの文にログインの鍵が入っていないことを確かめる。
func checkNoToken(t *testing.T, err error) {
	t.Helper()

	if err != nil && strings.Contains(err.Error(), "tok-secret") {
		t.Errorf("err %q contains the token", err)
	}
}

// checkDeployFailed は、配備の失敗が wrangler の出力の最後の20行を持つ DeployError かを確かめる。
func checkDeployFailed(t *testing.T, err error) {
	t.Helper()

	deployErr, ok := errors.AsType[*usecase.DeployError](err)
	if !ok {
		t.Fatalf("err = %v, want DeployError", err)
	}

	if !strings.HasPrefix(deployErr.Output, "line 10") || strings.Count(deployErr.Output, "\n") != outputLines-1 {
		t.Errorf("Output = %q, want last 20 lines", deployErr.Output)
	}
}

// checkLog は、log の行に patterns のそれぞれに合う行があるかを確かめる。
func checkLog(t *testing.T, log string, patterns []string) {
	t.Helper()

	lines := strings.Split(log, "\n")

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if !slices.ContainsFunc(lines, re.MatchString) {
			t.Errorf("log %q has no line matching %q", lines, pattern)
		}
	}
}

func newFakeClient(t *testing.T, env []string, hc *http.Client) (*Client, string) {
	t.Helper()

	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "log")

	for name, body := range map[string]string{"node": fakeNode, "npm": fakeNPM} {
		writeScript(t, filepath.Join(bin, name), body)
	}

	environ := append([]string{"PATH=/usr/bin:/bin", "FAKE_LOG=" + log}, env...)

	if hc == nil {
		hc = http.DefaultClient
	}

	return NewClient(filepath.Join(t.TempDir(), "deploy"), filepath.Join(bin, "node"), environ, hc, ""), log
}

func readLog(t *testing.T, log string) string {
	t.Helper()

	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// leaveTempFiles は、前の配備が途中で止まって残した、秘密の値と出力の一時のファイルを置く。
func leaveTempFiles(t *testing.T, dir string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"secrets-1.json", "output-1.ndjson"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// checkReason は、want が空でなければ、誤りの文が want（wrangler が止まった理由の行）で終わることを確かめる。
func checkReason(t *testing.T, err error, want string) {
	t.Helper()

	if want != "" && !strings.HasSuffix(err.Error(), want) {
		t.Errorf("err = %q, want suffix %q", err, want)
	}
}

// checkNoTempLeft は、秘密の値と出力の一時のファイルが deploy に残っていないことを確かめる。
func checkNoTempLeft(t *testing.T, dir string) {
	t.Helper()

	for _, pattern := range []string{"secrets-*", "output-*"} {
		left, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil || len(left) > 0 {
			t.Errorf("left %v", left)
		}
	}
}

// checkConfig は、書いた設定の住所と同梱の場所を確かめる。
func checkConfig(t *testing.T, dir string) {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, configName))
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err = json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	noBundle, _ := got["no_bundle"].(bool)
	workersDev, _ := got["workers_dev"].(bool)

	routes, err := json.Marshal(got["routes"])
	if err != nil || string(routes) != `[{"custom_domain":true,"pattern":"study.yukihi.tokyo"}]` ||
		got["main"] != "worker/index.js" || !noBundle || workersDev {
		t.Errorf("config = %s", data)
	}
}

func roundTrip(t *testing.T, v map[string]any) map[string]any {
	t.Helper()

	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	return out
}

var (
	lineComment   = regexp.MustCompile(`(?m)^\s*//.*$`)
	trailingComma = regexp.MustCompile(`,(\s*[}\]])`)
)

// jsonc は、行の頭からの // の注釈と、閉じ括弧の前のカンマを除いて JSON にする（relay/wrangler.jsonc の書き方に足りる分だけ）。
func jsonc(raw []byte) []byte {
	return trailingComma.ReplaceAll(lineComment.ReplaceAll(raw, nil), []byte("$1"))
}

func mustHost(t *testing.T, s string) relaycredential.Host {
	t.Helper()

	h, err := relaycredential.ParseHost(s)
	if err != nil {
		t.Fatal(err)
	}

	return h
}
