package usecase

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

var errVideoStore = errors.New("store failed")

func TestVideoUsecase_List(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(t.TempDir(), "proj")
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: folder})
	other := project.Reconstruct(project.Record{ID: project.NewID(), Name: "別", FolderPath: t.TempDir()})
	readyID := video.NewID()
	// 手直しで内容の版が上がった完了の動画
	ready := video.Reconstruct(video.Record{
		ID: readyID, ProjectID: p.ID(), Title: "第1回 fmt", FolderName: "videos/" + readyID.String(),
		State: video.StateReady, DurationMs: 180000, ContentRevision: 3,
	})
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)
	elsewhere := videoFixture(other.ID(), "別の動画", video.StateReady, 1000)
	derived := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "io.Readerとは", FolderName: "videos/d", State: video.StateMaking,
		Cut:           &video.Cut{ParentID: ready.ID(), TimeMs: 134000, Term: "io.Reader"},
		NeedsCutCheck: true,
	})
	ranges := []*watchedrange.WatchedRange{
		watchedrange.Reconstruct(ready.ID(), 0, 15000),
		watchedrange.Reconstruct(ready.ID(), 60000, 90000),
		watchedrange.Reconstruct(deleted.ID(), 0, 1000),
		watchedrange.Reconstruct(elsewhere.ID(), 0, 1000),
	}

	// 上げた動画。ready は内容の版 3 が限定公開で上がっていて埋め込む
	embedded := []*youtubeupload.YouTubeUpload{
		youtubeUploadFixture("yt-ready", ready, 3, youtubeupload.PrivacyUnlisted),
	}

	tests := []struct {
		name      string
		uploads   []*youtubeupload.YouTubeUpload
		videoErr  error
		rangeErr  error
		branchErr error
		uploadErr error
		projectID string
		want      []VideoOutput
		wantErr   error
	}{
		{
			name:      "削除していない動画を作った順に、切り出し元・再生した範囲・作成の失敗・閉じた枝・内容の版を付けて返す",
			uploads:   embedded,
			projectID: p.ID().String(),
			want: []VideoOutput{
				{
					ID: ready.ID().String(), Title: "第1回 fmt", State: "ready", DurationMs: 180000, ContentRevision: 3,
					Folder:         filepath.Join(folder, "videos", ready.ID().String()),
					Watched:        []WatchedRangeOutput{{StartMs: 0, EndMs: 15000}, {StartMs: 60000, EndMs: 90000}},
					YouTubeVideoID: "yt-ready",
				},
				{
					ID: making.ID().String(), Title: "第2回 io", State: "making",
					Folder: filepath.Join(folder, "videos", making.ID().String()),
				},
				{
					ID: derived.ID().String(), ParentVideoID: ready.ID().String(), CutTimeMs: 134000, Term: "io.Reader",
					Title: "io.Readerとは", State: "making", NeedsCutCheck: true,
					Folder: filepath.Join(folder, "videos", "d"), Failed: true, Collapsed: true,
				},
			},
		},
		{name: "プロジェクトの ID の形が違えば ErrInvalidProjectID", projectID: "x", wantErr: project.ErrInvalidProjectID},
		{name: "プロジェクトが無ければ ErrNotFound", projectID: project.NewID().String(), wantErr: project.ErrNotFound},
		{
			name: "記録を読めなければ包んで返す", videoErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
		{
			name: "再生した範囲を読めなければ包んで返す", rangeErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
		{
			name: "閉じた枝を読めなければ包んで返す", branchErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
		{
			name: "上げた動画の記録を読めなければ包んで返す", uploadErr: errVideoStore, projectID: p.ID().String(),
			wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			all := []*video.Video{ready, making, deleted, elsewhere, derived}
			// 作成の依頼が失敗している動画。別のプロジェクトの動画は返さない
			failed := []video.ID{derived.ID(), elsewhere.ID()}
			videos := &fakeVideoRepository{videos: all, failed: failed, err: tt.videoErr}
			watched := &fakeWatchedRangeRepository{ranges: ranges, videos: all, err: tt.rangeErr}
			// 閉じた枝。削除した動画へ出る枝は返さない
			branches := &fakeCollapsedBranchRepository{
				branches: []*collapsedbranch.CollapsedBranch{
					collapsedbranch.Reconstruct(p.ID(), derived.ID()),
					collapsedbranch.Reconstruct(p.ID(), deleted.ID()),
				},
				videos: all,
				err:    tt.branchErr,
			}
			uc := newVideoUsecaseFixture(VideoRecords{
				Videos:         videos,
				Projects:       &fakeProjectRepository{projects: []*project.Project{p, other}},
				Ranges:         watched,
				Branches:       branches,
				YouTubeUploads: &fakeYouTubeUploadRepository{uploads: tt.uploads, err: tt.uploadErr},
			})

			got, err := uc.List(t.Context(), ListVideoInput{ProjectID: tt.projectID})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}

func TestVideoUsecase_List_youTube(t *testing.T) {
	t.Parallel()

	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: t.TempDir()})
	readyID := video.NewID()
	// 手直しで内容の版が 2 になった完了の動画
	ready := video.Reconstruct(video.Record{
		ID: readyID, ProjectID: p.ID(), Title: "第1回", FolderName: "videos/" + readyID.String(),
		State: video.StateReady, DurationMs: 1000, ContentRevision: 2,
	})
	making := videoFixture(p.ID(), "第2回", video.StateMaking, 0)

	tests := []struct {
		name        string
		uploads     []*youtubeupload.YouTubeUpload
		published   publication.State // 空ならプロジェクトに公開の記録が無い
		roots       []video.ID        // 空なら範囲は全ての動画
		wantID      map[string]string
		wantReflect map[string]string
	}{
		{
			name: "今の内容の版が限定公開で上がっていれば YouTube の動画の ID を入れる",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 2, youtubeupload.PrivacyUnlisted),
			},
			wantID:      map[string]string{ready.ID().String(): "yt-1", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name: "公開中で、上げた版が今の内容の版より古ければ ID を入れず（HTML で再生する）、反映で載る印を付ける",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 1, youtubeupload.PrivacyUnlisted),
			},
			published:   publication.StatePublished,
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): ReflectFixed, making.ID().String(): ""},
		},
		{
			name: "反映中でも、反映で載る印を付ける",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 1, youtubeupload.PrivacyUnlisted),
			},
			published:   publication.StateUpdating,
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): ReflectFixed, making.ID().String(): ""},
		},
		{
			name:        "公開中で、範囲に入る完了の動画をまだ上げていなければ（最後の反映の後にできた）new を付ける",
			published:   publication.StatePublished,
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): ReflectNew, making.ID().String(): ""},
		},
		{
			name:        "公開中でも、範囲の外の動画には付けない",
			published:   publication.StatePublished,
			roots:       []video.ID{making.ID()},
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name: "公開をやめている間は、非公開にする依頼が済む前で限定公開の行が残っていても印を付けない",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 1, youtubeupload.PrivacyUnlisted),
			},
			published:   publication.StateStopping,
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name: "公開の記録が無ければ、限定公開の行が残っていても印を付けない",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 1, youtubeupload.PrivacyUnlisted),
			},
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name: "非公開にした動画は入れない",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-1", ready, 2, youtubeupload.PrivacyPrivate),
			},
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name: "作成中の動画は、前に上げた行があっても入れない",
			uploads: []*youtubeupload.YouTubeUpload{
				youtubeUploadFixture("yt-2", making, 0, youtubeupload.PrivacyUnlisted),
			},
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
		{
			name:        "上げていなければ入れない",
			uploads:     nil,
			wantID:      map[string]string{ready.ID().String(): "", making.ID().String(): ""},
			wantReflect: map[string]string{ready.ID().String(): "", making.ID().String(): ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := newVideoUsecaseFixture(VideoRecords{
				Videos:         &fakeVideoRepository{videos: []*video.Video{ready, making}},
				Projects:       &fakeProjectRepository{projects: []*project.Project{p}},
				YouTubeUploads: &fakeYouTubeUploadRepository{uploads: tt.uploads},
				Publications:   publicationsIn(p.ID(), tt.published, tt.roots...),
			})

			got, err := uc.List(t.Context(), ListVideoInput{ProjectID: p.ID().String()})
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			gotID := map[string]string{}
			gotReflect := map[string]string{}

			for _, item := range got.Items {
				gotID[item.ID] = item.YouTubeVideoID
				gotReflect[item.ID] = item.Reflect
			}

			if !reflect.DeepEqual(gotID, tt.wantID) {
				t.Errorf("List() YouTubeVideoID = %v, want %v", gotID, tt.wantID)
			}

			if !reflect.DeepEqual(gotReflect, tt.wantReflect) {
				t.Errorf("List() Reflect = %v, want %v", gotReflect, tt.wantReflect)
			}
		})
	}
}

