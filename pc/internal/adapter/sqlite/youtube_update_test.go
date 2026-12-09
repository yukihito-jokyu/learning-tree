package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// YouTube の設定を変える依頼で送る値を params_json に書いて読み戻す。動画が無い依頼は video_id を NULL にする。
func TestRequestRepository_youtubeUpdate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		withVideo  bool
		change     request.YouTubeChange
		wantParams string
	}{
		{
			name:       "非公開にする依頼は動画が無くても作れる",
			change:     request.YouTubeChange{YouTubeVideoID: "dQw4w9WgXcQ", Privacy: youtubeupload.PrivacyPrivate},
			wantParams: `{"youTubeVideoId":"dQw4w9WgXcQ","privacy":"private"}`,
		},
		{
			name:       "題を変える依頼は題だけを書く",
			withVideo:  true,
			change:     request.YouTubeChange{YouTubeVideoID: "dQw4w9WgXcQ", Title: "chan<- と <-ch"},
			wantParams: `{"youTubeVideoId":"dQw4w9WgXcQ","title":"chan＜- と ＜-ch"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewRequestRepository(db)
			r := createYouTubeUpdate(t, db, tt.withVideo, tt.change, now)

			checkExportRow(t, db, r.ID(), tt.wantParams, "{}")

			got, err := repo.FindByID(t.Context(), r.ID())
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}

			if got.Kind() != request.KindYouTubeUpdate || got.VideoID() != r.VideoID() ||
				got.YouTubeChange() != r.YouTubeChange() {
				t.Fatalf(
					"読んだ依頼 = %s %q %+v, want %+v",
					got.Kind(),
					got.VideoID(),
					got.YouTubeChange(),
					r.YouTubeChange(),
				)
			}
		})
	}
}

// ID で1行を読み、公開の設定と変えた時刻を書き換える。無い ID は youtubeupload.ErrNotFound にする。
func TestYouTubeUploadRepository_FindByIDAndUpdatePrivacy(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewYouTubeUploadRepository(db)

	for _, u := range []*youtubeupload.YouTubeUpload{
		newUploadOrFatal(t, "old", v, 1, base),
		newUploadOrFatal(t, "new", v, 2, base.Add(time.Minute)),
	} {
		if err := repo.Create(t.Context(), u); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	u, err := repo.FindByID(t.Context(), "old")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if u.Current() || u.ContentRevision() != 1 || u.Privacy() != youtubeupload.PrivacyUnlisted {
		t.Fatalf("FindByID() = 今の行 %v 版 %d %q, want 今の行でない 版 1 unlisted", u.Current(), u.ContentRevision(), u.Privacy())
	}

	changedAt := base.Add(time.Hour)
	if err = u.ChangePrivacy(youtubeupload.PrivacyPrivate, changedAt); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdatePrivacy(t.Context(), u); err != nil {
		t.Fatalf("UpdatePrivacy() error = %v", err)
	}

	got, err := repo.FindByID(t.Context(), "old")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if got.Privacy() != youtubeupload.PrivacyPrivate || !got.PrivacyChangedAt().Equal(changedAt) {
		t.Errorf("書き換えた後 = %q %v, want private %v", got.Privacy(), got.PrivacyChangedAt(), changedAt)
	}

	if _, err = repo.FindByID(t.Context(), "missing"); !errors.Is(err, youtubeupload.ErrNotFound) {
		t.Errorf("無い ID の FindByID() error = %v, want %v", err, youtubeupload.ErrNotFound)
	}

	missing := youtubeupload.Reconstruct(youtubeupload.Record{ID: "missing", Privacy: youtubeupload.PrivacyPrivate})
	if err = repo.UpdatePrivacy(t.Context(), missing); !errors.Is(err, youtubeupload.ErrNotFound) {
		t.Errorf("無い ID の UpdatePrivacy() error = %v, want %v", err, youtubeupload.ErrNotFound)
	}
}

// 選んだ動画の限定公開のままの行だけを、今の行でないものも含めて ID の順に返す。
func TestYouTubeUploadRepository_ListUnlistedByVideos(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	other := video.NewID()
	repo := NewYouTubeUploadRepository(db)

	row := func(id youtubeupload.ID, videoID video.ID, privacy youtubeupload.Privacy) *youtubeupload.YouTubeUpload {
		return youtubeupload.Reconstruct(youtubeupload.Record{
			ID: id, VideoID: videoID, ProjectID: project.NewID(), ContentRevision: 1, Privacy: privacy, Current: true,
			UploadedAt: base,
		})
	}

	for _, u := range []*youtubeupload.YouTubeUpload{
		row("b-old", v.ID(), youtubeupload.PrivacyUnlisted),
		row("a-new", v.ID(), youtubeupload.PrivacyUnlisted),
		row("c-hidden", v.ID(), youtubeupload.PrivacyPrivate),
		row("d-other", other, youtubeupload.PrivacyUnlisted),
	} {
		if err := repo.Create(t.Context(), u); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	tests := []struct {
		name     string
		videoIDs []video.ID
		want     []string
	}{
		{name: "今の行でない限定公開も選び、非公開は選ばない", videoIDs: []video.ID{v.ID()}, want: []string{"a-new:0", "b-old:0"}},
		{name: "複数の動画を選ぶ", videoIDs: []video.ID{v.ID(), other}, want: []string{"a-new:0", "b-old:0", "d-other:1"}},
		{name: "動画を選ばなければ空", want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := repo.ListUnlistedByVideos(t.Context(), tt.videoIDs)
			if err != nil {
				t.Fatalf("ListUnlistedByVideos() error = %v", err)
			}

			if rows := currentRows(got); !slices.Equal(rows, tt.want) {
				t.Errorf("ListUnlistedByVideos() = %v, want %v", rows, tt.want)
			}
		})
	}
}

// 30日後の掃除と同じく、1つのトランザクションで限定公開のままの行を選び、非公開にする依頼を入れてから、まとまりの行を消す。
// 接続が1本でも詰まらずにコミットでき、YouTube に上げた動画の行は残り、依頼は動画を持たずに残る。
func TestYouTubeUpdate_cleanupInOneTransaction(t *testing.T) {
	t.Parallel()

	f := newCleanupFixture(t)
	uploads := NewYouTubeUploadRepository(f.db)
	requests := NewRequestRepository(f.db)

	if err := uploads.Create(t.Context(), newUploadOrFatal(t, "rootVideo01", f.root, 1, f.at1)); err != nil {
		t.Fatal(err)
	}

	var created *request.Request

	err := NewTxManager(f.db).Do(t.Context(), func(ctx context.Context) error {
		var err error

		created, err = hideAndDeleteGroup(ctx, f, uploads, requests)

		return err
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	if got := videoTitles(t, f.db); !slices.Equal(got, []string{"別"}) {
		t.Errorf("残った動画 = %v, want [別]", got)
	}

	got, err := requests.FindByID(t.Context(), created.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if got.VideoID() != "" || got.YouTubeChange().YouTubeVideoID != "rootVideo01" || got.QueuePosition() != 2 {
		t.Errorf("入れた依頼 = %q %+v 並び %d", got.VideoID(), got.YouTubeChange(), got.QueuePosition())
	}

	if _, err = uploads.FindByID(t.Context(), "rootVideo01"); err != nil {
		t.Errorf("YouTube に上げた動画の行が消えた: %v", err)
	}
}

// hideAndDeleteGroup は、30日後の掃除の1つのまとまりと同じ順に、限定公開のままの行を選んで非公開にする依頼を入れ、まとまりの行を消す。
func hideAndDeleteGroup(
	ctx context.Context, f cleanupFixture, uploads *YouTubeUploadRepository, requests *RequestRepository,
) (*request.Request, error) {
	rows, err := uploads.ListUnlistedByVideos(ctx, []video.ID{f.root.ID(), f.child.ID()})
	if err != nil || len(rows) != 1 {
		return nil, fmt.Errorf("list unlisted = %d rows: %w", len(rows), err)
	}

	position, err := requests.MaxQueuePosition(ctx)
	if err != nil {
		return nil, err
	}

	r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID:     rows[0].ProjectID(),
		Change:        request.YouTubeChange{YouTubeVideoID: rows[0].ID(), Privacy: youtubeupload.PrivacyPrivate},
		QueuePosition: position + 1,
	}, f.at3)
	if err != nil {
		return nil, err
	}

	if err = requests.Create(ctx, r); err != nil {
		return nil, err
	}

	if err = f.repo.DeleteGroup(ctx, f.groupLate, f.at2); err != nil {
		return nil, err
	}

	return r, nil
}

// createYouTubeUpdate は、完了の動画を置き、その YouTube の動画の設定を change に変える依頼を作って記録する。withVideo が偽なら
// 依頼は動画を持たない（30日後の掃除が作った依頼）。
func createYouTubeUpdate(
	t *testing.T, db *sql.DB, withVideo bool, change request.YouTubeChange, now time.Time,
) *request.Request {
	t.Helper()

	v := readyVideo(t, db, now)

	in := request.YouTubeUpdate{ProjectID: v.ProjectID(), Change: change, QueuePosition: 1}
	if withVideo {
		in.VideoID = v.ID()
	}

	r, err := request.NewYouTubeUpdate(in, now)
	if err != nil {
		t.Fatal(err)
	}

	if err = NewRequestRepository(db).Create(t.Context(), r); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return r
}

// currentRows は、行を「ID:今の行か（1か0）」の形で並びのまま返す。
func currentRows(uploads []*youtubeupload.YouTubeUpload) []string {
	rows := make([]string, 0, len(uploads))

	for _, u := range uploads {
		current := "0"
		if u.Current() {
			current = "1"
		}

		rows = append(rows, u.ID().String()+":"+current)
	}

	return rows
}
