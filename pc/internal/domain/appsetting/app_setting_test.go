package appsetting_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		key     string
		value   string
		wantErr error
	}{
		{name: "projects_root に絶対パスを渡すと作れる", key: "projects_root", value: absPath(10)},
		{
			// flow:#13/E10
			name:    "projects_root に相対パスを渡すと ErrInvalidValue",
			key:     "projects_root",
			value:   "projects",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "projects_root が空だと ErrInvalidValue",
			key:     "projects_root",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			// flow:#13/E14
			name:  "値がちょうど1000文字の絶対パスなら作れる",
			key:   "projects_root",
			value: absPath(1000),
		},
		{
			// flow:#13/E15
			name:    "値が1001文字なら ErrInvalidValue",
			key:     "projects_root",
			value:   absPath(1001),
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "theme に system を渡すと作れる", key: "theme", value: "system"},
		{name: "theme に light を渡すと作れる", key: "theme", value: "light"},
		{name: "theme に dark を渡すと作れる", key: "theme", value: "dark"},
		{
			name:    "theme に決まった値にない auto を渡すと ErrInvalidValue",
			key:     "theme",
			value:   "auto",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "theme が大文字の Dark だと ErrInvalidValue",
			key:     "theme",
			value:   "Dark",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "theme が空だと ErrInvalidValue",
			key:     "theme",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "default_voice は声の画面の保存だけで書くので ErrInvalidKey",
			key:     "default_voice",
			value:   "omnivoice:my-voice",
			wantErr: appsetting.ErrInvalidKey,
		},
		{
			name:    "voicevox_url は声の画面の保存だけで書くので ErrInvalidKey",
			key:     "voicevox_url",
			value:   "http://localhost:50021",
			wantErr: appsetting.ErrInvalidKey,
		},
		{
			// flow:#13/E16
			name:    "名前が relay_url（設計書にはあるが、まだ受けない名前）なら ErrInvalidKey",
			key:     "relay_url",
			value:   "wss://example.com",
			wantErr: appsetting.ErrInvalidKey,
		},
		{name: "default_model_claude_code にモデルの値を渡すと作れる", key: "default_model_claude_code", value: "haiku"},
		{name: "default_model_codex に空の文字列（指定しない）を渡すと作れる", key: "default_model_codex", value: ""},
		{
			name:    "既定のモデルが1001文字なら ErrInvalidValue",
			key:     "default_model_codex",
			value:   strings.Repeat("a", 1001),
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "default_agent に claude_code を渡すと作れる", key: "default_agent", value: "claude_code"},
		{name: "default_agent に codex を渡すと作れる", key: "default_agent", value: "codex"},
		{
			name:    "default_agent に決まった値にない gemini を渡すと ErrInvalidValue",
			key:     "default_agent",
			value:   "gemini",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "default_agent が空だと ErrInvalidValue",
			key:     "default_agent",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "default_export に mp4 を渡すと作れる", key: "default_export", value: "mp4"},
		{name: "default_export に mp4,pptx を渡すと作れる", key: "default_export", value: "mp4,pptx"},
		{
			name:    "default_export が pptx だけだと ErrInvalidValue",
			key:     "default_export",
			value:   "pptx",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "default_export の並びが pptx,mp4 だと ErrInvalidValue",
			key:     "default_export",
			value:   "pptx,mp4",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "default_export が空だと ErrInvalidValue",
			key:     "default_export",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "auto_advance_queue に 0 を渡すと作れる", key: "auto_advance_queue", value: "0"},
		{name: "auto_advance_queue に 1 を渡すと作れる", key: "auto_advance_queue", value: "1"},
		{
			name:    "auto_advance_queue に 2 を渡すと ErrInvalidValue",
			key:     "auto_advance_queue",
			value:   "2",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			name:    "auto_advance_queue に true を渡すと ErrInvalidValue",
			key:     "auto_advance_queue",
			value:   "true",
			wantErr: appsetting.ErrInvalidValue,
		},
		{name: "add_origin_scene に 0 を渡すと作れる", key: "add_origin_scene", value: "0"},
		{name: "add_origin_scene に 1 を渡すと作れる", key: "add_origin_scene", value: "1"},
		{
			name:    "add_origin_scene が空だと ErrInvalidValue",
			key:     "add_origin_scene",
			value:   "",
			wantErr: appsetting.ErrInvalidValue,
		},
		{
			// flow:#13/E17
			name:    "名前が決まった名前にない foo なら ErrInvalidKey",
			key:     "foo",
			value:   "x",
			wantErr: appsetting.ErrInvalidKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := appsetting.New(tt.key, tt.value)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Key().String() != tt.key || got.Value() != tt.value {
				t.Errorf("New() = (%s, %s), want (%s, %s)", got.Key(), got.Value(), tt.key, tt.value)
			}
		})
	}
}

func TestDefaultModelKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		agent     string
		want      appsetting.Key
		wantAgent bool // 返した名前の設定を ModelAgent で読むと、同じ AI に戻るか
	}{
		{name: "Claude Code の既定のモデルの名前", agent: "claude_code", want: "default_model_claude_code", wantAgent: true},
		{name: "Codex の既定のモデルの名前", agent: "codex", want: "default_model_codex", wantAgent: true},
		{name: "決まった AI でなければ空", agent: "gemini", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := appsetting.DefaultModelKey(tt.agent)
			if got != tt.want {
				t.Fatalf("DefaultModelKey() = %q, want %q", got, tt.want)
			}

			agent, ok := appsetting.Reconstruct(got.String(), "").ModelAgent()
			if ok != tt.wantAgent || (ok && agent != tt.agent) {
				t.Errorf("ModelAgent() = (%q, %v), want (%q, %v)", agent, ok, tt.agent, tt.wantAgent)
			}
		})
	}
}

func TestAutoAdvanceQueue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "保存していなければ続ける", input: "", want: true},
		{name: "1 なら続ける", input: "1", want: true},
		{name: "0 なら1本ごとに止める", input: "0", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := appsetting.AutoAdvanceQueue(tt.input); got != tt.want {
				t.Errorf("AutoAdvanceQueue(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAddOriginScene(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "保存していなければ入れる", input: "", want: true},
		{name: "1 なら入れる", input: "1", want: true},
		{name: "0 なら入れない", input: "0", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := appsetting.AddOriginScene(tt.input); got != tt.want {
				t.Errorf("AddOriginScene(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestNewVoiceSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		engine    string
		voiceName string
		speaker   int64
		wantVoice string
	}{
		{name: "録音から作った声なら、その参照と場所の2つを作る", engine: "omnivoice", voiceName: "my-voice", wantVoice: "omnivoice:my-voice"},
		{name: "VOICEVOX なら、話者の参照と場所の2つを作る", engine: "voicevox", speaker: 8, wantVoice: "voicevox:8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sel, err := voice.NewSelection(tt.engine, tt.voiceName, tt.speaker, "http://localhost:50022")
			if err != nil {
				t.Fatal(err)
			}

			defaultVoice, voicevoxURL := appsetting.NewVoiceSettings(sel)
			if defaultVoice.Key() != appsetting.KeyDefaultVoice || defaultVoice.Value() != tt.wantVoice {
				t.Errorf(
					"default_voice = (%s, %s), want (default_voice, %s)",
					defaultVoice.Key(),
					defaultVoice.Value(),
					tt.wantVoice,
				)
			}

			if voicevoxURL.Key() != appsetting.KeyVoicevoxURL || voicevoxURL.Value() != "http://localhost:50022" {
				t.Errorf("voicevox_url = (%s, %s)", voicevoxURL.Key(), voicevoxURL.Value())
			}
		})
	}
}

// absPath は、ちょうど n 文字の絶対パスを作る。
func absPath(n int) string {
	root := string(filepath.Separator)
	return root + strings.Repeat("あ", n-len([]rune(root)))
}
