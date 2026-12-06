package usecase

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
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
			uc := NewVoiceUsecase(repo, fakeTxManager{}, tt.tts, tt.voicevox)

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
				repo,
				fakeTxManager{},
				&fakeLocalTTSClient{err: tt.err},
				&fakeVoicevoxClient{err: errFake},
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
			uc := NewVoiceUsecase(repo, fakeTxManager{}, tts, tt.voicevox)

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
			uc := NewVoiceUsecase(repo, fakeTxManager{}, tt.tts, tt.voicevox)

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
