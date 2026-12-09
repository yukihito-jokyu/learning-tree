// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// 同じ動画に上げ直すと前の行が今の行でなくなり、同じ ID を記録し直しても行が重ならないことを確かめる
// （設計書の確認 C023「youtube_uploadsにその動画のcurrentの行が1つだけある」）。
func TestYouTubeUploadRepository_Create(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		uploads []youtubeupload.ID
		want    []string
	}{
		{name: "初めて上げた行は今の行", uploads: []youtubeupload.ID{"first"}, want: []string{"first:1"}},
		{
			name:    "上げ直すと前の行は今の行でなくなる",
			uploads: []youtubeupload.ID{"first", "second"},
			want:    []string{"first:0", "second:1"},
		},
		{
			name:    "同じ ID を記録し直しても行は重ならない",
			uploads: []youtubeupload.ID{"first", "first"},
			want:    []string{"first:1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			v := readyVideo(t, db, base)
			repo := NewYouTubeUploadRepository(db)

			for i, id := range tt.uploads {
				u, err := youtubeupload.New(
					id,
					v.ID(),
					v.ProjectID(),
					int64(i+1),
					base.Add(time.Duration(i)*time.Minute),
				)
				if err != nil {
					t.Fatal(err)
				}

				if err = repo.Create(t.Context(), u); err != nil {
					t.Fatalf("Create() error = %v", err)
				}
			}

			if got := youtubeUploadRows(t, db); !slices.Equal(got, tt.want) {
				t.Errorf("rows = %v, want %v", got, tt.want)
			}
		})
	}
}

// プロジェクトの今の行だけを、書いた値のまま読む。動画が消えても行は残る（外部参照にしない）。
func TestYouTubeUploadRepository_ListCurrentByProject(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewYouTubeUploadRepository(db)

	for _, u := range []*youtubeupload.YouTubeUpload{
		newUploadOrFatal(t, "old", v, 1, base),
		newUploadOrFatal(t, "new", v, 2, base.Add(time.Minute)),
		youtubeupload.Reconstruct(youtubeupload.Record{
			ID: "other", VideoID: video.NewID(), ProjectID: project.NewID(), ContentRevision: 1,
			Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: base,
		}),
	} {
		if err := repo.Create(t.Context(), u); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	got, err := repo.ListCurrentByProject(t.Context(), v.ProjectID())
	if err != nil {
		t.Fatalf("ListCurrentByProject() error = %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("ListCurrentByProject() = %d 行, want 1", len(got))
	}

	want := youtubeupload.Record{
		ID: "new", VideoID: v.ID(), ProjectID: v.ProjectID(), ContentRevision: 2,
		Privacy: youtubeupload.PrivacyUnlisted, Current: true, UploadedAt: base.Add(time.Minute),
	}

	u := got[0]

	g := youtubeupload.Record{
		ID: u.ID(), VideoID: u.VideoID(), ProjectID: u.ProjectID(), ContentRevision: u.ContentRevision(),
		Privacy: u.Privacy(), Current: u.Current(), UploadedAt: u.UploadedAt(), PrivacyChangedAt: u.PrivacyChangedAt(),
	}
	if g != want {
		t.Errorf("ListCurrentByProject() = %+v, want %+v", g, want)
	}
}

// YouTube に上げる依頼の送信先の場所を params_json に、上げた動画の ID を result_json に書いて読み戻す。
// 送信先の場所は、状態を書き換えても、もう一度試すで待ちに戻しても消えない（設計書の確認 C023 の「続きから送り」）。
// sessionParams は、sessionFile を記録した params_json。
const sessionParams = `{"uploadUrl":"https://upload.example/session",` +
	`"uploadRevision":3,"uploadSize":10,"uploadModifiedAt":1767225600000}`

// sessionFile は、送信先の場所に送っている MP4（2026-01-01 00:00 UTC に書いた 10 バイト）。
var sessionFile = request.UploadFile{
	Revision:   3,
	Size:       10,
	ModifiedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
}

func TestRequestRepository_youtubeUpload(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, now)
	repo := NewRequestRepository(db)

	r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: 1}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.Create(t.Context(), r); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	checkExportRow(t, db, r.ID(), "{}", "{}")
	startOrFatal(t, repo, r, now)

	if err = r.KeepUploadURL("https://upload.example/session", sessionFile); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateParams(t.Context(), r); err != nil {
		t.Fatalf("UpdateParams() error = %v", err)
	}

	if err = r.Fail("送れない", now); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), r); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	if err = r.Retry(2); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), r); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	checkExportRow(
		t,
		db,
		r.ID(),
		sessionParams,
		"{}",
	)

	got, err := repo.FindByID(t.Context(), r.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if got.Kind() != request.KindYouTubeUpload ||
		got.Upload().URL != "https://upload.example/session" || !got.Upload().File.Same(sessionFile) {
		t.Fatalf("読んだ依頼 = %s %+v", got.Kind(), got.Upload())
	}

	startOrFatal(t, repo, got, now)

	if err = got.CompleteYouTubeUpload("dQw4w9WgXcQ", now); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), got); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	checkExportRow(
		t,
		db,
		r.ID(),
		sessionParams,
		`{"youTubeVideoId":"dQw4w9WgXcQ"}`,
	)

	err = repo.UpdateParams(t.Context(), request.Reconstruct(request.Record{ID: request.NewID()}))
	if !errors.Is(err, request.ErrNotFound) {
		t.Errorf("無い依頼の UpdateParams() error = %v, want %v", err, request.ErrNotFound)
	}
}

