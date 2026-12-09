package sqlite

import (
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// TestRequestRepository_ListFailedByProject は、公開中のプロジェクトを削除中にするときに取り消す、プロジェクトの失敗の依頼を
// 種類と run を問わず待ちの並びの順に読み、失敗でない依頼とほかのプロジェクトの依頼は読まないことを確かめる。
func TestRequestRepository_ListFailedByProject(t *testing.T) {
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

	// 位置 1 と 4 を失敗にし、位置 3 は待ちのままにする
	const q = `UPDATE requests SET state = 'failed' WHERE queue_position IN (1, 4)`
	if _, err = db.ExecContext(t.Context(), q); err != nil {
		t.Fatal(err)
	}

	failed, err := repo.ListFailedByProject(t.Context(), v.ProjectID())
	if err != nil || len(failed) != 2 || failed[0].ID() != upload.ID() || failed[1].QueuePosition() != 4 {
		t.Fatalf("ListFailedByProject() = %d本, %v, want 待ちの並びの順に失敗の2本", len(failed), err)
	}

	for _, r := range failed {
		if r.State() != request.StateFailed {
			t.Errorf("読んだ依頼の状態 = %s, want failed", r.State())
		}
	}

	other, err := repo.ListFailedByProject(t.Context(), project.NewID())
	if err != nil || len(other) != 0 {
		t.Errorf("ListFailedByProject(ほかのプロジェクト) = %d本, %v, want 0本", len(other), err)
	}
}
