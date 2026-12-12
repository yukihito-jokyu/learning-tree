package pendingnotification

import "uuid"

// ID は UUID 形式の知らせの識別子。取り次ぎ役への1通の id にもそのまま使い、取り次ぎ役は同じ id の知らせを2回送らない。
type ID string

// NewID は新しい ID をランダムに作る（設計書の決まりで UUID の版4）。
func NewID() ID {
	return ID(uuid.NewV4().String())
}

func (id ID) String() string { return string(id) }
