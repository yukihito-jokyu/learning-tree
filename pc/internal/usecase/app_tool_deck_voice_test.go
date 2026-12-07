package usecase

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// 2つのシーンの SSML（motion-deck の ssml が書く形）。
const (
	introSSML = `<speak><mark name="c0"/><s>こんにちは</s><mark name="c0e"/><break time="350ms"/>` +
		`<mark name="c1"/><s>始めます</s><mark name="c1e"/></speak>`
	endSSML = `<speak><mark name="c0"/><s>終わり</s><mark name="c0e"/></speak>`
)

func TestAppToolUsecase_Call_deckVoice(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	voicevox3 := voice.FromSettings("voicevox:3", voice.DefaultVoicevoxURL)
	learner := voice.FromSettings("voxcpm2:learner", voice.DefaultVoicevoxURL)
	scenes := []DeckSSML{{Scene: "intro", SSML: introSSML}, {Scene: "end", SSML: endSSML}}
	speech3 := TTSSpeech{Engine: "voicevox", Speaker: 3, VoicevoxURL: voice.DefaultVoicevoxURL}

	tests := []struct {
		name       string
		voice      string
		deck       string
		hashes     map[string]string
		resolveErr error
		ssmlErr    error // local-tts の speak の誤り
		lostMarks  []string
		stepErrs   map[string]error
		wantSpoken []spokenSSML
		wantPlaced []DeckNarration
		wantCalls  []string
		wantText   string
		wantCode   string
		wantMsg    string
		wantLog    string
	}{
		{
			name: "全てのシーンの声を依頼の声で作り、印の .json に motion の欄を足して置き、時間軸を作る", voice: "voicevox:3",
			wantSpoken: []spokenSSML{{speech: speech3, ssml: introSSML}, {speech: speech3, ssml: endSSML}},
			wantPlaced: []DeckNarration{
				narrationOf("intro", introSSML, voicevox3, now), narrationOf("end", endSSML, voicevox3, now),
			},
			wantCalls: []string{"ssml /work/v1", "place /work/v1 intro", "place /work/v1 end", "timeline /work/v1"},
			wantText: "ナレーションと時間軸を作った。声を作ったシーンは 2（intro, end）、原稿が変わらず前の声のままのシーンは 0。\n" +
				"ssml の出力：\nssml ok\ntimeline の出力：\ntimeline ok",
			wantLog: "info app_tool deck_voice: ok: ナレーションと時間軸を作った。",
		},
		{
			name: "録音から作った声なら、--voice の名前で読ませ、motion の voice を声の参照にする", voice: "voxcpm2:learner",
			deck: "sub", hashes: map[string]string{"end": voice.NarrationHash(endSSML, learner)},
			wantSpoken: []spokenSSML{{
				speech: TTSSpeech{
					Engine: "voxcpm2", Voice: "learner", Speaker: 3, VoicevoxURL: voice.DefaultVoicevoxURL,
				},
				ssml: introSSML,
			}},
			wantPlaced: []DeckNarration{narrationOf("intro", introSSML, learner, now)},
			wantCalls:  []string{"ssml /work/v1/sub", "place /work/v1/sub intro", "timeline /work/v1/sub"},
			wantText:   "ナレーションと時間軸を作った。声を作ったシーンは 1（intro）、原稿が変わらず前の声のままのシーンは 1。",
		},
		{
			name: "motion.hash が今の原稿と声の値と同じシーンは作り直さず、時間軸だけを作る", voice: "voicevox:3",
			hashes: map[string]string{
				"intro": voice.NarrationHash(introSSML, voicevox3), "end": voice.NarrationHash(endSSML, voicevox3),
			},
			wantCalls: []string{"ssml /work/v1", "timeline /work/v1"},
			wantText:  "ナレーションと時間軸を作った。声を作ったシーンは 0、原稿が変わらず前の声のままのシーンは 2。",
		},
		{
			name: "声を変えたら、原稿が同じでも作り直す", voice: "voicevox:3",
			hashes: map[string]string{
				"intro": voice.NarrationHash(introSSML, learner), "end": voice.NarrationHash(endSSML, voicevox3),
			},
			wantSpoken: []spokenSSML{{speech: speech3, ssml: introSSML}},
			wantPlaced: []DeckNarration{narrationOf("intro", introSSML, voicevox3, now)},
			wantCalls:  []string{"ssml /work/v1", "place /work/v1 intro", "timeline /work/v1"},
			wantText:   "ナレーションと時間軸を作った。声を作ったシーンは 1（intro）",
		},
		{
			name:  "SSML の印が speak の記録に足りなければ、そのシーンを置かずに STEP_FAILED にし、時間軸を作らない",
			voice: "voicevox:3", lostMarks: []string{"c1e"},
			wantSpoken: []spokenSSML{{speech: speech3, ssml: introSSML}},
			wantCalls:  []string{"ssml /work/v1"},
			wantCode:   AppToolCodeStepFailed, wantMsg: "シーン intro の声に、SSML の印 c1e の時刻が無い。",
			wantLog: "warn app_tool deck_voice: STEP_FAILED: ",
		},
		{
			name: "ssml が失敗したら、声を作らずに命令の出力を持つ STEP_FAILED にする", voice: "voicevox:3",
			stepErrs:  map[string]error{"ssml": &StepError{Output: "motion ssml: exit status 1\n英字が残る文"}},
			wantCalls: []string{"ssml /work/v1"},
			wantCode:  AppToolCodeStepFailed, wantMsg: "英字が残る文", wantLog: "warn app_tool deck_voice: STEP_FAILED: ",
		},
		{
			name: "local-tts を使えなければ TTS_NOT_READY にする", voice: "voicevox:3", ssmlErr: ErrLocalTTSMissing,
			wantSpoken: []spokenSSML{{speech: speech3, ssml: introSSML}},
			wantCalls:  []string{"ssml /work/v1"},
			wantCode:   codeTTSNotReady, wantLog: "warn app_tool deck_voice: TTS_NOT_READY: ",
		},
		{
			name: "speak が失敗したら、出力の末尾を持つ STEP_FAILED にする", voice: "voicevox:3",
			ssmlErr:    &StepError{Output: "local-tts speak: exit status 1: VOICEVOX ENGINE に接続できません"},
			wantSpoken: []spokenSSML{{speech: speech3, ssml: introSSML}},
			wantCalls:  []string{"ssml /work/v1"},
			wantCode:   AppToolCodeStepFailed, wantMsg: "VOICEVOX ENGINE に接続できません",
		},
		{
			name: "timeline が失敗したら STEP_FAILED にする", voice: "voicevox:3",
			hashes: map[string]string{
				"intro": voice.NarrationHash(introSSML, voicevox3), "end": voice.NarrationHash(endSSML, voicevox3),
			},
			stepErrs:  map[string]error{"timeline": &StepError{Output: "motion timeline: exit status 1\n印 c0 が無い"}},
			wantCalls: []string{"ssml /work/v1", "timeline /work/v1"},
			wantCode:  AppToolCodeStepFailed, wantMsg: "印 c0 が無い",
		},
		{
			name: "デッキが出力先の外を指せば、何もせずに OUTSIDE_FOLDER にする", voice: "voicevox:3", deck: "../x",
			resolveErr: ErrOutsideFolder,
			wantCode:   AppToolCodeOutsideFolder, wantLog: "warn app_tool deck_voice: OUTSIDE_FOLDER: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &fakeLocalTTSClient{ssmlErr: tt.ssmlErr, lostMarks: tt.lostMarks}
			decks := &fakeMotionDeckClient{
				text: "timeline ok", ssml: scenes, hashes: tt.hashes, stepErrs: tt.stepErrs,
			}
			f := newSpeakFixture(t, tt.voice, nil, tts, &fakeFolderClient{resolveErr: tt.resolveErr})
			f.uc.clients.Decks = decks

			got, err := f.uc.Call(t.Context(), deckVoiceInput(f, tt.deck))

			checkDeckVoice(t, deckVoiceRun{f: f, tts: tts, decks: decks, got: got, err: err}, deckVoiceWant{
				spoken: tt.wantSpoken, placed: tt.wantPlaced, calls: tt.wantCalls,
				text: tt.wantText, code: tt.wantCode, msg: tt.wantMsg, log: tt.wantLog,
			})
		})
	}
}