func TestVideoUsecase_Get(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(t.TempDir(), "proj")
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: folder})
	ready := videoFixture(p.ID(), "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)
	orphan := videoFixture(project.NewID(), "親の無い動画", video.StateReady, 1000)

	tests := []struct {
		name          string
		videoErr      error
		videoID       string
		want          VideoOutput
		wantErr       error
		wantConflicts string
	}{
		{
			name:    "完了の動画のフォルダを返す",
			videoID: ready.ID().String(),
			want: VideoOutput{
				ID: ready.ID().String(), Title: "第1回 fmt", State: "ready", DurationMs: 180000,
				Folder: filepath.Join(folder, "videos", ready.ID().String()),
			},
		},
		{name: "動画の ID の形が違えば ErrInvalidVideoID", videoID: "../index.html", wantErr: video.ErrInvalidVideoID},
		{name: "動画が無ければ ErrNotFound", videoID: video.NewID().String(), wantErr: video.ErrNotFound},
		{name: "作成中なら再生できない", videoID: making.ID().String(), wantConflicts: "making"},
		{name: "削除済みなら再生できない", videoID: deleted.ID().String(), wantConflicts: "deleted"},
		{name: "プロジェクトが無ければ ErrNotFound", videoID: orphan.ID().String(), wantErr: project.ErrNotFound},
		{name: "記録を読めなければ包んで返す", videoErr: errVideoStore, videoID: ready.ID().String(), wantErr: errVideoStore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: []*video.Video{ready, making, deleted, orphan}, err: tt.videoErr}
			uc := newVideoUsecaseFixture(VideoRecords{
				Videos: videos, Projects: &fakeProjectRepository{projects: []*project.Project{p}},
			})

			got, err := uc.Get(t.Context(), GetVideoInput{VideoID: tt.videoID})
			if tt.wantConflicts != "" {
				checkStateConflict(t, err, tt.wantConflicts)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Get() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestVideoUsecase_Rename(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	pid := project.NewID()
	ready := videoFixture(pid, "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(pid, "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(pid, "消した", video.StateDeleted, 60000)

	tests := []struct {
		name      string
		videoErr  error
		renameErr error
		input     RenameVideoInput
		want      VideoOutput
		wantErr   error
	}{
		{
			name:  "完了の動画の題を変えて、変えた後の版を返す",
			input: RenameVideoInput{VideoID: ready.ID().String(), Title: " fmt のしくみ ", ExpectedRevision: 0},
			want: VideoOutput{
				ID: ready.ID().String(), Title: "fmt のしくみ", State: "ready", DurationMs: 180000, Revision: 1,
			},
		},
		{
			name:  "作成中の動画の題も変えられる",
			input: RenameVideoInput{VideoID: making.ID().String(), Title: "io のしくみ", ExpectedRevision: 0},
			want:  VideoOutput{ID: making.ID().String(), Title: "io のしくみ", State: "making", Revision: 1},
		},
		{
			name:    "動画の ID の形が違えば ErrInvalidVideoID",
			input:   RenameVideoInput{VideoID: "x", Title: "題"},
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name:    "題が空なら、動画が無くても先に ErrInvalidTitle",
			input:   RenameVideoInput{VideoID: video.NewID().String(), Title: "  "},
			wantErr: video.ErrInvalidTitle,
		},
		{
			name:    "動画が無ければ ErrNotFound",
			input:   RenameVideoInput{VideoID: video.NewID().String(), Title: "題"},
			wantErr: video.ErrNotFound,
		},
		{
			name:    "削除済みは、版が違っても ErrNotFound",
			input:   RenameVideoInput{VideoID: deleted.ID().String(), Title: "題", ExpectedRevision: 9},
			wantErr: video.ErrNotFound,
		},
		{
			name:    "版が違えば ErrRevisionConflict",
			input:   RenameVideoInput{VideoID: ready.ID().String(), Title: "題", ExpectedRevision: 1},
			wantErr: ErrRevisionConflict,
		},
		{
			name:     "記録を読めなければ包んで返す",
			videoErr: errVideoStore,
			input:    RenameVideoInput{VideoID: ready.ID().String(), Title: "題"},
			wantErr:  errVideoStore,
		},
		{
			name:      "保存できなければ包んで返す",
			renameErr: errVideoStore,
			input:     RenameVideoInput{VideoID: ready.ID().String(), Title: "題"},
			wantErr:   errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{
				videos: []*video.Video{ready, making, deleted}, err: tt.videoErr, renameErr: tt.renameErr,
			}
			uc := newVideoUsecaseFixture(VideoRecords{Videos: videos})
			uc.now = func() time.Time { return now }

			got, err := uc.Rename(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Rename() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				checkNothingRenamed(t, videos.videos)

				return
			}

			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Rename() = %+v, want %+v", *got, tt.want)
			}

			checkRenamed(t, videos, tt.want, now)
		})
	}
}

// checkNothingRenamed は、断った後にどの動画も題を変えて保存されていないことを確かめる。
func checkNothingRenamed(t *testing.T, videos []*video.Video) {
	t.Helper()

	for _, v := range videos {
		if v.Revision() != 0 || v.TitleEdited() {
			t.Errorf("断った後に %q が版 %d 印 %v で保存された", v.Title(), v.Revision(), v.TitleEdited())
		}
	}
}

// checkRenamed は、want の動画が新しい題と変えた印と版と時刻で保存されたことを確かめる。
func checkRenamed(t *testing.T, videos *fakeVideoRepository, want VideoOutput, now time.Time) {
	t.Helper()

	saved, err := videos.FindByID(t.Context(), video.ID(want.ID))
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if saved.Title() != want.Title || !saved.TitleEdited() || saved.Revision() != 1 || !saved.UpdatedAt().Equal(now) {
		t.Errorf("保存した動画 = %q 印 %v 版 %d %v", saved.Title(), saved.TitleEdited(), saved.Revision(), saved.UpdatedAt())
	}
}

// newVideoUsecaseFixture は、records の空いた記録を空の fake で埋め（削除を確かめるテストは Deletions を渡す）、知らせとフォルダを空の fake にした VideoUsecase を作る。
func newVideoUsecaseFixture(records VideoRecords) *VideoUsecase {
	if records.Projects == nil {
		records.Projects = &fakeProjectRepository{}
	}

	if records.Ranges == nil {
		records.Ranges = &fakeWatchedRangeRepository{}
	}

	if records.Requests == nil {
		records.Requests = &fakeRequestRepository{}
	}

	if records.Deletions == nil {
		records.Deletions = &fakeVideoRepository{}
	}

	if records.Branches == nil {
		records.Branches = &fakeCollapsedBranchRepository{}
	}

	if records.YouTubeUploads == nil {
		records.YouTubeUploads = &fakeYouTubeUploadRepository{}
	}

	if records.Publications == nil {
		records.Publications = &fakePublicationRepository{}
	}

	return NewVideoUsecase(
		records, fakeTxManager{}, &fakeNotifier{}, VideoClients{
			Folders:    &fakeFolderClient{},
			Waker:      &fakeQueueWaker{},
			Images:     &fakeImageClient{},
			ImageWaker: &fakeImageWaker{},
		},
	)
}

// publicationsIn は、プロジェクトの公開の記録を state で1つ持つ fake を返す。state が空なら記録を持たない。
// roots が空なら範囲は全ての動画、あれば選んだ元の動画 roots とその子孫にする。
func publicationsIn(projectID project.ID, state publication.State, roots ...video.ID) *fakePublicationRepository {
	if state == "" {
		return &fakePublicationRepository{}
	}

	scope := publication.ScopeAll
	if len(roots) > 0 {
		scope = publication.ScopeSelected
	}

	return &fakePublicationRepository{pubs: []*publication.Publication{
		publication.Reconstruct(publication.Record{ProjectID: projectID, State: state, Scope: scope, Roots: roots}),
	}}
}

// videoFixture は、動画の usecase のテストで使うプロジェクトと動画を作る。
func videoFixture(projectID project.ID, title string, state video.State, durationMs int64) *video.Video {
	id := video.NewID()

	return video.Reconstruct(video.Record{
		ID:         id,
		ProjectID:  projectID,
		Title:      title,
		FolderName: "videos/" + id.String(),
		State:      state,
		DurationMs: durationMs,
		CreatedAt:  time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
}

// checkStateConflict は、err が今の状態 want を持つ StateConflictError かを確かめる。
func checkStateConflict(t *testing.T, err error, want string) {
	t.Helper()

	conflict, ok := errors.AsType[*StateConflictError](err)
	if !ok || conflict.CurrentState != want {
		t.Fatalf("error = %v, want state conflict %q", err, want)
	}
}

// youtubeUploadFixture は、動画 v の内容の版 contentRevision を公開の設定 privacy で上げた今の行を作る。
func youtubeUploadFixture(
	id string, v *video.Video, contentRevision int64, privacy youtubeupload.Privacy,
) *youtubeupload.YouTubeUpload {
	return youtubeupload.Reconstruct(youtubeupload.Record{
		ID: youtubeupload.ID(id), VideoID: v.ID(), ProjectID: v.ProjectID(), ContentRevision: contentRevision,
		Privacy: privacy, Current: true, UploadedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
}
