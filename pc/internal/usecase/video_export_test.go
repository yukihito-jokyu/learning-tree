package usecase

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestVideoUsecase_Export(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: "/work/go"})
	ready := videoFixture(p.ID(), "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)

	tests := []struct {
		name      string
		createErr error
		videoErr  error
		videoID   string
		formats   []string
		wantState string // STATE_CONFLICT の今の状態
		wantErr   error
	}{
		{name: "完了の動画の MP4 の書き出しを待ちの最後に入れる", videoID: ready.ID().String(), formats: []string{"mp4"}},
		{
			name:    "MP4 と PowerPoint の書き出しを、選んだ順のまま1つの依頼で入れる",
			videoID: ready.ID().String(),
			formats: []string{"pptx", "mp4"},
		},
		{
			name: "3つ以上の形式は REQUEST_INVALID_FORMATS", videoID: ready.ID().String(),
			formats: []string{"mp4", "pptx", "pptx"}, wantErr: request.ErrInvalidFormats,
		},
		{
			name:    "動画の ID の形が違えば VIDEO_INVALID_VIDEO_ID",
			videoID: "x",
			formats: []string{"mp4"},
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name: "ID の形を形式より先に確かめる", videoID: "x", formats: []string{},
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name:    "形式が無ければ REQUEST_INVALID_FORMATS",
			videoID: ready.ID().String(),
			formats: []string{},
			wantErr: request.ErrInvalidFormats,
		},
		{
			name: "形式を動画の有無より先に確かめる", videoID: video.NewID().String(), formats: []string{"mov"},
			wantErr: request.ErrInvalidFormats,
		},
		{
			name:    "無い動画は VIDEO_NOT_FOUND",
			videoID: video.NewID().String(),
			formats: []string{"mp4"},
			wantErr: video.ErrNotFound,
		},
		{
			name:    "削除済みは VIDEO_NOT_FOUND",
			videoID: deleted.ID().String(),
			formats: []string{"mp4"},
			wantErr: video.ErrNotFound,
		},
		{name: "作成中は STATE_CONFLICT", videoID: making.ID().String(), formats: []string{"mp4"}, wantState: "making"},
		{
			name: "動画を読めなければ包んで返す", videoID: ready.ID().String(), formats: []string{"mp4"},
			videoErr: errVideoStore, wantErr: errVideoStore,
		},
		{
			name: "依頼を保存できなければ包んで返す", videoID: ready.ID().String(), formats: []string{"mp4"},
			createErr: errVideoStore, wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: []*video.Video{ready, making, deleted}, err: tt.videoErr}
			exports := &fakeRequestRepository{maxPosition: 4, createErr: tt.createErr}
			notifier := &fakeNotifier{}
			waker := &fakeQueueWaker{}
			uc := NewVideoUsecase(
				VideoRecords{
					Videos: videos, Deletions: videos, Exports: exports, Requests: exports,
					Projects: &fakeProjectRepository{projects: []*project.Project{p}},
					Ranges:   &fakeWatchedRangeRepository{},
				},
				recordingTxManager{}, notifier, VideoClients{Folders: &fakeFolderClient{}, Waker: waker},
			)
			uc.now = func() time.Time { return now }

			got, err := uc.Export(t.Context(), ExportVideoInput{VideoID: tt.videoID, Formats: tt.formats})

			if tt.wantState != "" {
				checkStateConflict(t, err, tt.wantState)
			} else if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Export() error = %v, want %v", err, tt.wantErr)
			}

			sent := exportSent{exports: exports, notifier: notifier, waker: waker}
			if err != nil {
				sent.checkRefused(t)

				return
			}

			sent.checkCreated(t, *got, fmt.Sprintf(
				"%s %s export %v waiting 5 %v %q", p.ID(), ready.ID(), tt.formats, now, "",
			))
		})
	}
}

// exportSent は、書き出しを頼んだ後の、依頼の記録と知らせと処理役の fake。
type exportSent struct {
	exports  *fakeRequestRepository
	notifier *fakeNotifier
	waker    *fakeQueueWaker
}

// checkRefused は、断ったときに、依頼を足さず、知らせず、処理役を起こしていないことを確かめる。
func (s exportSent) checkRefused(t *testing.T) {
	t.Helper()

	exports, notifier, waker := s.exports, s.notifier, s.waker

	if len(exports.requests) != 0 || len(notifier.calls) != 0 || waker.count() != 0 {
		t.Errorf("断った後 = 依頼 %d 件・知らせ %v・起こした %d 回, want 何もしない",
			len(exports.requests), notifier.calls, waker.count())
	}
}

// checkCreated は、トランザクションの中で書き出しの依頼を1件足し（中身は want）、その ID を返し、
// 確定の後に作成キューの変化だけを知らせて処理役を起こしたことを確かめる。動画の状態は変えないので、マップの知らせは出さない。
func (s exportSent) checkCreated(t *testing.T, got ExportVideoOutput, want string) {
	t.Helper()

	exports, notifier, waker := s.exports, s.notifier, s.waker

	if len(exports.requests) != 1 || exports.createdOutsideTx != 0 {
		t.Fatalf("足した依頼 = %d 件（トランザクションの外 %d 回）, want 中で 1 件", len(exports.requests), exports.createdOutsideTx)
	}

	r := exports.requests[0]
	if got != (ExportVideoOutput{RequestID: r.ID().String()}) {
		t.Errorf("Export() = %+v, want 依頼の ID %s", got, r.ID())
	}

	gotRequest := fmt.Sprintf("%s %s %s %v %s %d %v %q", r.ProjectID(), r.VideoID(), r.Kind(), r.Formats(), r.State(),
		r.QueuePosition(), r.CreatedAt(), r.Agent())
	if gotRequest != want {
		t.Errorf("足した依頼 = %s, want %s", gotRequest, want)
	}

	wantCalls := []string{"queue_changed:" + r.ID().String()}
	if !slices.Equal(notifier.calls, wantCalls) || notifier.calledInTx != 0 {
		t.Errorf("知らせ = %v（中 %d 回）, want 確定の後に %v", notifier.calls, notifier.calledInTx, wantCalls)
	}

	if waker.count() != 1 {
		t.Errorf("処理役を起こした = %d 回, want 1", waker.count())
	}
}
