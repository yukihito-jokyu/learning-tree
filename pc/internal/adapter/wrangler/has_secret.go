package wrangler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// workerNotFound は、wrangler 4.158.0 の secret list が、Worker がまだ無いときに出す [ERROR] の行に含まれる文。
const workerNotFound = `Worker "` + workerName + `" not found`

var errSecretList = errors.New("wrangler: unexpected secret list output")

// workerSecret は、wrangler secret list --format json の1つ（名前と種類だけ。値は出ない）。
type workerSecret struct {
	Name string `json:"name"`
}

// HasSecret は、wrangler secret list --format json で、Worker に name の秘密の値があるかを、値を読まずに名前だけで確かめる。
// Worker がまだ無ければ（初めての配備）false を返す。ほかの理由で確かめられなければ誤りを返し、あるか無いかを決めない
// （無いと決めて空の文字列を送ると、Worker にある値を上書きするため）。
func (c *Client) HasSecret(ctx context.Context, name string) (bool, error) {
	if err := c.install(ctx); err != nil {
		return false, err
	}

	out, err := c.run(ctx, nil, "secret", "list", "--name", workerName, "--format", "json")
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			return false, err
		}

		if strings.Contains(reason(out), workerNotFound) {
			return false, nil
		}

		return false, fmt.Errorf("%w: secret list: %s", errWranglerFailed, reason(out))
	}

	secrets, err := parseSecretList(out)
	if err != nil {
		return false, err
	}

	for _, s := range secrets {
		if s.Name == name {
			return true, nil
		}
	}

	return false, nil
}

// parseSecretList は、wrangler secret list --format json の出力から、名前の一覧（JSON の配列）を読む。配列の前に注意の行が
// 混じることがあるので、[ で始まる最初の行から読む。
func parseSecretList(out []byte) ([]workerSecret, error) {
	start := 0

	for line := range bytes.Lines(out) {
		if !bytes.HasPrefix(bytes.TrimSpace(line), []byte("[")) {
			start += len(line)

			continue
		}

		var secrets []workerSecret
		if err := json.NewDecoder(bytes.NewReader(out[start:])).Decode(&secrets); err != nil {
			return nil, fmt.Errorf("%w: %w", errSecretList, err)
		}

		return secrets, nil
	}

	return nil, errSecretList
}
