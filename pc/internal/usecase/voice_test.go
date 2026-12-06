package usecase

import (
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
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
			uc := NewVoiceUsecase(repo, fakeTxManager{}, tt.tts, tt.voicevox, &fakeRecordingConverter{})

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
				&fakeRecordingConverter{},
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
			uc := NewVoiceUsecase(repo, fakeTxManager{}, tts, tt.voicevox, &fakeRecordingConverter{})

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
				&fakeAppSettingRepository{settings: map[string]string{}},
				fakeTxManager{},
				&fakeLocalTTSClient{err: errFake},
				&fakeVoicevoxClient{err: errFake},
				tt.converter,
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
