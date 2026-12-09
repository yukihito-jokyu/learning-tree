package usecase

import (
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
)

// TestProjectUsecase_DeletePublication は、プロジェクトの削除の公開の状態の検査と、公開中なら取り次ぎ役の公開の情報を
// 先に消すこと（本体の設計書の「プロジェクトを削除する」の許可状態）を確かめる。
func TestProjectUsecase_DeletePublication(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		state       publication.State // 空なら公開の設定が無い
		mapErr      error
		noRelay     bool // 取り次ぎ役をまだ配備していない
		deleteStale int  // 取り次ぎ役が削除に STALE を返す回数
		bump        bool // 公開の情報を消している間に、ほかの流れが公開の情報の版を進める
		wantDeleted []int64
		wantRowGone bool
		wantErr     error
	}{
		{name: "公開の設定が無ければ消す", wantRowGone: true},
		{name: "公開していなければ取り次ぎ役を呼ばずに消す", state: publication.StateUnpublished, wantRowGone: true},
		{
			name: "公開中なら次の版で公開の情報を消してから消す", state: publication.StatePublished,
			wantDeleted: []int64{4}, wantRowGone: true,
		},
		{
			name: "公開の情報を消せなければ ErrRelayFailed を返し、何も消さない", state: publication.StatePublished,
			mapErr: errFake, wantErr: ErrRelayFailed,
		},
		{
			name: "削除に STALE が返れば、取り次ぎ役が受ける最大の版で消し直してから消す", state: publication.StatePublished,
			deleteStale: 1, wantDeleted: []int64{4, maxPublicMapRevision}, wantRowGone: true,
		},
		{
			name: "最大の版でも STALE なら ErrRelayFailed を返し、何も消さない", state: publication.StatePublished,
			deleteStale: 2, wantDeleted: []int64{4, maxPublicMapRevision}, wantErr: ErrRelayFailed,
		},
		{
			name:  "消している間に公開の情報の版が変われば StateConflictError を返し、行を消さない",
			state: publication.StatePublished, bump: true, wantDeleted: []int64{4},
			wantErr: &StateConflictError{CurrentState: "published"},
		},
		{
			name: "取り次ぎ役の資格情報が無ければ ErrRelayFailed を返し、何も消さない", state: publication.StatePublished,
			noRelay: true, wantErr: ErrRelayFailed,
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
			name: "公開をやめているなら StateConflictError を返す", state: publication.StateStopping,
			wantErr: &StateConflictError{CurrentState: "stopping"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			id := project.NewID()
			projects := &fakeProjectRepository{projects: []*project.Project{reconstructProject(id, "線形代数", base, base)}}
			maps := &fakePublicMapClient{err: tt.mapErr, deleteStale: tt.deleteStale}
			uc, pubs := newDeleteUsecase(id, projects, tt.state, maps, tt.noRelay)

			if tt.bump {
				maps.onDelete = func() { pubs.pubs[0] = publishedAt(id, 5) }
			}

			err := uc.Delete(t.Context(), DeleteProjectInput{ProjectID: id.String()})

			checkStateErr(t, err, tt.wantErr)

			if !slices.Equal(maps.deleted, tt.wantDeleted) {
				t.Errorf("DeleteMap の revision = %v, want %v", maps.deleted, tt.wantDeleted)
			}

			if gone := len(projects.projects) == 0; gone != tt.wantRowGone {
				t.Errorf("行が消えた = %v, want %v", gone, tt.wantRowGone)
			}
		})
	}
}

// publishedAt は、プロジェクト id の、版 revision の公開中の公開を作る。
func publishedAt(id project.ID, revision int64) *publication.Publication {
	return publication.Reconstruct(publication.Record{
		ProjectID: id, State: publication.StatePublished, Scope: publication.ScopeAll, Viewer: publication.ViewerLink,
		Slug: "abcdefghijkl", MapRevision: revision,
	})
}

// newDeleteUsecase は、プロジェクト id の公開を state で置いた（空なら置かない）ProjectUsecase と公開の記録を作る。
// noRelay なら取り次ぎ役の資格情報を置かない。
func newDeleteUsecase(
	id project.ID, projects *fakeProjectRepository, state publication.State, maps *fakePublicMapClient, noRelay bool,
) (*ProjectUsecase, *fakePublicationRepository) {
	pubs := &fakePublicationRepository{}
	if state != "" {
		pubs.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
			ProjectID: id, State: state, Scope: publication.ScopeAll, Viewer: publication.ViewerLink,
			Slug: "abcdefghijkl", MapRevision: 3,
		})}
	}

	relay := &fakeRelayCredentials{current: testRelayCredential}
	if noRelay {
		relay.current = nil
	}

	return NewProjectUsecase(
		ProjectRecords{
			Projects:        projects,
			FolderDeletions: &fakeFolderDeletionRepository{},
			Requests:        &fakeRequestRepository{},
			Publications:    pubs,
		},
		ProjectClients{Folders: &fakeFolderClient{}, Relay: ProjectRelay{Maps: maps, Credentials: relay}},
		fakeTxManager{},
	), pubs
}
