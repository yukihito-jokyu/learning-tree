package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
)

// addNow は、声の登録の試しの中核の時計。
var addNow = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

// addSetup は、声の登録の1つの試しの準備。空の値は、声を作れる PC（mac24）・12.5秒に測る FFmpeg・my-voice だけがある
// local-tts・確認の文を返す voice add・行の無い記録にする。
type addSetup struct {
	machine   *fakeMachineClient
	converter *fakeRecordingConverter
	tts       *fakeLocalTTSClient
	rows      []*voiceregistration.VoiceRegistration
	saved     map[string]string
	// adding は、このプロセスがほかの登録をもう動かしていること（rows の registering の行は前に止まった行ではない）
	adding bool
}

func TestVoiceUsecase_Add(t *testing.T) {
	t.Parallel()

	recording := base64.StdEncoding.EncodeToString([]byte("recording"))
	input := AddVoiceInput{
		Name:       "my-voice-2",
		Transcript: "今日は新しいプロジェクトの進め方についてお話しします。",
		Recording:  recording,
		Ext:        "m4a",
		Consent:    true,
	}
	with := func(f func(in *AddVoiceInput)) AddVoiceInput {
		in := input
		f(&in)

		return in
	}

	tests := []struct {
		name  string
		setup addSetup
		input AddVoiceInput
		// want は返す値。wantAdded は voice add に渡したエンジン（空なら呼ばない）
		want       AddVoiceOutput
		wantAdded  string
		wantErr    error
		wantState  voiceregistration.State // 名前 input.Name の行の状態。空なら行が無い
		wantReason string
		wantRows   int
		// wantOther は、名前 other の行の状態（空なら確かめない）
		wantOther voiceregistration.State
	}{
		{
			name:  "録音を WAV にして登録中の行を書き、voice add の確認の文を返して登録済みにする",
			input: input,
			want: AddVoiceOutput{
				Name:    "my-voice-2",
				Seconds: 12.5,
				Engine:  "voxcpm2",
				Sample:  []byte("RIFF-sample"),
			},
			wantAdded: "voxcpm2",
			wantState: voiceregistration.StateRegistered,
			wantRows:  1,
		},
		{
			name:  "保存した使うエンジンが録音から声を作れるものなら、そのエンジンで確認の文を作る",
			setup: addSetup{saved: map[string]string{string(appsetting.KeyDefaultVoice): "omnivoice:my-voice"}},
			input: input,
			want: AddVoiceOutput{
				Name:    "my-voice-2",
				Seconds: 12.5,
				Engine:  "omnivoice",
				Sample:  []byte("RIFF-sample"),
			},
			wantAdded: "omnivoice",
			wantState: voiceregistration.StateRegistered,
			wantRows:  1,
		},
		{
			name: "使うエンジンが VOICEVOX なら、勧めたエンジンで確認の文を作る",
			setup: addSetup{
				machine: &fakeMachineClient{spec: mac16},
				saved:   map[string]string{string(appsetting.KeyDefaultVoice): "voicevox:3"},
			},
			input: input,
			want: AddVoiceOutput{
				Name:    "my-voice-2",
				Seconds: 12.5,
				Engine:  "omnivoice",
				Sample:  []byte("RIFF-sample"),
			},
			wantAdded: "omnivoice",
			wantState: voiceregistration.StateRegistered,
			wantRows:  1,
		},
		{
			name:    "同意が無ければ、ほかより先に断り、行を作らない",
			input:   with(func(in *AddVoiceInput) { in.Consent = false; in.Name = "" }),
			wantErr: voiceregistration.ErrInvalidConsent,
		},
		{
			name:    "名前の形が違えば断る",
			input:   with(func(in *AddVoiceInput) { in.Name = "my voice" }),
			wantErr: voiceregistration.ErrInvalidName,
		},
		{
			name:    "話した内容が空なら断る",
			input:   with(func(in *AddVoiceInput) { in.Transcript = " " }),
			wantErr: voiceregistration.ErrInvalidTranscript,
		},
		{
			name:    "受けない拡張子なら、FFmpeg を呼ばずに断る",
			input:   with(func(in *AddVoiceInput) { in.Ext = "flac" }),
			wantErr: voice.ErrInvalidExt,
		},
		{
			name:    "声を作れない PC なら、FFmpeg を呼ばずに断る",
			setup:   addSetup{machine: &fakeMachineClient{spec: mac8}},
			input:   input,
			wantErr: voice.ErrInvalidSelectionEngine,
		},
		{
			name:    "FFmpeg が変換できなければ、録音の誤りにする",
			setup:   addSetup{converter: &fakeRecordingConverter{err: ErrRecordingUnreadable}},
			input:   input,
			wantErr: voice.ErrInvalidRecording,
		},
		{
			name:    "シェルが答えなければ、録音の確かめと同じく FFmpeg を使えない誤りにする",
			setup:   addSetup{converter: &fakeRecordingConverter{err: ErrShellNoAnswer}},
			input:   input,
			wantErr: ErrFFmpegMissing,
		},
		{
			name:    "5秒に足りない録音は断る",
			setup:   addSetup{converter: &fakeRecordingConverter{seconds: 4.9}},
			input:   input,
			wantErr: voice.ErrInvalidRecording,
		},
		{
			name:    "local-tts に同じ名前の声があれば断る",
			input:   with(func(in *AddVoiceInput) { in.Name = "my-voice" }),
			wantErr: voiceregistration.ErrInvalidName,
		},
		{
			name:    "local-tts を使えなければ、行を作らずに理由の分かる誤りにする",
			setup:   addSetup{tts: &fakeLocalTTSClient{err: ErrUVMissing}},
			input:   input,
			wantErr: ErrUVMissing,
		},
		{
			name: "このプロセスが動かしているほかの登録が registering なら断る",
			setup: addSetup{
				rows:   []*voiceregistration.VoiceRegistration{addRow(t, "other", voiceregistration.StateRegistering)},
				adding: true,
			},
			input:    input,
			wantErr:  &StateConflictError{},
			wantRows: 1,
		},
		{
			name: "同じ名前の registering の行があれば、ほかの登録より先に名前の誤りにする",
			setup: addSetup{
				rows: []*voiceregistration.VoiceRegistration{
					addRow(t, "my-voice-2", voiceregistration.StateRegistering),
				},
				adding: true,
			},
			input:     input,
			wantErr:   voiceregistration.ErrInvalidName,
			wantState: voiceregistration.StateRegistering,
			wantRows:  1,
		},
		{
			name: "前に止まったときに残った registering の行は、片付けてから登録する",
			setup: addSetup{
				rows: []*voiceregistration.VoiceRegistration{addRow(t, "other", voiceregistration.StateRegistering)},
			},
			input: input,
			want: AddVoiceOutput{
				Name: "my-voice-2", Seconds: 12.5, Engine: "voxcpm2", Sample: []byte("RIFF-sample"),
			},
			wantAdded: "voxcpm2",
			wantState: voiceregistration.StateRegistered,
			wantRows:  2,
			wantOther: voiceregistration.StateFailed,
		},
		{
			name: "同じ名前の失敗の行は消して登録し直す",
			setup: addSetup{rows: []*voiceregistration.VoiceRegistration{
				addRow(t, "my-voice-2", voiceregistration.StateFailed),
			}},
			input: input,
			want: AddVoiceOutput{
				Name:    "my-voice-2",
				Seconds: 12.5,
				Engine:  "voxcpm2",
				Sample:  []byte("RIFF-sample"),
			},
			wantAdded: "voxcpm2",
			wantState: voiceregistration.StateRegistered,
			wantRows:  1,
		},
		{
			name: "声が local-tts に無くなった登録済みの行は消して登録し直す",
			setup: addSetup{rows: []*voiceregistration.VoiceRegistration{
				addRow(t, "my-voice-2", voiceregistration.StateRegistered),
			}},
			input: input,
			want: AddVoiceOutput{
				Name:    "my-voice-2",
				Seconds: 12.5,
				Engine:  "voxcpm2",
				Sample:  []byte("RIFF-sample"),
			},
			wantAdded: "voxcpm2",
			wantState: voiceregistration.StateRegistered,
			wantRows:  1,
		},
		{
			name: "voice add が失敗すれば、行を失敗にして local-tts の出力の末尾を返す",
			setup: addSetup{tts: &fakeLocalTTSClient{
				status: ttsStatus,
				addErr: &VoiceAddError{Reason: "ERROR: engine voxcpm2 is not installed"},
			}},
			input:      input,
			wantAdded:  "voxcpm2",
			wantErr:    &VoiceAddError{},
			wantState:  voiceregistration.StateFailed,
			wantReason: "ERROR: engine voxcpm2 is not installed",
			wantRows:   1,
		},
		{
			name:       "local-tts が声を作り終えてから失敗すれば、声を消さずに残したことを理由に足す",
			setup:      addSetup{tts: keptVoiceTTS(&VoiceAddError{Reason: "確認の文ができませんでした。"})},
			input:      input,
			wantAdded:  "voxcpm2",
			wantErr:    &VoiceAddError{},
			wantState:  voiceregistration.StateFailed,
			wantReason: "確認の文ができませんでした。\n声「my-voice-2」は local-tts にできていたので、消さずに残しています。",
			wantRows:   1,
		},
		{
			name:       "voice add のときに local-tts を使えなくなっていれば、学習者に見せる理由で失敗にする",
			setup:      addSetup{tts: &fakeLocalTTSClient{status: ttsStatus, addErr: ErrLocalTTSMissing}},
			input:      input,
			wantAdded:  "voxcpm2",
			wantErr:    ErrLocalTTSMissing,
			wantState:  voiceregistration.StateFailed,
			wantReason: ttsMissingText,
			wantRows:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newAddUsecase(t.Context(), t, tt.setup)

			got, err := f.uc.Add(t.Context(), tt.input)
			checkAddErr(t, err, tt.wantErr)
			checkAdded(t, f.tts, f.converter, tt.wantAdded)
			checkAddRow(
				t,
				f.repo,
				tt.input.Name,
				rowWant{state: tt.wantState, reason: tt.wantReason, rows: tt.wantRows},
			)

			if tt.wantOther != "" {
				checkAddRow(t, f.repo, "other", rowWant{
					state: tt.wantOther, reason: voiceregistration.InterruptedReason, rows: tt.wantRows,
				})
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Add() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// 画面を閉じても voice add は続け、アプリの終了でだけ止める（設計書の「声を登録する」の切断後の扱い）。
func TestVoiceUsecase_Add_Stop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		stopApp     bool // true ならアプリの終了、false なら呼び手の取り消し
		wantErr     error
		wantState   voiceregistration.State
		wantCtxErr  error
		wantUpdated bool
	}{
		{
			name:        "呼び手が取り消しても voice add と行の書き換えは続ける",
			wantState:   voiceregistration.StateRegistered,
			wantUpdated: true,
		},
		{
			name:       "アプリの終了で voice add を止め、行は起動の回復に任せて登録中のまま残す",
			stopApp:    true,
			wantErr:    context.Canceled,
			wantState:  voiceregistration.StateRegistering,
			wantCtxErr: context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			life, stopApp := context.WithCancel(t.Context())
			defer stopApp()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			tts := &fakeLocalTTSClient{status: ttsStatus, sample: []byte("RIFF-sample")}
			if tt.stopApp {
				tts.adding = func() { stopApp(); time.Sleep(50 * time.Millisecond) }
			} else {
				tts.adding = cancel
			}

			f := newAddUsecase(life, t, addSetup{tts: tts})

			_, err := f.uc.Add(ctx, AddVoiceInput{
				Name:       "v",
				Transcript: "こんにちは。",
				Recording:  base64.StdEncoding.EncodeToString([]byte("r")),
				Ext:        "wav",
				Consent:    true,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Add() error = %v, want %v", err, tt.wantErr)
			}

			if !errors.Is(tts.addCtxErr, tt.wantCtxErr) {
				t.Errorf("voice add の ctx の誤り = %v, want %v", tts.addCtxErr, tt.wantCtxErr)
			}

			if tt.wantUpdated && f.repo.updatedCtxErr != nil {
				t.Errorf("行を書き換える ctx が取り消されている: %v", f.repo.updatedCtxErr)
			}

			checkAddRow(t, f.repo, "v", rowWant{state: tt.wantState, rows: 1})
		})
	}
}

func TestVoiceUsecase_Recover(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		rows       []*voiceregistration.VoiceRegistration
		tts        *fakeLocalTTSClient
		repoErr    error
		wantErr    error
		wantStates map[string]voiceregistration.State
	}{
		{
			name: "声のフォルダに声があれば登録済みに、無ければ中断の理由で失敗にする",
			rows: []*voiceregistration.VoiceRegistration{
				addRow(t, "my-voice", voiceregistration.StateRegistering),
				addRow(t, "b", voiceregistration.StateRegistering),
				addRow(t, "c", voiceregistration.StateFailed),
			},
			tts: &fakeLocalTTSClient{status: ttsStatus},
			wantStates: map[string]voiceregistration.State{
				"my-voice": voiceregistration.StateRegistered,
				"b":        voiceregistration.StateFailed,
				"c":        voiceregistration.StateFailed,
			},
		},
		{
			name:       "登録中の行が無ければ local-tts を呼ばない",
			rows:       []*voiceregistration.VoiceRegistration{addRow(t, "c", voiceregistration.StateFailed)},
			tts:        &fakeLocalTTSClient{err: errFake},
			wantStates: map[string]voiceregistration.State{"c": voiceregistration.StateFailed},
		},
		{
			name:       "声の一覧を読めなければ、行を registering のまま残して誤りを返す",
			rows:       []*voiceregistration.VoiceRegistration{addRow(t, "b", voiceregistration.StateRegistering)},
			tts:        &fakeLocalTTSClient{err: ErrShellNoAnswer},
			wantErr:    ErrShellNoAnswer,
			wantStates: map[string]voiceregistration.State{"b": voiceregistration.StateRegistering},
		},
		{
			name:    "記録を読めなければ誤りを返す",
			tts:     &fakeLocalTTSClient{status: ttsStatus},
			repoErr: errFake,
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeVoiceRegistrationRepository(tt.rows...)
			repo.err = tt.repoErr
			uc := NewVoiceUsecase(
				t.Context(),
				&fakeAppSettingRepository{settings: map[string]string{}},
				repo,
				fakeTxManager{},
				VoiceClients{
					TTS:      tt.tts,
					Voicevox: &fakeVoicevoxClient{err: errFake},
					Machine:  &fakeMachineClient{err: errFake},
				},
			)
			uc.now = func() time.Time { return addNow.Add(time.Hour) }

			err := uc.Recover(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Recover() error = %v, want %v", err, tt.wantErr)
			}

			checkRecoveredVoices(t, repo, tt.wantStates)
		})
	}
}

