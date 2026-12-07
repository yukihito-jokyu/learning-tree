package video

import "uuid"

// ID は UUID 形式の動画の識別子。
type ID string

// NewID は新しい ID をランダムに作る（設計書の決まりで UUID の版4）。
func NewID() ID {
	return ID(uuid.NewV4().String())
}

// ParseID は文字列を検証して ID に変える。大文字などの表記の揺れは小文字のハイフン区切りにそろえる。
func ParseID(s string) (ID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return "", ErrInvalidVideoID
	}

	return ID(u.String()), nil
}

func (id ID) String() string { return string(id) }

// DeleteGroupID は、一緒に削除した動画のまとまりの識別子（設計書の videos.delete_group_id）。UUID 形式。
type DeleteGroupID string

// NewDeleteGroupID は新しい削除のまとまりの ID をランダムに作る（UUID の版4）。
func NewDeleteGroupID() DeleteGroupID {
	return DeleteGroupID(uuid.NewV4().String())
}

// ParseDeleteGroupID は文字列を検証して削除のまとまりの ID に変える。表記の揺れは ParseID と同じくそろえる。
func ParseDeleteGroupID(s string) (DeleteGroupID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return "", ErrInvalidDeleteGroupID
	}

	return DeleteGroupID(u.String()), nil
}

func (id DeleteGroupID) String() string { return string(id) }
