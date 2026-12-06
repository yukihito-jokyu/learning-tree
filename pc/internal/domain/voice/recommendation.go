package voice

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// 勧めるエンジンの閾値（設計書の判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」）。等号は上の段に入れる。
const (
	gib = 1 << 30
	// macVoxCPM2Memory と macOmniVoiceMemory は、Apple Silicon の Mac のメモリの閾値。
	macVoxCPM2Memory   = 24 * gib
	macOmniVoiceMemory = 16 * gib
	// windowsVoxCPM2VRAM と windowsOmniVoiceVRAM は、Windows の NVIDIA の GPU のメモリの閾値。
	windowsVoxCPM2VRAM   = 10 * gib
	windowsOmniVoiceVRAM = 6 * gib

	// minSpecBytes と maxSpecBytes は、読んだメモリの値として受ける範囲。外れた値は性能を読めなかったものとして扱う。
	// 上限は、今の PC が積めるメモリ（数 TiB）より十分に大きい 1PiB にする。
	minSpecBytes = 0
	maxSpecBytes = 1 << 50
	// maxSpecTextLength は、読んだ中央処理装置と GPU の名前として受ける長さ。外れた値は性能を読めなかったものとして扱う。
	maxSpecTextLength = 200
)

// 読んだ OS と中央処理装置の種類（Go の GOOS と GOARCH の値）。
const (
	osMac           = "darwin"
	osWindows       = "windows"
	archApple       = "arm64"
	useVoicevoxText = "VOICEVOX のキャラクターの声を使います。"
)

// Spec は、検証した PC の性能。os と arch は Go の GOOS と GOARCH の値、memoryBytes はメモリ、
// gpu は NVIDIA の GPU（無ければ空）。読めなかった名前は空、読めなかった大きさは 0 にする。
type Spec struct {
	os          string
	arch        string
	cpu         string
	memoryBytes int64
	gpu         GPU
}

// GPU は、検証した NVIDIA の GPU の名前とメモリ。無ければ名前が空でメモリは 0。
type GPU struct {
	name      string
	vramBytes int64
}

// Recommendation は、性能から勧めるエンジンと、録音から声を作れるかと、学習者に見せる理由の文。
type Recommendation struct {
	engine Engine
	clone  bool
	reason string
}

// NewGPU は、GPU の名前とメモリを検証して作る。名前が200文字を超えるか改行を含めば ErrInvalidSpecGPU、
// メモリが 0 から 1PiB の外なら ErrInvalidSpecVRAM を返す。
func NewGPU(name string, vramBytes int64) (GPU, error) {
	if !validSpecText(name) {
		return GPU{}, ErrInvalidSpecGPU
	}

	if !validSpecBytes(vramBytes) {
		return GPU{}, ErrInvalidSpecVRAM
	}

	return GPU{name: name, vramBytes: vramBytes}, nil
}

// NewSpec は、読んだ性能を検証して作る。中央処理装置の名前が200文字を超えるか改行を含めば ErrInvalidSpecCPU、
// メモリが 0 から 1PiB の外なら ErrInvalidSpecMemory を返す。範囲を外れた値は、使う側が性能を読めなかったものとして扱う。
func NewSpec(goos, arch, cpu string, memoryBytes int64, gpu GPU) (Spec, error) {
	if !validSpecText(cpu) {
		return Spec{}, ErrInvalidSpecCPU
	}

	if !validSpecBytes(memoryBytes) {
		return Spec{}, ErrInvalidSpecMemory
	}

	return Spec{os: goos, arch: arch, cpu: cpu, memoryBytes: memoryBytes, gpu: gpu}, nil
}

// Recommend は、性能から勧めるエンジンを決める（設計書の「性能から勧めるエンジン」の分かれ道）。
// Apple Silicon の Mac はメモリ、Windows は NVIDIA の GPU のメモリで決め、それ以外は voicevox を勧めて声を作れない PC とする。
func Recommend(s Spec) Recommendation {
	switch {
	case s.os == osMac && s.arch == archApple:
		return recommendMac(s)
	case s.os == osMac:
		return cannotClone("Apple Silicon ではない Mac では、声を作るエンジンが動きません。")
	case s.os == osWindows:
		return recommendWindows(s)
	default:
		return cannotClone("この OS では、声を作るエンジンが動きません。")
	}
}

// RecommendUnread は、性能を読めなかったときの勧め方。声を作れない PC として扱い、voicevox を勧める
// （設計書の「PCの性能を調べてエンジンを勧める」の異常）。
func RecommendUnread() Recommendation {
	return cannotClone("PC の性能を読めなかったため、声を作れない PC として扱います。")
}

// OS は Go の GOOS の値を返す。
func (s Spec) OS() string { return s.os }

