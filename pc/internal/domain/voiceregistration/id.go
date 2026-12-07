package voiceregistration

import "uuid"

// ID は UUID 形式の声の登録の識別子。
type ID string

// NewID は新しい ID をランダムに作る（設計書の決まりで UUID の版4）。
func NewID() ID {
	return ID(uuid.NewV4().String())
}

func (id ID) String() string { return string(id) }
