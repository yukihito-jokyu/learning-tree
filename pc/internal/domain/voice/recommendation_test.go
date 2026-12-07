package voice_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const gib = int64(1) << 30

const (
	unreadReason = "PC の性能を読めなかったため、声を作れない PC として扱います。VOICEVOX のキャラクターの声を使います。"
	useVoicevox  = "VOICEVOX のキャラクターの声を使います。"
)

// specInput は、試しの性能の読んだ値。gpu が空なら GPU の無い PC。
type specInput struct {
	goos   string
	arch   string
	cpu    string
	memory int64
	gpu    string
	vram   int64
}

func TestNewSpec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		cpu         string
		memoryBytes int64
		gpuName     string
		vramBytes   int64
		wantErr     error
	}{
		{name: "読んだ値を受ける", cpu: "Apple M4", memoryBytes: 32 * gib},
		{name: "名前を読めず大きさが 0 でも受ける", cpu: "", memoryBytes: 0},
		{name: "メモリが上限ちょうどなら受ける", memoryBytes: 1 << 50},
		{name: "名前がちょうど200文字なら受ける", cpu: strings.Repeat("a", 200), gpuName: strings.Repeat("あ", 200)},
		{name: "メモリが負なら ErrInvalidSpecMemory", memoryBytes: -1, wantErr: voice.ErrInvalidSpecMemory},
		{name: "メモリが上限 + 1 なら ErrInvalidSpecMemory", memoryBytes: 1<<50 + 1, wantErr: voice.ErrInvalidSpecMemory},
		{name: "中央処理装置の名前が201文字なら ErrInvalidSpecCPU", cpu: strings.Repeat("a", 201), wantErr: voice.ErrInvalidSpecCPU},
		{name: "中央処理装置の名前に改行があれば ErrInvalidSpecCPU", cpu: "Apple\nM4", wantErr: voice.ErrInvalidSpecCPU},
		{
			name:    "GPU の名前が201文字なら ErrInvalidSpecGPU",
			gpuName: strings.Repeat("a", 201),
			wantErr: voice.ErrInvalidSpecGPU,
		},
		{name: "GPU の名前に復帰があれば ErrInvalidSpecGPU", gpuName: "RTX\r3080", wantErr: voice.ErrInvalidSpecGPU},
		{name: "GPU のメモリが負なら ErrInvalidSpecVRAM", vramBytes: -1, wantErr: voice.ErrInvalidSpecVRAM},
		{name: "GPU のメモリが上限 + 1 なら ErrInvalidSpecVRAM", vramBytes: 1<<50 + 1, wantErr: voice.ErrInvalidSpecVRAM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gpu, err := voice.NewGPU(tt.gpuName, tt.vramBytes)
			if err == nil {
				var s voice.Spec

				s, err = voice.NewSpec("darwin", "arm64", tt.cpu, tt.memoryBytes, gpu)
				if err == nil &&
					(s.CPU() != tt.cpu || s.MemoryBytes() != tt.memoryBytes || s.GPU().Name() != tt.gpuName) {
					t.Errorf("NewSpec() = (%q, %d, %q)", s.CPU(), s.MemoryBytes(), s.GPU().Name())
				}
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSpec() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRecommend(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		goos        string
		arch        string
		cpu         string
		memoryBytes int64
		gpuName     string
		vramBytes   int64
		wantEngine  voice.Engine
		wantClone   bool
		wantReason  string
	}{
		{
			name: "Apple Silicon でメモリが 8GiB なら voicevox", goos: "darwin", arch: "arm64", cpu: "Apple M1",
			memoryBytes: 8 * gib, wantEngine: voice.EngineVoicevox,
			wantReason: "メモリが 8GB で、声を作るエンジンには足りません。" + useVoicevox,
		},
		{
			name: "Apple Silicon でメモリが 15.9GiB なら voicevox", goos: "darwin", arch: "arm64",
			memoryBytes: 16*gib - gib/10, wantEngine: voice.EngineVoicevox,
			wantReason: "メモリが 16GB で、声を作るエンジンには足りません。" + useVoicevox,
		},
		{
			name: "Apple Silicon でメモリが 16GiB ちょうどなら omnivoice", goos: "darwin", arch: "arm64", cpu: "Apple M2",
			memoryBytes: 16 * gib, wantEngine: voice.EngineOmniVoice, wantClone: true,
			wantReason: "Apple M2・メモリ 16GB。おすすめのエンジンは OmniVoice です。",
		},
		{
			name: "Apple Silicon でメモリが 23.9GiB なら omnivoice", goos: "darwin", arch: "arm64", cpu: "Apple M3",
			memoryBytes: 24*gib - gib/10, wantEngine: voice.EngineOmniVoice, wantClone: true,
			wantReason: "Apple M3・メモリ 24GB。おすすめのエンジンは OmniVoice です。",
		},
		{
			name: "Apple Silicon でメモリが 24GiB ちょうどなら voxcpm2", goos: "darwin", arch: "arm64", cpu: "Apple M4",
			memoryBytes: 24 * gib, wantEngine: voice.EngineVoxCPM2, wantClone: true,
			wantReason: "Apple M4・メモリ 24GB。おすすめのエンジンは VoxCPM2 です。",
		},
		{
			name: "デザインと同じ 32GB の Mac の文", goos: "darwin", arch: "arm64", cpu: "Apple M4",
			memoryBytes: 32 * gib, wantEngine: voice.EngineVoxCPM2, wantClone: true,
			wantReason: "Apple M4・メモリ 32GB。おすすめのエンジンは VoxCPM2 です。",
		},
		{
			name: "中央処理装置の名前を読めなければメモリだけを書く", goos: "darwin", arch: "arm64",
			memoryBytes: 32 * gib, wantEngine: voice.EngineVoxCPM2, wantClone: true,
			wantReason: "メモリ 32GB。おすすめのエンジンは VoxCPM2 です。",
		},
		{
			name: "Intel の Mac はメモリが多くても voicevox", goos: "darwin", arch: "amd64", cpu: "Intel Core i9",
			memoryBytes: 64 * gib, wantEngine: voice.EngineVoicevox,
			wantReason: "Apple Silicon ではない Mac では、声を作るエンジンが動きません。" + useVoicevox,
		},
		{
			name: "Windows で GPU のメモリが 4GiB なら voicevox", goos: "windows", arch: "amd64",
			gpuName: "NVIDIA GeForce GTX 1650", vramBytes: 4 * gib, wantEngine: voice.EngineVoicevox,
			wantReason: "GPU のメモリが 4GB で、声を作るエンジンには足りません。" + useVoicevox,
		},
		{
			name: "Windows で GPU のメモリが 5.9GiB なら voicevox", goos: "windows", arch: "amd64",
			gpuName: "GPU", vramBytes: 6*gib - gib/10, wantEngine: voice.EngineVoicevox,
			wantReason: "GPU のメモリが 6GB で、声を作るエンジンには足りません。" + useVoicevox,
		},
		{
			name: "Windows で GPU のメモリが 6GiB ちょうどなら omnivoice", goos: "windows", arch: "amd64",
			gpuName: "NVIDIA GeForce RTX 2060", vramBytes: 6 * gib, wantEngine: voice.EngineOmniVoice, wantClone: true,
			wantReason: "NVIDIA GeForce RTX 2060・GPU のメモリ 6GB。おすすめのエンジンは OmniVoice です。",
		},
		{
			name: "Windows で GPU のメモリが 9.9GiB なら omnivoice", goos: "windows", arch: "amd64",
			gpuName: "GPU", vramBytes: 10*gib - gib/10, wantEngine: voice.EngineOmniVoice, wantClone: true,
			wantReason: "GPU・GPU のメモリ 10GB。おすすめのエンジンは OmniVoice です。",
		},
		{
			name: "Windows で GPU のメモリが 10GiB ちょうどなら voxcpm2", goos: "windows", arch: "amd64",
			gpuName: "NVIDIA GeForce RTX 3080", vramBytes: 10 * gib, wantEngine: voice.EngineVoxCPM2, wantClone: true,
			wantReason: "NVIDIA GeForce RTX 3080・GPU のメモリ 10GB。おすすめのエンジンは VoxCPM2 です。",
		},
		{
			name: "Windows で NVIDIA の GPU が無ければ voicevox", goos: "windows", arch: "amd64",
			wantEngine: voice.EngineVoicevox,
			wantReason: "NVIDIA の GPU が見つからないため、声を作るエンジンが動きません。" + useVoicevox,
		},
		{
			name: "Mac と Windows のほかの OS は voicevox", goos: "linux", arch: "amd64", memoryBytes: 64 * gib,
			gpuName: "NVIDIA GeForce RTX 4090", vramBytes: 24 * gib, wantEngine: voice.EngineVoicevox,
			wantReason: "この OS では、声を作るエンジンが動きません。" + useVoicevox,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := voice.Recommend(
				spec(t, specInput{tt.goos, tt.arch, tt.cpu, tt.memoryBytes, tt.gpuName, tt.vramBytes}),
			)
			if got.Engine() != tt.wantEngine || got.Clone() != tt.wantClone || got.Reason() != tt.wantReason {
				t.Errorf(
					"Recommend() = (%s, %v, %q), want (%s, %v, %q)",
					got.Engine(), got.Clone(), got.Reason(), tt.wantEngine, tt.wantClone, tt.wantReason,
				)
			}
		})
	}
}

func TestRecommendUnread(t *testing.T) {
	t.Parallel()

	got := voice.RecommendUnread()
	if got.Engine() != voice.EngineVoicevox || got.Clone() || got.Reason() != unreadReason {
		t.Errorf("RecommendUnread() = (%s, %v, %q)", got.Engine(), got.Clone(), got.Reason())
	}
}

func TestRecommendation_Allows(t *testing.T) {
	t.Parallel()

	canClone := voice.Recommend(spec(t, specInput{goos: "darwin", arch: "arm64", memory: 32 * gib}))
	cannotClone := voice.RecommendUnread()

	tests := []struct {
		name   string
		rec    voice.Recommendation
		engine voice.Engine
		want   bool
	}{
		{name: "声を作れる PC では voxcpm2 を選べる", rec: canClone, engine: voice.EngineVoxCPM2, want: true},
		{name: "声を作れる PC では omnivoice を選べる", rec: canClone, engine: voice.EngineOmniVoice, want: true},
		{name: "声を作れる PC では voicevox を選べる", rec: canClone, engine: voice.EngineVoicevox, want: true},
		{name: "声を作れない PC では voxcpm2 を選べない", rec: cannotClone, engine: voice.EngineVoxCPM2},
		{name: "声を作れない PC では omnivoice を選べない", rec: cannotClone, engine: voice.EngineOmniVoice},
		{name: "声を作れない PC でも voicevox は選べる", rec: cannotClone, engine: voice.EngineVoicevox, want: true},
		{name: "知らないエンジンの名前は NewSelection が断るので通す", rec: cannotClone, engine: "s2", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.rec.Allows(tt.engine); got != tt.want {
				t.Errorf("Allows(%s) = %v, want %v", tt.engine, got, tt.want)
			}
		})
	}
}

func TestRecommendation_DefaultRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		goos        string
		memoryBytes int64
		want        string
	}{
		{name: "voxcpm2 を勧めたらモデルの声", goos: "darwin", memoryBytes: 32 * gib, want: "voxcpm2:"},
		{name: "omnivoice を勧めたらモデルの声", goos: "darwin", memoryBytes: 16 * gib, want: "omnivoice:"},
		{name: "voicevox を勧めたら voicevox:3", goos: "windows", want: "voicevox:3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := voice.Recommend(spec(t, specInput{goos: tt.goos, arch: "arm64", memory: tt.memoryBytes})).
				DefaultRef()
			if got != tt.want {
				t.Errorf("DefaultRef() = %s, want %s", got, tt.want)
			}
		})
	}
}

// spec は、試しの性能を NewGPU と NewSpec で作る。
func spec(t *testing.T, in specInput) voice.Spec {
	t.Helper()

	gpu, err := voice.NewGPU(in.gpu, in.vram)
	if err != nil {
		t.Fatal(err)
	}

	s, err := voice.NewSpec(in.goos, in.arch, in.cpu, in.memory, gpu)
	if err != nil {
		t.Fatal(err)
	}

	return s
}
