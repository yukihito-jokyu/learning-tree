package usecase

import (
	"context"
	"encoding/base64"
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
// 誤りの中身（パスや英語の文）は画面に出さず、Cause に入れてログにだけ残す。
// VoicevoxVersion と VoicevoxSpeakers は、VOICEVOX ENGINE が答えなければ空文字と nil にする。
type VoicePageOutput struct {
	Selection        VoiceSelectionOutput
	Engines          []TTSEngine
	Voices           []TTSVoice
	VoicevoxVersion  string
	VoicevoxSpeakers []VoicevoxSpeakerOutput
	Error            string
	Cause            error
}

// VoicevoxSpeakerOutput は、VOICEVOX の話者の1つの声の型に、表記と、非営利の目的だけで使えるかを付けたもの
// （設計書の「VOICEVOX ENGINEの版と話者を読む」の speakers）。
type VoicevoxSpeakerOutput struct {
	ID            int64
	Name          string
	Style         string
	Credit        string
	NonCommercial bool
}

// VoiceUsecase は声の画面の操作。
type VoiceUsecase struct {
	settings   AppSettingRepository
	tx         TxManager
	tts        LocalTTSClient
	voicevox   VoicevoxClient
	recordings RecordingConverter
}

// NewVoiceUsecase は VoiceUsecase を作る。
func NewVoiceUsecase(
	settings AppSettingRepository,
	tx TxManager,
	tts LocalTTSClient,
	voicevox VoicevoxClient,
	recordings RecordingConverter,
) *VoiceUsecase {
	return &VoiceUsecase{settings: settings, tx: tx, tts: tts, voicevox: voicevox, recordings: recordings}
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
		out.Error = ttsReason(err)
		out.Cause = err
	} else {
		out.Engines = status.Engines
		out.Voices = status.Voices
	}

	if version, speakers, err := uc.readVoicevox(ctx, sel.VoicevoxURL()); err == nil {
		out.VoicevoxVersion = version
		out.VoicevoxSpeakers = speakers
	}

	return out, nil
}

// Save は、使うエンジンと既定の声を検査し、声の参照を default_voice に、場所を voicevox_url に1つのトランザクションで保存する
// （設計書の「使うエンジンと既定の声を保存する」）。録音から作った声なら local-tts が答えれば登録した声かを、
// VOICEVOX なら ENGINE が答えれば話者があるかを確かめ、答えなければ形だけで保存する。
// 声を作れない PC かの検査は、性能を調べる #47 で足す（性能をまだ読めていないときは断らない）。
func (uc *VoiceUsecase) Save(ctx context.Context, in SaveVoiceInput) error {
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

// CheckRecordingInput は、録音を確かめるときの入力（設計書の「録音を確かめる（VoiceService.CheckRecording）」の recording と ext）。
// Recording は録音のバイト列の base64。
type CheckRecordingInput struct {
	Recording string
	Ext       string
}

// CheckRecordingOutput は、WAV にした録音の長さ（秒）。
type CheckRecordingOutput struct {
	Seconds float64
}

// CheckRecording は、録音を拡張子・大きさ・変換・長さの順に確かめ、WAV にした長さを返す（設計書の「録音を確かめる」）。
// 状態は変えない。base64 として読めない録音は、空の録音と同じく断る。
func (uc *VoiceUsecase) CheckRecording(ctx context.Context, in CheckRecordingInput) (*CheckRecordingOutput, error) {
	data, err := base64.StdEncoding.DecodeString(in.Recording)
	if err != nil {
		data = nil
	}

	rec, err := voice.NewRecording(data, in.Ext)
	if err != nil {
		return nil, err
	}

	seconds, err := uc.recordings.Measure(ctx, rec.Data(), rec.Ext(), voice.MaxRecordingSeconds)
	if err != nil {
		if errors.Is(err, ErrRecordingUnreadable) {
			return nil, fmt.Errorf("measure recording: %w: %w", voice.ErrInvalidRecording, err)
		}

		// シェルが答えないときは、FFmpeg を使えないときと同じく FFMPEG_NOT_READY にする。ErrShellNoAnswer は local-tts を
		// 使えない誤り（TTS_NOT_READY）にも当たるので、鎖に残さずに文だけを残す
		if errors.Is(err, ErrShellNoAnswer) {
			return nil, fmt.Errorf("measure recording: %w: %s", ErrFFmpegMissing, err.Error())
		}

		return nil, fmt.Errorf("measure recording: %w", err)
	}

	if err = voice.CheckSeconds(seconds); err != nil {
		return nil, err
	}

	return &CheckRecordingOutput{Seconds: seconds}, nil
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

// readVoicevox は、VOICEVOX ENGINE の版と話者をこの順に読み、話者に表記の表から作った表記と非営利の印を付ける
// （設計書の「VOICEVOX ENGINEの版と話者を読む」）。どちらかが答えなければエラーを返す。
func (uc *VoiceUsecase) readVoicevox(ctx context.Context, baseURL string) (string, []VoicevoxSpeakerOutput, error) {
	version, err := uc.voicevox.Version(ctx, baseURL)
	if err != nil {
		return "", nil, fmt.Errorf("voicevox version: %w", err)
	}

	speakers, err := uc.voicevox.Speakers(ctx, baseURL)
	if err != nil {
		return "", nil, fmt.Errorf("voicevox speakers: %w", err)
	}

	out := make([]VoicevoxSpeakerOutput, 0, len(speakers))
	for _, s := range speakers {
		out = append(out, VoicevoxSpeakerOutput{
			ID:            s.ID,
			Name:          s.Name,
			Style:         s.Style,
			Credit:        voice.Credit(s.Name),
			NonCommercial: voice.NonCommercialOnly(s.Name),
		})
	}

	return version, out, nil
}
