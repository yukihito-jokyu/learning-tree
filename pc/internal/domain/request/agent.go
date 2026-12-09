package request

// kindsWithAgent は、作成の AI が要る依頼の種類（設計書の requests.agent は root_create・derive_create・instruct_fix で必須）。
var kindsWithAgent = map[Kind]bool{
	KindRootCreate:    true,
	KindDeriveCreate:  true,
	KindExport:        false,
	KindYouTubeUpload: false,
	KindYouTubeUpdate: false,
	KindApplyFix:      false,
	KindInstructFix:   true,
}

// ParseAgent は、境界の agent を作成の AI に変える。claude_code か codex でなければ ErrInvalidAgent を返す。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、項目が依頼の有無より先）。
func ParseAgent(s string) (Agent, error) {
	a := Agent(s)
	if !a.valid() {
		return "", ErrInvalidAgent
	}

	return a, nil
}

// CheckAgentSwitchable は、作成の AI を変えられるかを確かめる。
// 作成の AI が要らない種類なら ErrInvalidAgent（設計書の「ほかの種類はINVALID_INPUT」）、待ちでなければ ErrInvalidTransition を返す。
func (r *Request) CheckAgentSwitchable() error {
	if !kindsWithAgent[r.kind] {
		return ErrInvalidAgent
	}

	if r.state != StateWaiting {
		return ErrInvalidTransition
	}

	return nil
}

// SwitchAgent は、待ちの依頼の作成の AI を agent に、モデルを model（新しい AI の設定の既定。空は「指定しない」）に変え、版を1つ上げる
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。
// 今と同じ AI でも版を上げる（画面が持っている版で送り直すと REVISION_CONFLICT になり、二重に動かないようにするため）。
// 選んだ AI とつながっていなくても変える。つながるまで待ちのまま残り、もう一方へは移さない（設計書の判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
// 変えられなければ CheckAgentSwitchable と同じエラーを、agent が正しくなければ ErrInvalidAgent を返し、どちらも変えない。
// モデルだけを変える操作は無い。AI を変えたら、モデルは新しい AI の既定に戻す（設計書の判断「作成のAIのモデルは依頼ごとに選び…」）。
func (r *Request) SwitchAgent(agent Agent, model string) error {
	if err := r.CheckAgentSwitchable(); err != nil {
		return err
	}

	if !agent.valid() {
		return ErrInvalidAgent
	}

	r.agent = agent
	r.model = model
	r.revision++

	return nil
}
