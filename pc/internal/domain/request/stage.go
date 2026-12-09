package request

import "strings"

// Stage は、作成中の依頼の段階。値は設計書の op=queue の stage と同じ文字列。
type Stage string

// 作成中の段階。
const (
	// StageScript は台本。声と書き出しのほかはすべてここに入る。
	StageScript Stage = "script"
	// StageVoice は声。アプリの声の道具を呼んでいる。
	StageVoice Stage = "voice"
	// StageExport は書き出し。書き出しの命令を実行している。
	StageExport Stage = "export"
)

// appToolMark は、アプリの道具の名前に入る、道具のサーバーの名前（learning-tree）。Claude Code では mcp__learning-tree__<道具>、
// Codex では mcp.learning-tree.<道具> の形で届く。
const appToolMark = "learning-tree"

// StageForTool は、作成の AI が呼んだ道具の名前から段階を決める（設計書の「作成キュー」の表示状態）。
// アプリの声の道具（名前に voice を含む）なら声、ほかは台本にする。
func StageForTool(name string) Stage {
	if strings.Contains(name, appToolMark) && strings.Contains(name, "voice") {
		return StageVoice
	}

	return StageScript
}

// FirstStage は、取り出した依頼の初めの段階を返す。書き出しと YouTube の2種類は命令を直接実行するので書き出し
// （上げる依頼は MP4 の書き出しと送信を、設定を変える依頼は YouTube への送信をこの段階で行う）、画面での手直しの反映は声だけを作り直すので声、ほかは台本にする
// （設計書の「作成キュー」の表示状態の「書き出しの命令なら書き出し」）。
func (r *Request) FirstStage() Stage {
	switch r.kind {
	case KindExport, KindYouTubeUpload, KindYouTubeUpdate:
		return StageExport
	case KindApplyFix:
		return StageVoice
	case KindRootCreate, KindDeriveCreate, KindInstructFix:
	}

	return StageScript
}