// 起動の回復で声の一覧を読めなかった行は registering のまま残し、次の登録の前に一覧を読めたときに決める。声がある行は
// registered にし、失敗にしない（見直しで、以後の登録がすべて STATE_CONFLICT になった流れと、声がある行を failed にした流れ）。
func TestVoiceUsecase_Add_AfterRecoverFailed(t *testing.T) {
	t.Parallel()

	withB := *ttsStatus
	withB.Voices = append(slices.Clone(ttsStatus.Voices), TTSVoice{Name: "b"})

	tests := []struct {
		name       string
		status     *LocalTTSStatus
		wantState  voiceregistration.State
		wantReason string
	}{
		{
			name: "声 b が無ければ、中断の理由で失敗にしてから登録する", status: ttsStatus, wantState: voiceregistration.StateFailed,
			wantReason: voiceregistration.InterruptedReason,
		},
		{name: "声 b があれば、登録済みにしてから登録する", status: &withB, wantState: voiceregistration.StateRegistered},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &fakeLocalTTSClient{err: ErrShellNoAnswer, status: tt.status, sample: []byte("RIFF-sample")}
			f := newAddUsecase(t.Context(), t, addSetup{
				tts:  tts,
				rows: []*voiceregistration.VoiceRegistration{addRow(t, "b", voiceregistration.StateRegistering)},
			})

			if err := f.uc.Recover(t.Context()); !errors.Is(err, ErrShellNoAnswer) {
				t.Fatalf("Recover() error = %v, want ErrShellNoAnswer", err)
			}

			if got := f.repo.rows["b"].State(); got != voiceregistration.StateRegistering {
				t.Fatalf("Recover の後の b の状態 = %s, want registering", got)
			}

			tts.err = nil

			if _, err := f.uc.Add(t.Context(), addInput("my-voice-2")); err != nil {
				t.Fatalf("Add() error = %v, want nil", err)
			}

			if got := f.repo.rows["b"]; got.State() != tt.wantState || got.Reason() != tt.wantReason {
				t.Errorf("b = %s %q, want %s %q", got.State(), got.Reason(), tt.wantState, tt.wantReason)
			}
		})
	}
}