// YouTube に送った題を、上げたときに記録し、題を変え終えたら書き換えて読めることを確かめる（PR #253 の見直しの指摘4）。
func TestYouTubeUploadRepository_UpdateTitle(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, base)
	repo := NewYouTubeUploadRepository(db)

	u, err := youtubeupload.New("titled", v.ID(), v.ProjectID(), 1, base)
	if err != nil {
		t.Fatal(err)
	}

	if err = errors.Join(u.ChangeTitle("chan＜- と ＜-ch"), repo.Create(t.Context(), u)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if got, findErr := repo.FindByID(t.Context(), "titled"); findErr != nil || got.Title() != "chan＜- と ＜-ch" {
		t.Fatalf("FindByID() = %+v, %v, want 上げたときの題", got, findErr)
	}

	if err = errors.Join(u.ChangeTitle("select"), repo.UpdateTitle(t.Context(), u)); err != nil {
		t.Fatalf("UpdateTitle() error = %v", err)
	}

	current, err := repo.ListCurrentByProject(t.Context(), v.ProjectID())
	if err != nil || len(current) != 1 || current[0].Title() != "select" {
		t.Fatalf("ListCurrentByProject() = %+v, %v, want 変えた題", current, err)
	}

	missing := youtubeupload.Reconstruct(youtubeupload.Record{ID: "missing", Title: "x"})
	if err = repo.UpdateTitle(t.Context(), missing); !errors.Is(err, youtubeupload.ErrNotFound) {
		t.Errorf("UpdateTitle(無い行) error = %v, want ErrNotFound", err)
	}
}

// startOrFatal は、依頼を取り出して作成中にし、保存する。
func startOrFatal(t *testing.T, repo *RequestRepository, r *request.Request, now time.Time) {
	t.Helper()

	if err := r.Start(now); err != nil {
		t.Fatal(err)
	}

	if err := repo.UpdateState(t.Context(), r); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}
}

// youtubeUploadRows は、youtube_uploads の行を「ID:current」の形で ID の順に返す。
func youtubeUploadRows(t *testing.T, db *sql.DB) []string {
	t.Helper()

	rows, err := db.QueryContext(t.Context(),
		`SELECT youtube_video_id || ':' || current FROM youtube_uploads ORDER BY youtube_video_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	got := []string{}

	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}

		got = append(got, s)
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return got
}

// newUploadOrFatal は、動画 v の内容の版 revision を now に上げた行を作る。
func newUploadOrFatal(
	t *testing.T, id youtubeupload.ID, v *video.Video, revision int64, now time.Time,
) *youtubeupload.YouTubeUpload {
	t.Helper()

	u, err := youtubeupload.New(id, v.ID(), v.ProjectID(), revision, now)
	if err != nil {
		t.Fatal(err)
	}

	return u
}
