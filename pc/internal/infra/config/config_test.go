package config_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/infra/config"
)

func TestNew(t *testing.T) {
	t.Parallel()

	dir := filepath.Join("base", "learning-tree")
	got := config.New(dir)
	want := config.Config{
		DataDir:       dir,
		DatabasePath:  filepath.Join(dir, "learning-tree.db"),
		LogDir:        filepath.Join(dir, "logs"),
		TmpDir:        filepath.Join(dir, "tmp"),
		AgentsDir:     filepath.Join(dir, "agents"),
		MotionDeckDir: filepath.Join(dir, "runtime", "motion-deck"),
		LocalTTSDir:   filepath.Join(dir, "runtime", "local-tts"),
	}

	if got != want {
		t.Errorf("New() = %+v, want %+v", got, want)
	}
}

func TestNewAgentEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		shell     string
		wantShell string
	}{
		{name: "SHELL があればそのシェルで node を探す", shell: "/bin/bash", wantShell: "/bin/bash"},
		{name: "SHELL が空なら /bin/zsh で node を探す", shell: "", wantShell: "/bin/zsh"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := config.NewAgentEnv(tt.shell, "/Users/a", []string{"PATH=/usr/bin"})
			if got.Shell != tt.wantShell || got.HomeDir != "/Users/a" ||
				!slices.Equal(got.Environ, []string{"PATH=/usr/bin"}) {
				t.Errorf("NewAgentEnv() = %+v, want shell %s", got, tt.wantShell)
			}
		})
	}
}

func TestConfig_Prepare(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, cfg config.Config) // 起動の前の状態を作る
		wantTmp   []string                              // tmp/ に残る名前
		wantFiles []string                              // 残っているはずのファイル
	}{
		{
			// flow:#13/E1
			name:    "データのフォルダがないと、フォルダと logs/・tmp/ ができる",
			setup:   func(t *testing.T, _ config.Config) { t.Helper() },
			wantTmp: []string{},
		},
		{
			// flow:#13/E2
			name: "tmp/ に前の起動のファイルとフォルダが残っていると、中身だけが消え、logs/ と記録は残る",
			setup: func(t *testing.T, cfg config.Config) {
				t.Helper()
				mustWrite(t, filepath.Join(cfg.TmpDir, "old.txt"))
				mustWrite(t, filepath.Join(cfg.TmpDir, "work", "part.bin"))
				mustWrite(t, filepath.Join(cfg.LogDir, "app.log"))
				mustWrite(t, cfg.DatabasePath)
			},
			wantTmp:   []string{},
			wantFiles: []string{"logs/app.log", "learning-tree.db"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.New(filepath.Join(t.TempDir(), "learning-tree"))
			tt.setup(t, cfg)

			if err := cfg.Prepare(); err != nil {
				t.Fatalf("Prepare() error = %v", err)
			}

			checkPrepared(t, cfg, tt.wantTmp, tt.wantFiles)
		})
	}
}

// checkPrepared は、フォルダがそろい、tmp/ の中身が wantTmp で、wantFiles が残っているかを確かめる。
func checkPrepared(t *testing.T, cfg config.Config, wantTmp, wantFiles []string) {
	t.Helper()

	for _, dir := range []string{cfg.DataDir, cfg.LogDir, cfg.TmpDir} {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Errorf("%s がフォルダとしてない: %v", dir, err)
		}
	}

	if got := names(t, cfg.TmpDir); !slices.Equal(got, wantTmp) {
		t.Errorf("tmp/ の中身 = %v, want %v", got, wantTmp)
	}

	for _, f := range wantFiles {
		if _, err := os.Stat(filepath.Join(cfg.DataDir, f)); err != nil {
			t.Errorf("%s が消えた: %v", f, err)
		}
	}
}

// mustWrite は、path にフォルダごと空のファイルを作る。
func mustWrite(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// names は、dir の直下の名前を並べて返す。
func names(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	got := []string{}
	for _, e := range entries {
		got = append(got, e.Name())
	}

	return got
}
