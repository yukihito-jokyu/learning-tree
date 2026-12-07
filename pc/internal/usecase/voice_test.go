package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

const (
	defaultVoicevoxURL = "http://127.0.0.1:50021"
	otherVoicevoxURL   = "http://localhost:50022"
)

// spoofedURL は、設計書の「使うエンジンと既定の声を保存する」にある、前方一致をごまかす場所の例。
const spoofedURL = "http://127.0.0.1:1@example.com/" //nolint:gosec // G101: 利用者の名前の形をした試しの値で、資格情報ではない

var (
	ttsStatus = &LocalTTSStatus{
		Engines: []TTSEngine{
			{Engine: "voxcpm2", Label: "VoxCPM2", Installed: true, Model: true},
			{Engine: "voicevox", Label: "VOICEVOX ENGINE"},
		},
		Voices: []TTSVoice{{
			Name:       "my-voice",
			Seconds:    10.1,
			CreatedAt:  time.Date(2026, time.November, 8, 1, 0, 0, 0, time.UTC),
			Transcript: "今日は新しいプロジェクトの進め方についてお話しします。",
		}},
	}
	speakers = []VoicevoxSpeaker{{ID: 3, Name: "ずんだもん", Style: "ノーマル"}, {ID: 8, Name: "春日部つむぎ", Style: "ノーマル"}}
	// speakerOutputs は、speakers に表記を付けたもの
	speakerOutputs = []VoicevoxSpeakerOutput{
		withCredit(speakers[0], "VOICEVOX:ずんだもん", false),
		withCredit(speakers[1], "VOICEVOX:春日部つむぎ", false),
	}
)

// mochiko と no7 は、表記の表にあるキャラクターと、非営利の目的だけで使えるキャラクターの話者。
var (
	mochiko = VoicevoxSpeaker{ID: 20, Name: "もち子さん", Style: "ノーマル"}
	no7     = VoicevoxSpeaker{ID: 29, Name: "No.7", Style: "ノーマル"}
)

// voicevoxVersion は、偽の VOICEVOX ENGINE が答える版。
const voicevoxVersion = "0.25.0"

func TestVoiceUsecase_Page(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		saved     map[string]string
		repoErr   error
		tts       *fakeLocalTTSClient
		voicevox  *fakeVoicevoxClient
		want      VoicePageOutput
		wantAsked []string
		wantErr   error
	}{
		{
			name:     "保存した既定の声と、local-tts と VOICEVOX の値を返す",
			saved:    map[string]string{"default_voice": "omnivoice:my-voice", "voicevox_url": otherVoicevoxURL},
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{speakers: speakers, version: voicevoxVersion},
			want: VoicePageOutput{
				Selection: VoiceSelectionOutput{
					Engine:      "omnivoice",
					Voice:       "my-voice",
					Speaker:     3,
					VoicevoxURL: otherVoicevoxURL,
				},
				Engines:          ttsStatus.Engines,
				Voices:           ttsStatus.Voices,
				VoicevoxVersion:  voicevoxVersion,
				VoicevoxSpeakers: speakerOutputs,
			},
			wantAsked: []string{otherVoicevoxURL},
		},
		{
			name:     "まだ保存していなければ voicevox:3 と既定の場所にする",
			saved:    map[string]string{},
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{speakers: speakers, version: voicevoxVersion},
			want: VoicePageOutput{
				Selection:        VoiceSelectionOutput{Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
				Engines:          ttsStatus.Engines,
				Voices:           ttsStatus.Voices,
				VoicevoxVersion:  voicevoxVersion,
				VoicevoxSpeakers: speakerOutputs,
			},
			wantAsked: []string{defaultVoicevoxURL},
		},
		{
			name:     "local-tts を使えなければ、エンジンと声を nil にして学習者向けの理由を入れる",
			saved:    map[string]string{"default_voice": "voicevox:8"},
			tts:      &fakeLocalTTSClient{err: errFake},
			voicevox: &fakeVoicevoxClient{speakers: speakers, version: voicevoxVersion},
			want: VoicePageOutput{
				Selection:        VoiceSelectionOutput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
				VoicevoxVersion:  voicevoxVersion,
				VoicevoxSpeakers: speakerOutputs,
				Error:            ttsFailedText,
				Cause:            errFake,
			},
			wantAsked: []string{defaultVoicevoxURL},
		},
		{
			name:     "VOICEVOX ENGINE が答えなければ、話者を nil にする",
			saved:    map[string]string{"default_voice": "voicevox:8"},
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{err: errFake},
			want: VoicePageOutput{
				Selection: VoiceSelectionOutput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
				Engines:   ttsStatus.Engines,
				Voices:    ttsStatus.Voices,
			},
			wantAsked: []string{defaultVoicevoxURL},
		},
		{
			name:  "表記の表にあるキャラクターは表の表記にし、非営利だけで使えるキャラクターに印を付ける",
			saved: map[string]string{"default_voice": "voicevox:20"},
			tts:   &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{
				speakers: []VoicevoxSpeaker{
					{ID: 20, Name: "もち子さん", Style: "ノーマル"},
					{ID: 29, Name: "No.7", Style: "ノーマル"},
				},
				version: voicevoxVersion,
			},
			want: VoicePageOutput{
				Selection:       VoiceSelectionOutput{Engine: "voicevox", Speaker: 20, VoicevoxURL: defaultVoicevoxURL},
				Engines:         ttsStatus.Engines,
				Voices:          ttsStatus.Voices,
				VoicevoxVersion: voicevoxVersion,
				VoicevoxSpeakers: []VoicevoxSpeakerOutput{
					withCredit(mochiko, "VOICEVOX:もち子(cv 明日葉よもぎ)", false),
					withCredit(no7, "VOICEVOX:No.7", true),
				},
			},
			wantAsked: []string{defaultVoicevoxURL},
		},
		{
			name:     "VOICEVOX ENGINE が版を答えても話者を答えなければ、版を空文字に、話者を nil にする",
			saved:    map[string]string{"default_voice": "voicevox:8"},
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{version: voicevoxVersion, err: errFake},
			want: VoicePageOutput{
				Selection: VoiceSelectionOutput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
				Engines:   ttsStatus.Engines,
				Voices:    ttsStatus.Voices,
			},
			wantAsked: []string{defaultVoicevoxURL},
		},
		{
			name:     "VOICEVOX ENGINE が版を答えなければ、話者を聞かずに nil にする",
			saved:    map[string]string{"default_voice": "voicevox:8"},
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{speakers: speakers, versionErr: errFake},
			want: VoicePageOutput{
				Selection: VoiceSelectionOutput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
				Engines:   ttsStatus.Engines,
				Voices:    ttsStatus.Voices,
			},
		},
		{
			name:     "記録を読めないと、エラーを包んで返す",
			saved:    map[string]string{},
			repoErr:  errFake,
			tts:      &fakeLocalTTSClient{status: ttsStatus},
			voicevox: &fakeVoicevoxClient{speakers: speakers, version: voicevoxVersion},
			wantErr:  errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved, err: tt.repoErr}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{TTS: tt.tts, Voicevox: tt.voicevox, Machine: &fakeMachineClient{err: errFake}},
			)

			got, err := uc.Page(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Page() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !samePage(*got, tt.want) {
				t.Errorf("Page() = %+v, want %+v", *got, tt.want)
			}

			if !reflect.DeepEqual(tt.voicevox.asked, tt.wantAsked) {
				t.Errorf("VOICEVOX に話者を聞いた場所 = %v, want %v", tt.voicevox.asked, tt.wantAsked)
			}
		})
	}
}