// TestAppToolUsecase_Call_deckVoiceLogs は、ssml と timeline の出力を命令ごとに依頼のログへ1行ずつ残し、ssml の出力が
// 長くても timeline の行が残ることと、後の命令が失敗しても ssml の行が残ることを確かめる。
func TestAppToolUsecase_Call_deckVoiceLogs(t *testing.T) {
	t.Parallel()

	longSSML := strings.Repeat("シーンの SSML を書いた（長い出力の行）\n", 80)

	tests := []struct {
		name        string
		ssmlOut     string
		ssmlReadErr error
		ssmlErr     error // local-tts の speak の誤り
		stepErrs    map[string]error
		wantLogs    []string // 行ごとの始まり
	}{
		{
			name: "ssml の出力が長くても、timeline の出力を別の行に残し、答えの行は要約だけにする", ssmlOut: longSSML,
			wantLogs: []string{
				"info app_tool deck_voice ssml: シーンの SSML を書いた",
				"info app_tool deck_voice timeline: end: 印を使う（2 個）",
				"info app_tool deck_voice: ok: ナレーションと時間軸を作った。声を作ったシーンは 2（intro, end）、" +
					"原稿が変わらず前の声のままのシーンは 0。",
			},
		},
		{
			name: "timeline が失敗しても、ssml の出力の行は残る", ssmlOut: "2 シーンの SSML を書いた",
			stepErrs: map[string]error{"timeline": &StepError{Output: "motion timeline: exit status 1\ntimeline の誤り"}},
			wantLogs: []string{
				"info app_tool deck_voice ssml: 2 シーンの SSML を書いた",
				"warn app_tool deck_voice: STEP_FAILED: timeline: ",
			},
		},
		{
			name: "speak が失敗しても、ssml の出力の行は残る", ssmlOut: "2 シーンの SSML を書いた",
			ssmlErr: &StepError{Output: "local-tts speak: exit status 1: ERROR"},
			wantLogs: []string{
				"info app_tool deck_voice ssml: 2 シーンの SSML を書いた",
				"warn app_tool deck_voice: STEP_FAILED: speak scene intro: ",
			},
		},
		{
			name: "ssml の後に SSML を読めなくても、ssml の出力の行は残る", ssmlOut: "2 シーンの SSML を書いた",
			ssmlReadErr: &StepError{Output: "SSML のフォルダを読めない: permission denied"},
			wantLogs: []string{
				"info app_tool deck_voice ssml: 2 シーンの SSML を書いた",
				"warn app_tool deck_voice: STEP_FAILED: ssml: ",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			decks := &fakeMotionDeckClient{
				text:        "end: 印を使う（2 個）",
				ssml:        []DeckSSML{{Scene: "intro", SSML: introSSML}, {Scene: "end", SSML: endSSML}},
				ssmlOut:     tt.ssmlOut,
				ssmlReadErr: tt.ssmlReadErr,
				stepErrs:    tt.stepErrs,
			}
			f := newSpeakFixture(t, "voicevox:3", nil, &fakeLocalTTSClient{ssmlErr: tt.ssmlErr}, &fakeFolderClient{})
			f.uc.clients.Decks = decks

			if _, err := f.uc.Call(t.Context(), deckVoiceInput(f, "")); err != nil && len(tt.stepErrs) == 0 &&
				tt.ssmlErr == nil && tt.ssmlReadErr == nil {
				t.Fatalf("Call() error = %v", err)
			}

			checkLogLines(t, f.logs.of(f.id), tt.wantLogs)
		})
	}
}

