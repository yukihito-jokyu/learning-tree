package request

import (
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// instructFixPrompt は、指示での手直しで、指示文（学習者が書いた直したいこと）の前に付ける決まった文
// （設計書の「動画の中身を手直しする」の目的「作り直さずに、間違いや分かりにくいところだけを直す」）。
const instructFixPrompt = "出力先のフォルダにある、作り終えた動画を手直ししてください。" +
	"作り直さずに、次の「直したいこと」に関わるところだけを直し、ほかの場面・ナレーション・見た目は変えないでください。" +
	"ナレーションの文を直したら、アプリの声の道具で声を作り直し、検査を通してから終えてください。\n\n" +
	"直したいこと:\n"

// InstructFix は、指示での手直しの依頼を作るのに使う値。
type InstructFix struct {
	// Video は直す動画。完了でなければならない。
	Video *video.Video
	// Instruction は学習者が書いた直したいこと。
	Instruction string
	// Agent は依頼を作る作成の AI。ResolveAgent で決めたもの。
	Agent Agent
	// Model は作成の AI のモデル。ResolveModel で決めたもので、空は「指定しない」。直す動画を作ったモデルは引き継がない。
	Model string
	// QueuePosition は待ちの並び。今の最大 + 1。
	QueuePosition int64
	// Source は頼んだ端末。ゼロの値は PC の画面。
	Source Source
}

// NewInstructFix は、指示での手直しの依頼を、待ちの状態で作る（設計書の「動画の中身を手直しする」の5と、
// 「作成キューに入れる依頼を作る」の kind=instruct_fix）。テンプレートは使わず、指示文は前後の空白を除いた直したいことの写しにする。
// 検査は、指示文（1文字以上4000文字以下）、動画が完了か、の順に行う。指示文が外れれば ErrInvalidInstruction、
// 動画が完了でなければ ErrInvalidTransition を返す。動画は作らない（対象の完了の動画を直す）。
func NewInstructFix(in InstructFix, now time.Time) (*Request, error) {
	instruction, err := normalizeInstruction(in.Instruction)
	if err != nil {
		return nil, err
	}

	if in.Video.State() != video.StateReady {
		return nil, ErrInvalidTransition
	}

	return &Request{
		id:            NewID(),
		projectID:     in.Video.ProjectID(),
		videoID:       in.Video.ID(),
		kind:          KindInstructFix,
		origin:        in.Source.Origin(),
		source:        in.Source,
		agent:         in.Agent,
		model:         in.Model,
		instruction:   instruction,
		state:         StateWaiting,
		queuePosition: in.QueuePosition,
		createdAt:     now,
	}, nil
}

// BacksUpVideo は、始める前に動画のフォルダの写しを .lt-backup/<依頼のID>/ に作り、失敗・取り消し・起動の回復で写しで戻す
// 依頼（画面での手直しの反映と指示での手直し）かを返す（設計書の「動画の中身を手直しする」の「異常・競合・中断」）。
func (r *Request) BacksUpVideo() bool {
	return r.kind == KindApplyFix || r.kind == KindInstructFix
}
