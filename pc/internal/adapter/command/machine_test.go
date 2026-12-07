//go:build !windows

package command

import (
	"cmp"
	"path/filepath"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestMachineClient_Spec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		goos    string
		script  string // sysctl か nvidia-smi の台本。空なら命令が無い
		timeout time.Duration
		want    *usecase.MachineSpec
		wantErr bool
	}{
		{
			name: "macOS では sysctl のメモリと中央処理装置の名前を読む",
			goos: "darwin",
			script: `[ "$*" = "-n hw.memsize machdep.cpu.brand_string" ] || exit 2` +
				"\nprintf '34359738368\\nApple M4\\n'\n",
			want: &usecase.MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryBytes: 34359738368},
		},
		{name: "sysctl が失敗すれば読めなかったものとする", goos: "darwin", script: "echo no >&2\nexit 1\n", wantErr: true},
		{name: "sysctl のメモリが数でなければ読めなかったものとする", goos: "darwin", script: "printf 'x\\nApple M4\\n'\n", wantErr: true},
		{name: "sysctl が無ければ読めなかったものとする", goos: "darwin", wantErr: true},
		{
			name:    "答えが上限の時間に間に合わなければ読めなかったものとする",
			goos:    "darwin",
			script:  "exec sleep 5\n",
			timeout: 200 * time.Millisecond,
			wantErr: true,
		},
		{
			name: "Windows では nvidia-smi の1枚目の GPU の名前とメモリを読む",
			goos: "windows",
			script: `[ "$*" = "--query-gpu=name,memory.total --format=csv,noheader,nounits" ] || exit 2` +
				"\nprintf 'NVIDIA GeForce RTX 3080, 10240\\nNVIDIA T400, 2048\\n'\n",
			want: &usecase.MachineSpec{
				OS:        "windows",
				Arch:      "arm64",
				GPU:       "NVIDIA GeForce RTX 3080",
				VRAMBytes: 10240 << 20,
			},
		},
		{
			name: "nvidia-smi が無ければ GPU の無い PC とする",
			goos: "windows",
			want: &usecase.MachineSpec{OS: "windows", Arch: "arm64"},
		},
		{
			name:   "nvidia-smi が何も答えなければ GPU の無い PC とする",
			goos:   "windows",
			script: "exit 0\n",
			want:   &usecase.MachineSpec{OS: "windows", Arch: "arm64"},
		},
		{name: "nvidia-smi が失敗すれば読めなかったものとする", goos: "windows", script: "exit 9\n", wantErr: true},
		{name: "nvidia-smi のメモリが読めなければ読めなかったものとする", goos: "windows", script: "echo 'GPU, N/A'\n", wantErr: true},
		{
			name: "Mac と Windows のほかでは OS と種類だけを返す",
			goos: "linux",
			want: &usecase.MachineSpec{OS: "linux", Arch: "arm64"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			command := filepath.Join(t.TempDir(), "command")
			if tt.script != "" {
				writeTTSScript(t, command, tt.script)
			}

			c := NewMachineClient(tt.goos, "arm64", command, command, cmp.Or(tt.timeout, 5*time.Second))

			start := time.Now()
			got, err := c.Spec(t.Context())

			if (err != nil) != tt.wantErr {
				t.Fatalf("Spec() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 答えない命令も、上限の時間で止める
			if elapsed := time.Since(start); tt.timeout != 0 && elapsed > 3*time.Second {
				t.Errorf("Spec() は %v かかった。上限の時間で止まっていない", elapsed)
			}

			if !tt.wantErr && *got != *tt.want {
				t.Errorf("Spec() = %+v, want %+v", *got, *tt.want)
			}
		})
	}
}

func TestMachineClient_Spec_notFoundInPath(t *testing.T) {
	t.Parallel()

	// nvidia-smi が PATH に無いときは、名前で探して見つからない誤りになり、GPU の無い PC とする
	c := NewMachineClient("windows", "amd64", "sysctl", "lt-no-such-nvidia-smi", 5*time.Second)

	got, err := c.Spec(t.Context())
	if err != nil || got.GPU != "" {
		t.Errorf("Spec() = %+v, %v, want GPU の無い PC", got, err)
	}
}
