package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"sync/atomic"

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

// TryVoiceInput は、試しに読むときの入力（設計書の「試しに読む（VoiceService.Try）」の text と selection）。
type TryVoiceInput struct {
	Text        string
	Engine      string
	Voice       string
	Speaker     int64
	VoicevoxURL string
}

// TryVoiceOutput は、試しに読んだ WAV のバイト列。
type TryVoiceOutput struct {
	WAV []byte
}

// VoicePageOutput は、声の画面の値（設計書の「声の画面の値を読む」）。
// Engines と Voices は local-tts を使えなければ nil にし、学習者に見せる理由を Error に入れる。
// 誤りの中身（パスや英語の文）は画面に出さず、Cause に入れてログにだけ残す。
// VoicevoxVersion と VoicevoxSpeakers は、VOICEVOX ENGINE が答えなければ空文字と nil にする。
// Spec と Recommended は起動のときに読んだ性能と勧めるエンジンで、性能を読めなかった誤りは SpecCause に入れてログにだけ残す。
type VoicePageOutput struct {
	Spec             VoiceSpecOutput
	Recommended      VoiceRecommendationOutput
	SpecCause        error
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
	machine    MachineClient
	recordings RecordingConverter
	spec       *voiceSpec
}

// VoiceClients は、VoiceUsecase が聞く外の相手。local-tts・VOICEVOX ENGINE・PC の性能を読む命令・録音を WAV にする FFmpeg を、
// 引数を1つにまとめて受け取る。
type VoiceClients struct {
	TTS        LocalTTSClient
	Voicevox   VoicevoxClient
	Machine    MachineClient
	Recordings RecordingConverter
}

// NewVoiceUsecase は VoiceUsecase を作る。life はアプリの終了で取り消される ctx で、性能の読み取りはこの下で行う。
func NewVoiceUsecase(
	life context.Context,
	settings AppSettingRepository,
	tx TxManager,
	clients VoiceClients,
) *VoiceUsecase {
	uc := &VoiceUsecase{
		settings:   settings,
		tx:         tx,
		tts:        clients.TTS,
		voicevox:   clients.Voicevox,
		machine:    clients.Machine,
		recordings: clients.Recordings,
	}
	uc.spec = newVoiceSpec(life.Done(), func() { uc.probeSpec(life) })

	return uc
}