func TestVoiceUsecase_Page_ttsReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "local-tts がまだ無い",
			err:  fmt.Errorf("%w: /Users/someone/runtime", ErrLocalTTSMissing),
			want: ttsMissingText,
		},
		{name: "uv が無い", err: ErrUVMissing, want: uvMissingText},
		{name: "シェルが答えない", err: fmt.Errorf("%w: /bin/zsh -ilc", ErrShellNoAnswer), want: shellNoReplyText},
		{name: "doctor が失敗した", err: errFake, want: ttsFailedText},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: map[string]string{}}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{
					TTS:      &fakeLocalTTSClient{err: tt.err},
					Voicevox: &fakeVoicevoxClient{err: errFake},
					Machine:  &fakeMachineClient{err: errFake},
				},
			)

			got, err := uc.Page(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			// 画面に渡す文にはパスや英語の文を入れず、中身は Cause に残す
			if got.Error != tt.want || !errors.Is(got.Cause, tt.err) {
				t.Errorf("Page() = (%q, %v), want (%q, %v)", got.Error, got.Cause, tt.want, tt.err)
			}
		})
	}
}

func TestVoiceUsecase_Save(t *testing.T) {
	t.Parallel()

	saved := map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL}

	tests := []struct {
		name      string
		repoErr   error
		tts       *fakeLocalTTSClient // nil なら ttsStatus を答える
		voicevox  *fakeVoicevoxClient
		input     SaveVoiceInput
		wantSaved map[string]string
		wantAsked int // VOICEVOX ENGINE に聞いた回数
		wantErr   error
	}{
		{
			name:      "録音から作った声を選ぶと、声の参照と場所を保存する",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "omnivoice", Voice: "my-voice", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "omnivoice:my-voice", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "登録していない声なら ErrInvalidSelectionVoice で、保存しない",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voxcpm2", Voice: "ghost", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionVoice,
		},
		{
			name:      "local-tts が答えなければ、登録を確かめずに形だけで保存する",
			tts:       &fakeLocalTTSClient{err: errFake},
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voxcpm2", Voice: "ghost", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voxcpm2:ghost", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "モデルの声（名前が空）は、登録を確かめずに保存する",
			tts:       &fakeLocalTTSClient{status: &LocalTTSStatus{}},
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "omnivoice", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "omnivoice:", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "VOICEVOX ENGINE にある話者なら保存する",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 8, VoicevoxURL: otherVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voicevox:8", "voicevox_url": otherVoicevoxURL},
			wantAsked: 1,
		},
		{
			name:      "VOICEVOX ENGINE が答えなければ、話者を確かめずに形だけで保存する",
			voicevox:  &fakeVoicevoxClient{err: errFake},
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 99, VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voicevox:99", "voicevox_url": defaultVoicevoxURL},
			wantAsked: 1,
		},
		{
			name:      "VOICEVOX ENGINE に無い話者なら ErrInvalidSelectionSpeaker で、保存しない",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 99, VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantAsked: 1,
			wantErr:   voice.ErrInvalidSelectionSpeaker,
		},
		{
			name:      "エンジンが選べないものなら ErrInvalidSelectionEngine で、保存しない",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "s2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionEngine,
		},
		{
			name:      "場所が自分の PC の外なら ErrInvalidSelectionVoicevoxURL で、VOICEVOX にも聞かない",
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 3, VoicevoxURL: spoofedURL},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:      "記録に書けないと、エラーを包んで返す",
			repoErr:   errFake,
			voicevox:  &fakeVoicevoxClient{speakers: speakers},
			input:     SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := tt.tts
			if tts == nil {
				tts = &fakeLocalTTSClient{status: ttsStatus}
			}

			repo := &fakeAppSettingRepository{settings: maps.Clone(saved), err: tt.repoErr}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{TTS: tts, Voicevox: tt.voicevox, Machine: &fakeMachineClient{err: errFake}},
			)

			err := uc.Save(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Save() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(repo.settings, tt.wantSaved) {
				t.Errorf("保存した設定 = %v, want %v", repo.settings, tt.wantSaved)
			}

			if len(tt.voicevox.asked) != tt.wantAsked {
				t.Errorf("VOICEVOX に聞いた回数 = %d, want %d", len(tt.voicevox.asked), tt.wantAsked)
			}
		})
	}
}