// TestAppToolUsecase_Call_deckVoiceRunning は、40秒で終わらない deck_voice を中核で続け、作成中はその動画のほかの deck_ の
// 道具と voice_speak を BUSY で断り、呼び直しで結果を1回返すことを、時間を進めずに確かめる。
func TestAppToolUsecase_Call_deckVoiceRunning(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// end なら、作成中を返した後に依頼の実行を終え、作業を止めて結果を捨てる
		end bool
	}{
		{name: "作成中はほかの道具を BUSY で断り、呼び直すと続きを待って結果を返し、その後は断らない"},
		{name: "依頼の実行が終わるか取り消されたら、続けていた作業を止めて結果を捨てる", end: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				tts := &fakeLocalTTSClient{release: make(chan struct{})}
				decks := &fakeMotionDeckClient{text: "ok", ssml: []DeckSSML{{Scene: "end", SSML: endSSML}}}
				f := newSpeakFixture(t, "voicevox:3", nil, tts, &fakeFolderClient{})
				f.uc.clients.Decks = decks
				f.uc.now = time.Now
				in := deckVoiceInput(f, "deck")

				checkSpeakText(t.Context(), t, f.uc, in, "作成中：声を作り始めてから 40 秒たった。中核で続けているので、同じ deck で deck_voice")
				checkBusy(t, f, decks)

				if tt.end {
					checkSpeakEnded(t, f, tts)

					return
				}

				close(tts.release)
				checkSpeakText(t.Context(), t, f.uc, in, "ナレーションと時間軸を作った。声を作ったシーンは 1（end）")

				if _, err := f.uc.Call(t.Context(), deckInput(f, "deck_check", "deck")); err != nil {
					t.Errorf("作り終えた後の deck_check error = %v", err)
				}

				close(f.end)
			})
		})
	}
}

