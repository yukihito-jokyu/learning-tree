// Package wrangler は、配備の命令が、アプリに同梱した取り次ぎ役のまとめた中身と公開ページを、
// 版を固定して取り込んだ wrangler で学習者の Cloudflare のアカウントに配備する（表 app_data_folder の deploy）。
package wrangler

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// entry は、取り込んだ wrangler の命令の入口（deploy の中の場所）。
	entry = "node_modules/wrangler/bin/wrangler.js"
	// installedLockName は、取り込みが終わったときに写す package-lock.json の名前。同梱の版と同じなら取り込み直さない。
	installedLockName = ".installed-package-lock.json"
	// configName は、表 relay_wrangler_config の雛形に公開の住所を入れて書く設定のファイル。
	configName = "wrangler.json"
	// workerDir と assetsDir は、同梱の取り次ぎ役のまとめた中身と公開ページを書き出す deploy の中のフォルダ。
	workerDir = "worker"
	assetsDir = "assets"
	// bundleRoot は、同梱したものの embed の中の根。
	bundleRoot = "dist"

	// installTimeout は、npm ci の取り込みを待つ上限。
	installTimeout = 10 * time.Minute
	// waitDelay は、ctx が止まった後に、子のプロセスが出力を閉じるのを待つ上限。
	waitDelay = 5 * time.Second
	// outputLines は、配備が失敗したときに見せる wrangler の出力の行の数（設計書の deploy_failed の message）。
	outputLines = 20
	// minZoneLabels は、ゾーンとして調べる住所の区切りの数の下限（トップレベルドメインだけは調べない）。
	minZoneLabels = 2

	// workerName・compatibilityDate は表 relay_wrangler_config の name と compatibility_date。
	// relay/wrangler.jsonc と同じ値にする（client_test.go が突き合わせる）。
	workerName        = "learning-tree-relay"
	compatibilityDate = "2026-11-05"

	// tokenAPIKey は、wrangler auth token --json の type のうち、API の鍵とメールの組（ほかは Bearer の鍵）。
	tokenAPIKey = "api_key"
	// keyName は、ゾーンの一覧の問い合わせと wrangler の設定の name の項目。
	keyName = "name"

	dirPerm  = 0o750
	filePerm = 0o600
)

// npmFiles は、wrangler の版を固定した package.json と package-lock.json。
//
//go:embed npm/package.json npm/package-lock.json
var npmFiles embed.FS

// bundle は、取り次ぎ役のまとめた中身（dist/worker/index.js）と公開ページのビルド（dist/assets。_headers を含む）。
// task build:deploy が作る。
//
//go:embed all:dist
var bundle embed.FS

var (
	errNodeNotFound = errors.New("wrangler: node not found in PATH")
	// errWranglerFailed は、wrangler がログインしていないこと以外の理由（通信の失敗・鍵が通らないなど）で止まったことを表す。
	errWranglerFailed = errors.New("wrangler: command failed")
	errNoVersionID    = errors.New("wrangler: no version id in output")
	errAuthToken      = errors.New("wrangler: unexpected auth token")
	errZoneLookup     = errors.New("wrangler: zone lookup failed")
)

var _ usecase.WranglerClient = (*Client)(nil)

// Client は、deploy のフォルダに取り込んだ wrangler を node で動かす。
type Client struct {
	dir     string
	node    string
	environ []string
	hc      *http.Client
	apiBase string
}

// NewClient は Client を作る。dir は deploy のフォルダ、node は node の絶対パス（見つからなければ空）、
// environ は wrangler と npm に渡す環境変数、apiBase は Cloudflare の API の根（https://api.cloudflare.com/client/v4）。
func NewClient(dir, node string, environ []string, hc *http.Client, apiBase string) *Client {
	// Cloudflare の API への鍵（X-Auth-Key など）を転送先へ送らないよう、転送を追わずに答えをそのまま受ける
	noRedirect := *hc
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return &Client{dir: dir, node: node, environ: environ, hc: &noRedirect, apiBase: apiBase}
}

