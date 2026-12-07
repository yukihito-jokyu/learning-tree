package usecase

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
)

func TestWatchedRangeUsecase_Update(t *testing.T) {
	t.Parallel()

	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go"})
	pid := p.ID().String()
	ready := videoFixture(p.ID(), "第1回 fmt", video.StateReady, 180000)
	making := videoFixture(p.ID(), "第2回 io", video.StateMaking, 0)
	deleted := videoFixture(p.ID(), "消した", video.StateDeleted, 60000)
	elsewhere := videoFixture(project.NewID(), "別の動画", video.StateReady, 180000)
	saved := []*watchedrange.WatchedRange{
		watchedrange.Reconstruct(ready.ID(), 0, 10000),
		watchedrange.Reconstruct(ready.ID(), 20000, 30000),
		watchedrange.Reconstruct(ready.ID(), 50000, 60000),
	}

	tests := []struct {
		name       string
		videoErr   error
		rangeErr   error
		replaceErr error
		input      UpdateWatchedRangeInput
		want       []string
		wantErr    error
	}{
		{
			name:  "重なる範囲と隣り合う範囲を1つにまとめ、離れた範囲は残す",
			input: UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 10000, EndMs: 25000},
			want:  []string{"50000-60000", "0-30000"},
		},
		{
			name:  "同じ範囲の再送は結果を変えない",
			input: UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 20000, EndMs: 30000},
			want:  []string{"0-10000", "50000-60000", "20000-30000"},
		},
		{
			name: "動画の長さちょうどまで保存する",
			input: UpdateWatchedRangeInput{
				ProjectID: pid,
				VideoID:   ready.ID().String(),
				StartMs:   170000,
				EndMs:     180000,
			},
			want: []string{"0-10000", "20000-30000", "50000-60000", "170000-180000"},
		},
		{
			name: "動画の長さ + 1 なら ErrInvalidEndMs",
			input: UpdateWatchedRangeInput{
				ProjectID: pid,
				VideoID:   ready.ID().String(),
				StartMs:   170000,
				EndMs:     180001,
			},
			wantErr: watchedrange.ErrInvalidEndMs,
		},
		{
			name:    "始まりが負なら ErrInvalidStartMs",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: -1, EndMs: 1000},
			wantErr: watchedrange.ErrInvalidStartMs,
		},
		{
			name:    "始まりが終わり以上なら ErrInvalidStartMs",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 1000, EndMs: 1000},
			wantErr: watchedrange.ErrInvalidStartMs,
		},
		{
			name:    "範囲の値は動画の有無より先に確かめる",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: video.NewID().String(), StartMs: -1, EndMs: 1000},
			wantErr: watchedrange.ErrInvalidStartMs,
		},
		{
			name:    "作成中の動画は長さが 0 なので ErrInvalidEndMs",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: making.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: watchedrange.ErrInvalidEndMs,
		},
		{
			name:    "プロジェクトの ID の形が違えば ErrInvalidProjectID",
			input:   UpdateWatchedRangeInput{ProjectID: "x", VideoID: ready.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: project.ErrInvalidProjectID,
		},
		{
			name:    "動画の ID の形が違えば ErrInvalidVideoID",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: "x", StartMs: 0, EndMs: 1000},
			wantErr: video.ErrInvalidVideoID,
		},
		{
			name:    "動画が無ければ ErrNotFound",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: video.NewID().String(), StartMs: 0, EndMs: 1000},
			wantErr: video.ErrNotFound,
		},
		{
			name:    "削除済みの動画は ErrNotFound",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: deleted.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: video.ErrNotFound,
		},
		{
			name:    "ほかのプロジェクトの動画は ErrNotFound",
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: elsewhere.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: video.ErrNotFound,
		},
		{
			name: "動画を読めなければ包んで返す", videoErr: errVideoStore,
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: errVideoStore,
		},
		{
			name: "範囲を読めなければ包んで返す", rangeErr: errVideoStore,
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: errVideoStore,
		},
		{
			name: "範囲を書けなければ包んで返す", replaceErr: errVideoStore,
			input:   UpdateWatchedRangeInput{ProjectID: pid, VideoID: ready.ID().String(), StartMs: 0, EndMs: 1000},
			wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			videos := &fakeVideoRepository{videos: []*video.Video{ready, making, deleted, elsewhere}, err: tt.videoErr}
			ranges := &fakeWatchedRangeRepository{
				ranges:     slices.Clone(saved),
				err:        tt.rangeErr,
				replaceErr: tt.replaceErr,
			}
			uc := NewWatchedRangeUsecase(ranges, videos, recordingTxManager{})

			err := uc.Update(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			want := tt.want
			if tt.wantErr != nil {
				want = rangeTexts(saved) // 失敗したら記録を変えない
			}

			if got := rangeTexts(ranges.ranges); !slices.Equal(got, want) {
				t.Errorf("保存した範囲 = %v, want %v", got, want)
			}

			if ranges.replacedOutside != 0 {
				t.Errorf("Replace をトランザクションの外で %d 回呼んだ", ranges.replacedOutside)
			}
		})
	}
}

// rangeTexts は、範囲を「始まり-終わり」の文字に並べる。
func rangeTexts(ranges []*watchedrange.WatchedRange) []string {
	out := make([]string, 0, len(ranges))
	for _, r := range ranges {
		out = append(out, fmt.Sprintf("%d-%d", r.StartMs(), r.EndMs()))
	}

	return out
}
