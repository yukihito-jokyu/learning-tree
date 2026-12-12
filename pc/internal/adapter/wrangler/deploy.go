package wrangler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// secretsPattern と outputPattern は、配備の間だけ deploy に置く、秘密の値と wrangler の出力の一時のファイルの名前。
const (
	secretsPattern = "secrets-*.json"
	outputPattern  = "output-*.ndjson"
)

// Deploy は、同梱したものと設定を deploy に書き、wrangler deploy で配備する。秘密の値は deploy の中の一時のファイル（0600）で
// --secrets-file に渡し、終わったら消す。版の ID は WRANGLER_OUTPUT_FILE_PATH の deploy の行から読む。
func (c *Client) Deploy(ctx context.Context, d usecase.WranglerDeployment) (string, error) {
	if err := c.install(ctx); err != nil {
		return "", err
	}

	if err := c.prepare(d.Host); err != nil {
		return "", err
	}

	args := []string{"deploy", "--config", configName}
	if d.DryRun {
		args = append(args, "--dry-run")
	}

	if len(d.Secrets) > 0 {
		secrets, err := c.writeTemp(secretsPattern, d.Secrets)
		if err != nil {
			return "", err
		}

		// 消せなくても配備の結果は変わらない。残っても 0600 のまま
		defer os.Remove(secrets)

		args = append(args, "--secrets-file", secrets)
	}

	output, err := c.writeTemp(outputPattern, nil)
	if err != nil {
		return "", err
	}

	defer os.Remove(output)

	out, err := c.run(ctx, []string{"WRANGLER_OUTPUT_FILE_PATH=" + output}, args...)
	if err != nil {
		// 止められたときは、wrangler が版を上げ終えたかは分からないので、wrangler の失敗とは分ける
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", fmt.Errorf("deploy stopped: %w", ctxErr)
		}

		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return "", &usecase.DeployError{Output: lastLines(out, outputLines)}
		}

		return "", err
	}

	if d.DryRun {
		return "", nil
	}

	return readVersionID(output)
}

// prepare は、同梱の取り次ぎ役と公開ページを deploy に書き直し、表 relay_wrangler_config の雛形に host を入れた設定を書く。
func (c *Client) prepare(host relaycredential.Host) error {
	for _, name := range []string{workerDir, assetsDir} {
		if err := os.RemoveAll(filepath.Join(c.dir, name)); err != nil {
			return fmt.Errorf("remove %s: %w", name, err)
		}
	}

	if err := c.removeLeftovers(); err != nil {
		return err
	}

	err := fs.WalkDir(bundle, bundleRoot, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel := strings.TrimPrefix(p, bundleRoot+"/")
		if p == bundleRoot {
			return nil
		}

		dst := filepath.Join(c.dir, filepath.FromSlash(rel))
		if entry.IsDir() {
			return os.MkdirAll(dst, dirPerm)
		}

		data, err := bundle.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}

		return os.WriteFile(dst, data, filePerm)
	})
	if err != nil {
		return fmt.Errorf("write bundle: %w", err)
	}

	data, err := json.MarshalIndent(config(host), "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", configName, err)
	}

	if err := os.WriteFile(filepath.Join(c.dir, configName), data, filePerm); err != nil {
		return fmt.Errorf("write %s: %w", configName, err)
	}

	return nil
}

// removeLeftovers は、前の配備が途中で止まって残した、秘密の値と出力の一時のファイルを消す。
func (c *Client) removeLeftovers() error {
	for _, pattern := range []string{secretsPattern, outputPattern} {
		left, err := filepath.Glob(filepath.Join(c.dir, pattern))
		if err != nil {
			return fmt.Errorf("find %s: %w", pattern, err)
		}

		for _, f := range left {
			if err := os.Remove(f); err != nil {
				return fmt.Errorf("remove %s: %w", f, err)
			}
		}
	}

	return nil
}

// writeTemp は、deploy の中に一時のファイル（0600）を作り、values があれば JSON で書く。
func (c *Client) writeTemp(pattern string, values map[string]string) (string, error) {
	f, err := os.CreateTemp(c.dir, pattern)
	if err != nil {
		return "", fmt.Errorf("create %s: %w", pattern, err)
	}

	if values != nil {
		err = json.NewEncoder(f).Encode(values)
	}

	if closeErr := f.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(f.Name())

		return "", fmt.Errorf("write %s: %w", pattern, err)
	}

	return f.Name(), nil
}

// config は、表 relay_wrangler_config の雛形に host を入れた設定。名前は wrangler の決まりの snake_case なので、
// struct のタグにせず map で書く（adapter の JSON の camelCase の決まりに当たらないよう）。
// main は同梱のまとめた中身で、no_bundle でまとめ直さない（task build:deploy の dry-run で確かめたものをそのまま上げる）。
func config(host relaycredential.Host) map[string]any {
	return map[string]any{
		keyName:              workerName,
		"main":               path.Join(workerDir, "index.js"),
		"no_bundle":          true,
		"compatibility_date": compatibilityDate,
		"workers_dev":        false,
		"preview_urls":       false,
		"observability":      map[string]any{"enabled": true},
		"assets": map[string]any{
			"directory":          "./" + assetsDir,
			"binding":            "ASSETS",
			"run_worker_first":   []string{"/api/*", "/pc/*", "/pub/*"},
			"not_found_handling": "single-page-application",
		},
		"routes": []any{map[string]any{"pattern": host.String(), "custom_domain": true}},
		"durable_objects": map[string]any{
			"bindings": []any{map[string]any{keyName: "RELAY", "class_name": "PcRelay"}},
		},
		"migrations": []any{map[string]any{"tag": "v1", "new_sqlite_classes": []string{"PcRelay"}}},
		// 秘密の値（表 relay_secrets）。初めての配備は --secrets-file で入れ、2回目からは Worker にあるものを引き継ぐ。
		// FCM_SERVICE_ACCOUNT は、Worker に無いときだけ配備の命令が空の文字列を入れる
		"secrets": map[string]any{
			"required": []string{
				relaycredential.NamePCID, relaycredential.NamePCKeySHA256, relaycredential.NameFCMServiceAccount,
			},
		},
	}
}

// readVersionID は、WRANGLER_OUTPUT_FILE_PATH の1行ずつの JSON から、type が deploy の行の version_id を読む。
func readVersionID(output string) (string, error) {
	data, err := os.ReadFile(output)
	if err != nil {
		return "", fmt.Errorf("read wrangler output: %w", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		var line map[string]any
		if json.Unmarshal(scanner.Bytes(), &line) != nil {
			continue
		}

		if id, ok := line["version_id"].(string); ok && line["type"] == "deploy" && id != "" {
			return id, nil
		}
	}

	return "", errNoVersionID
}
