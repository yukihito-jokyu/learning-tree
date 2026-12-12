package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// notificationKindNotify は、pending_notifications.kind の値（設計書の CHECK(kind IN ('notify'))）。
	notificationKindNotify = "notify"
	// notifyType は、body_json に書く1通の type（設計書の「知らせを送る（PCから取り次ぎ役へ）」の type=notify）。
	notifyType = "notify"
)

var (
	_ usecase.RequestNotificationRepository = (*PendingNotificationRepository)(nil)
	_ usecase.PendingNotificationRepository = (*PendingNotificationRepository)(nil)
)

// PendingNotificationRepository は、取り次ぎ役へまだ送れていない知らせの記録の SQLite での実装。
type PendingNotificationRepository struct {
	db *sql.DB
}

// NewPendingNotificationRepository は PendingNotificationRepository を作る。
func NewPendingNotificationRepository(db *sql.DB) *PendingNotificationRepository {
	return &PendingNotificationRepository{db: db}
}

// FindNotificationTarget は、依頼 id を頼んだスマホの ID と、依頼の題（キューの一覧と同じく動画の題）を返す。PC から頼んだ依頼なら
// スマホの ID は空、動画が無ければ題は空にする。依頼が無ければ request.ErrNotFound を返す。
func (r *PendingNotificationRepository) FindNotificationTarget(
	ctx context.Context,
	id request.ID,
) (usecase.NotificationTarget, error) {
	const q = `
		SELECT
			r.device_id,
			v.title
		FROM requests AS r
		LEFT JOIN videos AS v ON v.id = r.video_id
		WHERE r.id = ?
	`

	var deviceID, title sql.Null[string]

	err := conn(ctx, r.db).QueryRowContext(ctx, q, id.String()).Scan(&deviceID, &title)
	if errors.Is(err, sql.ErrNoRows) {
		return usecase.NotificationTarget{}, request.ErrNotFound
	}

	if err != nil {
		return usecase.NotificationTarget{}, fmt.Errorf("select notification target: %w", err)
	}

	return usecase.NotificationTarget{DeviceID: device.ID(deviceID.V), Title: title.V}, nil
}

// Add は知らせの1行を加える。body_json には、取り次ぎ役へ送る type=notify の1通の本文を書く。
func (r *PendingNotificationRepository) Add(ctx context.Context, n *pendingnotification.PendingNotification) error {
	const q = `
		INSERT INTO pending_notifications (
			id,
			kind,
			body_json,
			created_at
		) VALUES (?, ?, ?, ?)
	`

	body, err := encodeNotifyBody(n)
	if err != nil {
		return err
	}

	_, err = conn(
		ctx,
		r.db,
	).ExecContext(ctx, q, n.ID().String(), notificationKindNotify, body, n.CreatedAt().UnixMilli())
	if err != nil {
		return fmt.Errorf("insert pending notification: %w", err)
	}

	return nil
}

// List は、全ての行を古い順（置いた時刻の順、同じなら id の順）に返す。
func (r *PendingNotificationRepository) List(ctx context.Context) ([]*pendingnotification.PendingNotification, error) {
	const q = `
		SELECT
			id,
			body_json,
			created_at
		FROM pending_notifications
		ORDER BY
			created_at,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select pending notifications: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, scanPendingNotification)
}

// Delete は id の行を消す。行が無ければ pendingnotification.ErrNotFound を返す。
func (r *PendingNotificationRepository) Delete(ctx context.Context, id pendingnotification.ID) error {
	const q = `
		DELETE FROM pending_notifications
		WHERE id = ?
		RETURNING id
	`

	var deleted string

	err := conn(ctx, r.db).QueryRowContext(ctx, q, id.String()).Scan(&deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return pendingnotification.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("delete pending notification: %w", err)
	}

	return nil
}

// notifyBody は body_json の中身。項目の名前は設計書の1通のまま snake_case にするので、struct のタグ（アプリの記録の JSON は
// camelCase。.golangci.yml の tagliatelle）ではなく、名前を書いた map で読み書きする。
type notifyBody = map[string]string

// encodeNotifyBody は、n を type=notify の1通の本文にする（設計書の「知らせを送る（PCから取り次ぎ役へ）」の id・device_id・
// kind・title・request_id）。
func encodeNotifyBody(n *pendingnotification.PendingNotification) (string, error) {
	data, err := json.Marshal(notifyBody{
		"type":       notifyType,
		"id":         n.ID().String(),
		"device_id":  n.DeviceID().String(),
		"kind":       string(n.Kind()),
		"title":      n.Title(),
		"request_id": n.RequestID().String(),
	})
	if err != nil {
		return "", fmt.Errorf("encode notify body: %w", err)
	}

	return string(data), nil
}

func scanPendingNotification(row scanner) (*pendingnotification.PendingNotification, error) {
	var (
		id, bodyJSON string
		createdAt    int64
	)

	if err := row.Scan(&id, &bodyJSON, &createdAt); err != nil {
		return nil, fmt.Errorf("scan pending notification: %w", err)
	}

	var body notifyBody
	if err := json.Unmarshal([]byte(bodyJSON), &body); err != nil {
		return nil, fmt.Errorf("decode notify body: %w", err)
	}

	return pendingnotification.Reconstruct(pendingnotification.Record{
		ID:        pendingnotification.ID(id),
		DeviceID:  device.ID(body["device_id"]),
		Kind:      pendingnotification.Kind(body["kind"]),
		Title:     body["title"],
		RequestID: request.ID(body["request_id"]),
		CreatedAt: time.UnixMilli(createdAt).UTC(),
	}), nil
}