// 同じ名前の登録が重なり、後の登録が古い声の一覧を読んでも、前の登録の行（同意の記録）を消さずに名前の誤りにする
// （見直しで、前の登録の registered の行を消して作り直した流れ）。
func TestVoiceUsecase_Add_SameNameOverlap(t *testing.T) {
	t.Parallel()

	inAdd := make(chan struct{})
	releaseA := make(chan struct{})
	inStatus := make(chan struct{})
	releaseB := make(chan struct{})

	var statusCalls atomic.Int32

	tts := &fakeLocalTTSClient{status: ttsStatus, sample: []byte("RIFF-sample")}
	// A の voice add だけを止める（前の作りでは B も voice add まで進む）
	var first sync.Once

	tts.adding = func() {
		first.Do(func() {
			close(inAdd)
			<-releaseA
		})
	}
	// 2回目の一覧の読み取り（B の登録の始め）では、A の声ができる前の一覧を返す
	tts.statusHook = func() {
		if statusCalls.Add(1) == 2 {
			close(inStatus)
			<-releaseB
		}
	}

	f := newAddUsecase(t.Context(), t, addSetup{tts: tts})

	aUpdating := make(chan struct{}, 1)
	f.repo.onUpdate = func() {
		select {
		case aUpdating <- struct{}{}:
		default:
		}
	}

	errA := make(chan error, 1)

	go func() {
		_, err := f.uc.Add(t.Context(), addInput("x"))
		errA <- err
	}()

	<-inAdd

	errB := make(chan error, 1)

	go func() {
		_, err := f.uc.Add(t.Context(), addInput("x"))
		errB <- err
	}()

	<-inStatus
	// B が古い一覧を読んでいる間に A の voice add を終わらせ、A が行を書き換えに来るのを少し待つ。A の行の書き換えは、
	// B の確かめが終わるまで待たされるはずなので、来なくても B を進める
	close(releaseA)

	select {
	case <-aUpdating:
	case <-time.After(300 * time.Millisecond):
	}

	close(releaseB)

	if err := <-errB; !errors.Is(err, voiceregistration.ErrInvalidName) {
		t.Errorf("B の Add() error = %v, want ErrInvalidName", err)
	}

	if err := <-errA; err != nil {
		t.Fatalf("A の Add() error = %v", err)
	}

	if got := f.repo.rows["x"]; got.State() != voiceregistration.StateRegistered || len(f.repo.rows) != 1 {
		t.Errorf("x = %s（行 %d）, want A の registered の行だけ", got.State(), len(f.repo.rows))
	}
}

