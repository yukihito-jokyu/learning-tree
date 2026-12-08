package video_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestVideo_MarkContentFixed(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	tests := []struct {
		name         string
		state        video.State
		revision     int64
		wantChanged  bool
		wantErr      error
		wantContent  int64
		wantRevision int64
	}{
		{name: "完了の動画は版を上げる", state: video.StateReady, revision: 3, wantChanged: true, wantContent: 3, wantRevision: 6},
		{name: "今の版と同じなら変えない", state: video.StateReady, revision: 2, wantContent: 2, wantRevision: 5},
		{name: "今の版より小さければ変えない", state: video.StateReady, revision: 1, wantContent: 2, wantRevision: 5},
		{
			name: "作成中は断る", state: video.StateMaking, revision: 3, wantErr: video.ErrInvalidTransition,
			wantContent: 2, wantRevision: 5,
		},
		{
			name: "削除済みは断る", state: video.StateDeleted, revision: 3, wantErr: video.ErrInvalidTransition,
			wantContent: 2, wantRevision: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{
				ID: video.NewID(), State: tt.state, ContentRevision: 2, Revision: 5, UpdatedAt: created,
			})

			changed, err := v.MarkContentFixed(tt.revision, now)
			if !errors.Is(err, tt.wantErr) || changed != tt.wantChanged {
				t.Fatalf("MarkContentFixed() = %v, %v, want %v, %v", changed, err, tt.wantChanged, tt.wantErr)
			}

			if v.ContentRevision() != tt.wantContent || v.Revision() != tt.wantRevision {
				t.Errorf("content = %d, revision = %d, want %d, %d",
					v.ContentRevision(), v.Revision(), tt.wantContent, tt.wantRevision)
			}

			if changed && !v.UpdatedAt().Equal(now) {
				t.Errorf("UpdatedAt() = %v, want %v", v.UpdatedAt(), now)
			}
		})
	}
}

func TestVideo_MarkVoiceRemade(t *testing.T) {
	t.Parallel()

	testMarkRemade(t, (*video.Video).MarkVoiceRemade)
}

// 指示での手直しで作成の AI が直した後も、声の作り直しと同じ規則で内容の版と長さを書く
func TestVideo_MarkInstructFixed(t *testing.T) {
	t.Parallel()

	testMarkRemade(t, (*video.Video).MarkInstructFixed)
}

func TestValidateExpectedContentRevision(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		revision int64
		wantErr  error
	}{
		{name: "1", revision: 1},
		{name: "0", revision: 0, wantErr: video.ErrInvalidExpectedContentRevision},
		{name: "負", revision: -1, wantErr: video.ErrInvalidExpectedContentRevision},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := video.ValidateExpectedContentRevision(tt.revision); !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateExpectedContentRevision() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// testMarkRemade は、作り直した後に内容の版を1増やして長さを書く mark を、長さと状態の組で確かめる。
func testMarkRemade(t *testing.T, mark func(v *video.Video, durationMs int64, now time.Time) (bool, error)) {
	t.Helper()

	now := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		state       video.State
		durationMs  int64
		wantChanged bool
		wantErr     error
		wantContent int64
	}{
		{name: "長さが同じ", state: video.StateReady, durationMs: 60000, wantContent: 3},
		{name: "長さが変わった", state: video.StateReady, durationMs: 61000, wantChanged: true, wantContent: 3},
		{name: "長さが 0", state: video.StateReady, durationMs: 0, wantErr: video.ErrInvalidDurationMs, wantContent: 2},
		{
			name: "24時間を超える", state: video.StateReady, durationMs: 24*60*60*1000 + 1,
			wantErr: video.ErrInvalidDurationMs, wantContent: 2,
		},
		{
			name: "削除済みは断る", state: video.StateDeleted, durationMs: 60000,
			wantErr: video.ErrInvalidTransition, wantContent: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{
				ID: video.NewID(), State: tt.state, DurationMs: 60000, ContentRevision: 2, Revision: 5,
			})

			changed, err := mark(v, tt.durationMs, now)
			if !errors.Is(err, tt.wantErr) || changed != tt.wantChanged {
				t.Fatalf("mark() = %v, %v, want %v, %v", changed, err, tt.wantChanged, tt.wantErr)
			}

			if v.ContentRevision() != tt.wantContent {
				t.Errorf("ContentRevision() = %d, want %d", v.ContentRevision(), tt.wantContent)
			}

			if err == nil && (v.DurationMs() != tt.durationMs || v.Revision() != 6) {
				t.Errorf("duration = %d, revision = %d", v.DurationMs(), v.Revision())
			}
		})
	}
}
