// Package device は、PC につないだスマホ（表 devices の1行）を表す。スマホの鍵は取り次ぎ役だけが持ち、PC には置かない。
package device

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxNameLength = 40
	// minTimeMs と maxTimeMs は、時刻（中核の時計の UTC ミリ秒）の下限と上限。上限は 9999-12-31T23:59:59.999Z とする。
	minTimeMs = 1
	maxTimeMs = 253402300799999
)

// State は、つないだスマホの状態（設計書の「つないだスマホの状態」）。
type State string

// つないだスマホの状態。
const (
	// StatePaired はつないでいる。操作を送れる。
	StatePaired State = "paired"
	// StateRevoked は外した。鍵を使えない。
	StateRevoked State = "revoked"
)

// Device は、PC につないだスマホ。外した行は残し、一覧には出さない。
type Device struct {
	id          ID
	name        string
	state       State
	relaySynced bool
	pairedAt    time.Time
	revokedAt   time.Time
	lastSeenAt  time.Time
}

// Record は、保存した1行の値。Reconstruct に渡す。RevokedAt と LastSeenAt は、無ければゼロの値にする。
type Record struct {
	ID          ID
	Name        string
	State       State
	RelaySynced bool
	PairedAt    time.Time
	RevokedAt   time.Time
	LastSeenAt  time.Time
}

// New は、取り次ぎ役がつないだスマホを、つないでいる（paired）状態で作る。id は取り次ぎ役が付けたもの、name は取り次ぎ役が
// 付けた名前、now は中核の時計で取った今（設計書の devices.paired_at）。名前は前後の空白を除いてから数える。
// id が UUID の版4でなければ ErrInvalidDeviceID、名前が1〜40文字でなければ ErrInvalidName、
// now が下限から上限までになければ ErrInvalidPairedAt を返す。
func New(id, name string, now time.Time) (*Device, error) {
	deviceID, err := ParseID(id)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return nil, err
	}

	if !validTime(now) {
		return nil, ErrInvalidPairedAt
	}

	return &Device{id: deviceID, name: name, state: StatePaired, relaySynced: true, pairedAt: now}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *Device {
	return &Device{
		id:          r.ID,
		name:        r.Name,
		state:       r.State,
		relaySynced: r.RelaySynced,
		pairedAt:    r.PairedAt,
		revokedAt:   r.RevokedAt,
		lastSeenAt:  r.LastSeenAt,
	}
}

// UnpairForNewRelay は、取り次ぎ役の記録が空になった（初めての配備で pc_id が変わった）ために、スマホを外す
// （設計書の「取り次ぎ役と画面を配備し、PCの鍵を作り直す」の2）。新しい取り次ぎ役はこのスマホを知らないので、
// 外したことを送る相手が無く、relay_synced は1にする（人が決めた（2026-12-09、PR #254 の質問で答えた））。
// 外した後は ErrInvalidTransition、now が下限から上限までになければ ErrInvalidRevokedAt を返す。
func (d *Device) UnpairForNewRelay(now time.Time) error {
	if d.state != StatePaired {
		return ErrInvalidTransition
	}

	if !validTime(now) {
		return ErrInvalidRevokedAt
	}

	d.state = StateRevoked
	d.revokedAt = now
	d.relaySynced = true

	return nil
}

// Unpair は、学習者が PC からスマホを外す（設計書の「スマホを外す・名前を変える（PCから）」と遷移「paired → revoked」）。
// PC での記録を先に確定し、取り次ぎ役へはその後に送るので、relay_synced は0にする。外した後は ErrInvalidTransition、
// now が下限から上限までになければ ErrInvalidRevokedAt を返す。
func (d *Device) Unpair(now time.Time) error {
	if d.state != StatePaired {
		return ErrInvalidTransition
	}

	if !validTime(now) {
		return ErrInvalidRevokedAt
	}

	d.state = StateRevoked
	d.revokedAt = now
	d.relaySynced = false

	return nil
}

// ConfirmRelayRevoked は、外したことが取り次ぎ役へ届いた（device_revoked を受けた）ので relay_synced を1にする。
// 何度呼んでも同じ。つないでいるスマホなら ErrInvalidTransition を返す。
func (d *Device) ConfirmRelayRevoked() error {
	if d.state != StateRevoked {
		return ErrInvalidTransition
	}

	d.relaySynced = true

	return nil
}

// Rename は PC での名前を変える（設計書の op=rename。取り次ぎ役の名前は変えない）。New と同じ規則で検証し、
// 1〜40文字でなければ ErrInvalidName を返す。外したスマホは一覧に出さない行なので、無いものとして ErrNotFound を返す。
func (d *Device) Rename(name string) error {
	if d.state != StatePaired {
		return ErrNotFound
	}

	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return err
	}

	d.name = name

	return nil
}

// ReceiveOperation は、取り次ぎ役を通したスマホの操作を受け、最後に操作を受けた時刻を now にする（表 devices の last_seen_at。
// 人が決めた（2026-12-09、PR #260 の質問で答えた））。外したスマホは ErrInvalidTransition、now が下限から上限までになければ
// ErrInvalidLastSeenAt を返す。
func (d *Device) ReceiveOperation(now time.Time) error {
	if d.state != StatePaired {
		return ErrInvalidTransition
	}

	if !validTime(now) {
		return ErrInvalidLastSeenAt
	}

	d.lastSeenAt = now

	return nil
}

// ID は取り次ぎ役が付けた識別子を返す。
func (d *Device) ID() ID { return d.id }

// Name は名前を返す。
func (d *Device) Name() string { return d.name }

// State は状態を返す。
func (d *Device) State() State { return d.state }

// RelaySynced は、外したことを取り次ぎ役へ送れているか（外していなければ true）を返す。
func (d *Device) RelaySynced() bool { return d.relaySynced }

// PairedAt はつないだ時刻を返す。
func (d *Device) PairedAt() time.Time { return d.pairedAt }

// RevokedAt は外した時刻を返す。外していなければゼロの値。
func (d *Device) RevokedAt() time.Time { return d.revokedAt }

// LastSeenAt は最後に操作を受けた時刻を返す。まだ無ければゼロの値。
func (d *Device) LastSeenAt() time.Time { return d.lastSeenAt }

func validateName(name string) error {
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return ErrInvalidName
	}

	return nil
}

func validTime(t time.Time) bool {
	ms := t.UnixMilli()

	return ms >= minTimeMs && ms <= maxTimeMs
}