// CheckLogin は wrangler whoami --json で、ログインしているかを確かめる。0以外で終われば usecase.ErrWranglerLogin を返す。
func (c *Client) CheckLogin(ctx context.Context) error {
	if err := c.install(ctx); err != nil {
		return err
	}

	out, err := c.run(ctx, nil, "whoami", "--json")
	if err == nil {
		return nil
	}

	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		return err
	}

	// whoami は、ログインしていないときも通信に失敗したときも終了値1で終わる。ログインしていないときだけ {"loggedIn":false} を出す
	if loggedOut(out) {
		return usecase.ErrWranglerLogin
	}

	return fmt.Errorf("%w: whoami: %s", errWranglerFailed, reason(out))
}

// install は、同梱の版の wrangler がまだ取り込まれていなければ、node と同じフォルダの npm で npm ci する。
// 取り込みのスクリプトは動かさない（esbuild と workerd の実行ファイルは OS ごとの optionalDependencies で入る）。
func (c *Client) install(ctx context.Context) error {
	if c.node == "" {
		return errNodeNotFound
	}

	pkg, err := npmFiles.ReadFile("npm/package.json")
	if err != nil {
		return fmt.Errorf("read package.json: %w", err)
	}

	lock, err := npmFiles.ReadFile("npm/package-lock.json")
	if err != nil {
		return fmt.Errorf("read package-lock.json: %w", err)
	}

	marker := filepath.Join(c.dir, installedLockName)

	installed, err := os.ReadFile(marker)
	if err == nil && bytes.Equal(installed, lock) {
		return nil
	}

	if err := os.MkdirAll(c.dir, dirPerm); err != nil {
		return fmt.Errorf("create deploy dir: %w", err)
	}

	if err := os.Remove(marker); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove installed marker: %w", err)
	}

	for name, data := range map[string][]byte{"package.json": pkg, "package-lock.json": lock} {
		if err := os.WriteFile(filepath.Join(c.dir, name), data, filePerm); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()

	npm := filepath.Join(filepath.Dir(c.node), "npm")

	cmd := exec.CommandContext(ctx, npm, "ci", "--ignore-scripts", "--no-audit", "--no-fund")
	cmd.Dir = c.dir
	cmd.Env = c.environ
	cmd.WaitDelay = waitDelay

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("npm ci: %w: %s", err, lastLines(out, 1))
	}

	if err := os.WriteFile(marker, lock, filePerm); err != nil {
		return fmt.Errorf("write installed marker: %w", err)
	}

	return nil
}

// run は、取り込んだ wrangler を deploy のフォルダで動かし、出力（標準出力と標準エラー）を返す。
func (c *Client) run(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, c.node, append([]string{entry}, args...)...) //nolint:gosec // G204: 決まった入口と検査した引数だけ
	cmd.Dir = c.dir
	cmd.Env = slices.Concat(c.environ, env)
	cmd.WaitDelay = waitDelay

	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("wrangler %s: %w", args[0], err)
	}

	return out, nil
}

// loggedOut は、wrangler whoami --json の出力に {"loggedIn":false} の行があるかを返す。
func loggedOut(out []byte) bool {
	for line := range bytes.Lines(out) {
		var v map[string]any
		if json.Unmarshal(bytes.TrimSpace(line), &v) != nil {
			continue
		}

		if loggedIn, ok := v["loggedIn"].(bool); ok && !loggedIn {
			return true
		}
	}

	return false
}

// ansiEscape は、wrangler が出力に付ける色の符号。
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// logsWritten は、wrangler 4.158.0 が誤りで止まったときに最後に出す、ログのファイルの場所の行に含まれる文。
const logsWritten = "Logs were written to"

// reason は、wrangler が止まった理由の1行を返す。色の符号を外し、[ERROR] の行があれば最初のものを、
// 無ければログのファイルの場所の行を除いた最後の空でない行を返す。
func reason(out []byte) string {
	lines := strings.Split(ansiEscape.ReplaceAllString(string(out), ""), "\n")

	for _, line := range lines {
		if strings.Contains(line, "[ERROR]") {
			return strings.TrimSpace(line)
		}
	}

	for _, line := range slices.Backward(lines) {
		if line = strings.TrimSpace(line); line != "" && !strings.Contains(line, logsWritten) {
			return line
		}
	}

	return ""
}

// lastLines は、出力の最後の n 行を返す。
func lastLines(out []byte, n int) string {
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}

	return strings.Join(lines, "\n")
}
