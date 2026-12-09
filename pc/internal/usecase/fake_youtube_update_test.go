package usecase

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// YouTube の設定を変える依頼の fake。fake_test.go の fake に、設定を変える依頼で使うメソッドを足す。

func (r *fakeYouTubeUploadRepository) FindByID(
	_ context.Context, id youtubeupload.ID,
) (*youtubeupload.YouTubeUpload, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	for _, u := range r.uploads {
		if u.ID() == id {
			return youtubeupload.Reconstruct(youtubeUploadRecord(u)), nil
		}
	}

	return nil, youtubeupload.ErrNotFound
}

func (r *fakeYouTubeUploadRepository) UpdateTitle(_ context.Context, u *youtubeupload.YouTubeUpload) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	for i, cur := range r.uploads {
		if cur.ID() != u.ID() {
			continue
		}

		rec := youtubeUploadRecord(cur)
		rec.Title = u.Title()
		r.uploads[i] = youtubeupload.Reconstruct(rec)

		return nil
	}

	return youtubeupload.ErrNotFound
}

func (r *fakeYouTubeUploadRepository) UpdatePrivacy(_ context.Context, u *youtubeupload.YouTubeUpload) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return r.err
	}

	for i, cur := range r.uploads {
		if cur.ID() != u.ID() {
			continue
		}

		rec := youtubeUploadRecord(cur)
		rec.Privacy, rec.PrivacyChangedAt = u.Privacy(), u.PrivacyChangedAt()
		r.uploads[i] = youtubeupload.Reconstruct(rec)

		return nil
	}

	return youtubeupload.ErrNotFound
}

func (r *fakeYouTubeUploadRepository) ListUnlistedByVideos(
	_ context.Context, videoIDs []video.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	out := []*youtubeupload.YouTubeUpload{}

	for _, u := range r.uploads {
		if u.Privacy() == youtubeupload.PrivacyUnlisted && slices.Contains(videoIDs, u.VideoID()) {
			out = append(out, u)
		}
	}

	slices.SortFunc(out, func(a, b *youtubeupload.YouTubeUpload) int {
		return strings.Compare(a.ID().String(), b.ID().String())
	})

	return out, nil
}

func (r *fakeYouTubeUploadRepository) ListUnlistedByProject(
	_ context.Context, projectID project.ID,
) ([]*youtubeupload.YouTubeUpload, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.err != nil {
		return nil, r.err
	}

	out := []*youtubeupload.YouTubeUpload{}

	for _, u := range r.uploads {
		if u.Privacy() == youtubeupload.PrivacyUnlisted && u.ProjectID() == projectID {
			out = append(out, u)
		}
	}

	slices.SortFunc(out, func(a, b *youtubeupload.YouTubeUpload) int {
		return strings.Compare(a.ID().String(), b.ID().String())
	})

	return out, nil
}

// privacyOf は、r の YouTube の動画 id の公開の設定と、それを変えた時刻を返す。
func (r *fakeYouTubeUploadRepository) privacyOf(id youtubeupload.ID) (youtubeupload.Privacy, time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, u := range r.uploads {
		if u.ID() == id {
			return u.Privacy(), u.PrivacyChangedAt()
		}
	}

	return "", time.Time{}
}

// fakeYouTubeUpdateClient は、YouTube の設定を変える fake。privacy か err を返し、送った値を changes に順に残す。
// privacy が空なら、送った公開の設定をそのまま返す（題だけなら空）。hook を設定すると、答える前に呼ぶ（送る間に取り消すテストに使う）。
type fakeYouTubeUpdateClient struct {
	mu      sync.Mutex
	privacy string
	err     error
	hook    func()
	changes []YouTubeVideoChange
}

func (c *fakeYouTubeUpdateClient) UpdateVideo(_ context.Context, _ string, change YouTubeVideoChange) (string, error) {
	c.mu.Lock()
	hook := c.hook
	c.mu.Unlock()

	if hook != nil {
		hook()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.changes = append(c.changes, change)
	if c.err != nil {
		return "", c.err
	}

	if c.privacy != "" {
		return c.privacy, nil
	}

	return change.Privacy, nil
}

func (c *fakeYouTubeUpdateClient) sent() []YouTubeVideoChange {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.changes)
}

// fakeReuploads は、上げ直す依頼を、ほかの依頼と同じ run の依頼として足す記録の手書きの差し替え。
type fakeReuploads struct {
	mu          sync.Mutex
	maxPosition int64
	created     []reuploadRequest
}

// reuploadRequest は、足した依頼と、同じ run にした依頼の ID と、トランザクションの中で足したか。
type reuploadRequest struct {
	request *request.Request
	of      request.ID
	inTx    bool
}

func (r *fakeReuploads) MaxQueuePosition(context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.maxPosition, nil
}

func (r *fakeReuploads) CreateInRunOf(ctx context.Context, req *request.Request, of request.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.created = append(r.created, reuploadRequest{request: req, of: of, inTx: inTx(ctx)})

	return nil
}
