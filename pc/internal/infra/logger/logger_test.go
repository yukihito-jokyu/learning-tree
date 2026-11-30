package logger_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/logger"
)

// limit は、入れ替える大きさ（10MiB）。
const limit = 10 << 20

func TestOpen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		setup        func(t *testing.T, dir string) // 開く前の logs/ を作る
		wantBackups  []string                       // 入れ替えた古いログの中身（app.log.1 から順に）
		wantNewSmall bool                           // app.log が入れ替わって小さくなったか
	}{
		{
			name:         "app.log がないと作り、そこに書く",
			setup:        func(t *testing.T, _ string) { t.Helper() },
			wantBackups:  []string{},
			wantNewSmall: true,
		},
		{
			// flow:#13/E3
			name: "書き込みで app.log が 10MiB を超えると、app.log.1 に入れ替わり、新しい app.log に続きを書く",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				fill(t, filepath.Join(dir, "app.log"), limit-10)
			},
			wantBackups:  []string{"full"},
			wantNewSmall: true,
		},
		{
			// flow:#13/E4
			name: "app.log.1〜app.log.5 がある状態で入れ替わると、いちばん古いものが消え、古いログは5つのまま",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				fill(t, filepath.Join(dir, "app.log"), limit-10)

				for i := 1; i <= 5; i++ {
					write(t, filepath.Join(dir, "app.log."+strconv.Itoa(i)), "old"+strconv.Itoa(i))
				}
			},
			wantBackups:  []string{"full", "old1", "old2", "old3", "old4"},
			wantNewSmall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			tt.setup(t, dir)

			log, closer, err := logger.Open(dir)
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}

			log.Info("started", "attempt", 1)

			if err := closer.Close(); err != nil {
				t.Fatalf("Close() error = %v", err)
			}

			checkLogs(t, dir, tt.wantBackups, tt.wantNewSmall)
		})
	}
}

// checkLogs は、app.log に書けていて、入れ替えた古いログが want の順に並ぶかを確かめる。
func checkLogs(t *testing.T, dir string, want []string, wantSmall bool) {
	t.Helper()

	info, err := os.Stat(filepath.Join(dir, "app.log"))
	if err != nil {
		t.Fatalf("app.log がない: %v", err)
	}

	if info.Size() == 0 || (wantSmall && info.Size() >= limit) {
		t.Errorf("app.log の大きさ = %d", info.Size())
	}

	for i, w := range want {
		path := filepath.Join(dir, "app.log."+strconv.Itoa(i+1))
		if got := kind(t, path); got != w {
			t.Errorf("%s = %s, want %s", filepath.Base(path), got, w)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "app.log."+strconv.Itoa(len(want)+1))); !os.IsNotExist(err) {
		t.Errorf("app.log.%d が残っている: %v", len(want)+1, err)
	}
}

// kind は、ファイルが 10MiB 近くの入れ替えた app.log なら "full"、ほかは中身を返す。
func kind(t *testing.T, path string) string {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("%s がない: %v", path, err)
	}

	if info.Size() >= limit-10 {
		return "full"
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// fill は、path に size バイトのファイルを作る。
func fill(t *testing.T, path string, size int64) {
	t.Helper()

	write(t, path, "")

	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
}

// write は、path に text を書く。
func write(t *testing.T, path, text string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
