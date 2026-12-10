//go:build !windows

package command

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestLocalTTSClient_AddVoice(t *testing.T) {
	t.Parallel()

	addition := usecase.TTSVoiceAddition{
		Name:       "-my_voice",
		Transcript: "今日は新しいプロジェクトの進め方についてお話しします。",
		Engine:     "omnivoice",
		WAV:        []byte("RIFF-recording"),
	}

	tests := []struct {
		name        string
		noLocalTTS  bool
		uv          string // addRecorder の後に続ける台本
		timeout     time.Duration
		want        string
		wantErr     error
		wantReason  string // *usecase.VoiceAddError の理由に含む文
		wantRecords bool
	}{
		{
			name:        "録音と話した内容を一時のフォルダに書いて voice add を呼び、確認の文を返す",
			uv:          "mkdir -p outputs && printf 'RIFF-sample' > 'outputs/voice--my_voice.wav'\n",
			want:        "RIFF-sample",
			wantRecords: true,
		},
		{
			name:        "voice add が0以外で終われば、出力の末尾を理由にする",
			uv:          "echo 'loading'\necho 'ERROR: engine omnivoice is not installed' >&2\nexit 3\n",
			wantErr:     &usecase.VoiceAddError{},
			wantReason:  "ERROR: engine omnivoice is not installed",
			wantRecords: true,
		},
		{
			name:        "出力を残さずに0以外で終われば、英語の誤りの文でなく終了値の分かる文を理由にする",
			uv:          "exit 1\n",
			wantErr:     &usecase.VoiceAddError{},
			wantReason:  "local-tts が理由を出さずに終わりました（終了値 1）。",
			wantRecords: true,
		},
		{
			name:        "確認の文が無ければ、そのことを理由にする",
			uv:          "echo 'done'\n",
			wantErr:     &usecase.VoiceAddError{},
			wantReason:  addNoSampleText + "\ndone",
			wantRecords: true,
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
			c := newTTSFixture(t, ttsFixture{noLocalTTS: tt.noLocalTTS, uv: addRecorder(rec) + tt.uv})

			got, err := c.AddVoice(t.Context(), addition)
			checkAddErr(t, err, tt.wantErr, tt.wantReason)

			// 一時のフォルダは、成功しても失敗しても返す前に消す
			checkNoSpeakDir(t, c)

			if tt.wantRecords {
				checkAddRun(t, c, rec, addition)
			}

			if err == nil && string(got) != tt.want {
				t.Errorf("AddVoice() = %q, want %q", got, tt.want)
			}
		})
	}
}

// voice add が打ち切りか取り消しで止まったら、子と孫のプロセスを止め、一時のフォルダを消す。
func TestLocalTTSClient_AddVoice_Stop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		cancel bool // true なら呼び手が取り消す。false なら addTimeout で打ち切る
		// addTimeout は、テストで短くした voice add の上限。取り消しの場合も置き、子が番号を書かないときに止まらずに落ちるようにする
		addTimeout time.Duration
		wantErr    error
		wantReason string
	}{
		{
			name:       "10分の上限で打ち切れば、打ち切ったことを理由にする",
			addTimeout: 5 * time.Second,
			wantErr:    &usecase.VoiceAddError{},
			wantReason: addTimeoutText,
		},
		{name: "呼び手が取り消せば、取り消しの誤りにする", cancel: true, addTimeout: 30 * time.Second, wantErr: context.Canceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := t.TempDir()
			// 孫のプロセスを起こしてその番号を残し、子も止まらずに待つ
			script := addRecorder(rec) + "sleep 300 &\necho $! > '" + rec + "/grandchild'\necho $$ > '" + rec +
				"/child'\necho started\nwait\n"
			c := newTTSFixture(t, ttsFixture{uv: script})

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			c.addTimeout = tt.addTimeout

			child := filepath.Join(rec, "child")
			if tt.cancel {
				cancelWhenExists(ctx, child, cancel)
			}

			_, err := c.AddVoice(
				ctx,
				usecase.TTSVoiceAddition{Name: "v", Transcript: "a", Engine: "voxcpm2", WAV: []byte("x")},
			)
			checkChildStarted(t, child, c.addTimeout)
			checkAddErr(t, err, tt.wantErr, tt.wantReason)
			checkNoSpeakDir(t, c)

			for _, name := range []string{"child", "grandchild"} {
				checkStopped(t, readRecord(t, rec, name))
			}
		})
	}
}

