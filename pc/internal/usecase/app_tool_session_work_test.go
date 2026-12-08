package usecase

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// 道具の呼出しそのもの（deck_init などの同期の呼出しを含む）をセッションの作業に数え、セッションが終わったら呼出しの ctx を
// 止める。処理役が締め切ると、途中の呼出しが戻りきるまで待ち、その後の呼出しは NOT_RUNNING で断る。
func TestAppToolUsecase_Call_countsSessionWork(t *testing.T) {
	t.Parallel()

	id := request.NewID()
	work := &AppToolWork{}
	end := make(chan struct{})
	started := make(chan struct{})
	decks := &fakeMotionDeckClient{initStarted: started}
	logs := &fakeRequestLogRepository{}
	uc := NewAppToolUsecase(
		fakeAppToolSessionReader{
			session: AppToolSession{RequestID: id, Key: "k", Folder: "/work/v1", Done: end, Work: work},
		},
		AppToolRecords{
			Requests: &fakeRequestQueueRepository{
				requests: []*request.Request{request.Reconstruct(request.Record{ID: id, State: request.StateRunning})},
			},
			Logs: logs,
		},
		AppToolClients{Folders: &fakeFolderClient{}, Decks: decks},
	)
	in := CallAppToolInput{Key: "k", RequestID: id.String(), Tool: "deck_init", Deck: new(""), Title: new("t")}

	returned := make(chan error, 1)

	go func() {
		_, err := uc.Call(t.Context(), in)
		returned <- err
	}()

	<-started
	close(end)
	work.Close()

	// 呼出しは結果をログに残してから数えを外すので、締め切りの待ちの後にはログが残っている
	if got := logs.of(id); len(got) != 1 {
		t.Errorf("締め切りの待ちの後のログ = %v, want 途中の deck_init の呼出しが戻りきって 1 行", got)
	}

	if err := <-returned; !errors.Is(err, errAppToolSessionEnded) {
		t.Errorf("途中の Call() error = %v, want セッションが終わって止まる", err)
	}

	if _, err := uc.Call(t.Context(), in); AppToolErrorCode(err) != AppToolCodeNotRunning {
		t.Errorf("締め切った後の Call() error = %v, want NOT_RUNNING", err)
	}
}

// voice_speak が答えを返した後も中核で続ける合成は、セッションの作業に数える。処理役が締め切ると、合成が片付けを終えて
// 止まりきるまで待つ。
func TestAppToolUsecase_startJob_countsSessionWork(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		tts := &fakeLocalTTSClient{seconds: 1.25, release: make(chan struct{}), cleanup: 2 * time.Second}
		f := newSpeakFixture(t, "voxcpm2:learner", nil, tts, &fakeFolderClient{})
		f.uc.now = time.Now
		work := &AppToolWork{}
		f.uc.sessions = fakeAppToolSessionReader{
			session: AppToolSession{RequestID: f.id, Key: "k", Folder: "/work/v1", Done: f.end, Work: work},
		}
		in := speakInput(f.id, new("あ"), new("a.wav"))

		// 40秒で「作成中」と答えて呼出しは戻るが、合成は続く
		checkSpeakText(t.Context(), t, f.uc, in, "作成中：")

		close(f.end)

		start := time.Now()

		work.Close()

		if waited := time.Since(start); waited != tts.cleanup {
			t.Errorf("締め切りの待ち = %v, want 続けていた合成の片付けの %v", waited, tts.cleanup)
		}

		if stopped := tts.stopped(); len(stopped) != 1 || !errors.Is(stopped[0], errAppToolSessionEnded) {
			t.Errorf("止めた理由 = %v, want [%v]", stopped, errAppToolSessionEnded)
		}
	})
}
