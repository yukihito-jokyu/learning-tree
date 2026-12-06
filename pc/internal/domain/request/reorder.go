package request

// Direction は、待ちの依頼の順番を動かす向き。値は設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の direction と同じ文字列。
type Direction string

// 順番を動かす向き。
const (
	// DirectionUp は1つ前（先に作る側）へ動かす。
	DirectionUp Direction = "up"
	// DirectionDown は1つ後ろへ動かす。
	DirectionDown Direction = "down"
)

// ParseDirection は、境界の direction を向きに変える。up か down でなければ ErrInvalidDirection を返す。
func ParseDirection(s string) (Direction, error) {
	d := Direction(s)
	if d != DirectionUp && d != DirectionDown {
		return "", ErrInvalidDirection
	}

	return d, nil
}

// CheckReorderable は、並べ替えられる状態か（待ちか）を確かめる。待ちでなければ ErrInvalidTransition を返す
// （設計書の「作成中は並べ替えと指示文の直しを許さない」）。
func (r *Request) CheckReorderable() error {
	if r.state != StateWaiting {
		return ErrInvalidTransition
	}

	return nil
}

// SwapPosition は、待ちの依頼 r と、隣の待ちの依頼 other の待ちの並びを入れ替え、両方の版を1つ上げる
// （設計書の「並べ替えは、待ちの2件のqueue_positionを1つのトランザクションで入れ替える」）。
// どちらかが待ちでなければ、どちらも変えずに ErrInvalidTransition を返す。
func (r *Request) SwapPosition(other *Request) error {
	if err := r.CheckReorderable(); err != nil {
		return err
	}

	if err := other.CheckReorderable(); err != nil {
		return err
	}

	r.queuePosition, other.queuePosition = other.queuePosition, r.queuePosition
	r.revision++
	other.revision++

	return nil
}
