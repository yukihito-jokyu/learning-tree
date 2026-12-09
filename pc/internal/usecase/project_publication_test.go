package usecase

import (
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestProjectUsecase_DeletePublication は、プロジェクトの削除の公開の状態の検査と、公開中なら行を消さずに削除中にし、公開を
// やめているにして、限定公開の全てのアップロードを非公開にする依頼を入れることを確かめる（本体の設計書の「プロジェクトを削除する」の
// 許可状態。動画を非公開にし終えてから行を消すことは人が決めた（2026-12-09、#259 の質問で答えた））。
func TestProjectUsecase_DeletePublication(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state publication.State // 空なら公開の設定が無い
		// wantDeleting は削除中にしたか（false なら行をすぐ消す）
		wantDeleting bool
		// wantHidden は、新しく入れた非公開にする依頼の YouTube の動画の ID（入れた順）
		wantHidden []youtubeupload.ID
		// badPath は、行の folder_path をこのプロジェクトのフォルダの形でなくするか
		badPath bool
		wantErr error
	}{
		{name: "公開の設定が無ければすぐ消す"},
		{name: "公開していなければすぐ消す", state: publication.StateUnpublished},
		{
			name:  "公開中なら削除中にし、行を残して、限定公開の全てのアップロードを非公開にする依頼を入れる",
			state: publication.StatePublished, wantDeleting: true,
			wantHidden: []youtubeupload.ID{"gone00000001", "uploaded0001"},
		},
		{
			name:  "公開中でもフォルダの形が違えば、削除中にせず ErrInvalidPath を返す",
			state: publication.StatePublished, badPath: true, wantErr: folderdeletion.ErrInvalidPath,
		},
		{
			name: "準備中なら StateConflictError を返す", state: publication.StatePreparing,
			wantErr: &StateConflictError{CurrentState: "preparing"},
		},
		{
			name: "反映中なら StateConflictError を返す", state: publication.StateUpdating,
			wantErr: &StateConflictError{CurrentState: "updating"},
		},
		{
			name: "公開をやめている（削除中を含む）なら StateConflictError を返す", state: publication.StateStopping,
			wantErr: &StateConflictError{CurrentState: "stopping"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f, failedCreate := newDeletePublicationFixture(tt.state, tt.badPath)
			before := len(f.requests.requests)
			uc, projects := newDeleteUsecase(f)

			out, err := uc.Delete(t.Context(), DeleteProjectInput{ProjectID: f.project.ID().String()})

			checkStateErr(t, err, tt.wantErr)

			if tt.wantErr != nil {
				checkKept(t, projects)
				checkNotStopped(t, f, tt.state, before, failedCreate)

				return
			}

			if out.Deleting != tt.wantDeleting {
				t.Errorf("削除中 = %v, want %v", out.Deleting, tt.wantDeleting)
			}

			if !tt.wantDeleting {
				checkGone(t, projects)

				return
			}

			checkDeleting(t, f, projects, failedCreate)
			checkUnpublishHides(t, f, f.publications.find(f.project.ID()).RunID(), before, tt.wantHidden)
			checkUnpublishWoken(t, f)
		})
	}
}

// checkKept は、断ったときにプロジェクトの行を残し、削除中にもしていないことを確かめる。
func checkKept(t *testing.T, projects *fakeProjectRepository) {
	t.Helper()

	if len(projects.projects) != 1 || projects.projects[0].Deleting() {
		t.Errorf("プロジェクト = %v, want 断ったら何も変えない", projects.projects)
	}
}

// newDeletePublicationFixture は、公開の状態が state（空なら公開の設定が無い）で、前の公開で失敗したまま残った上げる依頼と、
// 作成に失敗した依頼があるプロジェクトの記録を作り、作成に失敗した依頼を返す。badPath なら、行の folder_path をこのプロジェクトの
// フォルダの形でなくする。
func newDeletePublicationFixture(state publication.State, badPath bool) (*publishFixture, *request.Request) {
	f := newPublishFixture()
	f.addGoneAndHiddenUploads()

	if state != "" {
		f.publications.pubs = []*publication.Publication{withPublicationState(f, state, "run-1")}
	}

	f.addRunRequests("run-1", []request.State{request.StateFailed})

	failedCreate := f.addCreate(request.StateFailed)

	if badPath {
		f.project = withFolderPath(f.project, "/r/not-the-id")
	}

	return f, failedCreate
}

