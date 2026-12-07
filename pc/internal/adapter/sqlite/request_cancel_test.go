package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestRequestUsecase_Cancel_records(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		state        string
		wantState    request.State
		wantRevision int64
		// wantVideo は、作成中の動画の行が残るか
		wantVideo bool
		// wantConflict は、取り消せないときの今の状態。取り消せるときは空
		wantConflict string
	}{
		{
			name: "待ちは取り消し済みにし、作成中の動画の行を消して、依頼の動画を NULL にする", state: "waiting",
			wantState: request.StateCanceled, wantRevision: 1,
		},
		{
			name: "失敗は取り消し済みにし、作成中の動画の行を消す", state: "failed",
			wantState: request.StateCanceled, wantRevision: 1,
		},
		{
			name: "作成中は取り消し中にし、動画の行は残す", state: "running",
			wantState: request.StateCanceling, wantRevision: 1, wantVideo: true,
		},
		{
			name: "完了は取り消せず、記録を変えない", state: "done",
			wantState: request.StateDone, wantVideo: true, wantConflict: "done",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
			db := openDBWithForeignKeys(t)
			migrateApp(t, db)

			f := createRootRequest(t, db, "行列", 1, now)
			setRequestState(t, db, f.request.ID(), tt.state)

			in := usecase.CancelRequestInput{RequestID: f.request.ID().String()}
			_, err := newCancelUsecase(db).Cancel(t.Context(), in)
			checkConflict(t, err, tt.wantConflict)
			checkCanceledRecords(
				t,
				db,
				f,
				cancelRecordWant{state: tt.wantState, revision: tt.wantRevision, video: tt.wantVideo},
			)
		})
	}
}

// 設計書の確認「取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす」。取り消しが先にコミットされたら、
// 処理役が取り出したときの版で書く完了は条件付きの更新で弾かれ、取り消し中のまま残る（後で取り消し済みにする）。
func TestRequestRepository_UpdateState_afterCancel(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	repo := NewRequestRepository(db)

	claimed, err := repo.FindByID(t.Context(), f.request.ID())
	if err != nil {
		t.Fatal(err)
	}

	if err = claimed.Start(now); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), claimed); err != nil {
		t.Fatalf("取り出しの UpdateState() error = %v", err)
	}

	in := usecase.CancelRequestInput{RequestID: claimed.ID().String()}
	if _, err = newCancelUsecase(db).Cancel(t.Context(), in); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	if err = claimed.Complete(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), claimed); !errors.Is(err, usecase.ErrRevisionConflict) {
		t.Fatalf("完了の UpdateState() error = %v, want ErrRevisionConflict", err)
	}

	got, err := repo.FindByID(t.Context(), claimed.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != request.StateCanceling || got.Revision() != 2 {
		t.Errorf("依頼 = %s 版 %d, want canceling 版 2", got.State(), got.Revision())
	}
}

func TestVideoRepository_DeleteMaking(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列", 1, now)
	repo := NewVideoRepository(db)

	v, err := repo.FindByID(t.Context(), f.video.ID())
	if err != nil {
		t.Fatal(err)
	}

	if err = v.MarkReady(183000, now); err != nil {
		t.Fatal(err)
	}

	if err = repo.MarkReady(t.Context(), v); err != nil {
		t.Fatal(err)
	}

	// 完了した動画の行は消さない
	if err = repo.DeleteMaking(t.Context(), v.ID()); !errors.Is(err, video.ErrNotFound) {
		t.Fatalf("完了の DeleteMaking() error = %v, want ErrNotFound", err)
	}

	second := createRootRequestIn(t, db, f, "固有値", 2)
	if err = repo.DeleteMaking(t.Context(), second.video.ID()); err != nil {
		t.Fatalf("作成中の DeleteMaking() error = %v", err)
	}

	if _, err = repo.FindByID(t.Context(), second.video.ID()); !errors.Is(err, video.ErrNotFound) {
		t.Errorf("消した後の FindByID() error = %v, want ErrNotFound", err)
	}

	if _, err = repo.FindByID(t.Context(), v.ID()); err != nil {
		t.Errorf("完了の動画の FindByID() error = %v", err)
	}
}

// checkConflict は、err が今の状態 want の StateConflictError か（want が空なら誤りが無いか）を確かめる。
func checkConflict(t *testing.T, err error, want string) {
	t.Helper()

	if want == "" {
		if err != nil {
			t.Fatalf("Cancel() error = %v", err)
		}

		return
	}

	got, ok := errors.AsType[*usecase.StateConflictError](err)
	if !ok || got.CurrentState != want {
		t.Fatalf("Cancel() error = %v, want 今の状態 %s の StateConflictError", err, want)
	}
}

// checkCanceledRecords は、保存した依頼の状態と版と、作成中の動画の行が残ったか（残ったなら依頼が動画を指すか）を確かめる。
// cancelRecordWant は、取り消しの後に保存した依頼の状態と版と、作成中の動画の行が残るか。
type cancelRecordWant struct {
	state    request.State
	revision int64
	video    bool
}

func checkCanceledRecords(t *testing.T, db *sql.DB, f rootRequestFixture, want cancelRecordWant) {
	t.Helper()

	got, err := NewRequestRepository(db).FindByID(t.Context(), f.request.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != want.state || got.Revision() != want.revision {
		t.Errorf("依頼 = %s 版 %d, want %s 版 %d", got.State(), got.Revision(), want.state, want.revision)
	}

	_, findErr := NewVideoRepository(db).FindByID(t.Context(), f.video.ID())

	hasVideo := findErr == nil
	if hasVideo != want.video || (got.VideoID() == "") == want.video {
		t.Errorf("動画の行がある = %v・依頼の動画 = %q, want 動画の行がある %v", hasVideo, got.VideoID(), want.video)
	}
}

// nopFolders は、フォルダを消したことにする。記録とトランザクションだけを確かめるテストで使う。
type nopFolders struct{}

func (nopFolders) CheckWritable(context.Context, string) error { return nil }
func (nopFolders) Create(context.Context, string) error        { return nil }
func (nopFolders) Remove(context.Context, string) error        { return nil }
func (nopFolders) RemoveAll(context.Context, string) error     { return nil }
func (nopFolders) ResolveInside(_ context.Context, folder, rel string) (string, error) {
	return filepath.Join(folder, rel), nil
}

// nopCanceler は、処理役に止めるよう伝える合図を捨てる。
type nopCanceler struct{}

func (nopCanceler) Cancel(request.ID) {}

// newCancelUsecase は、本物の記録とトランザクションで取り消しを行う RequestUsecase を作る。
func newCancelUsecase(db *sql.DB) *usecase.RequestUsecase {
	return usecase.NewRequestUsecase(
		usecase.RequestRecords{
			Requests: NewRequestRepository(db),
			Videos:   NewVideoRepository(db),
			Projects: NewProjectRepository(db),
		},
		NewTxManager(db),
		nopNotifier{},
		usecase.RequestClients{Canceler: nopCanceler{}, Folders: nopFolders{}},
	)
}
