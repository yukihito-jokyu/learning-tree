package voiceregistration_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
)

var now = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

func TestNewSubmission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		voiceName      string
		transcript     string
		consent        bool
		wantName       string
		wantErr        error
		wantTranscript string
	}{
		{
			name: "英数字・-・_ の名前と話した内容を受ける", voiceName: "my_voice-2", transcript: "  こんにちは。 ", consent: true,
			wantName: "my_voice-2", wantTranscript: "こんにちは。",
		},
		{
			name:       "名前は40文字まで受ける",
			voiceName:  strings.Repeat("a", 40),
			transcript: "a",
			consent:    true,
			wantName:   strings.Repeat("a", 40),
		},
		{
			name:       "名前の41文字は断る",
			voiceName:  strings.Repeat("a", 41),
			transcript: "a",
			consent:    true,
			wantErr:    voiceregistration.ErrInvalidName,
		},
		{name: "空の名前は断る", voiceName: "", transcript: "a", consent: true, wantErr: voiceregistration.ErrInvalidName},
		{
			name:       "日本語の名前は断る",
			voiceName:  "わたし",
			transcript: "a",
			consent:    true,
			wantErr:    voiceregistration.ErrInvalidName,
		},
		{
			name:       "空白を含む名前は断る",
			voiceName:  "my voice",
			transcript: "a",
			consent:    true,
			wantErr:    voiceregistration.ErrInvalidName,
		},
		{
			name: "話した内容は500文字まで受ける", voiceName: "v", transcript: strings.Repeat("あ", 500), consent: true,
			wantName: "v",
		},
		{
			name: "話した内容の501文字は断る", voiceName: "v", transcript: strings.Repeat("あ", 501), consent: true,
			wantErr: voiceregistration.ErrInvalidTranscript,
		},
		{
			name:       "空白だけの話した内容は断る",
			voiceName:  "v",
			transcript: " \n ",
			consent:    true,
			wantErr:    voiceregistration.ErrInvalidTranscript,
		},
		{
			name:       "同意が無ければ、ほかより先に断る",
			voiceName:  "",
			transcript: "",
			consent:    false,
			wantErr:    voiceregistration.ErrInvalidConsent,
		},
		{name: "同意の次に名前を確かめる", voiceName: "", transcript: "", consent: true, wantErr: voiceregistration.ErrInvalidName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voiceregistration.NewSubmission(tt.voiceName, tt.transcript, tt.consent)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSubmission() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Name() != tt.wantName {
				t.Errorf("Name() = %q, want %q", got.Name(), tt.wantName)
			}

			checkTranscript(t, got, tt.wantTranscript)
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	sub, err := voiceregistration.NewSubmission("my-voice", "こんにちは。", true)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		engine  voice.Engine
		seconds float64
		wantErr error
	}{
		{name: "VoxCPM2 で5秒ちょうどを受ける", engine: voice.EngineVoxCPM2, seconds: 5},
		{name: "OmniVoice で30秒ちょうどを受ける", engine: voice.EngineOmniVoice, seconds: 30},
		{name: "VOICEVOX では作れない", engine: voice.EngineVoicevox, seconds: 10, wantErr: voice.ErrInvalidSelectionEngine},
		{name: "4.99秒は断る", engine: voice.EngineVoxCPM2, seconds: 4.99, wantErr: voice.ErrInvalidRecording},
		{name: "30.01秒は断る", engine: voice.EngineVoxCPM2, seconds: 30.01, wantErr: voice.ErrInvalidRecording},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := voiceregistration.New(sub, tt.engine, tt.seconds, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			want := voiceregistration.Record{
				ID:               got.ID(),
				Name:             "my-voice",
				Engine:           tt.engine,
				RecordingSeconds: tt.seconds,
				Transcript:       "こんにちは。",
				ConsentText:      voiceregistration.ConsentText,
				ConsentedAt:      now,
				State:            voiceregistration.StateRegistering,
				CreatedAt:        now,
				UpdatedAt:        now,
			}
			if record(got) != want {
				t.Errorf("New() = %+v, want %+v", record(got), want)
			}

			if len(got.ID()) != 36 {
				t.Errorf("ID() = %q, want UUID", got.ID())
			}
		})
	}
}

