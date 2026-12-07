package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestAppToolUsecase_Call_voiceSpeak(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		voice        string
		settings     map[string]string
		text         *string
		out          *string
		resolveErr   error
		speakFileErr error
		wantText     string
		wantSpoken   []spokenFile
		wantCode     string
		wantMessage  string // 空でなければ、*StepError の Output に含む文
		wantLog      string
	}{
		{
			name:  "文を依頼の声で出力先の中の WAV にし、相対パス・長さ・エンジン・声の名前を返して、ログにも残す",
			voice: "voxcpm2:learner", text: new("Q&A <入門>"), out: new("voice/./try.wav"),
			wantText: `{"out":"voice/try.wav","seconds":1.25,"engine":"voxcpm2","voice":"learner"}`,
			wantSpoken: []spokenFile{
				{
					speech: TTSSpeech{
						Text:        "Q&A <入門>",
						Engine:      "voxcpm2",
						Voice:       "learner",
						Speaker:     3,
						VoicevoxURL: "http://127.0.0.1:50021",
					},
					path: "/work/v1/voice/try.wav",
				},
			},
			wantLog: `info app_tool voice_speak: ok: {"out":"voice/try.wav"`,
		},
		{
			name:  "VOICEVOX の声なら、設定の場所と話者で読ませ、話者の ID を返す",
			voice: "voicevox:8", settings: map[string]string{"voicevox_url": "http://localhost:50121"},
			text: new("こんにちは"), out: new("a.wav"),
			wantText: `{"out":"a.wav","seconds":1.25,"engine":"voicevox","speaker":8}`,
			wantSpoken: []spokenFile{{
				speech: TTSSpeech{Text: "こんにちは", Engine: "voicevox", Speaker: 8, VoicevoxURL: "http://localhost:50121"},
				path:   "/work/v1/a.wav",
			}},
			wantLog: `info app_tool voice_speak: ok: {"out":"a.wav"`,
		},
		{
			name: "文が空なら読ませずに INVALID_ARGUMENT にする", voice: "voxcpm2:learner", text: new(""), out: new("a.wav"),
			wantCode: AppToolCodeInvalidArgument, wantLog: "warn app_tool voice_speak: INVALID_ARGUMENT: ",
		},
		{
			name: "out が .wav で終わらなければ INVALID_ARGUMENT にする", voice: "voxcpm2:learner",
			text: new("あ"), out: new("a.mp3"),
			wantCode: AppToolCodeInvalidArgument, wantLog: "warn app_tool voice_speak: INVALID_ARGUMENT: ",
		},
		{
			name: "out が出力先の外を指せば、読ませずに OUTSIDE_FOLDER にする", voice: "voxcpm2:learner",
			text: new("あ"), out: new("../a.wav"), resolveErr: ErrOutsideFolder,
			wantCode: AppToolCodeOutsideFolder, wantLog: "warn app_tool voice_speak: OUTSIDE_FOLDER: ",
		},
		{
			name: "local-tts を使えなければ TTS_NOT_READY にする", voice: "voxcpm2:learner",
			text: new("あ"), out: new("a.wav"), speakFileErr: ErrUVMissing,
			wantSpoken: []spokenFile{
				{
					speech: TTSSpeech{
						Text:        "あ",
						Engine:      "voxcpm2",
						Voice:       "learner",
						Speaker:     3,
						VoicevoxURL: "http://127.0.0.1:50021",
					},
					path: "/work/v1/a.wav",
				},
			},
			wantCode: codeTTSNotReady, wantLog: "warn app_tool voice_speak: TTS_NOT_READY: ",
		},
		{
			name: "speak が失敗したら、命令の出力の末尾を持つ STEP_FAILED にする", voice: "voxcpm2:learner",
			text: new("あ"), out: new("a.wav"),
			speakFileErr: &StepError{Output: "local-tts speak: exit status 1: ERROR: model missing"},
			wantSpoken: []spokenFile{
				{
					speech: TTSSpeech{
						Text:        "あ",
						Engine:      "voxcpm2",
						Voice:       "learner",
						Speaker:     3,
						VoicevoxURL: "http://127.0.0.1:50021",
					},
					path: "/work/v1/a.wav",
				},
			},
			wantCode: AppToolCodeStepFailed, wantMessage: "ERROR: model missing",
			wantLog: "warn app_tool voice_speak: STEP_FAILED: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &fakeLocalTTSClient{seconds: 1.25, speakFileErr: tt.speakFileErr}
			f := newSpeakFixture(t, tt.voice, tt.settings, tts, &fakeFolderClient{resolveErr: tt.resolveErr})

			got, err := f.uc.Call(t.Context(), speakInput(f.id, tt.text, tt.out))

			checkSpoken(t, tts.files(), tt.wantSpoken)

			if l := f.logs.of(f.id); len(l) != 1 || !strings.HasPrefix(l[0], tt.wantLog) {
				t.Errorf("logs = %q, want 1 line starting with %q", l, tt.wantLog)
			}

			if tt.wantCode != "" {
				checkVoicePlanError(t, err, tt.wantCode, tt.wantMessage)

				return
			}

			if err != nil {
				t.Fatalf("Call() error = %v", err)
			}

			if fmt.Sprint(got.Content) != fmt.Sprint([]AppToolContent{{Text: tt.wantText}}) {
				t.Errorf("Call() = %v, want %s", got.Content, tt.wantText)
			}
		})
	}
}