// addInput は、名前 name で、ほかは正しい登録の入力。
func addInput(name string) AddVoiceInput {
	return AddVoiceInput{
		Name:       name,
		Transcript: "こんにちは。",
		Recording:  base64.StdEncoding.EncodeToString([]byte("recording")),
		Ext:        "m4a",
		Consent:    true,
	}
}

// checkRecoveredVoices は、行の状態が want になり、起動の回復で失敗にした b に中断の理由が付いたことを確かめる。
func checkRecoveredVoices(
	t *testing.T,
	repo *fakeVoiceRegistrationRepository,
	want map[string]voiceregistration.State,
) {
	t.Helper()

	for name, state := range want {
		got := repo.rows[name]
		if got.State() != state {
			t.Errorf("%s の状態 = %s, want %s", name, got.State(), state)
		}

		if name == "b" && state == voiceregistration.StateFailed &&
			got.Reason() != voiceregistration.InterruptedReason {
			t.Errorf("b の理由 = %q, want %q", got.Reason(), voiceregistration.InterruptedReason)
		}
	}
}

// keptVoiceTTS は、voice add が声を作り終えてから err で失敗する local-tts（失敗の後の声の一覧に my-voice-2 がある）。
func keptVoiceTTS(err error) *fakeLocalTTSClient {
	status := *ttsStatus
	status.Voices = slices.Clone(ttsStatus.Voices)
	c := &fakeLocalTTSClient{status: &status, addErr: err}
	c.adding = func() {
		status.Voices = append(status.Voices, TTSVoice{Name: "my-voice-2"})
	}

	return c
}

