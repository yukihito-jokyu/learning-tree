// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/pendingnotification"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// 依頼を頼んだスマホと題は、スマホの依頼なら device_id と動画の題を、PC の依頼ならスマホの ID を空で返す。
func TestPendingNotificationRepository_FindNotificationTarget(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)
	addDevice(t, NewDeviceRepository(db), phoneDeviceID, now)

	base := createRootRequest(t, db, "PC から", 1, now)
	phone := createPhoneRootRequest(t, db, base, phoneClientRequestID)
	repo := NewPendingNotificationRepository(db)

	tests := []struct {
		name    string
		id      request.ID
		want    usecase.NotificationTarget
		wantErr error
	}{
		{
			name: "スマホから頼んだ依頼は、スマホの ID と動画の題",
			id:   phone.request.ID(),
			want: usecase.NotificationTarget{DeviceID: phoneDeviceID, Title: phone.video.Title()},
		},
		{
			name: "PC から頼んだ依頼は、スマホの ID が空",
			id:   base.request.ID(),
			want: usecase.NotificationTarget{Title: base.video.Title()},
		},
		{name: "依頼が無ければ ErrNotFound", id: request.NewID(), wantErr: request.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := repo.FindNotificationTarget(t.Context(), tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindNotificationTarget() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("FindNotificationTarget() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// 置いた知らせは、body_json に type=notify の1通の本文を書き、古い順に読め、消せる。
func TestPendingNotificationRepository_AddListDelete(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewPendingNotificationRepository(db)
	later := newPendingNotification(t, request.StateFailed, "後の依頼", now.Add(time.Minute))
	earlier := newPendingNotification(t, request.StateDone, "先の依頼", now)

	for _, n := range []*pendingnotification.PendingNotification{later, earlier} {
		if err := repo.Add(t.Context(), n); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	const q = `SELECT kind, body_json FROM pending_notifications WHERE id = ?`

	var kind, body string

	err := db.QueryRowContext(t.Context(), q, earlier.ID().String()).Scan(&kind, &body)
	if err != nil {
		t.Fatal(err)
	}

	var gotBody map[string]string
	if err := json.Unmarshal([]byte(body), &gotBody); err != nil {
		t.Fatal(err)
	}

	wantBody := map[string]string{
		"type": "notify", "id": earlier.ID().String(), "device_id": phoneDeviceID, "kind": "done", "title": "先の依頼",
		"request_id": earlier.RequestID().String(),
	}
	if kind != "notify" || !maps.Equal(gotBody, wantBody) {
		t.Errorf("kind = %q・body_json = %v, want notify・%v", kind, gotBody, wantBody)
	}

	got := listPending(t, repo)
	if len(got) != 2 || *got[0] != *earlier || *got[1] != *later {
		t.Fatalf("List() = %v, want 古い順に %v・%v", got, earlier, later)
	}

	if err := repo.Delete(t.Context(), earlier.ID()); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if err := repo.Delete(t.Context(), earlier.ID()); !errors.Is(err, pendingnotification.ErrNotFound) {
		t.Errorf("消した行の Delete() error = %v, want ErrNotFound", err)
	}

	ids := []pendingnotification.ID{}
	for _, n := range listPending(t, repo) {
		ids = append(ids, n.ID())
	}

	if !slices.Equal(ids, []pendingnotification.ID{later.ID()}) {
		t.Errorf("消した後の List() = %v, want [%s]", ids, later.ID())
	}
}

func newPendingNotification(
	t *testing.T, state request.State, title string, now time.Time,
) *pendingnotification.PendingNotification {
	t.Helper()

	n, err := pendingnotification.New(request.NewID(), device.ID(phoneDeviceID), state, title, now)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func listPending(t *testing.T, repo *PendingNotificationRepository) []*pendingnotification.PendingNotification {
	t.Helper()

	got, err := repo.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	return got
}