// TestAppToolUsecase_Call_voiceSpeakRunning は、40秒で終わらない合成を中核で続け、同じ呼出しの呼び直しで結果を1回返し、
// 依頼の実行が終わったら止めることを、時間を進めずに確かめる。
func TestAppToolUsecase_Call_voiceSpeakRunning(t *testing.T) {
	t.Parallel()

	const done = `{"out":"a.wav","seconds":1.25,"engine":"voxcpm2","voice":"learner"}`

	tests := []struct {
		name string
		// disconnect なら、呼出しの ctx を40秒より前の3秒で止める（道具のサーバーとの接続が切れた）
		disconnect bool
		// end なら、作成中を返した後に依頼の実行を終え、合成を止めて結果を捨てる
		end         bool
		wantRunning string
	}{
		{
			name:        "40秒で終わらなければ作成中を返し、呼び直すと続きを待って結果を1回返し、その後は作り直す",
			wantRunning: "作成中：声を作り始めてから 40 秒たった。",
		},
		{
			name:        "道具のサーバーとの接続が切れても合成は続け、呼び直すと結果を返す",
			disconnect:  true,
			wantRunning: "作成中：声を作り始めてから 3 秒たった。",
		},
		{
			name:        "依頼の実行が終わるか取り消されたら、続けていた合成を止めて結果を捨てる",
			end:         true,
			wantRunning: "作成中：声を作り始めてから 40 秒たった。",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{})}
				f := newSpeakFixture(t, "voxcpm2:learner", nil, tts, &fakeFolderClient{})
				f.uc.now = time.Now
				in := speakInput(f.id, new("あ"), new("a.wav"))

				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()

				if tt.disconnect {
					ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
					defer cancel()
				}

				checkSpeakText(ctx, t, f.uc, in, tt.wantRunning)

				if tt.end {
					checkSpeakEnded(t, f, tts)

					return
				}

				close(tts.release)
				checkSpeakAgain(t, f.uc, tts, in, done)
				close(f.end)
			})
		})
	}
}

