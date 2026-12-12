package usecase

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// TestAppToolUsecase_Call_voiceUnready は、声の道具が TTS_NOT_READY を返すとセッションに残り、その後に deck_voice で
// 声を作れると下り、作れた後はほかの声の道具の TTS_NOT_READY では残らないことを確かめる（作成の処理役は、作り終えたときに残っていれば依頼を失敗にする。#311）。
func TestAppToolUsecase_Call_voiceUnready(t *testing.T) {
	t.Parallel()

	// voiceCall は、道具の呼出し1つと、そのときの local-tts の答え。
	type voiceCall struct {
		tool      string
		statusErr error // doctor（voice_list）の誤り
		speakErr  error // speak（voice_speak・deck_voice）の誤り
	}

	notReady := ErrLocalTTSMissing
	stepFailed := &StepError{Output: "local-tts speak: exit status 1: ERROR"}

	tests := []struct {
		name        string
		calls       []voiceCall
		wantUnready bool
	}{
		{
			name:        "voice_list が TTS_NOT_READY を返したら残る",
			calls:       []voiceCall{{tool: "voice_list", statusErr: errors.New("local-tts doctor: exit status 2")}},
			wantUnready: true,
		},
		{
			name:        "deck_voice が TTS_NOT_READY を返したら残る",
			calls:       []voiceCall{{tool: "deck_voice", speakErr: notReady}},
			wantUnready: true,
		},
		{
			name:        "voice_speak が TTS_NOT_READY を返したら残る",
			calls:       []voiceCall{{tool: "voice_speak", speakErr: notReady}},
			wantUnready: true,
		},
		{
			name: "TTS_NOT_READY の後に deck_voice で声を作れたら下りる",
			calls: []voiceCall{
				{tool: "voice_list", statusErr: errors.New("local-tts doctor: exit status 2")}, {tool: "deck_voice"},
			},
			wantUnready: false,
		},
		{
			name:        "deck_voice で声を作った後に voice_speak が TTS_NOT_READY を返しても、声はあるので残らない",
			calls:       []voiceCall{{tool: "deck_voice"}, {tool: "voice_speak", speakErr: notReady}},
			wantUnready: false,
		},
		{
			name: "deck_voice で声を作った後に voice_list が TTS_NOT_READY を返しても残らない",
			calls: []voiceCall{
				{tool: "deck_voice"}, {tool: "voice_list", statusErr: errors.New("local-tts doctor: exit status 2")},
			},
			wantUnready: false,
		},
		{
			name:        "deck_voice で声を作った後に、deck_voice が TTS_NOT_READY を返したら残る",
			calls:       []voiceCall{{tool: "deck_voice"}, {tool: "deck_voice", speakErr: notReady}},
			wantUnready: true,
		},
		{
			name:        "TTS_NOT_READY でない失敗（STEP_FAILED）では残らない",
			calls:       []voiceCall{{tool: "deck_voice", speakErr: stepFailed}},
			wantUnready: false,
		},
		{
			name:        "声の道具を呼ばなければ残らない",
			calls:       []voiceCall{{tool: "deck_check"}},
			wantUnready: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &fakeLocalTTSClient{status: &LocalTTSStatus{}}
			f := newSpeakFixture(t, "voicevox:3", nil, tts, &fakeFolderClient{})
			f.uc.clients.Decks = &fakeMotionDeckClient{
				text: "timeline ok", ssml: []DeckSSML{{Scene: "intro", SSML: introSSML}},
			}

			v := &AppToolVoice{}
			sess := f.uc.sessions.AppToolSession()
			sess.Voice = v
			f.uc.sessions = fakeAppToolSessionReader{session: sess}

			for _, c := range tt.calls {
				tts.err, tts.ssmlErr, tts.speakFileErr = c.statusErr, c.speakErr, c.speakErr

				in := deckInput(f, c.tool, "")
				if c.tool == "voice_speak" {
					text, out := "こんにちは", "a.wav"
					in = speakInput(f.id, &text, &out)
				}

				//nolint:errcheck // 道具の答えではなく、セッションに残った声の結果を確かめる
				_, _ = f.uc.Call(t.Context(), in)
			}

			if got := v.Unready(); got != tt.wantUnready {
				t.Errorf("Unready() = %v, want %v", got, tt.wantUnready)
			}
		})
	}
}

// TestAppToolUsecase_Call_deckVoiceUnreadyLater は、deck_voice が「作成中」を返した後に中核の作業が終わったときも、作成の AI が
// 呼び直さないまま、作業の終わりで声の結果がセッションに残ることを確かめる（作成の AI が作り終える前に終わった場合）。
func TestAppToolUsecase_Call_deckVoiceUnreadyLater(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		unready     bool  // 呼ぶ前に、ほかの声の道具が TTS_NOT_READY を返していたか
		speakErr    error // 作業の中の speak の誤り
		wantUnready bool
	}{
		{name: "作成中の後に TTS_NOT_READY で終われば残る", speakErr: ErrLocalTTSMissing, wantUnready: true},
		{name: "作成中の後に声を作れれば、前の TTS_NOT_READY が下りる", unready: true, wantUnready: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				tts := &fakeLocalTTSClient{release: make(chan struct{}), ssmlErr: tt.speakErr}
				f := newSpeakFixture(t, "voicevox:3", nil, tts, &fakeFolderClient{})
				f.uc.clients.Decks = &fakeMotionDeckClient{text: "ok", ssml: []DeckSSML{{Scene: "end", SSML: endSSML}}}
				f.uc.now = time.Now

				v := &AppToolVoice{}
				if tt.unready {
					v.markUnready()
				}

				sess := f.uc.sessions.AppToolSession()
				sess.Voice = v
				f.uc.sessions = fakeAppToolSessionReader{session: sess}

				checkSpeakText(t.Context(), t, f.uc, deckVoiceInput(f, "deck"), "作成中：")

				close(tts.release)
				synctest.Wait()

				if got := v.Unready(); got != tt.wantUnready {
					t.Errorf("Unready() = %v, want %v", got, tt.wantUnready)
				}

				close(f.end)
			})
		})
	}
}