const testGiB = int64(1) << 30

// 設計書の確認条件「メモリが8GiB・16GiB・24GiBのApple Silicon…」の8つの PC。
var (
	mac8     = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M1", MemoryBytes: 8 * testGiB}
	mac16    = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M2", MemoryBytes: 16 * testGiB}
	mac24    = &MachineSpec{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryBytes: 24 * testGiB}
	macIntel = &MachineSpec{OS: "darwin", Arch: "amd64", CPU: "Intel Core i7", MemoryBytes: 32 * testGiB}
	win4     = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce GTX 1650", VRAMBytes: 4 * testGiB}
	win6     = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 2060", VRAMBytes: 6 * testGiB}
	win10    = &MachineSpec{OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 3080", VRAMBytes: 10 * testGiB}
	winNoGPU = &MachineSpec{OS: "windows", Arch: "amd64"}
)

func TestVoiceUsecase_Page_spec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		machine         *fakeMachineClient
		saved           map[string]string
		wantEngine      string
		wantClone       bool
		wantSpec        VoiceSpecOutput
		wantSelection   string // 既定の声として示すエンジン
		wantSpecCauseIs error
	}{
		{
			name:          "メモリ 8GiB の Apple Silicon は voicevox で、既定の声も voicevox にする",
			machine:       &fakeMachineClient{spec: mac8},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M1", MemoryGiB: 8},
			wantSelection: "voicevox",
		},
		{
			name:          "メモリ 16GiB の Apple Silicon は omnivoice で、既定の声も omnivoice のモデルの声にする",
			machine:       &fakeMachineClient{spec: mac16},
			saved:         map[string]string{},
			wantEngine:    "omnivoice",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M2", MemoryGiB: 16},
			wantSelection: "omnivoice",
		},
		{
			name:          "メモリ 24GiB の Apple Silicon は voxcpm2",
			machine:       &fakeMachineClient{spec: mac24},
			saved:         map[string]string{},
			wantEngine:    "voxcpm2",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryGiB: 24},
			wantSelection: "voxcpm2",
		},
		{
			name:          "Intel の Mac は voicevox",
			machine:       &fakeMachineClient{spec: macIntel},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "amd64", CPU: "Intel Core i7", MemoryGiB: 32},
			wantSelection: "voicevox",
		},
		{
			name:       "GPU のメモリ 4GiB の Windows は voicevox",
			machine:    &fakeMachineClient{spec: win4},
			saved:      map[string]string{},
			wantEngine: "voicevox",
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce GTX 1650", VRAMGiB: 4,
			},
			wantSelection: "voicevox",
		},
		{
			name:       "GPU のメモリ 6GiB の Windows は omnivoice",
			machine:    &fakeMachineClient{spec: win6},
			saved:      map[string]string{},
			wantEngine: "omnivoice",
			wantClone:  true,
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 2060", VRAMGiB: 6,
			},
			wantSelection: "omnivoice",
		},
		{
			name:       "GPU のメモリ 10GiB の Windows は voxcpm2",
			machine:    &fakeMachineClient{spec: win10},
			saved:      map[string]string{},
			wantEngine: "voxcpm2",
			wantClone:  true,
			wantSpec: VoiceSpecOutput{
				OS: "windows", Arch: "amd64", GPU: "NVIDIA GeForce RTX 3080", VRAMGiB: 10,
			},
			wantSelection: "voxcpm2",
		},
		{
			name:          "NVIDIA の GPU の無い Windows は voicevox",
			machine:       &fakeMachineClient{spec: winNoGPU},
			saved:         map[string]string{},
			wantEngine:    "voicevox",
			wantSpec:      VoiceSpecOutput{OS: "windows", Arch: "amd64"},
			wantSelection: "voicevox",
		},
		{
			name:            "性能を読めなければ voicevox にし、誤りは SpecCause に残す",
			machine:         &fakeMachineClient{err: errFake},
			saved:           map[string]string{},
			wantEngine:      "voicevox",
			wantSelection:   "voicevox",
			wantSpecCauseIs: errFake,
		},
		{
			name:            "読んだメモリが範囲の外なら、性能を読めなかったものとして voicevox にする",
			machine:         &fakeMachineClient{spec: &MachineSpec{OS: "darwin", Arch: "arm64", MemoryBytes: -1}},
			saved:           map[string]string{},
			wantEngine:      "voicevox",
			wantSelection:   "voicevox",
			wantSpecCauseIs: voice.ErrInvalidSpecMemory,
		},
		{
			name:          "保存した既定の声は、勧めたエンジンと違っても保存したまま示す",
			machine:       &fakeMachineClient{spec: mac24},
			saved:         map[string]string{"default_voice": "voicevox:8"},
			wantEngine:    "voxcpm2",
			wantClone:     true,
			wantSpec:      VoiceSpecOutput{OS: "darwin", Arch: "arm64", CPU: "Apple M4", MemoryGiB: 24},
			wantSelection: "voicevox",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{
					TTS:      &fakeLocalTTSClient{status: ttsStatus},
					Voicevox: &fakeVoicevoxClient{speakers: speakers},
					Machine:  tt.machine,
				},
			)

			got, err := uc.Page(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			// 理由の文の中身は domain のテストで確かめ、ここでは入っていることだけを見る
			gotView := specView{got.Recommended.Engine, got.Recommended.Clone, got.Spec, got.Selection.Engine}

			wantView := specView{tt.wantEngine, tt.wantClone, tt.wantSpec, tt.wantSelection}
			if gotView != wantView || got.Recommended.Reason == "" {
				t.Errorf("Page() = %+v (理由 %q), want %+v", gotView, got.Recommended.Reason, wantView)
			}

			if !errors.Is(got.SpecCause, tt.wantSpecCauseIs) {
				t.Errorf("SpecCause = %v, want %v", got.SpecCause, tt.wantSpecCauseIs)
			}

			// 画面の値を読むだけで、記録は変えない
			if !maps.Equal(repo.settings, tt.saved) {
				t.Errorf("記録 = %v, want %v", repo.settings, tt.saved)
			}
		})
	}
}

