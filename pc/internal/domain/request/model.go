package request

import "slices"

// ResolveModel は、頼むときの依頼のモデルを決める（設計書の「作成キューに入れる依頼を作る」の model）。
// requested が nil なら「指定しない」（空）にする。listed は依頼の作成の AI の今のモデルの一覧の値、defaultModel はその AI の
// 設定の既定のモデル（空は「指定しない」）。requested が一覧にあればそれにする。一覧が空のとき（つながっていないか読めなかった）は、
// 設定の既定の値だけを受ける。ほか（空の文字列を含む）は ErrInvalidModel を返す（空の文字列は依頼に入れない）。
func ResolveModel(requested *string, listed []string, defaultModel string) (string, error) {
	if requested == nil {
		return "", nil
	}

	model := *requested

	switch {
	case model == "":
		return "", ErrInvalidModel
	case len(listed) == 0 && model == defaultModel:
		return model, nil
	case slices.Contains(listed, model):
		return model, nil
	default:
		return "", ErrInvalidModel
	}
}
