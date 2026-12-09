package usecase

import (
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestPublicationWorker_AdvanceAllDeleting は、削除中のプロジェクトの公開をやめている途中を進めると、動画を非公開にし終えて
// 公開の情報を消せたら、公開していないにせずにプロジェクトの行を消してフォルダも消すことを確かめる（本体の設計書の「プロジェクトを
// 削除する」。非公開にし終えてから行を消すことは人が決めた（2026-12-09、#259 の質問で答えた））。
func TestPublicationWorker_AdvanceAllDeleting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// hide は run-2 の uploaded0001 を非公開にする依頼の状態
		hide request.State
		// create は run の外の作成の依頼の状態（空なら無い）
		create request.State
		maps   *fakePublicMapClient
		// wantGone は行とフォルダを消したか
		wantGone bool
		// wantRerun は、run を作り直して非公開にする依頼を新しい run で入れ直したか
		wantRerun   bool
		wantErr     bool
		wantNotices []string
	}{
		{
			name: "非公開にする依頼が全て完了し、公開の情報を消せたら、行とフォルダを消す",
			hide: request.StateDone, maps: &fakePublicMapClient{}, wantGone: true,
		},
		{
			name: "非公開にし終えても、作成の依頼が作成中なら行を残す",
			hide: request.StateDone, create: request.StateRunning, maps: &fakePublicMapClient{},
		},
		{
			name: "非公開にし終えても、作成の依頼が取り消し中なら行を残す",
			hide: request.StateDone, create: request.StateCanceling, maps: &fakePublicMapClient{},
		},
		{
			name: "非公開にし終え、作成の依頼が失敗なら、行とフォルダを消す",
			hide: request.StateDone, create: request.StateFailed, maps: &fakePublicMapClient{}, wantGone: true,
		},
		{
			name: "非公開にする依頼が待ちなら、行を残す",
			hide: request.StateWaiting, maps: &fakePublicMapClient{},
		},
		{
			name: "非公開にする依頼が失敗なら、行を残し、作成キューのもう一度を待つ",
			hide: request.StateFailed, maps: &fakePublicMapClient{},
		},
		{
			name: "非公開にする依頼が取り消されたら、新しい run で非公開にする依頼を入れ直す",
			hide: request.StateCanceled, maps: &fakePublicMapClient{}, wantRerun: true,
		},
		{
			name: "取り次ぎ役が鍵が合わないと断れば、行を残してエラーを返し、鍵を作り直すよう知らせる",
			hide: request.StateDone, maps: &fakePublicMapClient{err: errUnauthorized}, wantErr: true,
			wantNotices: []string{unauthorizedNotice("Go")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPublishFixture()
			f.project = deletingCopy(f.project)
			f.prepareStopping(tt.hide, false)

			if tt.create != "" {
				f.addCreate(tt.create)
			}

			w := newStoppingWorker(f, tt.maps, false, false)
			fakes := deleteFakes{
				projects:  &fakeProjectRepository{projects: []*project.Project{f.project}},
				folders:   &fakeFolderClient{},
				deletions: &fakeFolderDeletionRepository{},
			}
			w.records.Projects, w.records.Folders = fakes.projects, fakes.folders
			w.records.FolderDeletions = fakes.deletions

			before := len(f.requests.requests)

			err := w.AdvanceAll(t.Context())
			if (err != nil) != tt.wantErr {
				t.Fatalf("AdvanceAll error = %v, wantErr %v", err, tt.wantErr)
			}

			checkDeleted(t, f, fakes, tt.wantGone)

			if !slices.Equal(f.notifier.notices, tt.wantNotices) {
				t.Errorf("知らせ = %q, want %q", f.notifier.notices, tt.wantNotices)
			}

			checkRerun(t, f, before, tt.wantRerun)
		})
	}
}

// checkDeleted は、wantGone のときだけ、プロジェクトの行とフォルダを消し（後で消すフォルダの行も残さない）、公開が変わったことを
// 知らせたことを確かめる。
func checkDeleted(t *testing.T, f *publishFixture, fakes deleteFakes, wantGone bool) {
	t.Helper()

	projects, folders, deletions := fakes.projects, fakes.folders, fakes.deletions

	if gone := len(projects.projects) == 0; gone != wantGone {
		t.Errorf("行を消した = %v, want %v", gone, wantGone)
	}

	wantRemoved := []string(nil)
	if wantGone {
		wantRemoved = []string{f.project.FolderPath()}
	}

	if !slices.Equal(folders.removedAll, wantRemoved) || len(deletions.deletions) != 0 {
		t.Errorf(
			"消したフォルダ = %v・残った後で消すフォルダ = %d, want %v・0",
			folders.removedAll, len(deletions.deletions), wantRemoved,
		)
	}

	if wantGone != slices.Contains(f.notifier.changed, f.project.ID().String()) {
		t.Errorf("公開の知らせ = %v, want 行を消したときだけ", f.notifier.changed)
	}
}

// deleteFakes は、処理役が削除中のプロジェクトの行とフォルダを消すのに使う記録とつなぎの差し替え。
type deleteFakes struct {
	projects  *fakeProjectRepository
	folders   *fakeFolderClient
	deletions *fakeFolderDeletionRepository
}

// checkRerun は、wantRerun のときだけ、公開を新しい run にして、uploaded0001 を非公開にする依頼をその run で入れ直したことを
// 確かめる。
func checkRerun(t *testing.T, f *publishFixture, before int, wantRerun bool) {
	t.Helper()

	pub := f.publications.find(f.project.ID())
	if pub == nil {
		return
	}

	if rerun := pub.RunID() != "run-2"; rerun != wantRerun || pub.State() != publication.StateStopping {
		t.Fatalf("公開 = 状態 %s・run %s, want stopping・作り直す %v", pub.State(), pub.RunID(), wantRerun)
	}

	want := []youtubeupload.ID(nil)
	if wantRerun {
		want = []youtubeupload.ID{"uploaded0001"}
	}

	checkUnpublishHides(t, f, pub.RunID(), before, want)
}

// deletingCopy は、p を削除中にした写しを返す。
func deletingCopy(p *project.Project) *project.Project {
	c := reconstructCopy(p)
	if err := c.StartDeleting(publishNow); err != nil {
		panic(err)
	}

	return c
}
