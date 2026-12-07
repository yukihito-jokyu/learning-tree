//go:build !windows

package command

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestLocalTTSClient_Plan(t *testing.T) {
	t.Parallel()

	const ssml = "<speak>はじめに。<break time=\"500ms\"/>次へ。</speak>\n"

	tests := []struct {
		name       string
		noLocalTTS bool
		uv         string // speakRecorder の後に続ける台本
		want       string
		wantErr    error
		wantStep   string // 空でなければ、*usecase.StepError の Output に含む文
	}{
		{
			name: "SSML をそのまま一時のファイルに書いて plan を呼び、字下げした JSON の空白を詰めて返す",
			uv: `cat <<'JSON'
{
  "profile": "local-tts-ssml-1.1-subset",
  "warnings": [],
  "events": [
    {"type": "speech", "text": "はじめに。"},
    {"type": "break", "ms": 500}
  ]
}
JSON
`,
			want: `{"profile":"local-tts-ssml-1.1-subset","warnings":[],` +
				`"events":[{"type":"speech","text":"はじめに。"},{"type":"break","ms":500}]}`,
		},
		{
			name:     "plan が失敗すれば、標準エラーの末尾を持つ StepError にする",
			uv:       "echo 'ERROR: unsupported SSML element: <audio>' >&2\nexit 2\n",
			wantStep: "local-tts plan: exit status 2: ERROR: unsupported SSML element: <audio>",
		},
		{
			name:     "答えが JSON でなければ StepError にする",
			uv:       "echo 'not json'\n",
			wantStep: "local-tts plan の答えが JSON でない: not json",
		},
		{
			name:       "local-tts を展開していなければ失敗にする",
			noLocalTTS: true,
			wantErr:    usecase.ErrLocalTTSMissing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := t.TempDir()
			c := newTTSFixture(t, ttsFixture{noLocalTTS: tt.noLocalTTS, uv: speakRecorder(rec) + tt.uv})

			got, err := c.Plan(t.Context(), ssml)

			// 一時のフォルダは、成功しても失敗しても返す前に消す
			checkNoSpeakDir(t, c)

			if !matchPlanErr(err, tt.wantErr, tt.wantStep) {
				t.Fatalf("Plan() error = %v, want %v or StepError containing %q", err, tt.wantErr, tt.wantStep)
			}

			if err != nil {
				return
			}

			if got != tt.want {
				t.Errorf("Plan() = %s, want %s", got, tt.want)
			}

			checkPlanRun(t, c, rec, ssml)
		})
	}
}

// matchPlanErr は、step が空でなければ Output に step を含む *usecase.StepError か、空なら errors.Is(err, want) かを返す。
func matchPlanErr(err, want error, step string) bool {
	if step == "" {
		return errors.Is(err, want)
	}

	s, ok := errors.AsType[*usecase.StepError](err)

	return ok && strings.Contains(s.Output, step)
}

// checkPlanRun は、uv の台本が rec に書き残した引数・SSML・作業のフォルダを確かめる。
func checkPlanRun(t *testing.T, c *LocalTTSClient, rec, ssml string) {
	t.Helper()

	args := strings.Split(strings.TrimSuffix(readRecord(t, rec, "args"), "\n"), "\n")
	want := []string{
		"run",
		"--quiet",
		"--project",
		filepath.Join(c.localTTS, "tools"),
		"local-tts",
		"plan",
		"input.ssml",
	}

	if !reflect.DeepEqual(args, want) {
		t.Errorf("uv の引数 = %q, want %q", args, want)
	}

	if got := readRecord(t, rec, "ssml"); got != ssml {
		t.Errorf("SSML = %q, want %q", got, ssml)
	}

	// 命令は tmp/tts の中の一時のフォルダ（plan-）で動かす
	pwd := strings.TrimSpace(readRecord(t, rec, "pwd"))
	if !strings.HasPrefix(filepath.Base(pwd), "plan-") || filepath.Base(filepath.Dir(pwd)) != filepath.Base(c.workDir) {
		t.Errorf("作業のフォルダ = %s, want %s の中の plan-", pwd, c.workDir)
	}
}
