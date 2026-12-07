package video_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestNewDerive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	ready := parentVideo(video.StateReady)

	tests := []struct {
		name      string
		parent    *video.Video
		cutTimeMs int64
		term      string
		wantTerm  string
		wantErr   error
	}{
		{
			name:      "用語を仮の題にして作成中で作る",
			parent:    ready,
			cutTimeMs: 3100,
			term:      "io.Copy",
			wantTerm:  "io.Copy",
		},
		{name: "用語の前後の空白を除く", parent: ready, term: "　io.Copy ", wantTerm: "io.Copy"},
		{name: "切り出し点が 0 なら作れる", parent: ready, term: "a", wantTerm: "a"},
		{name: "切り出し点が長さ - 1 なら作れる", parent: ready, cutTimeMs: 59999, term: "a", wantTerm: "a"},
		{
			name: "用語がちょうど100文字なら作れる", parent: ready,
			term: strings.Repeat("あ", 100), wantTerm: strings.Repeat("あ", 100),
		},
		{
			name:    "用語が101文字なら ErrInvalidTerm",
			parent:  ready,
			term:    strings.Repeat("あ", 101),
			wantErr: video.ErrInvalidTerm,
		},
		{
			name:    "用語が空白だけなら ErrInvalidTerm",
			parent:  ready,
			term:    " \t",
			wantErr: video.ErrInvalidTerm,
		},
		{
			name:      "切り出し点が -1 なら ErrInvalidCutTimeMs",
			parent:    ready,
			cutTimeMs: -1,
			term:      "a",
			wantErr:   video.ErrInvalidCutTimeMs,
		},
		{
			name:      "切り出し点が長さなら ErrInvalidCutTimeMs",
			parent:    ready,
			cutTimeMs: 60000,
			term:      "a",
			wantErr:   video.ErrInvalidCutTimeMs,
		},
		{
			name:    "切り出し元が作成中なら ErrInvalidTransition",
			parent:  parentVideo(video.StateMaking),
			term:    "a",
			wantErr: video.ErrInvalidTransition,
		},
		{
			name:    "切り出し元が削除済みなら ErrNotFound",
			parent:  parentVideo(video.StateDeleted),
			term:    "a",
			wantErr: video.ErrNotFound,
		},
		{
			name:    "用語と切り出し元の両方が正しくなければ、用語の誤りを先に返す",
			parent:  parentVideo(video.StateMaking),
			term:    "",
			wantErr: video.ErrInvalidTerm,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := video.NewDerive(tt.parent, tt.cutTimeMs, tt.term, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewDerive() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			cut, ok := got.Cut()
			wantCut := video.Cut{ParentID: tt.parent.ID(), TimeMs: tt.cutTimeMs, Term: tt.wantTerm}

			if !ok || cut != wantCut || got.Title() != tt.wantTerm || got.ProjectID() != tt.parent.ProjectID() ||
				got.State() != video.StateMaking || got.Revision() != 0 || got.TitleEdited() ||
				!got.CreatedAt().Equal(now) || got.FolderName() != "videos/"+got.ID().String() {
				t.Errorf("NewDerive() = cut %+v(%v) 題 %q %q %q rev=%d, want cut %+v 題 %q 作成中 rev=0",
					cut, ok, got.Title(), got.ProjectID(), got.State(), got.Revision(), wantCut, tt.wantTerm)
			}
		})
	}
}

func TestVideo_AdoptDeckTitle(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	derive := func(titleEdited bool) *video.Video {
		return video.Reconstruct(video.Record{
			ID: video.NewID(), ProjectID: project.NewID(),
			Cut:   &video.Cut{ParentID: video.NewID(), TimeMs: 1000, Term: "io.Copy"},
			Title: "io.Copy", FolderName: "videos/d", State: video.StateMaking, TitleEdited: titleEdited,
			Revision: 2, CreatedAt: now, UpdatedAt: now,
		})
	}
	root := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: project.NewID(), Title: "第3回 io", FolderName: "videos/r",
		State: video.StateMaking, Revision: 2, CreatedAt: now, UpdatedAt: now,
	})

	tests := []struct {
		name      string
		video     *video.Video
		deckTitle string
		wantTitle string
	}{
		{name: "派生はデッキの題の前後の空白を除いて題にする", video: derive(false), deckTitle: " io.Copy のしくみ\n", wantTitle: "io.Copy のしくみ"},
		{
			name:      "デッキの題がちょうど100文字なら題にする",
			video:     derive(false),
			deckTitle: strings.Repeat("あ", 100),
			wantTitle: strings.Repeat("あ", 100),
		},
		{name: "デッキの題が101文字なら仮の題のまま", video: derive(false), deckTitle: strings.Repeat("あ", 101), wantTitle: "io.Copy"},
		{name: "デッキの題が無ければ仮の題のまま", video: derive(false), deckTitle: "  ", wantTitle: "io.Copy"},
		{name: "学習者が題を変えていれば変えない", video: derive(true), deckTitle: "io.Copy のしくみ", wantTitle: "io.Copy"},
		{name: "元の動画は変えない", video: root, deckTitle: "io.Copy のしくみ", wantTitle: "第3回 io"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.video.AdoptDeckTitle(tt.deckTitle)

			if tt.video.Title() != tt.wantTitle || tt.video.Revision() != 2 {
				t.Errorf(
					"AdoptDeckTitle() 題 = %q rev=%d, want %q rev=2",
					tt.video.Title(),
					tt.video.Revision(),
					tt.wantTitle,
				)
			}
		})
	}
}

func TestValidateTerm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		term    string
		wantErr error
	}{
		{name: "1文字なら通る", term: "a"},
		{name: "前後の空白を除いて100文字なら通る", term: " " + strings.Repeat("あ", 100) + " "},
		{name: "101文字なら ErrInvalidTerm", term: strings.Repeat("あ", 101), wantErr: video.ErrInvalidTerm},
		{name: "空なら ErrInvalidTerm", term: "", wantErr: video.ErrInvalidTerm},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := video.ValidateTerm(tt.term); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateTerm() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCutTimeMs(t *testing.T) {
	t.Parallel()

	const day = 24 * 60 * 60 * 1000

	tests := []struct {
		name    string
		timeMs  int64
		wantErr error
	}{
		{name: "0 なら通る", timeMs: 0},
		{name: "24時間 - 1 なら通る", timeMs: day - 1},
		{name: "-1 なら ErrInvalidCutTimeMs", timeMs: -1, wantErr: video.ErrInvalidCutTimeMs},
		{name: "24時間なら ErrInvalidCutTimeMs", timeMs: day, wantErr: video.ErrInvalidCutTimeMs},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := video.ValidateCutTimeMs(tt.timeMs); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateCutTimeMs() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// parentVideo は、長さ 60000 ミリ秒で状態が state の切り出し元を作る。
func parentVideo(state video.State) *video.Video {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	var duration int64
	if state == video.StateReady {
		duration = 60000
	}

	return video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: project.NewID(), Title: "第3回 io", FolderName: "videos/p",
		State: state, DurationMs: duration, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})
}