// newAddUsecase は、setup の空の値を既定で埋めて声の usecase を作る。性能は起動のときと同じく読み終えておく。
func newAddUsecase(life context.Context, t *testing.T, s addSetup) addFixture {
	t.Helper()

	if s.machine == nil {
		s.machine = &fakeMachineClient{spec: mac24}
	}

	if s.converter == nil {
		s.converter = &fakeRecordingConverter{seconds: 12.5, wav: []byte("RIFF-recording")}
	}

	if s.tts == nil {
		s.tts = &fakeLocalTTSClient{status: ttsStatus, sample: []byte("RIFF-sample")}
	}

	if s.saved == nil {
		s.saved = map[string]string{}
	}

	repo := newFakeVoiceRegistrationRepository(s.rows...)
	uc := NewVoiceUsecase(
		life,
		&fakeAppSettingRepository{settings: s.saved},
		repo,
		fakeTxManager{},
		VoiceClients{
			TTS:        s.tts,
			Voicevox:   &fakeVoicevoxClient{err: errFake},
			Machine:    s.machine,
			Recordings: s.converter,
		},
	)
	uc.now = func() time.Time { return addNow }
	uc.adding = s.adding

	if _, err := uc.readSpec(t.Context()); err != nil {
		t.Fatal(err)
	}

	return addFixture{uc: uc, repo: repo, tts: s.tts, converter: s.converter}
}

