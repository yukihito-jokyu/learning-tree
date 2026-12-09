package sqlite

import (
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// 公開をやめるときに、プロジェクトの YouTube の続きの依頼を run を問わずに読み、選んだ依頼を新しい run に移し、run の依頼を
// 状態を問わずに読めることを確かめる。動画を持たない非公開にする依頼（動画の行が消えたアップロード）も読む。
func TestRequestRepository_Unpublish(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewRequestRepository(db)

	upload, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 1}, base)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.CreateInRun(t.Context(), upload, "run-1"); err != nil {
		t.Fatal(err)
	}

	// 位置 3 の題を変える依頼（run-1）と位置 4 の非公開にする依頼（run の外）
	createYouTubeUpdates(t, repo, v, base)

	gone, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: v.ProjectID(), QueuePosition: 5,
		Change: request.YouTubeChange{YouTubeVideoID: "gone0000001", Privacy: youtubeupload.PrivacyPrivate},
	}, base)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.CreateInRun(t.Context(), gone, "run-1"); err != nil {
		t.Fatal(err)
	}

	open, err := repo.ListOpenYouTubeByProject(t.Context(), v.ProjectID())
	if err != nil || len(open) != 4 || open[0].ID() != upload.ID() || open[3].ID() != gone.ID() {
		t.Fatalf("ListOpenYouTubeByProject() = %d本, %v, want 待ちの並びの順に4本", len(open), err)
	}

	other, err := repo.ListOpenYouTubeByProject(t.Context(), project.NewID())
	if err != nil || len(other) != 0 {
		t.Errorf("ListOpenYouTubeByProject(ほかのプロジェクト) = %d本, %v, want 0本", len(other), err)
	}

	// 失敗のまま残った依頼は続きの依頼として読み、完了したものは読まない
	if err = upload.Cancel(base); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), upload); err != nil {
		t.Fatal(err)
	}

	if err = repo.AdoptRequests(t.Context(), "run-2", []request.ID{open[2].ID(), gone.ID()}); err != nil {
		t.Fatalf("AdoptRequests() error = %v", err)
	}

	checkRunRequests(t, repo, "run-1", []request.ID{upload.ID(), open[1].ID()})
	checkRunRequests(t, repo, "run-2", []request.ID{open[2].ID(), gone.ID()})

	if left, leftErr := repo.ListOpenYouTubeByProject(t.Context(), v.ProjectID()); leftErr != nil || len(left) != 3 {
		t.Errorf("取り消した後の ListOpenYouTubeByProject() = %d本, %v, want 3本", len(left), leftErr)
	}
}

// プロジェクトの限定公開のままの行だけを、今の行でないものと動画の行が無いものも含めて ID の順に返す。
func TestYouTubeUploadRepository_ListUnlistedByProject(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewYouTubeUploadRepository(db)

	row := func(id youtubeupload.ID, projectID project.ID, privacy youtubeupload.Privacy) *youtubeupload.YouTubeUpload {
		return youtubeupload.Reconstruct(youtubeupload.Record{
			ID: id, VideoID: v.ID(), ProjectID: projectID, ContentRevision: 1, Privacy: privacy, Current: true,
			UploadedAt: base,
		})
	}

	gone := youtubeupload.Reconstruct(youtubeupload.Record{
		ID: "c-gone", VideoID: "00000000-0000-4000-8000-000000000001", ProjectID: v.ProjectID(), ContentRevision: 1,
		Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: base,
	})

	for _, u := range []*youtubeupload.YouTubeUpload{
		row("b-old", v.ProjectID(), youtubeupload.PrivacyUnlisted),
		row("a-new", v.ProjectID(), youtubeupload.PrivacyUnlisted),
		row("d-hidden", v.ProjectID(), youtubeupload.PrivacyPrivate),
		row("e-other", project.NewID(), youtubeupload.PrivacyUnlisted),
		gone,
	} {
		if err := repo.Create(t.Context(), u); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	got, err := repo.ListUnlistedByProject(t.Context(), v.ProjectID())
	if err != nil {
		t.Fatalf("ListUnlistedByProject() error = %v", err)
	}

	ids := make([]youtubeupload.ID, 0, len(got))
	for _, u := range got {
		ids = append(ids, u.ID())
	}

	if want := []youtubeupload.ID{"a-new", "b-old", "c-gone"}; !slices.Equal(ids, want) {
		t.Errorf("ListUnlistedByProject() = %v, want %v", ids, want)
	}
}

// checkRunRequests は、run の依頼が want の順にあることを確かめる。
func checkRunRequests(t *testing.T, repo *RequestRepository, run publication.RunID, want []request.ID) {
	t.Helper()

	got, err := repo.ListByRun(t.Context(), run)
	if err != nil {
		t.Fatalf("ListByRun(%s) error = %v", run, err)
	}

	ids := make([]request.ID, 0, len(got))
	for _, r := range got {
		ids = append(ids, r.ID())
	}

	if !slices.Equal(ids, want) {
		t.Errorf("ListByRun(%s) = %v, want %v", run, ids, want)
	}
}