// TestAppToolUsecase_Call_voiceSpeakReplace は、同じ場所に違う文が来たら、前の合成を止めて片付けが終わるのを待ってから
// 新しい合成を始め、前の結果を残さないことを確かめる。
func TestAppToolUsecase_Call_voiceSpeakReplace(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{}), cleanup: 2 * time.Second}
		f := newSpeakFixture(t, "voxcpm2:learner", nil, tts, &fakeFolderClient{})
		f.uc.now = time.Now
		first := speakInput(f.id, new("一つ目"), new("a.wav"))
		second := speakInput(f.id, new("二つ目"), new("a.wav"))

		checkSpeakText(t.Context(), t, f.uc, first, "作成中：声を作り始めてから 40 秒たった。")
		checkSpeakText(t.Context(), t, f.uc, second, "作成中：声を作り始めてから 40 秒たった。")

		if stopped := tts.stopped(); len(stopped) != 1 || !errors.Is(stopped[0], errSpeakReplaced) {
			t.Errorf("止めた理由 = %v, want [%v]", stopped, errSpeakReplaced)
		}

		if got := tts.mostActive(); got != 1 {
			t.Errorf("同時の SpeakFile = %d, want 前の片付けを待って 1", got)
		}

		if len(f.uc.jobs) != 1 {
			t.Errorf("持っている作業 = %d 件, want 前の作業を残さず 1 件", len(f.uc.jobs))
		}

		close(tts.release)
		checkSpeakText(t.Context(), t, f.uc, second, `{"out":"a.wav","seconds":1.25`)

		if files := tts.files(); len(files) != 2 || files[1].speech.Text != "二つ目" {
			t.Errorf("SpeakFile = %+v, want 一つ目・二つ目の2回", files)
		}

		close(f.end)
	})
}

// TestAppToolUsecase_Call_voiceSpeakReplaceTwice は、同じ場所に違う文が3回続いても、2つ目が止められて先に終わったときに
// 3つ目が1つ目の片付けを追い越さず、同時の合成が1つだけであることを確かめる。
func TestAppToolUsecase_Call_voiceSpeakReplaceTwice(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{}), cleanup: 2 * time.Second}
		f := newSpeakFixture(t, "voxcpm2:learner", nil, tts, &fakeFolderClient{})
		f.uc.now = time.Now

		// 呼出しはすぐ戻し（道具のサーバーとの接続が切れた）、1つ目の片付け（2秒）の間に3つを続ける
		for _, text := range []string{"一つ目", "二つ目", "三つ目"} {
			ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
			checkSpeakText(ctx, t, f.uc, speakInput(f.id, new(text), new("a.wav")), "作成中：")
			cancel()
		}

		synctest.Wait()

		if got := tts.mostActive(); got != 1 {
			t.Errorf("同時の SpeakFile = %d, want 前の片付けを待って 1", got)
		}

		close(tts.release)
		checkSpeakText(t.Context(), t, f.uc, speakInput(f.id, new("三つ目"), new("a.wav")), `{"out":"a.wav"`)

		if got := tts.mostActive(); got != 1 {
			t.Errorf("同時の SpeakFile = %d, want 1", got)
		}

		close(f.end)
	})
}

// TestAppToolUsecase_Shutdown は、アプリの終了で続けている合成を止め、片付けが終わるまで待つことと、
// 待つ上限を過ぎたら理由を返すことと、その後は新しい合成を始めないことを確かめる。
func TestAppToolUsecase_Shutdown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		limit    time.Duration // Shutdown に渡す ctx の上限
		wantWait time.Duration // Shutdown が戻るまでの時間
		wantErr  error
	}{
		{name: "合成を止め、片付けが終わってから戻る", limit: 5 * time.Second, wantWait: 2 * time.Second},
		{
			name: "上限までに片付けが終わらなければ、待つのをやめて理由を返す", limit: time.Second,
			wantWait: time.Second, wantErr: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{}), cleanup: 2 * time.Second}
				f := newSpeakFixture(t, "voxcpm2:learner", nil, tts, &fakeFolderClient{})
				f.uc.now = time.Now
				in := speakInput(f.id, new("あ"), new("a.wav"))

				checkSpeakText(t.Context(), t, f.uc, in, "作成中：")

				ctx, cancel := context.WithTimeout(t.Context(), tt.limit)
				defer cancel()

				start := time.Now()
				err := f.uc.Shutdown(ctx)

				if waited := time.Since(start); waited != tt.wantWait || !errors.Is(err, tt.wantErr) {
					t.Errorf("Shutdown() = %v after %v, want %v after %v", err, waited, tt.wantErr, tt.wantWait)
				}

				// 上限で待つのをやめても、合成は片付けを終えて止まる
				time.Sleep(tts.cleanup)
				synctest.Wait()

				if stopped := tts.stopped(); len(stopped) != 1 || !errors.Is(stopped[0], errAppToolShutdown) {
					t.Errorf("止めた理由 = %v, want [%v]", stopped, errAppToolShutdown)
				}

				if _, err = f.uc.Call(t.Context(), in); AppToolErrorCode(err) != AppToolCodeNotRunning {
					t.Errorf("終了の後の Call() error = %v, want NOT_RUNNING", err)
				}
			})
		})
	}
}