// checkAddErr は、err が want か、want が *usecase.VoiceAddError なら reason を含む理由の VoiceAddError かを確かめる。
func checkAddErr(t *testing.T, err, want error, reason string) {
	t.Helper()

	if _, ok := errors.AsType[*usecase.VoiceAddError](want); ok {
		failed, isFailed := errors.AsType[*usecase.VoiceAddError](err)
		if !isFailed || !strings.Contains(failed.Reason, reason) {
			t.Fatalf("AddVoice() error = %v, want VoiceAddError %q", err, reason)
		}

		return
	}

	if !errors.Is(err, want) {
		t.Fatalf("AddVoice() error = %v, want %v", err, want)
	}
}

// checkAddRun は、uv の台本が rec に書き残した引数・録音・話した内容・NO_PROXY・作業のフォルダを確かめる。
func checkAddRun(t *testing.T, c *LocalTTSClient, rec string, addition usecase.TTSVoiceAddition) {
	t.Helper()

	args := strings.Split(strings.TrimSuffix(readRecord(t, rec, "args"), "\n"), "\n")

	want := []string{
		"run", "--quiet", "--project", filepath.Join(c.localTTS, "tools"), "local-tts",
		"voice", "add", "--text-file", "transcript.txt", "--no-preview", "--engine", addition.Engine,
		"--", addition.Name, "recording.wav",
	}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("uv の引数 = %q, want %q", args, want)
	}

	if got := readRecord(t, rec, "recording"); got != string(addition.WAV) {
		t.Errorf("録音 = %q, want %q", got, addition.WAV)
	}

	if got := readRecord(t, rec, "transcript"); got != addition.Transcript {
		t.Errorf("話した内容 = %q, want %q", got, addition.Transcript)
	}

	if got := readRecord(t, rec, "noproxy"); got != "127.0.0.1,localhost" {
		t.Errorf("NO_PROXY = %q, want 127.0.0.1,localhost", got)
	}

	pwd := strings.TrimSpace(readRecord(t, rec, "pwd"))

	parent, err := filepath.EvalSymlinks(filepath.Dir(pwd))
	if err != nil {
		t.Fatal(err)
	}

	workDir, err := filepath.EvalSymlinks(c.workDir)
	if err != nil {
		t.Fatal(err)
	}

	if parent != workDir || !strings.HasPrefix(filepath.Base(pwd), "voice-add-") {
		t.Errorf("作業のフォルダ = %s, want %s の中", pwd, workDir)
	}
}

// checkStopped は、番号 pid のプロセスが止まったことを確かめる。親が止まって引き取られるまで少し待つ。
func checkStopped(t *testing.T, pid string) {
	t.Helper()

	n, err := strconv.Atoi(strings.TrimSpace(pid))
	if err != nil {
		t.Fatalf("プロセスの番号を読めない: %q", pid)
	}

	for range 50 {
		if errors.Is(syscall.Kill(n, 0), syscall.ESRCH) {
			return
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Errorf("プロセス %d が止まっていない", n)

	if err := syscall.Kill(n, syscall.SIGKILL); err != nil {
		t.Logf("残ったプロセス %d を止められない: %v", n, err)
	}
}

// checkChildStarted は、uv の台本が子の番号を child に書いたかを確かめる。書かないまま上限で打ち切ったら、分かる文で落ちる。
func checkChildStarted(t *testing.T, child string, limit time.Duration) {
	t.Helper()

	if _, err := os.Stat(child); err != nil {
		t.Fatalf("uv の台本が子の番号を書かないまま、%v の上限で打ち切った", limit)
	}
}

// cancelWhenExists は、path ができたら cancel を呼ぶ。ctx が先に止まったら待つのをやめる。
// テストが先に終わったら defer の cancel で ctx が止まる（テストが終わった後に t を使うと、テストの実行ファイルごと落ちるので t を使わない）。
func cancelWhenExists(ctx context.Context, path string, cancel func()) {
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(path); err == nil {
				cancel()

				return
			}

			time.Sleep(50 * time.Millisecond)
		}
	}()
}

// addRecorder は、uv の台本が受けた引数・録音・話した内容・NO_PROXY・作業のフォルダを rec のフォルダに書き残す sh の行。
func addRecorder(rec string) string {
	return `printf '%s\n' "$@" > '` + rec + `/args'
cat recording.wav > '` + rec + `/recording'
cat transcript.txt > '` + rec + `/transcript'
printf '%s' "$NO_PROXY" > '` + rec + `/noproxy'
pwd > '` + rec + `/pwd'
`
}
