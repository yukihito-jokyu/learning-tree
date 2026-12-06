package usecase

import (
	"context"
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const (
	// bytesPerGiB は、メモリのバイト数を GiB にするときの割る数。
	bytesPerGiB = 1 << 30
	// gibDecimals は、GiB を小数1桁に丸めるときの掛ける数。
	gibDecimals = 10
)

// VoiceSpecOutput は、PC の性能（設計書の「声の画面の値を読む」の spec）。MemoryGiB と VRAMGiB は小数1桁の GiB で、
// 読めなかったか無いときは 0。
type VoiceSpecOutput struct {
	OS        string
	Arch      string
	CPU       string
	MemoryGiB float64
	GPU       string
	VRAMGiB   float64
}

// VoiceRecommendationOutput は、勧めるエンジン（設計書の「声の画面の値を読む」の recommended）。
// Clone は録音から声を作れる PC か、Reason は学習者に見せる理由の文。
type VoiceRecommendationOutput struct {
	Engine string
	Clone  bool
	Reason string
}

// voiceSpec は、起動のときに1回だけ読んだ性能と勧めるエンジン（中核の状態）。性能は PC アプリが動いている間は変わらないものとする
// （設計書の判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」）。
type voiceSpec struct {
	once sync.Once
	// read は読み終えた結果。読み終える前は nil で、Save は「性能をまだ読めていない」として断らない
	read atomic.Pointer[specResult]
}

// specResult は、読んだ性能と勧めるエンジン。cause は性能を読めなかった誤りで、画面には出さずにログにだけ残す。
type specResult struct {
	spec  MachineSpec
	rec   voice.Recommendation
	cause error
}

// Inspect は、PC の性能を調べてエンジンを勧め、既定の声がまだ保存されていなければ、勧めたエンジンの初めの値を保存する
// （設計書の「PCの性能を調べてエンジンを勧める」）。main.go が起動のときに、記録の移行が終わってから別の流れで呼ぶ。
// 性能を読めなくても誤りにせず、声を作れない PC として扱う。誤りを返すのは記録を読み書きできないときだけ。
func (uc *VoiceUsecase) Inspect(ctx context.Context) error {
	r := uc.readSpec(ctx)

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		settings, err := uc.settings.List(ctx)
		if err != nil {
			return fmt.Errorf("list app settings: %w", err)
		}

		if findSetting(settings, appsetting.KeyDefaultVoice) != "" {
			return nil
		}

		sel := voice.FromSettings(r.rec.DefaultRef(), findSetting(settings, appsetting.KeyVoicevoxURL))

		defaultVoice, voicevoxURL := appsetting.NewVoiceSettings(sel)
		for _, s := range []*appsetting.AppSetting{defaultVoice, voicevoxURL} {
			if saveErr := uc.settings.Save(ctx, s); saveErr != nil {
				return fmt.Errorf("save %s: %w", s.Key(), saveErr)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("save recommended voice: %w", err)
	}

	return nil
}

// readSpec は、性能をまだ読んでいなければ読んで勧めるエンジンを決め、読み終えた結果を返す。
// 同時に呼ばれたときは、先に読み始めたものが終わるまで待つ。
func (uc *VoiceUsecase) readSpec(ctx context.Context) *specResult {
	uc.spec.once.Do(func() {
		r := &specResult{}

		s, err := uc.machine.Spec(ctx)
		if err != nil {
			r.rec = voice.RecommendUnread()
			r.cause = fmt.Errorf("read machine spec: %w", err)
		} else {
			r.spec = *s
			r.rec = voice.Recommend(voice.Spec{
				OS:          s.OS,
				Arch:        s.Arch,
				CPU:         s.CPU,
				MemoryBytes: s.MemoryBytes,
				GPU:         s.GPU,
				VRAMBytes:   s.VRAMBytes,
			})
		}

		uc.spec.read.Store(r)
	})

	return uc.spec.read.Load()
}

// allows は、この PC で engine を選べるかを返す。性能をまだ読めていないときは断らない（設計書の「使うエンジンと既定の声を保存する」の検査順）。
func (uc *VoiceUsecase) allows(engine string) bool {
	r := uc.spec.read.Load()

	return r == nil || r.rec.Allows(voice.Engine(engine))
}

func newVoiceSpecOutput(r *specResult) (VoiceSpecOutput, VoiceRecommendationOutput) {
	return VoiceSpecOutput{
		OS:        r.spec.OS,
		Arch:      r.spec.Arch,
		CPU:       r.spec.CPU,
		MemoryGiB: toGiB(r.spec.MemoryBytes),
		GPU:       r.spec.GPU,
		VRAMGiB:   toGiB(r.spec.VRAMBytes),
	}, VoiceRecommendationOutput{
		Engine: string(r.rec.Engine()),
		Clone:  r.rec.Clone(),
		Reason: r.rec.Reason(),
	}
}

// toGiB は、バイト数を小数1桁の GiB にする。
func toGiB(bytes int64) float64 {
	return math.Round(float64(bytes)/bytesPerGiB*gibDecimals) / gibDecimals
}
