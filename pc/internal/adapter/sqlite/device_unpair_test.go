package sqlite

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// PC から外す・名前を変えるで使う読み書き（Find・ListPaired の並び・ListRevoked・Update の名前と relay_synced）を確かめる。
func TestDeviceRepository_FindListRevokedAndRename(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewDeviceRepository(db)

	// id の順と逆に、つないだ順を付ける
	addDevice(t, repo, deviceID2, now)
	addDevice(t, repo, deviceID1, now.Add(time.Minute))

	if paired := listPaired(t, repo); len(paired) != 2 || paired[0].ID() != deviceID2 || paired[1].ID() != deviceID1 {
		t.Fatalf("ListPaired() はつないだ順でない = %v", paired)
	}

	d, err := repo.Find(t.Context(), deviceID1)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if err = d.Rename("仕事のスマホ"); err != nil {
		t.Fatal(err)
	}

	if err = d.Unpair(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if err = repo.Update(t.Context(), d); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.Find(t.Context(), deviceID1)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if got.Name() != "仕事のスマホ" || got.State() != device.StateRevoked || got.RelaySynced() ||
		!got.RevokedAt().Equal(now.Add(time.Hour)) {
		t.Errorf("書いた後の行 = %+v", *got)
	}

	revoked, err := repo.ListRevoked(t.Context())
	if err != nil {
		t.Fatalf("ListRevoked() error = %v", err)
	}

	if len(revoked) != 1 || revoked[0].ID() != deviceID1 || revoked[0].RelaySynced() {
		t.Errorf("ListRevoked() = %v", revoked)
	}

	if _, err := repo.Find(t.Context(), "33333333-3333-4333-8333-333333333333"); !errors.Is(err, device.ErrNotFound) {
		t.Errorf("無い行の Find() error = %v, want ErrNotFound", err)
	}
}
