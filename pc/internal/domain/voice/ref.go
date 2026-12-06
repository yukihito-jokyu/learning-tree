package voice

// NewSelectionFromRef は、声の参照（「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」）を NewSelection と同じ規則で検証して読む。
// voicevoxURL は検証済みの VOICEVOX ENGINE の場所。FromSettings と違い、形の合わない参照は置き換えずに誤りを返す
// （プロジェクトを作るときに選んだ声の検査。設計書の「プロジェクトを作る・直す」の voice）。
func NewSelectionFromRef(ref, voicevoxURL string) (Selection, error) {
	return parseRef(ref, voicevoxURL)
}