// TestAppToolUsecase_Call_deckVoiceWaitsSpeak は、デッキの中に voice_speak の合成が続いていれば、deck_voice はその片付けが
// 終わってから声を作り始める（同じ場所へ2つの合成を並べて書かない）ことを確かめる。
func TestAppToolUsecase_Call_deckVoiceWaitsSpeak(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{})}
		decks := &fakeMotionDeckClient{text: "ok", ssml: []DeckSSML{{Scene: "end", SSML: endSSML}}}
		f := newSpeakFixture(t, "voicevox:3", nil, tts, &fakeFolderClient{})
		f.uc.clients.Decks = decks
		f.uc.now = time.Now
		speak := speakInput(f.id, new("あ"), new("narration/scenes/end.wav"))

		checkSpeakText(t.Context(), t, f.uc, speak, "作成中：")
		checkSpeakText(t.Context(), t, f.uc, deckVoiceInput(f, ""), "作成中：")

		if calls := decks.called(); len(calls) != 0 {
			t.Errorf("motion-deck の命令 = %q, want voice_speak の合成が終わるまで呼ばない", calls)
		}

		close(tts.release)
		synctest.Wait()

		if got := tts.mostActive(); got != 1 {
			t.Errorf("同時の合成 = %d, want voice_speak を待って 1", got)
		}

		if n := len(tts.spokenSSMLs()); n != 1 {
			t.Errorf("SpeakSSML = %d 回, want voice_speak の後に 1 回", n)
		}

		close(f.end)
	})
}

// checkLogLines は、ログの行が want と同じ数で、それぞれ want の行で始まり、答えの行に命令の出力を重ねていないことを確かめる。
func checkLogLines(t *testing.T, got, want []string) {
	t.Helper()

	for _, l := range got {
		if strings.Contains(l, "の出力：") {
			t.Errorf("答えの行に命令の出力が重なっている: %q", l)
		}
	}

	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = strings.HasPrefix(got[i], want[i])
	}

	if !same {
		t.Errorf("logs = %q, want 始まりが %q", got, want)
	}
}

