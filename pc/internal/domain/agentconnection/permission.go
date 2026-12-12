package agentconnection

import (
	"path/filepath"
	"regexp"
	"strings"
)

// 許可を求められた操作の種類（ACP の toolCall.kind）。
const (
	ToolKindRead       ToolKind = "read"
	ToolKindEdit       ToolKind = "edit"
	ToolKindDelete     ToolKind = "delete"
	ToolKindMove       ToolKind = "move"
	ToolKindSearch     ToolKind = "search"
	ToolKindExecute    ToolKind = "execute"
	ToolKindThink      ToolKind = "think"
	ToolKindFetch      ToolKind = "fetch"
	ToolKindSwitchMode ToolKind = "switch_mode"
	ToolKindOther      ToolKind = "other"
)

// 許可の要求を断った理由（ログに残す）。
const (
	reasonUnknownKind    = "操作の種類が無いか分からない"
	reasonCommand        = "命令の実行は許さない"
	reasonKindNotAllowed = "この種類の操作は許さない"
	reasonNoLocations    = "対象のパスが無い"
	reasonNoFolder       = "出力先のフォルダが決まっていない"
	reasonOutsideFolder  = "出力先のフォルダの外"
)

var (
	// knownKinds は、ACP の v1 の仕様にある操作の種類。
	knownKinds = map[ToolKind]bool{
		ToolKindRead: true, ToolKindEdit: true, ToolKindDelete: true, ToolKindMove: true, ToolKindSearch: true,
		ToolKindExecute: true, ToolKindThink: true, ToolKindFetch: true, ToolKindSwitchMode: true, ToolKindOther: true,
	}

	// appToolName は、アプリに組み込んだ道具（サーバーの名前は learning-tree）の呼出しの名前。
	// Claude Code は mcp__learning-tree__<道具>、Codex は mcp.learning-tree.<道具>（#8 の試し）。
	appToolName = regexp.MustCompile(`^(mcp__learning-tree__|mcp\.learning-tree\.)[A-Za-z0-9_-]+$`)
)

// ToolKind は、許可を求められた操作の種類。
type ToolKind string

// PermissionRequest は、作成の AI の許可の要求のうち、判定に使う項目（設計書の「作成のAIの許可の要求に答える」）。
// パスは、シンボリックリンクを解いた実体の絶対パスにしてから渡す。
type PermissionRequest struct {
	// Kind は操作の種類。要求に無ければ空。
	Kind ToolKind
	// ToolName は道具の名前。要求に無ければ、同じ toolCallId の直前の tool_call の知らせの名前。
	ToolName string
	// Command は、要求の rawInput にある命令の文。無ければ空。
	Command string
	// Paths は、対象のパス（locations）。命令の実行では、EditTargets が返した書き換える先も含める。
	Paths []string
	// Folder は、出力先のフォルダ（作成では videos/<動画のID>、手直しでは直す動画のフォルダ）。
	Folder string
}

// PermissionResponse は、許可の要求への答え。Allowed なら一度だけ許し、そうでなければ Reason を付けて断る。
type PermissionResponse struct {
	Allowed bool
	Reason  string
}

// RespondPermission は、許可の要求に許すか断るかを決める（設計書の判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）。
// 出力先のフォルダの中の読み取り・検索・書き込みと、アプリの道具の呼出しと、出力先のフォルダの中だけを書き換える
// 決まった形の命令（sed -i ”。EditTargets）だけを許し、ほかの命令の実行を含むほかは断る。
// 判定に要る情報が無いときは断る。同じ要求には同じ答えを返す。
func RespondPermission(req PermissionRequest) PermissionResponse {
	if !knownKinds[req.Kind] {
		return rejected(reasonUnknownKind)
	}

	// 命令の題がアプリの道具の名前に見えても、命令の文があれば命令の実行として判定する。
	// 許すのは、出力先のフォルダの中だけを書き換える決まった形の命令（EditTargets）だけ
	if req.Kind == ToolKindExecute && req.Command != "" {
		if _, ok := EditTargets(req.Command); !ok {
			return rejected(reasonCommand)
		}

		return inFolderPaths(req)
	}

	if appToolName.MatchString(req.ToolName) {
		return PermissionResponse{Allowed: true}
	}

	if !req.Kind.inFolderOnly() {
		return rejected(reasonKindNotAllowed)
	}

	return inFolderPaths(req)
}

// inFolderPaths は、対象のパスが1つ以上あり、全て出力先のフォルダの中なら許す。
func inFolderPaths(req PermissionRequest) PermissionResponse {
	if len(req.Paths) == 0 {
		return rejected(reasonNoLocations)
	}

	if !filepath.IsAbs(req.Folder) {
		return rejected(reasonNoFolder)
	}

	for _, p := range req.Paths {
		if !inFolder(p, req.Folder) {
			return rejected(reasonOutsideFolder + ": " + p)
		}
	}

	return PermissionResponse{Allowed: true}
}

// inFolderOnly は、対象のパスが全て出力先のフォルダの中なら許す種類（読み取り・検索・書き込み）かを返す。
func (k ToolKind) inFolderOnly() bool {
	switch k {
	case ToolKindRead, ToolKindSearch, ToolKindEdit:
		return true
	default:
		return false
	}
}

// inFolder は、絶対パス p が folder そのものか、その中かを返す。
func inFolder(p, folder string) bool {
	if !filepath.IsAbs(p) {
		return false
	}

	rel, err := filepath.Rel(folder, p)
	if err != nil {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func rejected(reason string) PermissionResponse {
	return PermissionResponse{Reason: reason}
}