// checkSpeakEnded は、依頼の実行を終えると、続けていた合成を止めて結果を捨てることを確かめる。
func checkSpeakEnded(t *testing.T, f speakFixture, tts *fakeLocalTTSClient) {
	t.Helper()

	close(f.end)
	synctest.Wait()

	if stopped := tts.stopped(); len(stopped) != 1 || !errors.Is(stopped[0], errAppToolSessionEnded) {
		t.Errorf("止めた理由 = %v, want [%v]", stopped, errAppToolSessionEnded)
	}

	if len(f.uc.jobs) != 0 {
		t.Errorf("続けている合成 = %d 件, want 結果を捨てて 0 件", len(f.uc.jobs))
	}
}

// checkSpeakAgain は、合成が終わった後の呼び直しが新しく読ませずに結果を返し、その次の呼出しは作り直すことを確かめる。
func checkSpeakAgain(t *testing.T, uc *AppToolUsecase, tts *fakeLocalTTSClient, in CallAppToolInput, want string) {
	t.Helper()

	checkSpeakText(t.Context(), t, uc, in, want)

	if n := len(tts.files()); n != 1 {
		t.Errorf("SpeakFile = %d 回, want 1 回", n)
	}

	checkSpeakText(t.Context(), t, uc, in, want)

	if n := len(tts.files()); n != 2 {
		t.Errorf("SpeakFile = %d 回, want 作り直して 2 回", n)
	}
}

// checkSpoken は、SpeakFile が受けた声と場所を確かめる。
func checkSpoken(t *testing.T, got, want []spokenFile) {
	t.Helper()

	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = got[i].speech == want[i].speech && got[i].path == want[i].path
	}

	if !same {
		t.Errorf("SpeakFile に渡した声と場所 = %+v, want %+v", got, want)
	}
}

// checkSpeakText は、voice_speak を呼び、答えの文が want で始まることを確かめる。
func checkSpeakText(ctx context.Context, t *testing.T, uc *AppToolUsecase, in CallAppToolInput, want string) {
	t.Helper()

	got, err := uc.Call(ctx, in)
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}

	if len(got.Content) != 1 || !strings.HasPrefix(got.Content[0].Text, want) {
		t.Errorf("Call() = %v, want %s で始まる文", got.Content, want)
	}
}

// speakFixture は、voice_speak を呼ぶ AppToolUsecase と、そのログ・依頼の ID・閉じると依頼の実行が終わる end。
type speakFixture struct {
	uc   *AppToolUsecase
	logs *fakeRequestLogRepository
	id   request.ID
	end  chan struct{}
}

// newSpeakFixture は、作成中の依頼1つと、出力先 /work/v1 と end を持つセッションで AppToolUsecase を作る。
// end はテストの終わりに閉じていなければ閉じる。
func newSpeakFixture(
	t *testing.T,
	ref string,
	settings map[string]string,
	tts *fakeLocalTTSClient,
	folders *fakeFolderClient,
) speakFixture {
	t.Helper()

	uc, logs, id := newVoiceListUsecase(
		ref, nil, &fakeAppSettingRepository{settings: settings}, AppToolClients{TTS: tts, Folders: folders},
	)

	end := make(chan struct{})
	uc.sessions = fakeAppToolSessionReader{
		session: AppToolSession{RequestID: id, Key: "k", Folder: "/work/v1", Done: end},
	}

	t.Cleanup(func() {
		select {
		case <-end:
		default:
			close(end)
		}
	})

	return speakFixture{uc: uc, logs: logs, id: id, end: end}
}

func speakInput(id request.ID, text, out *string) CallAppToolInput {
	return CallAppToolInput{Key: "k", RequestID: id.String(), Tool: "voice_speak", Text: text, Out: out}
}
