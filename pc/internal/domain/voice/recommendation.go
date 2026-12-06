package voice

import (
	"fmt"
	"math"
	"strings"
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

// Spec は、PC の性能の読んだ値。OS と Arch は Go の GOOS と GOARCH の値、MemoryBytes はメモリ、
// GPU と VRAMBytes は NVIDIA の GPU の名前とメモリ（無ければ空と 0）。読めなかった項目は空か 0 にする。
// 保存した1行の Record と同じく、読んだ値を渡すための入れ物なのでフィールドを公開する。
type Spec struct {
	OS          string
	Arch        string
	CPU         string
	MemoryBytes int64
	GPU         string
	VRAMBytes   int64
}

// Recommendation は、性能から勧めるエンジンと、録音から声を作れるかと、学習者に見せる理由の文。
type Recommendation struct {
	engine Engine
	clone  bool
	reason string
}

// Recommend は、性能から勧めるエンジンを決める（設計書の「性能から勧めるエンジン」の分かれ道）。
// Apple Silicon の Mac はメモリ、Windows は NVIDIA の GPU のメモリで決め、それ以外は voicevox を勧めて声を作れない PC とする。
// 範囲を外れた値は、性能を読めなかったものとして扱う。
func Recommend(s Spec) Recommendation {
	if !s.valid() {
		return RecommendUnread()
	}

	switch {
	case s.OS == osMac && s.Arch == archApple:
		return recommendMac(s)
	case s.OS == osMac:
		return cannotClone("Apple Silicon ではない Mac では、声を作るエンジンが動きません。")
	case s.OS == osWindows:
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
	spec := joinSpec(s.CPU, "メモリ "+formatGB(s.MemoryBytes))

	switch {
	case s.MemoryBytes >= macVoxCPM2Memory:
		return canClone(EngineVoxCPM2, spec)
	case s.MemoryBytes >= macOmniVoiceMemory:
		return canClone(EngineOmniVoice, spec)
	default:
		return cannotClone(fmt.Sprintf("メモリが %s で、声を作るエンジンには足りません。", formatGB(s.MemoryBytes)))
	}
}

func recommendWindows(s Spec) Recommendation {
	if s.GPU == "" {
		return cannotClone("NVIDIA の GPU が見つからないため、声を作るエンジンが動きません。")
	}

	spec := joinSpec(s.GPU, "GPU のメモリ "+formatGB(s.VRAMBytes))

	switch {
	case s.VRAMBytes >= windowsVoxCPM2VRAM:
		return canClone(EngineVoxCPM2, spec)
	case s.VRAMBytes >= windowsOmniVoiceVRAM:
		return canClone(EngineOmniVoice, spec)
	default:
		return cannotClone(fmt.Sprintf("GPU のメモリが %s で、声を作るエンジンには足りません。", formatGB(s.VRAMBytes)))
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

// valid は、読んだ値が受ける範囲にあるかを返す。
func (s Spec) valid() bool {
	for _, b := range []int64{s.MemoryBytes, s.VRAMBytes} {
		if b < minSpecBytes || b > maxSpecBytes {
			return false
		}
	}

	for _, t := range []string{s.CPU, s.GPU} {
		if len([]rune(t)) > maxSpecTextLength || strings.ContainsAny(t, "\n\r") {
			return false
		}
	}

	return true
}
