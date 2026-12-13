package acp

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
)

// reasonNoAllowOption は、許す答えに決まったが、一度だけ許す選択肢が要求に無かったときの断る理由。
const reasonNoAllowOption = "一度だけ許す選択肢が無い"

// respondPermission は、開いているセッションへの許可の要求に答える（設計書の「作成のAIの許可の要求に答える」）。
// 取り消し中は取り消しで答える。許すときは一度だけ許す選択肢を選び、断るときはセッションを止める合図を送る。
func respondPermission(s *activeSession, req sdk.RequestPermissionRequest) sdk.RequestPermissionOutcome {
	if s.canceling() {
		return sdk.NewRequestPermissionOutcomeCancelled()
	}

	pr := s.permissionRequest(req.ToolCall)
	what := describeToolCall(req.ToolCall, pr.ToolName)

	res := agentconnection.RespondPermission(pr)
	if res.Allowed {
		if outcome, ok := allowOutcome(req.Options); ok {
			s.allow(what)

			return outcome
		}

		res.Reason = reasonNoAllowOption
	}

	s.reject(what + "（" + res.Reason + "）")

	return rejectOutcome(req.Options)
}

// permissionRequest は、許可の要求を判定に使う形にする。道具の名前が要求に無ければ、同じ toolCallId の直前の
// tool_call の知らせの名前を使う（Codex の道具の呼出しの要求には名前が入らない）。命令の実行では、命令の文から読んだ
// 書き換える先（cd の先を含む）もパスに足す。パスはシンボリックリンクを解く。
func (s *activeSession) permissionRequest(tc sdk.ToolCallUpdate) agentconnection.PermissionRequest {
	kind, _ := tc.Kind.Value()

	name, _ := tc.Name.Value()
	if name == "" {
		name = s.toolName(tc.ToolCallId)
	}

	locations, _ := tc.Locations.Value()

	paths := make([]string, 0, len(locations))
	for _, l := range locations {
		paths = append(paths, resolvePath(l.Path))
	}

	raw, _ := tc.RawInput.Value()
	command := commandOf(raw)

	// 書き換えの命令は、命令の文から読んだ書き換える先も、locations と同じくリンクを解いて比べる
	if agentconnection.ToolKind(kind) == agentconnection.ToolKindExecute {
		if targets, ok := agentconnection.EditTargets(command); ok {
			for _, t := range targets {
				paths = append(paths, resolvePath(t))
			}
		}
	}

	return agentconnection.PermissionRequest{
		Kind:     agentconnection.ToolKind(kind),
		ToolName: name,
		Command:  command,
		Paths:    paths,
		Folder:   resolvePath(s.folder),
	}
}

// resolvePath は、絶対パスのシンボリックリンクを解いた実体を返す。まだ無いファイルは、今ある一番深い親を解いて残りをつなぐ。
// 相対パスはそのまま返す（判定で外とみなす）。解けないとき（壊れたリンクなど）は空を返す（判定で外とみなす）。
// 要素に .. を含むパスも解けないとする。Clean は .. を文字の上で消すが、OS は .. の前のリンクを解いてから上へ戻るため、
// <出力先>/link/../x.md が中に見えて、実際はリンクの先の親へ書かれるから。
func resolvePath(p string) string {
	if !filepath.IsAbs(p) {
		return p
	}

	if slices.Contains(strings.Split(filepath.ToSlash(p), "/"), "..") {
		return ""
	}

	cur := filepath.Clean(p)
	rest := ""

	for {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			return filepath.Join(resolved, rest)
		}

		// 無いのではなく読めないか、リンクはあるが先が無いなら、書くと外へ出うるので解けないとする
		if !errors.Is(err, fs.ErrNotExist) {
			return ""
		}

		if _, lerr := os.Lstat(cur); lerr == nil {
			return ""
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}

		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// commandOf は、許可の要求の rawInput の命令の文（command）を返す。文字列か文字列の配列を読み、無ければ空を返す。
func commandOf(raw json.RawMessage) string {
	var in struct {
		Command json.RawMessage `json:"command"`
	}

	if json.Unmarshal(raw, &in) != nil || len(in.Command) == 0 || string(in.Command) == jsonNull {
		return ""
	}

	var text string
	if json.Unmarshal(in.Command, &text) == nil {
		return text
	}

	return string(in.Command)
}

// allowOutcome は、一度だけ許す選択肢を選んだ答えを返す。いつも許す選択肢は使わない。
func allowOutcome(options []sdk.PermissionOption) (sdk.RequestPermissionOutcome, bool) {
	for _, o := range options {
		if o.Kind == sdk.PermissionOptionKindAllowOnce {
			return sdk.NewRequestPermissionOutcomeSelected(o.OptionId), true
		}
	}

	return sdk.RequestPermissionOutcome{}, false
}
