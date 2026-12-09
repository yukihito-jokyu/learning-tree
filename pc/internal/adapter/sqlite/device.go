package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.DeviceRepository = (*DeviceRepository)(nil)

// DeviceRepository は、つないだスマホの記録の SQLite での実装。
type DeviceRepository struct {
	db *sql.DB
}

// NewDeviceRepository は DeviceRepository を作る。
func NewDeviceRepository(db *sql.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

// Add は d の行を加え、加えたら true を返す。同じ id の行がもうあれば（外した行も）変えずに false を返す。
// 1つの文で確かめて加えるので、トランザクションで囲まなくても同じスマホが2行にならない。
func (r *DeviceRepository) Add(ctx context.Context, d *device.Device) (bool, error) {
	const q = `
		INSERT INTO devices (
			id,
			name,
			state,
			relay_synced,
			paired_at,
			revoked_at,
			last_seen_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO NOTHING
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		d.ID().String(),
		d.Name(),
		string(d.State()),
		boolToInt(d.RelaySynced()),
		d.PairedAt().UnixMilli(),
		nullMilli(d.RevokedAt()),
		nullMilli(d.LastSeenAt()),
	)
	if err != nil {
		return false, fmt.Errorf("insert device: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}

	return n == 1, nil
}

// Find は id の行を返す（外した行も）。無ければ device.ErrNotFound を返す。
func (r *DeviceRepository) Find(ctx context.Context, id device.ID) (*device.Device, error) {
	const q = `
		SELECT
			id,
			name,
			state,
			relay_synced,
			paired_at,
			revoked_at,
			last_seen_at
		FROM devices
		WHERE id = ?
	`

	return scanOne(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()), scanDevice, device.ErrNotFound)
}

// ListPaired は、つないでいる（paired の）行を、つないだ順（同じ時刻なら id の順）に返す。
func (r *DeviceRepository) ListPaired(ctx context.Context) ([]*device.Device, error) {
	return r.list(ctx, device.StatePaired)
}

// ListRevoked は、外した（revoked の）行を、つないだ順（同じ時刻なら id の順）に返す。
func (r *DeviceRepository) ListRevoked(ctx context.Context) ([]*device.Device, error) {
	return r.list(ctx, device.StateRevoked)
}

// Update は d の名前・状態・relay_synced・外した時刻を書き換える。行が無ければ device.ErrNotFound を返す。
func (r *DeviceRepository) Update(ctx context.Context, d *device.Device) error {
	const q = `
		UPDATE devices
		SET
			name = ?,
			state = ?,
			relay_synced = ?,
			revoked_at = ?
		WHERE id = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		d.Name(),
		string(d.State()),
		boolToInt(d.RelaySynced()),
		nullMilli(d.RevokedAt()),
		d.ID().String(),
	)
	if err != nil {
		return fmt.Errorf("update device: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if n == 0 {
		return device.ErrNotFound
	}

	return nil
}

// UpdateLastSeen は d の最後に操作を受けた時刻だけを書き換える。行が無ければ device.ErrNotFound を返す。
func (r *DeviceRepository) UpdateLastSeen(ctx context.Context, d *device.Device) error {
	const q = `
		UPDATE devices
		SET
			last_seen_at = ?
		WHERE id = ?
	`

	return updateRows(ctx, r.db, q, device.ErrNotFound, nullMilli(d.LastSeenAt()), d.ID().String())
}

// list は、state の行を、つないだ順（同じ時刻なら id の順）に返す。
func (r *DeviceRepository) list(ctx context.Context, state device.State) ([]*device.Device, error) {
	const q = `
		SELECT
			id,
			name,
			state,
			relay_synced,
			paired_at,
			revoked_at,
			last_seen_at
		FROM devices
		WHERE state = ?
		ORDER BY
			paired_at,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q, string(state))
	if err != nil {
		return nil, fmt.Errorf("select %s devices: %w", state, err)
	}
	defer rows.Close()

	return scanAll(rows, scanDevice)
}

func scanDevice(row scanner) (*device.Device, error) {
	var (
		id, name, state       string
		relaySynced, pairedAt int64
		revokedAt, lastSeenAt sql.Null[int64]
	)

	if err := row.Scan(&id, &name, &state, &relaySynced, &pairedAt, &revokedAt, &lastSeenAt); err != nil {
		return nil, fmt.Errorf("scan device: %w", err)
	}

	return device.Reconstruct(device.Record{
		ID:          device.ID(id),
		Name:        name,
		State:       device.State(state),
		RelaySynced: relaySynced == 1,
		PairedAt:    time.UnixMilli(pairedAt).UTC(),
		RevokedAt:   fromNullMilli(revokedAt),
		LastSeenAt:  fromNullMilli(lastSeenAt),
	}), nil
}

// boolToInt は、真偽を 0 か 1 の列の値にする。
func boolToInt(b bool) int {
	if b {
		return 1
	}

	return 0
}
