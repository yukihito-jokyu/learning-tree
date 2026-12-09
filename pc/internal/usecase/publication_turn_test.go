package usecase

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// TestPublicMapTurn_WorkerAndCleanup は、反映中に公開の処理役と30日後の掃除が並んでも、同じ revision を取り合わず、
// 後から置いたほうの revision と中身が記録に残ることを確かめる（PR #253 の見直しの指摘）。
func TestPublicMapTurn_WorkerAndCleanup(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	tr := newCleanupTree(t, now)
	pubs := republishedRecords(tr, publication.StateUpdating, now)
	pubs.pubs = []*publication.Publication{publication.Reconstruct(publication.Record{
		ProjectID: tr.project.ID(), State: publication.StateUpdating, Scope: publication.ScopeAll,
		Viewer: publication.ViewerLink, Slug: "abcdefghijkl", RunID: "run-1", MapRevision: 2,
	})}
	videos := &lockedVideoRepository{fakeVideoRepository: &fakeVideoRepository{videos: tr.videos()}}
	uploads := &fakeYouTubeUploadRepository{uploads: []*youtubeupload.YouTubeUpload{
		youtubeupload.Reconstruct(youtubeupload.Record{
			ID: "root00000001", VideoID: tr.root.ID(), ProjectID: tr.project.ID(), ContentRevision: 1,
			Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: now,
		}),
	}}
	maps := &fakePublicMapClient{entered: make(chan struct{}), release: make(chan struct{})}
	turn := &PublicMapTurn{}
	clients := PublicMapClients{
		Maps: maps, Credentials: &fakeRelayCredentials{current: testRelayCredential}, Images: &fakeImageClient{},
		Turn: turn,
	}
	projects := &fakeProjectRepository{projects: []*project.Project{tr.project}}
	worker := NewPublicationWorker(
		PublicationWorkerRecords{
			Publications: pubs, Requests: &fakePublishRequests{}, Projects: projects, Videos: videos, Uploads: uploads,
			Hides: &fakeRequestRepository{},
		},
		clients, fakeTxManager{}, &fakePublicationNotifier{}, &fakeQueueWaker{},
	)
	cleanup := NewCleanup(
		CleanupRecords{
			Videos: videos, Projects: projects, YouTubeUploads: uploads, Requests: &fakeRequestRepository{},
			Publishing: CleanupPublishing{
				Publications: pubs, Videos: videos, Maps: clients, Notifier: &fakePublicationNotifier{},
				Tx: fakeTxManager{},
			},
		},
		fakeTxManager{}, &fakeFolderClient{}, &fakeNotifier{}, &fakeQueueWaker{},
	)
	cleanup.now = func() time.Time { return now }

	// 掃除が置いている途中で、処理役が進めに来る
	cleanupDone := make(chan error, 1)
	go func() { cleanupDone <- cleanup.Run(t.Context()) }()

	<-maps.entered

	workerDone := make(chan error, 1)
	go func() { workerDone <- worker.AdvanceAll(t.Context()) }()

	// 掃除が置いている間に、処理役は公開の情報を置かない
	time.Sleep(50 * time.Millisecond)
	maps.mu.Lock()
	early := len(maps.maps)
	maps.mu.Unlock()
	close(maps.release)

	if err := <-workerDone; err != nil {
		t.Fatalf("AdvanceAll error = %v", err)
	}

	if err := <-cleanupDone; err != nil {
		t.Fatalf("Cleanup error = %v", err)
	}

	if early != 0 {
		t.Errorf("掃除が置いている間に処理役が置いた回数 = %d, want 0", early)
	}

	revisions := make([]int64, 0, len(maps.maps))
	for _, m := range maps.maps {
		revisions = append(revisions, m.Revision)
	}

	if len(revisions) != 2 || revisions[0] != 3 || revisions[1] != 4 {
		t.Fatalf("置いた revision = %v, want [3 4]（掃除の後に処理役）", revisions)
	}

	if got := pubs.find(tr.project.ID()); got.MapRevision() != 4 || got.State() != publication.StatePublished {
		t.Errorf("記録 = 版 %d・%s, want 版 4・published", got.MapRevision(), got.State())
	}
}

// lockedVideoRepository は、処理役と掃除が並んで読み書きする動画の差し替えを錠で守る（本物は SQLite が守る）。
type lockedVideoRepository struct {
	*fakeVideoRepository

	mu sync.Mutex
}

func (r *lockedVideoRepository) ListByProject(ctx context.Context, id project.ID) ([]*video.Video, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.fakeVideoRepository.ListByProject(ctx, id)
}

func (r *lockedVideoRepository) ListExpiredGroups(
	ctx context.Context,
	cutoff time.Time,
) ([]video.DeleteGroupID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.fakeVideoRepository.ListExpiredGroups(ctx, cutoff)
}

func (r *lockedVideoRepository) ListGroupWithDescendants(
	ctx context.Context, group video.DeleteGroupID,
) ([]*video.Video, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.fakeVideoRepository.ListGroupWithDescendants(ctx, group)
}

func (r *lockedVideoRepository) DeleteGroup(ctx context.Context, group video.DeleteGroupID, cutoff time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.fakeVideoRepository.DeleteGroup(ctx, group, cutoff)
}