func TestVoiceRegistration_Complete(t *testing.T) {
	t.Parallel()

	later := now.Add(time.Minute)

	tests := []struct {
		name      string
		state     voiceregistration.State
		wantState voiceregistration.State
		wantErr   error
	}{
		{name: "登録中を登録済みにする", state: voiceregistration.StateRegistering, wantState: voiceregistration.StateRegistered},
		{
			name:    "登録済みからは移れない",
			state:   voiceregistration.StateRegistered,
			wantErr: voiceregistration.ErrInvalidTransition,
		},
		{name: "失敗からは移れない", state: voiceregistration.StateFailed, wantErr: voiceregistration.ErrInvalidTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := voiceregistration.Reconstruct(voiceregistration.Record{State: tt.state, UpdatedAt: now})

			err := r.Complete(later)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Complete() error = %v, want %v", err, tt.wantErr)
			}

			want := voiceregistration.Record{State: tt.wantState, UpdatedAt: later}
			if tt.wantErr != nil {
				want = voiceregistration.Record{State: tt.state, UpdatedAt: now}
			}

			if got := record(r); got != want {
				t.Errorf("Complete() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestVoiceRegistration_Fail(t *testing.T) {
	t.Parallel()

	later := now.Add(time.Minute)

	tests := []struct {
		name       string
		state      voiceregistration.State
		reason     string
		wantReason string
		wantErr    error
	}{
		{
			name:       "理由を残して失敗にする",
			state:      voiceregistration.StateRegistering,
			reason:     " engine not installed \n",
			wantReason: "engine not installed",
		},
		{
			name: "2000文字ちょうどはそのまま残す", state: voiceregistration.StateRegistering,
			reason: strings.Repeat("あ", 2000), wantReason: strings.Repeat("あ", 2000),
		},
		{
			name: "2000文字を超えれば末尾を残す", state: voiceregistration.StateRegistering,
			reason: "先" + strings.Repeat("あ", 1999) + "末", wantReason: strings.Repeat("あ", 1999) + "末",
		},
		{
			name:    "登録済みからは移れない",
			state:   voiceregistration.StateRegistered,
			reason:  "x",
			wantErr: voiceregistration.ErrInvalidTransition,
		},
		{
			name:    "失敗からは移れない",
			state:   voiceregistration.StateFailed,
			reason:  "x",
			wantErr: voiceregistration.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := voiceregistration.Reconstruct(voiceregistration.Record{State: tt.state, UpdatedAt: now})

			err := r.Fail(tt.reason, later)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Fail() error = %v, want %v", err, tt.wantErr)
			}

			want := voiceregistration.Record{
				State:     voiceregistration.StateFailed,
				Error:     tt.wantReason,
				UpdatedAt: later,
			}
			if tt.wantErr != nil {
				want = voiceregistration.Record{State: tt.state, UpdatedAt: now}
			}

			if got := record(r); got != want {
				t.Errorf("Fail() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestVoiceRegistration_Replaceable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		state       voiceregistration.State
		voiceExists bool
		want        bool
	}{
		{name: "失敗の行は消してよい", state: voiceregistration.StateFailed, voiceExists: false, want: true},
		{name: "失敗の行は、同じ名前の声があっても消してよい", state: voiceregistration.StateFailed, voiceExists: true, want: true},
		{name: "声が無くなった登録済みの行は消してよい", state: voiceregistration.StateRegistered, voiceExists: false, want: true},
		{name: "声がある登録済みの行は残す", state: voiceregistration.StateRegistered, voiceExists: true, want: false},
		{name: "登録中の行は残す", state: voiceregistration.StateRegistering, voiceExists: false, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := voiceregistration.Reconstruct(voiceregistration.Record{State: tt.state})
			if got := r.Replaceable(tt.voiceExists); got != tt.want {
				t.Errorf("Replaceable(%v) = %v, want %v", tt.voiceExists, got, tt.want)
			}
		})
	}
}

// record は、比べるために行の値を Record にする。
func record(r *voiceregistration.VoiceRegistration) voiceregistration.Record {
	return voiceregistration.Record{
		ID:               r.ID(),
		Name:             r.Name(),
		Engine:           r.Engine(),
		RecordingSeconds: r.RecordingSeconds(),
		Transcript:       r.Transcript(),
		ConsentText:      r.ConsentText(),
		ConsentedAt:      r.ConsentedAt(),
		State:            r.State(),
		Error:            r.Reason(),
		CreatedAt:        r.CreatedAt(),
		UpdatedAt:        r.UpdatedAt(),
	}
}

// checkTranscript は、want が空でなければ、検査に通った話した内容が want になったことを、作った行で確かめる。
func checkTranscript(t *testing.T, s voiceregistration.Submission, want string) {
	t.Helper()

	if want == "" {
		return
	}

	r, err := voiceregistration.New(s, voice.EngineVoxCPM2, 10, now)
	if err != nil {
		t.Fatal(err)
	}

	if r.Transcript() != want {
		t.Errorf("Transcript() = %q, want %q", r.Transcript(), want)
	}
}