// Page は、性能と勧めるエンジン、既定の声の参照と、local-tts のエンジンと登録した声、VOICEVOX の話者を読む（設計書の「声の画面の値を読む」）。
// アプリの記録を読めないときだけエラーにし、local-tts と VOICEVOX ENGINE が使えないときは値を空にして返す。
// 起動のときの性能の読み取りが終わっていなければ待つ。既定の声をまだ保存していなければ、勧めたエンジンの初めの値を示す。
func (uc *VoiceUsecase) Page(ctx context.Context) (*VoicePageOutput, error) {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	spec, err := uc.readSpec(ctx)
	if err != nil {
		return nil, err
	}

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

	if version, speakers, err := uc.readVoicevox(ctx, sel.VoicevoxURL()); err == nil {
		out.VoicevoxVersion = version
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

// Try は、文と声を検査し、local-tts の speak で読ませた WAV を返す（設計書の「試しに読む（VoiceService.Try）」）。
// 状態は変えない。VOICEVOX なら先に ENGINE に話者を聞き、答えなければ ErrVoicevoxNotRunning、話者が無ければ断る
// （speak の失敗を待たずに「VOICEVOX が起動していません」と示すため。設計書の確認条件「プロジェクトの声の参照がvoicevox:3で…」）。
// 合成の途中で止まったときも ErrVoicevoxNotRunning にする（speakError）。
// 同じエンジンで前の作業があれば、local-tts のエンジンのサーバーが終わるまで待たせる（設計書の並行制御「local-ttsのエンジンのサーバー」）。
func (uc *VoiceUsecase) Try(ctx context.Context, in TryVoiceInput) (*TryVoiceOutput, error) {
	trial, err := voice.NewTrial(in.Text, in.Engine, in.Voice, in.Speaker, in.VoicevoxURL)
	if err != nil {
		return nil, err
	}

	sel := trial.Selection()
	if sel.Engine() == voice.EngineVoicevox {
		speakers, askErr := uc.voicevox.Speakers(ctx, sel.VoicevoxURL())
		if askErr != nil {
			return nil, fmt.Errorf("%w: %w", ErrVoicevoxNotRunning, askErr)
		}

		if !slices.ContainsFunc(speakers, func(s VoicevoxSpeaker) bool { return s.ID == sel.Speaker() }) {
			return nil, voice.ErrInvalidSelectionSpeaker
		}
	}

	wav, err := uc.tts.Speak(ctx, TTSSpeech{
		Text:        trial.Text(),
		Engine:      string(sel.Engine()),
		Voice:       sel.Voice(),
		Speaker:     sel.Speaker(),
		VoicevoxURL: sel.VoicevoxURL(),
	})
	if err != nil {
		return nil, uc.speakError(ctx, sel, err)
	}

	return &TryVoiceOutput{WAV: wav}, nil
}

// Inspect は、PC の性能を調べてエンジンを勧め、既定の声がまだ保存されていなければ、勧めたエンジンの初めの値を保存する
// （設計書の「PCの性能を調べてエンジンを勧める」）。main.go が起動のときに、記録の移行が終わってから別の流れで呼ぶ。
// 性能を読めなくても誤りにせず、声を作れない PC として扱う。誤りを返すのは、ctx が止まったときと記録を読み書きできないときだけ。
func (uc *VoiceUsecase) Inspect(ctx context.Context) error {
	r, err := uc.readSpec(ctx)
	if err != nil {
		return err
	}

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		settings, listErr := uc.settings.List(ctx)
		if listErr != nil {
			return fmt.Errorf("list app settings: %w", listErr)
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

// speakError は speak の失敗を包む。VOICEVOX で、local-tts は動いたのに失敗したときは、ENGINE に聞き直し、
// 答えなければ合成の途中で止まったとして ErrVoicevoxNotRunning にする（設計書の確認条件「プロジェクトの声の参照がvoicevox:3で…」）。
func (uc *VoiceUsecase) speakError(ctx context.Context, sel voice.Selection, err error) error {
	ttsUnavailable := errors.Is(err, ErrLocalTTSMissing) || errors.Is(err, ErrUVMissing) ||
		errors.Is(err, ErrShellNoAnswer)
	if sel.Engine() == voice.EngineVoicevox && !ttsUnavailable {
		if _, askErr := uc.voicevox.Speakers(ctx, sel.VoicevoxURL()); askErr != nil {
			return fmt.Errorf("speak: %w: %w: %w", ErrVoicevoxNotRunning, err, askErr)
		}
	}

	return fmt.Errorf("speak: %w", err)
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

// PC の性能と勧めるエンジン（設計書の「PCの性能を調べてエンジンを勧める」）。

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
	// probe は性能を読む。アプリの終了で取り消される ctx を閉じ込めてあり、どの呼び出しが読み始めても終了の取り消しが命令に届く
	probe func()
	// closing はアプリの終了で閉じる
	closing <-chan struct{}
	// done は読み終えたら閉じる
	done chan struct{}
	// read は読み終えた結果。読み終える前は nil で、Save は「性能をまだ読めていない」として断らない
	read atomic.Pointer[specResult]
}

// specResult は、読んだ性能と勧めるエンジン。cause は性能を読めなかった誤りで、画面には出さずにログにだけ残す。
type specResult struct {
	spec  voice.Spec
	rec   voice.Recommendation
	cause error
}

func newVoiceSpec(closing <-chan struct{}, probe func()) *voiceSpec {
	return &voiceSpec{probe: probe, closing: closing, done: make(chan struct{})}
}

// readSpec は、性能をまだ読み始めていなければ読み始め、読み終えた結果を返す。読み取りは呼んだ側の取り消しではなく
// アプリの終了で止まる（上限の時間は adapter の5秒）。取り消された呼び出しは待つのをやめて ctx の誤りを返す。
// ただしアプリの終了のときは、読む命令が止まって読み取りが終わるまで待ってから返し、命令を残してプロセスが終わらないようにする。
// 終了で止めた読み取りを「性能を読めなかった」として既定の声を保存しないよう、アプリの終了の後は結果を返さない。
func (uc *VoiceUsecase) readSpec(ctx context.Context) (*specResult, error) {
	uc.spec.once.Do(func() {
		go uc.spec.probe()
	})

	select {
	case <-uc.spec.done:
	case <-ctx.Done():
		select {
		case <-uc.spec.closing:
			<-uc.spec.done
		default:
		}

		return nil, fmt.Errorf("wait machine spec: %w", ctx.Err())
	}

	select {
	case <-uc.spec.closing:
		return nil, fmt.Errorf("wait machine spec: %w", context.Canceled)
	default:
		return uc.spec.read.Load(), nil
	}
}

// probeSpec は、性能を読んで勧めるエンジンを決め、結果を残してから done を閉じる。範囲を外れた値は読めなかったものとする。
func (uc *VoiceUsecase) probeSpec(ctx context.Context) {
	defer close(uc.spec.done)

	r := &specResult{rec: voice.RecommendUnread()}

	s, err := uc.machine.Spec(ctx)
	if err == nil {
		r.spec, err = newSpec(s)
	}

	if err != nil {
		r.cause = fmt.Errorf("read machine spec: %w", err)
	} else {
		r.rec = voice.Recommend(r.spec)
	}

	uc.spec.read.Store(r)
}

// allows は、この PC で engine を選べるかを返す。性能をまだ読めていないときは断らない（設計書の「使うエンジンと既定の声を保存する」の検査順）。
func (uc *VoiceUsecase) allows(engine string) bool {
	r := uc.spec.read.Load()

	return r == nil || r.rec.Allows(voice.Engine(engine))
}

// newSpec は、読んだ性能を domain の検証に通す。
func newSpec(s *MachineSpec) (voice.Spec, error) {
	gpu, err := voice.NewGPU(s.GPU, s.VRAMBytes)
	if err != nil {
		return voice.Spec{}, err
	}

	return voice.NewSpec(s.OS, s.Arch, s.CPU, s.MemoryBytes, gpu)
}

func newVoiceSpecOutput(r *specResult) (VoiceSpecOutput, VoiceRecommendationOutput) {
	return VoiceSpecOutput{
		OS:        r.spec.OS(),
		Arch:      r.spec.Arch(),
		CPU:       r.spec.CPU(),
		MemoryGiB: toGiB(r.spec.MemoryBytes()),
		GPU:       r.spec.GPU().Name(),
		VRAMGiB:   toGiB(r.spec.GPU().VRAMBytes()),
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
