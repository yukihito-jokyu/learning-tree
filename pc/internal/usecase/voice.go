package usecase

import (
	"context"
	"errors"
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
// Engines と Voices は local-tts を使えなければ nil にし、学習者に見せる理由を Error に入れる。
// 誤りの中身（パスや英語の文）は画面に出さず、Cause に入れてログにだけ残す。VoicevoxSpeakers は VOICEVOX ENGINE が答えなければ nil にする。
// Spec と Recommended は起動のときに読んだ性能と勧めるエンジンで、性能を読めなかった誤りは SpecCause に入れてログにだけ残す。
type VoicePageOutput struct {
	Spec             VoiceSpecOutput
	Recommended      VoiceRecommendationOutput
	SpecCause        error
	Selection        VoiceSelectionOutput
	Engines          []TTSEngine
	Voices           []TTSVoice
	VoicevoxSpeakers []VoicevoxSpeaker
	Error            string
	Cause            error
}

// VoiceUsecase は声の画面の操作。
type VoiceUsecase struct {
	settings AppSettingRepository
	tx       TxManager
	tts      LocalTTSClient
	voicevox VoicevoxClient
	machine  MachineClient
	spec     *voiceSpec
}

// NewVoiceUsecase は VoiceUsecase を作る。
func NewVoiceUsecase(
	settings AppSettingRepository,
	tx TxManager,
	tts LocalTTSClient,
	voicevox VoicevoxClient,
	machine MachineClient,
) *VoiceUsecase {
	return &VoiceUsecase{settings: settings, tx: tx, tts: tts, voicevox: voicevox, machine: machine, spec: &voiceSpec{}}
}

// Page は、性能と勧めるエンジン、既定の声の参照と、local-tts のエンジンと登録した声、VOICEVOX の話者を読む（設計書の「声の画面の値を読む」）。
// アプリの記録を読めないときだけエラーにし、local-tts と VOICEVOX ENGINE が使えないときは値を空にして返す。
// 起動のときの性能の読み取りが終わっていなければ待つ。既定の声をまだ保存していなければ、勧めたエンジンの初めの値を示す。
func (uc *VoiceUsecase) Page(ctx context.Context) (*VoicePageOutput, error) {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	spec := uc.readSpec(ctx)

	ref := findSetting(settings, appsetting.KeyDefaultVoice)
	if ref == "" {
		ref = spec.rec.DefaultRef()
	}

	sel := voice.FromSettings(ref, findSetting(settings, appsetting.KeyVoicevoxURL))

	out := &VoicePageOutput{SpecCause: spec.cause, Selection: VoiceSelectionOutput{
		Engine:      string(sel.Engine()),
		Voice:       sel.Voice(),
		Speaker:     sel.Speaker(),
		VoicevoxURL: sel.VoicevoxURL(),
	}}
	out.Spec, out.Recommended = newVoiceSpecOutput(spec)

	if status, err := uc.tts.Status(ctx); err != nil {
		out.Error = ttsReason(err)
		out.Cause = err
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
// （設計書の「使うエンジンと既定の声を保存する」）。録音から作った声なら local-tts が答えれば登録した声かを、
// VOICEVOX なら ENGINE が答えれば話者があるかを確かめ、答えなければ形だけで保存する。
// 声を作れない PC で voxcpm2 か omnivoice を選んだら ErrInvalidSelectionEngine にする（性能をまだ読めていないときは断らない）。
func (uc *VoiceUsecase) Save(ctx context.Context, in SaveVoiceInput) error {
	// 検査順はエンジン → 声を作れる PC か → 声の名前…。選べないエンジンの名前は allows が通し、NewSelection が断る
	if !uc.allows(in.Engine) {
		return voice.ErrInvalidSelectionEngine
	}

	sel, err := voice.NewSelection(in.Engine, in.Voice, in.Speaker, in.VoicevoxURL)
	if err != nil {
		return err
	}

	if err = uc.checkRegistered(ctx, sel); err != nil {
		return err
	}

	defaultVoice, voicevoxURL := appsetting.NewVoiceSettings(sel)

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

// checkRegistered は、選んだ声が今あるかを確かめる。録音から作った声は local-tts の登録した声に、
// VOICEVOX の話者は ENGINE の話者にあるかを見る。相手が答えないときは確かめずに通す（設計書の「設定を保存する」の検査順）。
func (uc *VoiceUsecase) checkRegistered(ctx context.Context, sel voice.Selection) error {
	if sel.Engine() == voice.EngineVoicevox {
		speakers, err := uc.voicevox.Speakers(ctx, sel.VoicevoxURL())
		if err == nil && !slices.ContainsFunc(speakers, func(s VoicevoxSpeaker) bool { return s.ID == sel.Speaker() }) {
			return voice.ErrInvalidSelectionSpeaker
		}

		return nil
	}

	// 名前が空ならモデルの声で、登録は要らない
	if sel.Voice() == "" {
		return nil
	}

	status, err := uc.tts.Status(ctx)
	if err == nil && !slices.ContainsFunc(status.Voices, func(v TTSVoice) bool { return v.Name == sel.Voice() }) {
		return voice.ErrInvalidSelectionVoice
	}

	return nil
}

// local-tts を使えない理由の、学習者に見せる文。
const (
	ttsMissingText   = "local-tts がこの PC にまだ用意されていません。"
	uvMissingText    = "uv が見つかりません。uv を入れてから、この画面を開き直してください。"
	shellNoReplyText = "シェルから uv の場所を読めませんでした。ターミナルでシェルが起動するかを確かめてから、この画面を開き直してください。"
	ttsFailedText    = "local-tts の状態を読めませんでした。しばらくしてから、この画面を開き直してください。"
)

// ttsReason は、local-tts を使えない誤りを、学習者に見せる文に置き換える。
func ttsReason(err error) string {
	switch {
	case errors.Is(err, ErrLocalTTSMissing):
		return ttsMissingText
	case errors.Is(err, ErrUVMissing):
		return uvMissingText
	case errors.Is(err, ErrShellNoAnswer):
		return shellNoReplyText
	default:
		return ttsFailedText
	}
}
