// Package deploy は取り次ぎ役と画面を学習者の Cloudflare に配備する命令（IF042）。
// 初めての配備と鍵の作り直しはこの命令で行い、秘密の値を入れる。コードだけの更新は CI（main への merge）でも行える。
// Cloudflare の秘密の値は配備をまたいで残るため、2 回目からは秘密の値を渡さずにコードだけを上げる。
package deploy

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"learningtree/pc/internal/cred"
)

// 終了値（IF042）。
const (
	ExitUsage          = 1
	ExitWranglerLogin  = 2
	ExitDomainNotFound = 3
	ExitDeployFailed   = 4
	ExitKeyringFailed  = 5
)

// Host は住所（ホスト名）の形。
var Host = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// Options は命令の引数。
type Options struct {
	PublicHost string // 公開ページ・PC の接続・スマホアプリの窓口の住所（例 study.example.com）
	Rekey      bool
	DryRun     bool
	RelayDir   string // 取り次ぎ役のコードのフォルダ（基盤ではリポジトリの relay）
	WebDir     string // 画面を作るワークスペースの最上位（基盤ではリポジトリの最上位）
	Out        io.Writer
}

// Result は配備の結果。
type Result struct {
	VersionID string
	PublicURL string
	PCID      string
	Secrets   []string // 入れた秘密の値の名前（値は出さない）
}

// Error は終了値を持つ失敗。
type Error struct {
	Code int
	Name string
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Name, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

func fail(code int, name string, err error) error { return &Error{Code: code, Name: name, Err: err} }

// Run は検査の順（住所の形、wrangler のログイン、配備）に進める。住所のゾーンがアカウントに無いことは配備の失敗の出力で知る。
func Run(ctx context.Context, store *cred.Store, o Options) (Result, error) {
	o.PublicHost = strings.ToLower(strings.TrimSpace(o.PublicHost))
	if !Host.MatchString(o.PublicHost) {
		return Result{}, fail(ExitUsage, "USAGE", fmt.Errorf("住所の形が違う: %q", o.PublicHost))
	}
	if out, err := wrangler(ctx, o, "whoami"); err != nil || strings.Contains(out, "not authenticated") {
		return Result{}, fail(ExitWranglerLogin, "WRANGLER_LOGIN", errors.New("wrangler にログインしていない。先に pnpm exec wrangler login を実行する"))
	}

	cur, err := store.Relay()
	if err != nil {
		return Result{}, fail(ExitKeyringFailed, "KEYRING_FAILED", err)
	}
	next, secrets, first, err := plan(cur, o)
	if err != nil {
		return Result{}, err
	}

	// 鍵を変えるときは、配備の前に relay_next に書く。PC の接続が新しい鍵で通ったときに relay へ移す（RC014）。
	keyChanged := first || o.Rekey
	if keyChanged && !o.DryRun {
		if err := store.SetRelayNext(next); err != nil {
			return Result{}, fail(ExitKeyringFailed, "KEYRING_FAILED", err)
		}
	}

	if err := run(ctx, o.WebDir, o.Out, nil, "pnpm", "--filter", "@lt/public", "build"); err != nil {
		return Result{}, fail(ExitDeployFailed, "DEPLOY_FAILED", err)
	}
	if err := run(ctx, o.RelayDir, o.Out, []string{"PUBLIC_HOST=" + o.PublicHost}, "node", "scripts/prod-config.mjs"); err != nil {
		return Result{}, fail(ExitDeployFailed, "DEPLOY_FAILED", err)
	}

	args := []string{"deploy", "-c", "wrangler.prod.jsonc"}
	if len(secrets) > 0 {
		f, err := writeSecrets(secrets)
		if err != nil {
			return Result{}, fail(ExitDeployFailed, "DEPLOY_FAILED", err)
		}
		defer func() { _ = os.Remove(f) }()
		args = append(args, "--secrets-file", f)
	}
	if o.DryRun {
		args = append(args, "--dry-run")
	}
	out, err := wrangler(ctx, o, args...)
	if err != nil {
		if strings.Contains(strings.ToLower(out), "zone") {
			return Result{}, fail(ExitDomainNotFound, "DOMAIN_NOT_FOUND", fmt.Errorf("%s のゾーンが Cloudflare のアカウントに無い: %w", o.PublicHost, err))
		}
		return Result{}, fail(ExitDeployFailed, "DEPLOY_FAILED", err)
	}
	r := Result{PublicURL: next.RelayURL, PCID: next.PCID}
	if m := regexp.MustCompile(`Current Version ID: ([0-9a-f-]+)`).FindStringSubmatch(out); m != nil {
		r.VersionID = m[1]
	}
	for k := range secrets {
		r.Secrets = append(r.Secrets, k)
	}
	return r, nil
}

// plan は、保管にある接続先と引数から、新しい接続先と入れる秘密の値を決める。
// 保管に接続先が無いか、あっても別の住所（手元の試しの取り次ぎ役など）なら、初めての配備として鍵を全部作る。
func plan(cur *cred.Relay, o Options) (cred.Relay, map[string]string, bool, error) {
	next := cred.Relay{RelayURL: "https://" + o.PublicHost}
	secrets := map[string]string{}
	first := cur == nil || cur.RelayURL != next.RelayURL
	if first {
		next.PCID = newUUID()
		next.PCKey = randomKey()
		secrets["PC_ID"] = next.PCID
		secrets["PC_KEY_SHA256"] = sha256Hex(next.PCKey)
		return next, secrets, true, nil
	}
	next.PCID, next.PCKey = cur.PCID, cur.PCKey
	if o.Rekey {
		next.PCKey = randomKey()
		secrets["PC_KEY_SHA256"] = sha256Hex(next.PCKey)
	}
	return next, secrets, false, nil
}

func wrangler(ctx context.Context, o Options, args ...string) (string, error) {
	var buf bytes.Buffer
	w := io.Writer(&buf)
	if o.Out != nil {
		w = io.MultiWriter(&buf, o.Out)
	}
	err := run(ctx, o.RelayDir, w, nil, "pnpm", append([]string{"exec", "wrangler"}, args...)...)
	return buf.String(), err
}

func run(ctx context.Context, dir string, out io.Writer, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // 命令の名前は固定で、引数は検査した住所と固定の値だけ
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out == nil {
		out = io.Discard
	}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// writeSecrets は秘密の値を JSON にして、本人だけが読める一時のファイルに書く。呼ぶ側が消す。
func writeSecrets(m map[string]string) (string, error) {
	f, err := os.CreateTemp("", "lt-secrets-*.json")
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	if err := f.Chmod(0o600); err != nil {
		return "", err
	}
	if err := json.NewEncoder(f).Encode(m); err != nil {
		return "", err
	}
	return filepath.Clean(f.Name()), nil
}

func randomKey() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}
