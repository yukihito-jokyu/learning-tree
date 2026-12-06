package usecase

import (
	"context"
	"fmt"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// SaveVoiceInput は、使うエンジンと既定の声を保存するときの入力（設計書の「使うエンジンと既定の声を保存する」の selection）。
type SaveVoiceInput struct {
	Engine      string
	Voice       string
	Speaker     int64
	VoicevoxURL string
}

// VoiceSelectionOutput は、既定の声の参照をエンジン・声の名前・話者の ID・VOICEVOX ENGINE の場所に分けたもの。
type VoiceSelectionOutput struct {
	Engine      string
	Voice       string
	Speaker     int64
	VoicevoxURL string
}

// VoicePageOutput は、声の画面の値（設計書の「声の画面の値を読む」）。
// Engines と Voices は local-tts を使えなければ nil にし、理由を Error に入れる。VoicevoxSpeakers は VOICEVOX ENGINE が答えなければ nil にする。
type VoicePageOutput struct {
	Selection        VoiceSelectionOutput
	Engines          []TTSEngine
	Voices           []TTSVoice
	VoicevoxSpeakers []VoicevoxSpeaker
	Error            string
}

// VoiceUsecase は声の画面の操作。
type VoiceUsecase struct {
	settings AppSettingRepository
	tx       TxManager
	tts      LocalTTSClient
	voicevox VoicevoxClient
}

// NewVoiceUsecase は VoiceUsecase を作る。
func NewVoiceUsecase(
	settings AppSettingRepository,
	tx TxManager,
	tts LocalTTSClient,
	voicevox VoicevoxClient,
) *VoiceUsecase {
	return &VoiceUsecase{settings: settings, tx: tx, tts: tts, voicevox: voicevox}
}

// Page は、既定の声の参照と、local-tts のエンジンと登録した声、VOICEVOX の話者を読む（設計書の「声の画面の値を読む」）。
// アプリの記録を読めないときだけエラーにし、local-tts と VOICEVOX ENGINE が使えないときは値を空にして返す。
func (uc *VoiceUsecase) Page(ctx context.Context) (*VoicePageOutput, error) {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	sel := voice.FromSettings(
		findSetting(settings, appsetting.KeyDefaultVoice),
		findSetting(settings, appsetting.KeyVoicevoxURL),
	)

	out := &VoicePageOutput{Selection: VoiceSelectionOutput{
		Engine:      string(sel.Engine()),
		Voice:       sel.Voice(),
		Speaker:     sel.Speaker(),
		VoicevoxURL: sel.VoicevoxURL(),
	}}

	if status, err := uc.tts.Status(ctx); err != nil {
		out.Error = err.Error()
	} else {
		out.Engines = status.Engines
		out.Voices = status.Voices
	}

	if speakers, err := uc.voicevox.Speakers(ctx, sel.VoicevoxURL()); err == nil {
		out.VoicevoxSpeakers = speakers
	}

	return out, nil
}

// Save は、使うエンジンと既定の声を検査し、声の参照を default_voice に、場所を voicevox_url に1つのトランザクションで保存する
// （設計書の「使うエンジンと既定の声を保存する」）。VOICEVOX ENGINE が答えれば話者があるかを確かめ、答えなければ形だけで保存する。
// 声を作れない PC かの検査は、性能を調べる #47 で足す（性能をまだ読めていないときは断らない）。
func (uc *VoiceUsecase) Save(ctx context.Context, in SaveVoiceInput) error {
	sel, err := voice.NewSelection(in.Engine, in.Voice, in.Speaker, in.VoicevoxURL)
	if err != nil {
		return err
	}

	if sel.Engine() == voice.EngineVoicevox {
		speakers, askErr := uc.voicevox.Speakers(ctx, sel.VoicevoxURL())
		if askErr == nil &&
			!slices.ContainsFunc(speakers, func(s VoicevoxSpeaker) bool { return s.ID == sel.Speaker() }) {
			return voice.ErrInvalidSelectionSpeaker
		}
	}

	defaultVoice, err := appsetting.New(appsetting.KeyDefaultVoice.String(), sel.Ref())
	if err != nil {
		return err
	}

	voicevoxURL, err := appsetting.New(appsetting.KeyVoicevoxURL.String(), sel.VoicevoxURL())
	if err != nil {
		return err
	}

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		for _, s := range []*appsetting.AppSetting{defaultVoice, voicevoxURL} {
			if saveErr := uc.settings.Save(ctx, s); saveErr != nil {
				return fmt.Errorf("save %s: %w", s.Key(), saveErr)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("save voice: %w", err)
	}

	return nil
}
