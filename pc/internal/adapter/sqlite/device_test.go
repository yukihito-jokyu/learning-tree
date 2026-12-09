// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

const (
	deviceID1 = "11111111-1111-4111-8111-111111111111"
	deviceID2 = "22222222-2222-4222-8222-222222222222"
)

// 同じスマホを2回加えても1行で、外した行は paired で加え直しても外したままであることを確かめる。
func TestDeviceRepository_Add(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		first     *device.Device
		wantState device.State
	}{
		{
			name: "つないでいる行があれば加えない",
			first: device.Reconstruct(
				device.Record{
					ID:          deviceID1,
					Name:        "Pixel 8",
					State:       device.StatePaired,
					RelaySynced: true,
					PairedAt:    now,
				},
			),
			wantState: device.StatePaired,
		},
		{
			name: "外した行は paired で加え直しても外したまま",
			first: device.Reconstruct(device.Record{
				ID:          deviceID1,
				Name:        "Pixel 8",
				State:       device.StateRevoked,
				RelaySynced: true,
				PairedAt:    now,
				RevokedAt:   now,
			}),
			wantState: device.StateRevoked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewDeviceRepository(db)

			again, err := device.New(deviceID1, "Pixel 8", now.Add(time.Minute))
			if err != nil {
				t.Fatal(err)
			}

			for i, d := range []*device.Device{tt.first, again} {
				// 1回目だけ加える
				if added, addErr := repo.Add(t.Context(), d); addErr != nil || added != (i == 0) {
					t.Fatalf("%d 回目の Add() = %v, %v", i+1, added, addErr)
				}
			}

			checkOneDevice(t, db, tt.wantState, now)
		})
	}
}

// paired の行だけを id の順に、書いた値のまま読み、外すと一覧から消えることを確かめる。
func TestDeviceRepository_ListPairedAndUpdate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewDeviceRepository(db)

	for _, id := range []string{deviceID2, deviceID1} {
		addDevice(t, repo, id, now)
	}

	paired := listPaired(t, repo)
	if len(paired) != 2 || paired[0].ID() != deviceID1 || paired[1].ID() != deviceID2 {
		t.Fatalf("ListPaired() = %v", paired)
	}

	first := paired[0]
	if first.Name() != "端末1" || first.State() != device.StatePaired || !first.RelaySynced() ||
		!first.PairedAt().Equal(now) || !first.RevokedAt().IsZero() || !first.LastSeenAt().IsZero() {
		t.Errorf("読んだ行 = %+v", *first)
	}

	if err := first.UnpairForNewRelay(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(t.Context(), first); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if paired = listPaired(t, repo); len(paired) != 1 || paired[0].ID() != deviceID2 {
		t.Errorf("外した後の ListPaired() = %v", paired)
	}

	missing := device.Reconstruct(device.Record{ID: "33333333-3333-4333-8333-333333333333", State: device.StateRevoked})
	if err := repo.Update(t.Context(), missing); !errors.Is(err, device.ErrNotFound) {
		t.Errorf("無い行の Update() error = %v, want ErrNotFound", err)
	}
}

// Find は外した行も id で返し、UpdateLastSeen は最後に操作を受けた時刻だけを書くことを確かめる。
func TestDeviceRepository_FindAndUpdateLastSeen(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewDeviceRepository(db)
	addDevice(t, repo, deviceID1, now)

	d, err := repo.Find(t.Context(), deviceID1)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if err = d.ReceiveOperation(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateLastSeen(t.Context(), d); err != nil {
		t.Fatalf("UpdateLastSeen() error = %v", err)
	}

	got, err := repo.Find(t.Context(), deviceID1)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if !got.LastSeenAt().Equal(now.Add(time.Minute)) || got.State() != device.StatePaired || got.Name() != "端末1" {
		t.Errorf("書いた後の行 = %+v", *got)
	}

	if err := got.UnpairForNewRelay(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(t.Context(), got); err != nil {
		t.Fatal(err)
	}

	if revoked, err := repo.Find(t.Context(), deviceID1); err != nil || revoked.State() != device.StateRevoked {
		t.Errorf("外した行の Find() = %v, %v", revoked, err)
	}

	if _, err := repo.Find(t.Context(), deviceID2); !errors.Is(err, device.ErrNotFound) {
		t.Errorf("無い行の Find() error = %v, want ErrNotFound", err)
	}

	missing := device.Reconstruct(device.Record{ID: deviceID2, State: device.StatePaired, LastSeenAt: now})
	if err := repo.UpdateLastSeen(t.Context(), missing); !errors.Is(err, device.ErrNotFound) {
		t.Errorf("無い行の UpdateLastSeen() error = %v, want ErrNotFound", err)
	}
}

// addDevice は、id のスマホを「端末<id の頭の1文字>」の名前で加える。
func addDevice(t *testing.T, repo *DeviceRepository, id string, now time.Time) {
	t.Helper()

	d, err := device.New(id, "端末"+id[:1], now)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repo.Add(t.Context(), d); err != nil {
		t.Fatal(err)
	}
}

func listPaired(t *testing.T, repo *DeviceRepository) []*device.Device {
	t.Helper()

	paired, err := repo.ListPaired(t.Context())
	if err != nil {
		t.Fatalf("ListPaired() error = %v", err)
	}

	return paired
}

// checkOneDevice は、表 devices が1行だけで、その状態と paired_at が wantState と wantPairedAt であることを確かめる。
func checkOneDevice(t *testing.T, db *sql.DB, wantState device.State, wantPairedAt time.Time) {
	t.Helper()

	var (
		count    int
		state    string
		pairedAt int64
	)

	const q = `
		SELECT
			COUNT(*),
			MAX(state),
			MAX(paired_at)
		FROM devices
	`

	if err := db.QueryRowContext(t.Context(), q).Scan(&count, &state, &pairedAt); err != nil {
		t.Fatal(err)
	}

	if count != 1 || device.State(state) != wantState || pairedAt != wantPairedAt.UnixMilli() {
		t.Errorf("行 = %d %s %d, want 1 %s %d", count, state, pairedAt, wantState, wantPairedAt.UnixMilli())
	}
}