// checkBusy は、deck_voice の作成中に、同じ依頼の deck_ の道具と voice_speak を、デッキの場所によらず BUSY で断り、
// 命令を呼ばないことを確かめる。
func checkBusy(t *testing.T, f speakFixture, decks *fakeMotionDeckClient) {
	t.Helper()

	before := len(decks.called())

	for _, in := range []CallAppToolInput{
		deckInput(f, "deck_check", "deck"),
		deckInput(f, "deck_check", ""),
		deckInput(f, "deck_check", "other"),
		{Key: "k", RequestID: f.id.String(), Tool: "deck_still", Deck: new("deck")},
		speakInput(f.id, new("あ"), new("deck/narration/try.wav")),
		speakInput(f.id, new("あ"), new("other/try.wav")),
	} {
		if _, err := f.uc.Call(t.Context(), in); AppToolErrorCode(err) != AppToolCodeBusy {
			t.Errorf("作成中の %s %v error = %v, want BUSY", in.Tool, in, err)
		}
	}

	if calls := decks.called(); len(calls) != before {
		t.Errorf("BUSY の後の命令 = %q, want 呼ばない", calls[before:])
	}
}

// deckVoiceRun は、deck_voice を1回呼んだ AppToolUsecase と部品と答え。
type deckVoiceRun struct {
	f     speakFixture
	tts   *fakeLocalTTSClient
	decks *fakeMotionDeckClient
	got   *AppToolOutput
	err   error
}

// deckVoiceWant は、deck_voice の1回の呼出しで期待すること。code が空でなければ誤りのコード、空なら text で始まる答え。
type deckVoiceWant struct {
	spoken []spokenSSML
	placed []DeckNarration
	calls  []string
	text   string
	code   string
	msg    string
	log    string
}

// checkDeckVoice は、speak に渡した声と SSML、置いた声、motion-deck の命令の順、ログ、答えか誤りを確かめる。
func checkDeckVoice(t *testing.T, run deckVoiceRun, want deckVoiceWant) {
	t.Helper()

	checkSpokenSSML(t, run.tts.spokenSSMLs(), want.spoken)

	if got := run.decks.placed; fmt.Sprint(got) != fmt.Sprint(want.placed) {
		t.Errorf("PlaceNarration = %+v, want %+v", got, want.placed)
	}

	if got := run.decks.called(); !slices.Equal(got, want.calls) {
		t.Errorf("motion-deck の命令 = %q, want %q", got, want.calls)
	}

	if l := run.f.logs.of(run.f.id); want.log != "" && (len(l) == 0 || !strings.HasPrefix(l[len(l)-1], want.log)) {
		t.Errorf("logs = %q, want 最後の行が %q で始まる", l, want.log)
	}

	if want.code != "" {
		checkVoicePlanError(t, run.err, want.code, want.msg)

		return
	}

	if run.err != nil {
		t.Fatalf("Call() error = %v", run.err)
	}

	if len(run.got.Content) != 1 || !strings.HasPrefix(run.got.Content[0].Text, want.text) {
		t.Errorf("Call() = %v, want %q で始まる文", run.got.Content, want.text)
	}

	if len(run.f.uc.jobs) != 0 {
		t.Errorf("持っている作業 = %d 件, want 結果を返して 0 件", len(run.f.uc.jobs))
	}
}

// checkSpokenSSML は、SpeakSSML が受けた声と SSML を確かめる。
func checkSpokenSSML(t *testing.T, got, want []spokenSSML) {
	t.Helper()

	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = got[i].speech == want[i].speech && got[i].ssml == want[i].ssml
	}

	if !same {
		t.Errorf("SpeakSSML に渡した声と SSML = %+v, want %+v", got, want)
	}
}

// narrationOf は、偽の speak の結果から置く、シーン scene の声を返す。
func narrationOf(scene, ssml string, sel voice.Selection, now time.Time) DeckNarration {
	return DeckNarration{
		Scene: scene, WAV: "/tts/speak-1/output.wav", Result: []byte(`{"audio_seconds": 1.5}`),
		Motion: NarrationMotion{
			Hash: voice.NarrationHash(
				ssml,
				sel,
			),
			TTS:     "local",
			Voice:   sel.Ref(),
			Engine:  string(sel.Engine()),
			Created: now,
		},
	}
}

func deckVoiceInput(f speakFixture, deck string) CallAppToolInput {
	return deckInput(f, "deck_voice", deck)
}

func deckInput(f speakFixture, tool, deck string) CallAppToolInput {
	return CallAppToolInput{Key: "k", RequestID: f.id.String(), Tool: tool, Deck: &deck}
}
