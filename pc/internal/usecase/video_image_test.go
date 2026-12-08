package usecase

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestVideoUsecase_List_images(t *testing.T) {
	t.Parallel()

	f := newImageFixture(t)
	all := map[string]string{
		f.path("videos/r", f.startName()):     "r",
		f.path("videos/d", "start-1.jpg"):     "d",
		f.path("videos/d", f.cutName()):       "dc",
		f.path("videos/o", "start-1.jpg"):     "o",
		f.path("videos/m", "start-0.jpg"):     "作成中には無いはず",
		f.path("videos/d", "cut-old-1-1.jpg"): "付け替える前の画像",
	}

	tests := []struct {
		name   string
		files  map[string]string
		hasErr error
		// want は、動画の順の始まりと切り出し点の画像の名前
		want      [][2]string
		wantWants int
	}{
		{
			name:  "画像がそろっていれば名前を付け、処理役には頼まない",
			files: all,
			want:  [][2]string{{f.startName(), ""}, {"start-1.jpg", f.cutName()}, {"", ""}, {"start-1.jpg", ""}},
		},
		{
			name: "足りない画像は空にして、処理役に頼む（前からある完了の動画・撮れなかった画像）",
			files: map[string]string{
				f.path("videos/r", f.startName()): "r",
			},
			want:      [][2]string{{f.startName(), ""}, {"", ""}, {"", ""}, {"", ""}},
			wantWants: 1,
		},
		{
			name: "切り出し元の内容の版が変わった後の古い画像は、名前が合わないので使わない",
			files: map[string]string{
				f.path("videos/r", "start-1.jpg"):                               "手直しの前",
				f.path("videos/d", "start-1.jpg"):                               "d",
				f.path("videos/d", "cut-"+f.root.ID().String()+"-1-134000.jpg"): "手直しの前",
				f.path("videos/o", "start-1.jpg"):                               "o",
			},
			want:      [][2]string{{"", ""}, {"start-1.jpg", ""}, {"", ""}, {"start-1.jpg", ""}},
			wantWants: 1,
		},
		{
			name:      "画像があるかを確かめられなければ、無いとして題を出し、処理役に頼む",
			files:     all,
			hasErr:    errFake,
			want:      [][2]string{{"", ""}, {"", ""}, {"", ""}, {"", ""}},
			wantWants: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			images := &fakeImageClient{files: tt.files, hasErr: tt.hasErr}
			waker := &fakeImageWaker{}
			uc := newVideoUsecaseFixture(VideoRecords{
				Videos:   &fakeVideoRepository{videos: f.videos()},
				Projects: &fakeProjectRepository{projects: []*project.Project{f.project}},
			})
			uc.images, uc.imageWaker = images, waker

			got, err := uc.List(t.Context(), ListVideoInput{ProjectID: f.project.ID().String()})
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			names := make([][2]string, len(got.Items))
			for i, item := range got.Items {
				names[i] = [2]string{item.StartImage, item.CutImage}
			}

			if !reflect.DeepEqual(names, tt.want) {
				t.Errorf("画像の名前 = %v, want %v", names, tt.want)
			}

			wantWanted := slices.Repeat([]string{f.project.ID().String()}, tt.wantWants)
			if got := waker.list(); !slices.Equal(got, wantWanted) {
				t.Errorf("頼んだプロジェクト = %v, want %v", got, wantWanted)
			}
		})
	}
}