func TestVoiceUsecase_Inspect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		machine   *fakeMachineClient
		saved     map[string]string
		repoErr   error
		wantSaved map[string]string
		wantErr   error
	}{
		{
			name:      "まだ保存していなければ、勧めた voxcpm2 のモデルの声と既定の場所を保存する",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voxcpm2:", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "声を作れない PC では voicevox:3 を保存する",
			machine:   &fakeMachineClient{spec: winNoGPU},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "性能を読めなくても voicevox:3 を保存し、誤りにしない",
			machine:   &fakeMachineClient{err: errFake},
			saved:     map[string]string{},
			wantSaved: map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "VOICEVOX の場所だけ保存してあれば、その場所のまま既定の声を足す",
			machine:   &fakeMachineClient{spec: mac16},
			saved:     map[string]string{"voicevox_url": otherVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "omnivoice:", "voicevox_url": otherVoicevoxURL},
		},
		{
			name:      "既定の声を保存してあれば、書き換えない",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{"default_voice": "voicevox:8"},
			wantSaved: map[string]string{"default_voice": "voicevox:8"},
		},
		{
			name:      "記録を読めないと、エラーを包んで返す",
			machine:   &fakeMachineClient{spec: mac24},
			saved:     map[string]string{},
			repoErr:   errFake,
			wantSaved: map[string]string{},
			wantErr:   errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: tt.saved, err: tt.repoErr}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{
					TTS:      &fakeLocalTTSClient{status: ttsStatus},
					Voicevox: &fakeVoicevoxClient{speakers: speakers},
					Machine:  tt.machine,
				},
			)

			err := uc.Inspect(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Inspect() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(repo.settings, tt.wantSaved) {
				t.Errorf("保存した設定 = %v, want %v", repo.settings, tt.wantSaved)
			}
		})
	}
}

func TestVoiceUsecase_Inspect_readsOnce(t *testing.T) {
	t.Parallel()

	machine := &fakeMachineClient{spec: mac24}
	uc := NewVoiceUsecase(
		t.Context(),
		&fakeAppSettingRepository{settings: map[string]string{}},
		newFakeVoiceRegistrationRepository(),
		fakeTxManager{},
		VoiceClients{
			TTS:      &fakeLocalTTSClient{status: ttsStatus},
			Voicevox: &fakeVoicevoxClient{speakers: speakers},
			Machine:  machine,
		},
	)

	// 起動のときの読み取りと、画面を開いたときの読み取りが重なっても、性能は1回だけ読む
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if r, err := uc.readSpec(t.Context()); r == nil || err != nil {
				t.Errorf("readSpec() = %v, %v", r, err)
			}
		})
	}

	wg.Wait()

	if err := uc.Inspect(t.Context()); err != nil {
		t.Fatal(err)
	}

	if machine.calls != 1 {
		t.Errorf("性能を読んだ回数 = %d, want 1", machine.calls)
	}
}