// addFixture は、声の登録の試しの usecase と、その fake。
type addFixture struct {
	uc        *VoiceUsecase
	repo      *fakeVoiceRegistrationRepository
	tts       *fakeLocalTTSClient
	converter *fakeRecordingConverter
}

// addRow は、録音10秒の VoxCPM2 の行を、state の状態で作る。
func addRow(t *testing.T, name string, state voiceregistration.State) *voiceregistration.VoiceRegistration {
	t.Helper()

	return voiceregistration.Reconstruct(voiceregistration.Record{
		ID:               voiceregistration.NewID(),
		Name:             name,
		Engine:           voice.EngineVoxCPM2,
		RecordingSeconds: 10,
		Transcript:       "こんにちは。",
		ConsentText:      voiceregistration.ConsentText,
		ConsentedAt:      addNow,
		State:            state,
		CreatedAt:        addNow,
		UpdatedAt:        addNow,
	})
}

// checkAddErr は、err が want か、want が *StateConflictError・*VoiceAddError ならその型の誤りかを確かめる。
// 録音の確かめと同じく、シェルが答えない誤りは鎖に残さない（TTS_NOT_READY にしない）。
func checkAddErr(t *testing.T, err, want error) {
	t.Helper()

	_, wantConflict := errors.AsType[*StateConflictError](want)
	_, wantFailed := errors.AsType[*VoiceAddError](want)
	conflict, isConflict := errors.AsType[*StateConflictError](err)
	_, isFailed := errors.AsType[*VoiceAddError](err)

	switch {
	case wantConflict:
		if !isConflict || conflict.CurrentState != string(voiceregistration.StateRegistering) {
			t.Fatalf("Add() error = %v, want state conflict registering", err)
		}

	case wantFailed:
		if !isFailed {
			t.Fatalf("Add() error = %v, want VoiceAddError", err)
		}

	case !errors.Is(err, want):
		t.Fatalf("Add() error = %v, want %v", err, want)
	}

	if errors.Is(want, ErrFFmpegMissing) && errors.Is(err, ErrShellNoAnswer) {
		t.Errorf("Add() error = %v, シェルが答えない誤りを鎖に残している", err)
	}
}