func TestVideoUsecase_GetImage(t *testing.T) {
	t.Parallel()

	f := newImageFixture(t)
	deleted := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: f.project.ID(), Title: "消した", FolderName: "videos/x", State: video.StateDeleted,
		ContentRevision: 1, DeletedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
	files := map[string]string{
		f.path("videos/r", f.startName()): "始まりの JPEG",
		f.path("videos/d", f.cutName()):   "切り出し点の JPEG",
		f.path("videos/x", "start-1.jpg"): "消した動画の JPEG",
	}

	tests := []struct {
		name    string
		videoID string
		kind    string
		readErr error
		want    string
		wantErr error
	}{
		{name: "元の動画の始まりの画像を返す", videoID: f.root.ID().String(), kind: "start", want: "始まりの JPEG"},
		{name: "派生の切り出し点の画像を返す", videoID: f.derived.ID().String(), kind: "cut", want: "切り出し点の JPEG"},
		{name: "まだ撮っていない画像は ErrNotFound", videoID: f.derived.ID().String(), kind: "start", wantErr: video.ErrNotFound},
		{name: "元の動画の切り出し点は ErrNotFound", videoID: f.root.ID().String(), kind: "cut", wantErr: video.ErrNotFound},
		{name: "作成中の動画は ErrNotFound", videoID: f.making.ID().String(), kind: "start", wantErr: video.ErrNotFound},
		{
			name:    "切り出し元が無い派生の切り出し点は ErrNotFound",
			videoID: f.orphan.ID().String(),
			kind:    "cut",
			wantErr: video.ErrNotFound,
		},
		{name: "削除済みの動画は ErrNotFound", videoID: deleted.ID().String(), kind: "start", wantErr: video.ErrNotFound},
		{name: "動画が無ければ ErrNotFound", videoID: video.NewID().String(), kind: "start", wantErr: video.ErrNotFound},
		{name: "動画の ID の形が違えば ErrInvalidVideoID", videoID: "x", kind: "start", wantErr: video.ErrInvalidVideoID},
		{
			name:    "種類が違えば ErrInvalidImageKind",
			videoID: f.root.ID().String(),
			kind:    "end",
			wantErr: video.ErrInvalidImageKind,
		},
		{name: "画像を読めなければ包んで返す", videoID: f.root.ID().String(), kind: "start", readErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := newVideoUsecaseFixture(VideoRecords{
				Videos:   &fakeVideoRepository{videos: append(f.videos(), deleted)},
				Projects: &fakeProjectRepository{projects: []*project.Project{f.project}},
			})
			uc.images = &fakeImageClient{files: files, readErr: tt.readErr}

			got, err := uc.GetImage(t.Context(), GetVideoImageInput{VideoID: tt.videoID, Kind: tt.kind})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetImage() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && string(got.JPEG) != tt.want {
				t.Errorf("GetImage() = %q, want %q", got.JPEG, tt.want)
			}
		})
	}
}

func TestImageWorker_fill(t *testing.T) {
	t.Parallel()

	f := newImageFixture(t)
	rootDeck := filepath.Join(f.project.FolderPath(), "videos", "r")
	derivedDeck := filepath.Join(f.project.FolderPath(), "videos", "d")
	orphanDeck := filepath.Join(f.project.FolderPath(), "videos", "o")

	tests := []struct {
		name    string
		files   map[string]string
		takeErr map[string]error
		// projectErr は、プロジェクトを読めないこと
		projectErr bool
		// times は、続けて撮らせる回数
		times     int
		wantCalls []imageCall
		wantMap   int
	}{
		{
			name:  "足りない画像を、撮るデッキごとに1回でまとめて撮り、マップが変わったことを知らせる",
			times: 1,
			wantCalls: []imageCall{
				{deck: rootDeck, shots: []ImageShot{
					f.shot(0, "videos/r", f.startName()),
					f.shot(134000, "videos/d", f.cutName()),
				}},
				{deck: derivedDeck, shots: []ImageShot{f.shot(0, "videos/d", "start-1.jpg")}},
				{deck: orphanDeck, shots: []ImageShot{f.shot(0, "videos/o", "start-1.jpg")}},
			},
			wantMap: 1,
		},
		{
			name: "そろっていれば撮らず、知らせない",
			files: map[string]string{
				f.path("videos/r", f.startName()): "r", f.path("videos/d", f.cutName()): "dc",
				f.path("videos/d", "start-1.jpg"): "d", f.path("videos/o", "start-1.jpg"): "o",
			},
			times: 2,
		},
		{
			name:    "撮れなかったデッキはアプリを開いている間は撮り直さず、ほかのデッキは撮る",
			takeErr: map[string]error{rootDeck: &StepError{Output: "ブラウザを起動できません"}},
			times:   2,
			wantCalls: []imageCall{
				{deck: rootDeck, shots: []ImageShot{
					f.shot(0, "videos/r", f.startName()),
					f.shot(134000, "videos/d", f.cutName()),
				}},
				{deck: derivedDeck, shots: []ImageShot{f.shot(0, "videos/d", "start-1.jpg")}},
				{deck: orphanDeck, shots: []ImageShot{f.shot(0, "videos/o", "start-1.jpg")}},
			},
			wantMap: 1,
		},
		{
			name: "どれも撮れなければ知らせない",
			takeErr: map[string]error{
				rootDeck: errFake, derivedDeck: errFake, orphanDeck: errFake,
			},
			times: 1,
			wantCalls: []imageCall{
				{deck: rootDeck, shots: []ImageShot{
					f.shot(0, "videos/r", f.startName()),
					f.shot(134000, "videos/d", f.cutName()),
				}},
				{deck: derivedDeck, shots: []ImageShot{f.shot(0, "videos/d", "start-1.jpg")}},
				{deck: orphanDeck, shots: []ImageShot{f.shot(0, "videos/o", "start-1.jpg")}},
			},
		},
		{name: "プロジェクトを読めなければ何もしない", projectErr: true, times: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := &fakeProjectRepository{projects: []*project.Project{f.project}}
			if tt.projectErr {
				projects = &fakeProjectRepository{}
			}

			images := &fakeImageClient{files: tt.files, takeErr: tt.takeErr}
			notifier := &fakeNotifier{}
			w := NewImageWorker(&fakeVideoRepository{videos: f.videos()}, projects, images, notifier)

			for range tt.times {
				w.fill(t.Context(), f.project.ID().String())
			}

			if got := images.taken(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("撮った = %+v, want %+v", got, tt.wantCalls)
			}

			wantMap := slices.Repeat([]string{"map_changed:" + f.project.ID().String()}, tt.wantMap)
			if !slices.Equal(notifier.calls, wantMap) {
				t.Errorf("知らせ = %v, want %v", notifier.calls, wantMap)
			}
		})
	}
}

