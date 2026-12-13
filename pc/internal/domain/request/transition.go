package request

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// maxErrorSummaryLength は、失敗の要約（一覧に出す1行）の文字数の上限。長い理由はログに残し、要約は切り詰める。
const maxErrorSummaryLength = 200

// transitions は、設計書の遷移の表（「作成の依頼の状態」）。状態ごとに、次に移れる状態を持つ。
var transitions = map[State][]State{
	// 処理役が取り出す・待ちを取り消す
	StateWaiting: {StateRunning, StateCanceled},
	// 実行が終わる・作成できなかった・作成の AI が利用の上限に当たった・作成中を取り消す
	StateRunning: {StateDone, StateFailed, StateWaiting, StateCanceling},
	// 実行が止まった
	StateCanceling: {StateCanceled},
	StateDone:      {},
	// 失敗をやめる・もう一度試す
	StateFailed:   {StateCanceled, StateWaiting},
	StateCanceled: {},
}

// Start は、処理役が取り出した依頼を作成中にする（遷移「waiting → running（処理役が取り出す）」）。
// 始めた時刻を now にし、版を1つ上げる。待ちでなければ ErrInvalidTransition を返す。
func (r *Request) Start(now time.Time) error {
	if err := r.moveTo(StateRunning); err != nil {
		return err
	}

	r.startedAt = now
	r.finishedAt = time.Time{}
	r.errorSummary = ""

	return nil
}

// Complete は、作り終えた依頼を完了にする（遷移「running → done（実行が終わる）」）。
// 作成中でなければ ErrInvalidTransition を返す。
func (r *Request) Complete(now time.Time) error {
	if err := r.moveTo(StateDone); err != nil {
		return err
	}

	r.finishedAt = now

	return nil
}

// Fail は、作れなかった依頼を失敗にする（遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」）。
// summary は一覧に出す1行にし、最初の行の前後の空白を除いて 200 文字までに切り詰める。空なら ErrInvalidErrorSummary、
// 作成中でなければ ErrInvalidTransition を返す。
func (r *Request) Fail(summary string, now time.Time) error {
	line, _, _ := strings.Cut(strings.TrimSpace(summary), "\n")

	line = strings.TrimSpace(line)
	if line == "" {
		return ErrInvalidErrorSummary
	}

	if err := r.moveTo(StateFailed); err != nil {
		return err
	}

	if utf8.RuneCountInString(line) > maxErrorSummaryLength {
		line = string([]rune(line)[:maxErrorSummaryLength])
	}

	r.errorSummary = line
	r.finishedAt = now

	return nil
}

// Postpone は、作成の AI が利用の上限に当たった依頼を待ちに戻す（遷移「running → waiting（作成のAIが利用の上限に当たった）」）。
// 同じ順番で再開するので、待ちの並びは変えない。作成中でなければ ErrInvalidTransition を返す
// （失敗から待ちへは、もう一度試す Retry だけが移す）。
func (r *Request) Postpone() error {
	if r.state != StateRunning {
		return ErrInvalidTransition
	}

	if err := r.moveTo(StateWaiting); err != nil {
		return err
	}

	r.startedAt = time.Time{}

	return nil
}

// Prompt は、作成の AI に送る文を返す。指示文の写しの後に、出力先のフォルダと使う声と作り方を書いた決まった文を付ける
// （設計書の「作成の処理役が依頼を1本ずつ処理する」の7）。folder は出力先のフォルダの絶対パス、voice はプロジェクトの声。
// 派生では、動画の題を付けてデッキの script.json の title に書くよう頼む文も付ける（設計書の「用語と時刻から派生の作成を頼む」の4）。
// 指示での手直しでは、指示文（直したいこと）の前に、出力先の作った動画を作り直さずに直すよう頼む文を付ける（同じく「動画の中身を手直しする」の5）。
func (r *Request) Prompt(folder, voice string) string {
	text := r.instruction + "\n\n---\n"
	if r.kind == KindInstructFix {
		text = instructFixPrompt + text
	}

	text += "出力先のフォルダ: " + folder + "\n" +
		"使う声: " + voice + "\n" +
		"作り方は、アプリの道具（learning-tree）の guide で workflow・style・authoring・narration の節を読んでから始めてください。\n" +
		"雛形・検査・静止画・声はアプリの道具で行ってください。ファイルの書き換えは、編集の道具で行ってください。\n" +
		"命令で書き換えるときは、出力先のフォルダの中のファイルを絶対パスで指した sed -i '' だけを使えます。" +
		"ほかの命令（python3 など）を求めると、作成はそこで止まります。\n"

	if r.kind == KindDeriveCreate {
		text += deriveTitlePrompt
	}

	return text
}

// StartedAt は、処理役が取り出した時刻を返す。作成中になっていなければゼロの値。
func (r *Request) StartedAt() time.Time { return r.startedAt }

// FinishedAt は、完了か失敗になった時刻を返す。終わっていなければゼロの値。
func (r *Request) FinishedAt() time.Time { return r.finishedAt }

// NeedsAgent は、作成の AI が要る依頼かを返す（元の動画・派生の作成と指示での手直し）。
func (r *Request) NeedsAgent() bool { return r.agent != "" }

// moveTo は、遷移の表にある変化だけを行い、版を1つ上げる。
func (r *Request) moveTo(next State) error {
	if !slices.Contains(transitions[r.state], next) {
		return ErrInvalidTransition
	}

	r.state = next
	r.revision++

	return nil
}
