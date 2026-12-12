package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/sqlite"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

var errUnpair = errors.New("database is locked")

// 新しい pc_id の取り次ぎ役を配備した後に、一時のフォルダの記録のつないでいるスマホを全て外すことを確かめる。
func TestUnpairDevices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// 記録に入れておくスマホ（id と、外してあるか）
		devices   map[string]bool
		wantCount int
	}{
		{
			name: "つないでいるスマホを全て外し、外した台数を返す",
			devices: map[string]bool{
				"11111111-1111-4111-8111-111111111111": false,
				"22222222-2222-4222-8222-222222222222": false,
				"33333333-3333-4333-8333-333333333333": true,
			},
			wantCount: 2,
		},
		{name: "スマホが無ければ0台", devices: map[string]bool{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "learning-tree.db")
			seedDevices(t, path, tt.devices)

			got, err := unpairDevices(t.Context(), path)
			if err != nil {
				t.Fatalf("unpairDevices: %v", err)
			}

			if got != tt.wantCount {
				t.Errorf("外した台数 = %d, want %d", got, tt.wantCount)
			}

			if paired := pairedCount(t, path); paired != 0 {
				t.Errorf("paired の行 = %d, want 0", paired)
			}
		})
	}
}

// 記録のファイルが無ければ（アプリをまだ起動していない）、開かず作らずに0台とすることを確かめる。
func TestUnpairDevices_NoDatabase(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "learning-tree.db")

	got, err := unpairDevices(t.Context(), path)
	if err != nil || got != 0 {
		t.Fatalf("unpairDevices = %d, %v, want 0, nil", got, err)
	}

	if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("記録のファイルを作った: %v", statErr)
	}
}

// 記録を開けなければ誤りを返すことを確かめる（フォルダは SQLite の記録として開けない）。
func TestUnpairDevices_Failed(t *testing.T) {
	t.Parallel()

	if _, err := unpairDevices(t.Context(), t.TempDir()); err == nil {
		t.Error("unpairDevices の err = nil, want error")
	}
}

func TestPrintUnpaired(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		count      int
		err        error
		wantStdout string
		wantStderr string
	}{
		{
			name:  "外したら台数とつなぎ直す案内を出す",
			count: 2,
			wantStdout: "このPCにつないでいたスマホ2台を外しました。取り次ぎ役が新しくなったので、" +
				"PCの「設定 › スマホから頼む › 端末を追加する」で作ったコードを、スマホの「設定」の「PC」に入れて「つなぐ」を押してください。\n",
		},
		{name: "外したスマホが無ければ何も出さない"},
		{
			name: "外せなければ、配備は済んでいるので注意を出す",
			err:  errUnpair,
			wantStderr: "注意: このPCにつないでいたスマホを記録から外せませんでした。取り次ぎ役が新しくなったので、" +
				"前につないだスマホはもう使えません。" +
				"PCの「設定 › スマホから頼む › 端末を追加する」で作ったコードを、スマホの「設定」の「PC」に入れて「つなぐ」を押してください。\ndatabase is locked\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			printUnpaired(tt.count, tt.err, &stdout, &stderr)

			if stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf(
					"stdout = %q, stderr = %q, want %q, %q",
					stdout.String(),
					stderr.String(),
					tt.wantStdout,
					tt.wantStderr,
				)
			}
		})
	}
}

// TestPrintUnpairMarkKept は、外したことの印を消せなかったときだけ注意を出すことを確かめる。
func TestPrintUnpairMarkKept(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "消せたら何も出さない"},
		{
			name: "消せなければ、次の配備でもう一度外すと注意を出す",
			err:  errors.New("keychain locked"),
			want: "注意: スマホを外したことを資格情報の保管に書けませんでした。次の配備で、つないだスマホをもう一度外します。\nkeychain locked\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer
			printUnpairMarkKept(tt.err, &stderr)

			if stderr.String() != tt.want {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.want)
			}
		})
	}
}

// seedDevices は、path に記録を作って移行し、devices の行を入れる。値が true のスマホは外しておく。
func seedDevices(t *testing.T, path string, devices map[string]bool) {
	t.Helper()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	db, err := openDatabase(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	repo := sqlite.NewDeviceRepository(db)

	for id, revoked := range devices {
		d, err := device.New(id, "Pixel", now)
		if err != nil {
			t.Fatal(err)
		}

		if revoked {
			d = device.Reconstruct(device.Record{
				ID:          d.ID(),
				Name:        d.Name(),
				State:       device.StateRevoked,
				RelaySynced: true,
				PairedAt:    now,
				RevokedAt:   now,
			})
		}

		if _, err := repo.Add(t.Context(), d); err != nil {
			t.Fatal(err)
		}
	}
}

// pairedCount は、path の記録の paired の行の数を返す。
func pairedCount(t *testing.T, path string) int {
	t.Helper()

	db, err := openDatabase(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	paired, err := sqlite.NewDeviceRepository(db).ListPaired(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return len(paired)
}
