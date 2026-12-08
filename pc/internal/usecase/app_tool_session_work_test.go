package usecase

import (
	"errors"
	"testing"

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
