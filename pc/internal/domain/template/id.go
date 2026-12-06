package template

import "uuid"

// ID は UUID 形式のテンプレートの識別子。
type ID string

// NewID は新しい ID をランダムに作る（設計書の決まりで UUID の版4）。
func NewID() ID {
	return ID(uuid.NewV4().String())
}

// ParseID は文字列を検証して ID に変える。大文字などの表記の揺れは小文字のハイフン区切りにそろえる。
func ParseID(s string) (ID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return "", ErrInvalidTemplateID
	}

	return ID(u.String()), nil
}

func (id ID) String() string { return string(id) }
