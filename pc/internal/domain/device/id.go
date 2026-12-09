package device

import "uuid"

const (
	// uuidVersion4 は、UUID の7バイト目の上の4ビットに入る版。
	uuidVersion4 = 4
	// uuidVariantMask と uuidVariantRFC は、UUID の9バイト目の上の2ビットと、RFC 9562 の変種の値。
	uuidVariantMask = 0xc0
	uuidVariantRFC  = 0x80
	uuidVersionByte = 6
	uuidVariantByte = 8
	uuidVersionBits = 4
)

// ID は、取り次ぎ役が付けたスマホの識別子（UUID の版4の小文字の文字列）。PC では作らない。
type ID string

// ParseID は文字列を検証して ID に変える。UUID の版4でなければ ErrInvalidDeviceID を返す。
// 大文字などの表記の揺れは小文字のハイフン区切りにそろえる。
func ParseID(s string) (ID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return "", ErrInvalidDeviceID
	}

	if u[uuidVersionByte]>>uuidVersionBits != uuidVersion4 || u[uuidVariantByte]&uuidVariantMask != uuidVariantRFC {
		return "", ErrInvalidDeviceID
	}

	return ID(u.String()), nil
}

func (id ID) String() string { return string(id) }