// checkAdded は、voice add に渡したもの（engine が空なら呼ばない）と、WAV にした録音を渡したことを確かめる。
func checkAdded(t *testing.T, tts *fakeLocalTTSClient, converter *fakeRecordingConverter, engine string) {
	t.Helper()

	if engine == "" {
		if len(tts.added) != 0 {
			t.Errorf("voice add を呼んだ: %+v", tts.added)
		}

		return
	}

	if len(tts.added) != 1 {
		t.Fatalf("voice add の回数 = %d, want 1", len(tts.added))
	}

	got := tts.added[0]
	if got.Engine != engine || string(got.WAV) != string(converter.wav) || !strings.HasPrefix(got.Transcript, "今日は") {
		t.Errorf("voice add に渡したもの = %+v, want エンジン %s と WAV %q", got, engine, converter.wav)
	}
}

// rowWant は、名前の行に期待する状態（空なら行が無い）・理由と、記録の行の数。
type rowWant struct {
	state  voiceregistration.State
	reason string
	rows   int
}

// checkAddRow は、名前 name の行の状態・理由と、記録の行の数を確かめる。
func checkAddRow(t *testing.T, repo *fakeVoiceRegistrationRepository, name string, want rowWant) {
	t.Helper()

	state, reason, rows := want.state, want.reason, want.rows

	if len(repo.rows) != rows {
		t.Errorf("行の数 = %d, want %d", len(repo.rows), rows)
	}

	got, ok := repo.rows[name]
	if state == "" {
		if ok {
			t.Errorf("行を作った: %+v", got)
		}

		return
	}

	if !ok {
		t.Fatalf("%s の行が無い", name)
	}

	if got.State() != state || got.Reason() != reason || got.ConsentText() != voiceregistration.ConsentText ||
		!got.ConsentedAt().Equal(addNow) {
		t.Errorf(
			"%s の行 = %s %q %q %v, want %s %q",
			name,
			got.State(),
			got.Reason(),
			got.ConsentText(),
			got.ConsentedAt(),
			state,
			reason,
		)
	}
}
