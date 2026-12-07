package watchedrange_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
)

const (
	durationMs = 180000
	maxEndMs   = 24 * 60 * 60 * 1000
)

func TestValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		startMs int64
		endMs   int64
		wantErr error
	}{
		{name: "始まりが 0 で終わりがその後なら通す", startMs: 0, endMs: 1},
		{name: "終わりが上限ちょうどなら通す", startMs: maxEndMs - 1, endMs: maxEndMs},
		{name: "始まりが負なら ErrInvalidStartMs", startMs: -1, endMs: 10, wantErr: watchedrange.ErrInvalidStartMs},
		{
			name:    "始まりが上限で終わりと同じなら ErrInvalidStartMs",
			startMs: maxEndMs,
			endMs:   maxEndMs,
			wantErr: watchedrange.ErrInvalidStartMs,
		},
		{name: "始まりが終わりと同じなら ErrInvalidStartMs", startMs: 10, endMs: 10, wantErr: watchedrange.ErrInvalidStartMs},
		{name: "始まりが終わりより後なら ErrInvalidStartMs", startMs: 10, endMs: 5, wantErr: watchedrange.ErrInvalidStartMs},
		{name: "終わりが上限 + 1 なら ErrInvalidEndMs", startMs: 0, endMs: maxEndMs + 1, wantErr: watchedrange.ErrInvalidEndMs},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := watchedrange.Validate(tt.startMs, tt.endMs); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	ready := readyVideo(durationMs)
	making := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateMaking})

	tests := []struct {
		name    string
		v       *video.Video
		startMs int64
		endMs   int64
		wantErr error
	}{
		{name: "動画の長さちょうどまでの範囲を作る", v: ready, startMs: 5000, endMs: durationMs},
		{
			name:    "動画の長さ + 1 なら ErrInvalidEndMs",
			v:       ready,
			startMs: 5000,
			endMs:   durationMs + 1,
			wantErr: watchedrange.ErrInvalidEndMs,
		},
		{
			name:    "作成中の動画は長さが 0 なので ErrInvalidEndMs",
			v:       making,
			startMs: 0,
			endMs:   1,
			wantErr: watchedrange.ErrInvalidEndMs,
		},
		{
			name:    "始まりが負なら長さより先に ErrInvalidStartMs",
			v:       ready,
			startMs: -1,
			endMs:   durationMs + 1,
			wantErr: watchedrange.ErrInvalidStartMs,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := watchedrange.New(tt.v, tt.startMs, tt.endMs)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.VideoID() != tt.v.ID() || got.StartMs() != tt.startMs || got.EndMs() != tt.endMs {
				t.Errorf(
					"New() = %v %d-%d, want %v %d-%d",
					got.VideoID(),
					got.StartMs(),
					got.EndMs(),
					tt.v.ID(),
					tt.startMs,
					tt.endMs,
				)
			}
		})
	}
}

func TestWatchedRange_Merge(t *testing.T) {
	t.Parallel()

	id := video.NewID()
	other := video.NewID()
	at := func(startMs, endMs int64) *watchedrange.WatchedRange {
		return watchedrange.Reconstruct(id, startMs, endMs)
	}

	tests := []struct {
		name      string
		saved     []*watchedrange.WatchedRange
		r         *watchedrange.WatchedRange
		wantStart int64
		wantEnd   int64
	}{
		{name: "保存した範囲が無ければそのまま", r: at(10, 20), wantStart: 10, wantEnd: 20},
		{
			name:      "離れた範囲は取り込まない",
			saved:     []*watchedrange.WatchedRange{at(0, 5), at(30, 40)},
			r:         at(10, 20),
			wantStart: 10,
			wantEnd:   20,
		},
		{
			name:      "重なる範囲を1つにまとめる",
			saved:     []*watchedrange.WatchedRange{at(15, 25)},
			r:         at(10, 20),
			wantStart: 10,
			wantEnd:   25,
		},
		{
			name:      "隣り合う範囲を1つにまとめる",
			saved:     []*watchedrange.WatchedRange{at(0, 10), at(20, 30)},
			r:         at(10, 20),
			wantStart: 0,
			wantEnd:   30,
		},
		{
			name:      "同じ範囲の再送は変わらない",
			saved:     []*watchedrange.WatchedRange{at(10, 20)},
			r:         at(10, 20),
			wantStart: 10,
			wantEnd:   20,
		},
		{
			name:      "含まれる範囲は広い方になる",
			saved:     []*watchedrange.WatchedRange{at(0, 100)},
			r:         at(10, 20),
			wantStart: 0,
			wantEnd:   100,
		},
		{
			name:      "広げた先に届いた範囲もまとめる",
			saved:     []*watchedrange.WatchedRange{at(0, 5), at(5, 12)},
			r:         at(10, 20),
			wantStart: 0,
			wantEnd:   20,
		},
		{
			name:      "ほかの動画の範囲は取り込まない",
			saved:     []*watchedrange.WatchedRange{watchedrange.Reconstruct(other, 0, 100)},
			r:         at(10, 20),
			wantStart: 10,
			wantEnd:   20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.r.Merge(tt.saved)
			if got.VideoID() != id || got.StartMs() != tt.wantStart || got.EndMs() != tt.wantEnd {
				t.Errorf("Merge() = %d-%d, want %d-%d", got.StartMs(), got.EndMs(), tt.wantStart, tt.wantEnd)
			}
		})
	}
}

func readyVideo(durationMs int64) *video.Video {
	return video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, DurationMs: durationMs})
}