// checkNotStopped は、断ったときに、公開の状態も依頼も変えていないことを確かめる。
func checkNotStopped(
	t *testing.T,
	f *publishFixture,
	state publication.State,
	before int,
	failedCreate *request.Request,
) {
	t.Helper()

	if pub := f.publications.find(f.project.ID()); pub.State() != state || pub.RunID() != "run-1" {
		t.Errorf("公開 = 状態 %s・run %q, want 断ったら %s・run-1 のまま", pub.State(), pub.RunID(), state)
	}

	if len(f.requests.requests) != before || failedCreate.State() != request.StateFailed {
		t.Errorf("依頼 = %d 件（作成の失敗 %s）, want 断ったら %d 件・failed のまま", len(f.requests.requests),
			failedCreate.State(), before)
	}
}

// checkGone は、すぐ行を消したことを確かめる。
func checkGone(t *testing.T, projects *fakeProjectRepository) {
	t.Helper()

	if len(projects.projects) != 0 {
		t.Errorf("行が残った = %v, want すぐ消す", projects.projects)
	}
}

// checkDeleting は、行を残して削除中にし、公開を新しい run で公開をやめているにして、前の失敗の依頼（作成の失敗も）を
// 取り消したことを確かめる。
func checkDeleting(t *testing.T, f *publishFixture, projects *fakeProjectRepository, failedCreate *request.Request) {
	t.Helper()

	if len(projects.projects) != 1 || !projects.projects[0].Deleting() {
		t.Fatalf("プロジェクト = %v, want 行を残して削除中にする", projects.projects)
	}

	pub := f.publications.find(f.project.ID())
	if pub.State() != publication.StateStopping || pub.RunID() == "run-1" || pub.RunID() == "" {
		t.Errorf("公開 = 状態 %s・run %q, want stopping・新しい run", pub.State(), pub.RunID())
	}

	canceled := 0

	for _, rr := range f.requests.requests {
		if rr.request.State() == request.StateCanceled {
			canceled++
		}
	}

	if canceled != 2 || failedCreate.State() != request.StateCanceled {
		t.Errorf("取り消した依頼 = %d（作成の失敗 %s）, want 2・canceled", canceled, failedCreate.State())
	}
}

// addCreate は、状態が state の元の動画の作成の依頼を run の外に足す。
func (f *publishFixture) addCreate(state request.State) *request.Request {
	r := request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindRootCreate,
		State: state,
	})
	f.requests.requests = append(f.requests.requests, runRequest{request: r})

	return r
}

// newDeleteUsecase は、f の記録を使う ProjectUsecase と、そのプロジェクトの記録を作る。取り次ぎ役は渡さない（削除は取り次ぎ役を
// 呼ばず、公開の情報は公開の処理役が消す）。
func newDeleteUsecase(f *publishFixture) (*ProjectUsecase, *fakeProjectRepository) {
	projects := &fakeProjectRepository{projects: []*project.Project{f.project}}

	uc := NewProjectUsecase(
		ProjectRecords{
			Projects:        projects,
			FolderDeletions: &fakeFolderDeletionRepository{},
			Videos:          f.videos,
			Requests:        &fakeRequestRepository{},
			Publications:    f.publications,
			PublishRequests: f.requests,
			Uploads:         f.uploads,
		},
		ProjectClients{
			Folders: &fakeFolderClient{}, Queue: f.queue, Publisher: f.publisher, Notifier: f.notifier,
		},
		fakeTxManager{},
	)
	uc.now = func() time.Time { return publishNow }

	return uc, projects
}