func TestVoiceUsecase_Save_spec(t *testing.T) {
	t.Parallel()

	saved := map[string]string{"default_voice": "voicevox:3", "voicevox_url": defaultVoicevoxURL}

	tests := []struct {
		name      string
		machine   *fakeMachineClient
		inspect   bool // Save の前に性能を読み終えておく
		input     SaveVoiceInput
		wantSaved map[string]string
		wantErr   error
	}{
		{
			name:      "声を作れない PC で voxcpm2 を選ぶと ErrInvalidSelectionEngine で、保存しない",
			machine:   &fakeMachineClient{spec: mac8},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionEngine,
		},
		{
			name:    "声を作れない PC で omnivoice を選ぶと、声の名前の誤りより先に ErrInvalidSelectionEngine",
			machine: &fakeMachineClient{err: errFake},
			inspect: true,
			input: SaveVoiceInput{
				Engine: "omnivoice", Voice: "my voice", VoicevoxURL: defaultVoicevoxURL,
			},
			wantSaved: saved,
			wantErr:   voice.ErrInvalidSelectionEngine,
		},
		{
			name:      "声を作れない PC でも voicevox は保存する",
			machine:   &fakeMachineClient{spec: winNoGPU},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voicevox", Speaker: 8, VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voicevox:8", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "声を作れる PC では voxcpm2 を保存する",
			machine:   &fakeMachineClient{spec: mac24},
			inspect:   true,
			input:     SaveVoiceInput{Engine: "voxcpm2", Voice: "my-voice", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voxcpm2:my-voice", "voicevox_url": defaultVoicevoxURL},
		},
		{
			name:      "性能をまだ読めていないときは、声を作れない PC でも断らない",
			machine:   &fakeMachineClient{spec: mac8},
			input:     SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSaved: map[string]string{"default_voice": "voxcpm2:", "voicevox_url": defaultVoicevoxURL},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: maps.Clone(saved)}
			uc := newInspectedVoiceUsecase(t, repo, tt.machine, tt.inspect)

			err := uc.Save(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Save() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !maps.Equal(repo.settings, tt.wantSaved) {
				t.Errorf("保存した設定 = %v, want %v", repo.settings, tt.wantSaved)
			}

			if !tt.inspect && tt.machine.calls != 0 {
				t.Errorf("Save が性能を読んだ回数 = %d, want 0", tt.machine.calls)
			}
		})
	}
}

func TestVoiceUsecase_Page_canceledFirst(t *testing.T) {
	t.Parallel()

	// 取り消された画面の呼び出しが先に読み始めても、性能の読み取りはその取り消しに引きずられない
	machine := &fakeMachineClient{spec: mac24, wait: make(chan struct{})}
	repo := &fakeAppSettingRepository{settings: map[string]string{}}
	uc := newInspectedVoiceUsecase(t, repo, machine, false)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := uc.Page(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("取り消した Page() error = %v, want context.Canceled", err)
	}

	close(machine.wait)

	got, err := uc.Page(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got.Recommended.Engine != "voxcpm2" || !got.Recommended.Clone || got.SpecCause != nil || machine.ctxErr != nil {
		t.Errorf("次の Page() = %+v, %v, 読んだときの ctx の誤り %v", got.Recommended, got.SpecCause, machine.ctxErr)
	}

	if err = uc.Save(t.Context(), SaveVoiceInput{Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL}); err != nil {
		t.Errorf("24GiB の Mac で voxcpm2 を保存すると %v", err)
	}

	if machine.calls != 1 {
		t.Errorf("性能を読んだ回数 = %d, want 1", machine.calls)
	}
}

func TestVoiceUsecase_Inspect_canceled(t *testing.T) {
	t.Parallel()

	// 起動の流れが止められたら、読み終わりを待たずに返り、記録は書かない
	machine := &fakeMachineClient{spec: mac24, wait: make(chan struct{})}
	repo := &fakeAppSettingRepository{settings: map[string]string{}}
	uc := newInspectedVoiceUsecase(t, repo, machine, false)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	if err := uc.Inspect(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("Inspect() error = %v, want context.Canceled", err)
	}

	close(machine.wait)

	if len(repo.settings) != 0 {
		t.Errorf("保存した設定 = %v, want 空", repo.settings)
	}
}

func TestVoiceUsecase_readSpec_appClosing(t *testing.T) {
	t.Parallel()

	inspect := func(uc *VoiceUsecase, ctx context.Context) error { return uc.Inspect(ctx) }
	page := func(uc *VoiceUsecase, ctx context.Context) error {
		_, err := uc.Page(ctx)

		return err
	}

	tests := []struct {
		name   string
		first  func(uc *VoiceUsecase, ctx context.Context) error
		second func(uc *VoiceUsecase, ctx context.Context) error
	}{
		{name: "起動の Inspect が先に読み始めても、終了の取り消しが命令に届く", first: inspect, second: page},
		{name: "画面の Page が先に読み始めても、終了の取り消しが命令に届く", first: page, second: inspect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 答えない命令（読み始めたら、取り消されるまで止まる）
			machine := &fakeMachineClient{spec: mac24, wait: make(chan struct{}), entered: make(chan struct{})}
			repo := &fakeAppSettingRepository{settings: map[string]string{}}
			life, stopLife := context.WithCancel(t.Context())
			uc := NewVoiceUsecase(
				life,
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{
					TTS:      &fakeLocalTTSClient{status: ttsStatus},
					Voicevox: &fakeVoicevoxClient{speakers: speakers},
					Machine:  machine,
				},
			)

			ctx, cancel := context.WithCancel(t.Context())
			errs := make(chan error, 2)

			go func() { errs <- tt.first(uc, ctx) }()

			<-machine.entered

			go func() { errs <- tt.second(uc, ctx) }()

			// 終了の手順と同じく、アプリの終了の取り消しをしてから、呼び出しを取り消す
			stopLife()
			cancel()

			for range 2 {
				if err := <-errs; !errors.Is(err, context.Canceled) {
					t.Errorf("呼び出しの誤り = %v, want context.Canceled", err)
				}
			}

			// 呼び出しが返った時点で、命令は取り消しを受けて読み終えている
			if !errors.Is(machine.ctxErr, context.Canceled) || machine.calls != 1 {
				t.Errorf("命令の ctx の誤り = %v、読んだ回数 = %d, want context.Canceled, 1", machine.ctxErr, machine.calls)
			}

			if len(repo.settings) != 0 {
				t.Errorf("保存した設定 = %v, want 空", repo.settings)
			}
		})
	}
}