func TestImageWorker_Run(t *testing.T) {
	t.Parallel()

	f := newImageFixture(t)
	images := &fakeImageClient{}
	notifier := &fakeNotifier{}
	w := NewImageWorker(&fakeVideoRepository{videos: f.videos()}, &fakeProjectRepository{
		projects: []*project.Project{f.project},
	}, images, notifier)

	// 動かす前に同じプロジェクトを2回頼んでも、1回にまとめて撮る
	w.WantImages(f.project.ID().String())
	w.WantImages(f.project.ID().String())

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- w.Run(ctx) }()

	deadline := time.After(5 * time.Second)

	for notifier.count() == 0 {
		select {
		case <-deadline:
			t.Fatal("画像を撮らなかった")
		case <-time.After(time.Millisecond):
		}
	}

	cancel()

	if err := <-done; err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// デッキごとに1回動かし、元の動画のデッキでは始まりと派生の切り出し点を一緒に撮る
	calls := images.taken()
	if len(calls) != 3 || calls[0].deck != filepath.Join(f.project.FolderPath(), "videos", "r") ||
		len(calls[0].shots) != 2 {
		t.Errorf("命令を動かした = %+v, want デッキごとに3回・元の動画のデッキで2枚", calls)
	}
}

// imageFixture は、画面の画像のテストで使うプロジェクトと動画（完了の元の動画・完了の派生・作成中の派生・付け替えで切り出し元が
// 一覧に無い派生）。
type imageFixture struct {
	project *project.Project
	root    *video.Video
	derived *video.Video
	making  *video.Video
	orphan  *video.Video
}

func newImageFixture(t *testing.T) imageFixture {
	t.Helper()

	p := project.Reconstruct(
		project.Record{ID: project.NewID(), Name: "Go", FolderPath: filepath.Join(t.TempDir(), "proj")},
	)
	root := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "Go の io", FolderName: "videos/r", State: video.StateReady,
		DurationMs: 600000, ContentRevision: 2,
	})
	derived := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "io.Readerとは", FolderName: "videos/d", State: video.StateReady,
		DurationMs: 120000, ContentRevision: 1, Cut: &video.Cut{ParentID: root.ID(), TimeMs: 134000, Term: "io.Reader"},
	})
	making := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "EOF", FolderName: "videos/m", State: video.StateMaking,
		Cut: &video.Cut{ParentID: root.ID(), TimeMs: 420000, Term: "EOF"},
	})
	orphan := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: p.ID(), Title: "親が無い", FolderName: "videos/o", State: video.StateReady,
		DurationMs: 1000, ContentRevision: 1, Cut: &video.Cut{ParentID: video.NewID(), TimeMs: 0, Term: "x"},
	})

	return imageFixture{project: p, root: root, derived: derived, making: making, orphan: orphan}
}

func (f imageFixture) videos() []*video.Video {
	return []*video.Video{f.root, f.derived, f.making, f.orphan}
}

// path は、動画のフォルダの out/stills/ の下の name の絶対パス。
func (f imageFixture) path(folder, name string) string {
	return filepath.Join(f.project.FolderPath(), folder, "out", "stills", name)
}

// shot は、動画のフォルダ folder の out/stills/ の下の name に、デッキの atMs の画面を置く1枚。
func (f imageFixture) shot(atMs int64, folder, name string) ImageShot {
	return ImageShot{AtMs: atMs, Folder: filepath.Join(f.project.FolderPath(), folder), Out: f.path(folder, name)}
}

func (imageFixture) startName() string { return "start-2.jpg" }
func (f imageFixture) cutName() string { return "cut-" + f.root.ID().String() + "-2-134000.jpg" }