// Arch は Go の GOARCH の値を返す。
func (s Spec) Arch() string { return s.arch }

// CPU は中央処理装置の名前を返す。読めなかったときは空。
func (s Spec) CPU() string { return s.cpu }

// MemoryBytes はメモリのバイト数を返す。読めなかったときは 0。
func (s Spec) MemoryBytes() int64 { return s.memoryBytes }

// GPU は NVIDIA の GPU を返す。
func (s Spec) GPU() GPU { return s.gpu }

// Name は GPU の名前を返す。無ければ空。
func (g GPU) Name() string { return g.name }

// VRAMBytes は GPU のメモリのバイト数を返す。無ければ 0。
func (g GPU) VRAMBytes() int64 { return g.vramBytes }

// Engine は勧めるエンジンを返す。
func (r Recommendation) Engine() Engine { return r.engine }

// Clone は、録音から声を作れる PC かを返す。
func (r Recommendation) Clone() bool { return r.clone }

// Reason は、学習者に見せる理由の文を返す。
func (r Recommendation) Reason() string { return r.reason }

// Allows は、この PC で engine を選べるかを返す。声を作れない PC では voxcpm2 と omnivoice を選べない。
// 選べないエンジンの名前（s2 など）は、NewSelection が断るので通す。
func (r Recommendation) Allows(engine Engine) bool {
	return r.clone || (engine != EngineVoxCPM2 && engine != EngineOmniVoice)
}

// DefaultRef は、既定の声をまだ保存していないときの声の参照。勧めたエンジンが voicevox なら FallbackRef、
// そうでなければ勧めたエンジンのモデルの声（例「voxcpm2:」）にする（設計書の判断「声の参照は…」）。
func (r Recommendation) DefaultRef() string {
	if r.engine == EngineVoicevox {
		return FallbackRef
	}

	return string(r.engine) + ":"
}

func recommendMac(s Spec) Recommendation {
	spec := joinSpec(s.cpu, "メモリ "+formatGB(s.memoryBytes))

	switch {
	case s.memoryBytes >= macVoxCPM2Memory:
		return canClone(EngineVoxCPM2, spec)
	case s.memoryBytes >= macOmniVoiceMemory:
		return canClone(EngineOmniVoice, spec)
	default:
		return cannotClone(fmt.Sprintf("メモリが %s で、声を作るエンジンには足りません。", formatGB(s.memoryBytes)))
	}
}

func recommendWindows(s Spec) Recommendation {
	if s.gpu.name == "" {
		return cannotClone("NVIDIA の GPU が見つからないため、声を作るエンジンが動きません。")
	}

	spec := joinSpec(s.gpu.name, "GPU のメモリ "+formatGB(s.gpu.vramBytes))

	switch {
	case s.gpu.vramBytes >= windowsVoxCPM2VRAM:
		return canClone(EngineVoxCPM2, spec)
	case s.gpu.vramBytes >= windowsOmniVoiceVRAM:
		return canClone(EngineOmniVoice, spec)
	default:
		return cannotClone(fmt.Sprintf("GPU のメモリが %s で、声を作るエンジンには足りません。", formatGB(s.gpu.vramBytes)))
	}
}

func canClone(engine Engine, spec string) Recommendation {
	return Recommendation{
		engine: engine,
		clone:  true,
		reason: fmt.Sprintf("%s。おすすめのエンジンは %s です。", spec, engineLabel(engine)),
	}
}

func cannotClone(why string) Recommendation {
	return Recommendation{engine: EngineVoicevox, reason: why + useVoicevoxText}
}

// engineLabel は、理由の文に出すエンジンの名前（画面の選択肢の名前と同じ）。
func engineLabel(engine Engine) string {
	if engine == EngineOmniVoice {
		return "OmniVoice"
	}

	return "VoxCPM2"
}

// joinSpec は、名前と大きさを「・」でつなぐ。名前を読めなかったときは大きさだけにする。
func joinSpec(name, size string) string {
	if name == "" {
		return size
	}

	return name + "・" + size
}

// formatGB は、バイト数を GiB の整数にして「32GB」の形にする（デザインの書き方。PC の表示と同じく GB と書く）。
func formatGB(bytes int64) string {
	return fmt.Sprintf("%dGB", int64(math.Round(float64(bytes)/gib)))
}

// validSpecBytes は、読んだ大きさが受ける範囲にあるかを返す。
func validSpecBytes(b int64) bool {
	return b >= minSpecBytes && b <= maxSpecBytes
}

// validSpecText は、読んだ名前が受ける長さで、改行を含まないかを返す。
func validSpecText(t string) bool {
	return utf8.RuneCountInString(t) <= maxSpecTextLength && !strings.ContainsAny(t, "\n\r")
}