func TestVoiceUsecase_Save_cannotCloneCode(t *testing.T) {
	t.Parallel()

	// 声を作れない PC で断ったときは、画面に VOICE_INVALID_SELECTION_ENGINE を返す（新しいコードは足さない）
	repo := &fakeAppSettingRepository{settings: map[string]string{}}
	uc := newInspectedVoiceUsecase(t, repo, &fakeMachineClient{spec: winNoGPU}, true)

	err := uc.Save(t.Context(), SaveVoiceInput{Engine: "omnivoice", VoicevoxURL: defaultVoicevoxURL})
	if got, known := DescribeError(err, "SAVE_FAILED"); got.Code != "VOICE_INVALID_SELECTION_ENGINE" || !known {
		t.Errorf("DescribeError(%v) = %+v, %v, want VOICE_INVALID_SELECTION_ENGINE", err, got, known)
	}
}

func TestVoiceUsecase_Try(t *testing.T) {
	t.Parallel()

	wav := []byte("RIFF....WAVE")

	tests := []struct {
		name       string
		tts        *fakeLocalTTSClient
		voicevox   *fakeVoicevoxClient
		input      TryVoiceInput
		want       TryVoiceOutput
		wantSpoken []TTSSpeech
		wantErr    error
		wantNotErr error // 返すエラーが包んでいてはいけないもの
	}{
		{
			name:     "録音から作った声で読ませた WAV を返す",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input: TryVoiceInput{
				Text:        "こんにちは。",
				Engine:      "omnivoice",
				Voice:       "my-voice",
				Speaker:     3,
				VoicevoxURL: defaultVoicevoxURL,
			},
			want: TryVoiceOutput{WAV: wav},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "omnivoice", Voice: "my-voice", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			},
		},
		{
			name:     "VOICEVOX ENGINE にある話者なら、その話者で読ませる",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 8, VoicevoxURL: otherVoicevoxURL},
			want:     TryVoiceOutput{WAV: wav},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voicevox", Speaker: 8, VoicevoxURL: otherVoicevoxURL},
			},
		},
		{
			name:     "VOICEVOX ENGINE が答えなければ ErrVoicevoxNotRunning で、読ませない",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{err: errFake},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			wantErr:  ErrVoicevoxNotRunning,
		},
		{
			name:     "VOICEVOX ENGINE に無い話者なら ErrInvalidSelectionSpeaker で、読ませない",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 99, VoicevoxURL: defaultVoicevoxURL},
			wantErr:  voice.ErrInvalidSelectionSpeaker,
		},
		{
			name:     "文が空なら ErrInvalidText で、読ませない",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "", Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantErr:  voice.ErrInvalidText,
		},
		{
			name:     "選び方が違えば、そのエラーで読ませない",
			tts:      &fakeLocalTTSClient{wav: wav},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: spoofedURL},
			wantErr:  voice.ErrInvalidSelectionVoicevoxURL,
		},
		{
			name:     "local-tts を使えなければ、その理由を包んで返す",
			tts:      &fakeLocalTTSClient{speakErr: ErrUVMissing},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			},
			wantErr: ErrUVMissing,
		},
		{
			name:     "VOICEVOX ENGINE が合成の途中で止まれば ErrVoicevoxNotRunning にする",
			tts:      &fakeLocalTTSClient{speakErr: errFake},
			voicevox: &fakeVoicevoxClient{speakers: speakers, err: errFake, answerFirst: 1},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			},
			wantErr: ErrVoicevoxNotRunning,
		},
		{
			name:     "VOICEVOX ENGINE が答え続けていれば、speak の失敗をそのまま包む",
			tts:      &fakeLocalTTSClient{speakErr: errFake},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			},
			wantErr:    errFake,
			wantNotErr: ErrVoicevoxNotRunning,
		},
		{
			name:     "VOICEVOX でも local-tts を使えなければ、ENGINE が止まっていても local-tts の理由を返す",
			tts:      &fakeLocalTTSClient{speakErr: ErrUVMissing},
			voicevox: &fakeVoicevoxClient{speakers: speakers, err: errFake, answerFirst: 1},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voicevox", Speaker: 3, VoicevoxURL: defaultVoicevoxURL},
			},
			wantErr:    ErrUVMissing,
			wantNotErr: ErrVoicevoxNotRunning,
		},
		{
			name:     "speak が失敗すれば、エラーを包んで返す",
			tts:      &fakeLocalTTSClient{speakErr: errFake},
			voicevox: &fakeVoicevoxClient{speakers: speakers},
			input:    TryVoiceInput{Text: "こんにちは。", Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			wantSpoken: []TTSSpeech{
				{Text: "こんにちは。", Engine: "voxcpm2", VoicevoxURL: defaultVoicevoxURL},
			},
			wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeAppSettingRepository{settings: map[string]string{}}
			uc := NewVoiceUsecase(
				t.Context(),
				repo,
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{TTS: tt.tts, Voicevox: tt.voicevox, Machine: &fakeMachineClient{err: errFake}},
			)

			got, err := uc.Try(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) || (tt.wantNotErr != nil && errors.Is(err, tt.wantNotErr)) {
				t.Fatalf("Try() error = %v, wantErr %v, wantNotErr %v", err, tt.wantErr, tt.wantNotErr)
			}

			if !reflect.DeepEqual(tt.tts.spoken, tt.wantSpoken) {
				t.Errorf("読ませた中身 = %+v, want %+v", tt.tts.spoken, tt.wantSpoken)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Try() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestVoiceUsecase_CheckRecording(t *testing.T) {
	t.Parallel()

	rec := base64.StdEncoding.EncodeToString([]byte("recording"))
	unreadable := fmt.Errorf("ffmpeg: %w", ErrRecordingUnreadable)

	tests := []struct {
		name         string
		converter    *fakeRecordingConverter
		input        CheckRecordingInput
		want         CheckRecordingOutput
		wantMeasured []string
		wantErr      error
		wantSeconds  float64
	}{
		{
			name:         "WAV にした長さを返す",
			converter:    &fakeRecordingConverter{seconds: 12.5},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			want:         CheckRecordingOutput{Seconds: 12.5},
			wantMeasured: []string{"webm 9 30"},
		},
		{
			name:         "ちょうど5秒なら受ける",
			converter:    &fakeRecordingConverter{seconds: 5},
			input:        CheckRecordingInput{Recording: rec, Ext: "m4a"},
			want:         CheckRecordingOutput{Seconds: 5},
			wantMeasured: []string{"m4a 9 30"},
		},
		{
			name:         "5秒に足りなければ、測った長さを付けて断る",
			converter:    &fakeRecordingConverter{seconds: 3.2},
			input:        CheckRecordingInput{Recording: rec, Ext: "mp4"},
			wantMeasured: []string{"mp4 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  3.2,
		},
		{
			name:         "30秒を超えたら、測った長さを付けて断る",
			converter:    &fakeRecordingConverter{seconds: 30.5},
			input:        CheckRecordingInput{Recording: rec, Ext: "wav"},
			wantMeasured: []string{"wav 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  30.5,
		},
		{
			name:      "受けない拡張子なら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: rec, Ext: "flac"},
			wantErr:   voice.ErrInvalidExt,
		},
		{
			name:      "空の録音なら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: "", Ext: "wav"},
			wantErr:   voice.ErrInvalidRecording,
		},
		{
			name:      "base64 として読めない録音は、空の録音と同じく断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input:     CheckRecordingInput{Recording: "not base64!", Ext: "wav"},
			wantErr:   voice.ErrInvalidRecording,
		},
		{
			name:      "20MiBを超えたら、FFmpeg を呼ばずに断る",
			converter: &fakeRecordingConverter{seconds: 10},
			input: CheckRecordingInput{
				Recording: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", voice.MaxRecordingBytes+1))),
				Ext:       "wav",
			},
			wantErr: voice.ErrInvalidRecording,
		},
		{
			name:         "FFmpeg が変換できなければ、録音の誤りにする",
			converter:    &fakeRecordingConverter{err: unreadable},
			input:        CheckRecordingInput{Recording: rec, Ext: "ogg"},
			wantMeasured: []string{"ogg 9 30"},
			wantErr:      ErrRecordingUnreadable,
		},
		{
			name:         "FFmpeg が無ければ、そのことを包んで返す",
			converter:    &fakeRecordingConverter{err: ErrFFmpegMissing},
			input:        CheckRecordingInput{Recording: rec, Ext: "aac"},
			wantMeasured: []string{"aac 9 30"},
			wantErr:      ErrFFmpegMissing,
		},
		{
			name:         "シェルが答えなければ、録音の誤りにせず FFmpeg を使えない誤りに包み替える",
			converter:    &fakeRecordingConverter{err: fmt.Errorf("%w: /bin/zsh -ilc", ErrShellNoAnswer)},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			wantMeasured: []string{"webm 9 30"},
			wantErr:      ErrFFmpegMissing,
		},
		{
			name:         "30秒を超えて測った長さは、WAV にしなくてもその長さで断る",
			converter:    &fakeRecordingConverter{seconds: 3600},
			input:        CheckRecordingInput{Recording: rec, Ext: "webm"},
			wantMeasured: []string{"webm 9 30"},
			wantErr:      voice.ErrInvalidRecording,
			wantSeconds:  3600,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := NewVoiceUsecase(
				t.Context(),
				&fakeAppSettingRepository{settings: map[string]string{}},
				newFakeVoiceRegistrationRepository(),
				fakeTxManager{},
				VoiceClients{
					TTS:        &fakeLocalTTSClient{err: errFake},
					Voicevox:   &fakeVoicevoxClient{err: errFake},
					Machine:    &fakeMachineClient{err: errFake},
					Recordings: tt.converter,
				},
			)

			got, err := uc.CheckRecording(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckRecording() error = %v, want %v", err, tt.wantErr)
			}

			if !reflect.DeepEqual(tt.converter.measured, tt.wantMeasured) {
				t.Errorf("measured = %+v, want %+v", tt.converter.measured, tt.wantMeasured)
			}

			if tt.wantErr != nil {
				assertRecordingErr(t, err, tt.wantSeconds)

				return
			}

			if *got != tt.want {
				t.Errorf("CheckRecording() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// samePage は、声の画面の値が同じかを返す。誤りの中身（Cause）は errors.Is で比べる。
func samePage(got, want VoicePageOutput) bool {
	return got.Selection == want.Selection && got.Error == want.Error && errors.Is(got.Cause, want.Cause) &&
		reflect.DeepEqual(got.Engines, want.Engines) && reflect.DeepEqual(got.Voices, want.Voices) &&
		got.VoicevoxVersion == want.VoicevoxVersion && reflect.DeepEqual(got.VoicevoxSpeakers, want.VoicevoxSpeakers)
}

// withCredit は、話者に表記と非営利の印を付けた、Page が返す話者を作る。
func withCredit(s VoicevoxSpeaker, credit string, nonCommercial bool) VoicevoxSpeakerOutput {
	return VoicevoxSpeakerOutput{ID: s.ID, Name: s.Name, Style: s.Style, Credit: credit, NonCommercial: nonCommercial}
}

// specView は、声の画面の値のうち、性能と勧めるエンジンと、既定の声として示すエンジン。
type specView struct {
	Engine    string
	Clone     bool
	Spec      VoiceSpecOutput
	Selection string
}

// newInspectedVoiceUsecase は、声の usecase を作る。inspect なら、起動のときと同じく性能を読み終えておく。
func newInspectedVoiceUsecase(
	t *testing.T,
	repo *fakeAppSettingRepository,
	machine *fakeMachineClient,
	inspect bool,
) *VoiceUsecase {
	t.Helper()

	uc := NewVoiceUsecase(
		t.Context(),
		repo,
		newFakeVoiceRegistrationRepository(),
		fakeTxManager{},
		VoiceClients{
			TTS:      &fakeLocalTTSClient{status: ttsStatus},
			Voicevox: &fakeVoicevoxClient{speakers: speakers},
			Machine:  machine,
		},
	)

	if inspect {
		if err := uc.Inspect(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	return uc
}

// assertRecordingErr は、変換できなかった誤りも録音の誤りとして見分けられることと、長さの誤りに測った長さが付くことを確かめる。
func assertRecordingErr(t *testing.T, err error, wantSeconds float64) {
	t.Helper()

	// シェルが答えない誤りを鎖に残すと、local-tts を使えない誤り（TTS_NOT_READY）と見分けられない
	if errors.Is(err, ErrShellNoAnswer) {
		t.Errorf("CheckRecording() error = %v, want ErrShellNoAnswer を包まない", err)
	}

	if errors.Is(err, ErrFFmpegMissing) {
		if got, _ := DescribeError(err, "INTERNAL"); got.Code != "FFMPEG_NOT_READY" {
			t.Errorf("DescribeError(%v) = %+v, want FFMPEG_NOT_READY", err, got)
		}
	}

	if errors.Is(err, ErrRecordingUnreadable) && !errors.Is(err, voice.ErrInvalidRecording) {
		t.Errorf("CheckRecording() error = %v, want ErrInvalidRecording も包む", err)
	}

	secondsErr, ok := errors.AsType[*voice.SecondsError](err)
	if wantSeconds == 0 {
		if ok {
			t.Errorf("CheckRecording() error = %v, want 長さなし", err)
		}

		return
	}

	if !ok || secondsErr.Seconds != wantSeconds {
		t.Errorf("CheckRecording() error = %v, want %v 秒の長さ", err, wantSeconds)
	}
}
