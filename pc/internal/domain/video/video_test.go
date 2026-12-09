package video_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

func TestNewRoot(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	projectID := project.NewID()

	tests := []struct {
		name      string
		title     string
		wantTitle string
		wantErr   error
	}{
		{name: "題を渡すと作成中で作れる", title: "行列の固有値", wantTitle: "行列の固有値"},
		{name: "題の前後の空白を除く", title: "  行列の固有値\t", wantTitle: "行列の固有値"},
		{name: "題がちょうど100文字なら作れる", title: strings.Repeat("あ", 100), wantTitle: strings.Repeat("あ", 100)},
		{name: "題が101文字なら ErrInvalidTitle", title: strings.Repeat("あ", 101), wantErr: video.ErrInvalidTitle},
		{name: "題が空なら ErrInvalidTitle", title: "", wantErr: video.ErrInvalidTitle},
		{name: "題が空白だけなら ErrInvalidTitle", title: " \t　", wantErr: video.ErrInvalidTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := video.NewRoot(projectID, tt.title, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewRoot() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Title() != tt.wantTitle || got.ProjectID() != projectID || got.State() != video.StateMaking ||
				got.Revision() != 0 || !got.CreatedAt().Equal(now) || !got.UpdatedAt().Equal(now) {
				t.Errorf("NewRoot() = %q %q %q rev=%d, want %q %q making rev=0",
					got.Title(), got.ProjectID(), got.State(), got.Revision(), tt.wantTitle, projectID)
			}

			if want := "videos/" + got.ID().String(); got.FolderName() != want {
				t.Errorf("FolderName() = %q, want %q", got.FolderName(), want)
			}
		})
	}
}

func TestValidateTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{name: "1文字なら通る", title: "a"},
		{name: "前後の空白を除いて100文字なら通る", title: " " + strings.Repeat("あ", 100) + " "},
		{name: "101文字なら ErrInvalidTitle", title: strings.Repeat("あ", 101), wantErr: video.ErrInvalidTitle},
		{name: "空白だけなら ErrInvalidTitle", title: "  ", wantErr: video.ErrInvalidTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := video.ValidateTitle(tt.title); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateTitle() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestVideo_MarkReady(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		state    video.State
		duration int64
		wantErr  error
	}{
		{name: "作成中を完了にし、長さと内容の版 1 を持つ", state: video.StateMaking, duration: 183000},
		{name: "長さ 1 ミリ秒は受ける", state: video.StateMaking, duration: 1},
		{name: "長さ 24 時間ちょうどは受ける", state: video.StateMaking, duration: 86_400_000},
		{
			name:     "長さ 0 は ErrInvalidDurationMs",
			state:    video.StateMaking,
			duration: 0,
			wantErr:  video.ErrInvalidDurationMs,
		},
		{
			name:     "長さ 24 時間 + 1 ミリ秒は ErrInvalidDurationMs",
			state:    video.StateMaking,
			duration: 86_400_001,
			wantErr:  video.ErrInvalidDurationMs,
		},
		{
			name:     "完了は ErrInvalidTransition",
			state:    video.StateReady,
			duration: 1000,
			wantErr:  video.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), Title: "行列", State: tt.state, Revision: 2})

			err := v.MarkReady(tt.duration, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("MarkReady() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if v.ContentRevision() != 0 {
					t.Errorf("断った後の内容の版 = %d, want 0 のまま", v.ContentRevision())
				}

				return
			}

			if v.State() != video.StateReady || v.DurationMs() != tt.duration || v.Revision() != 3 ||
				v.ContentRevision() != 1 || !v.UpdatedAt().Equal(now) {
				t.Errorf("MarkReady() の後 = %s %d 版 %d 内容の版 %d %v",
					v.State(), v.DurationMs(), v.Revision(), v.ContentRevision(), v.UpdatedAt())
			}
		})
	}
}

func TestVideo_Rename(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		state     video.State
		title     string
		wantTitle string
		wantErr   error
	}{
		{name: "完了の動画の題を変え、前後の空白を除く", state: video.StateReady, title: "  第1回 fmt の基本  ", wantTitle: "第1回 fmt の基本"},
		{name: "作成中の動画の題も変えられる", state: video.StateMaking, title: "io.Reader とは", wantTitle: "io.Reader とは"},
		{name: "1文字は受ける", state: video.StateReady, title: "a", wantTitle: "a"},
		{
			name:      "100文字ちょうどは受ける",
			state:     video.StateReady,
			title:     strings.Repeat("あ", 100),
			wantTitle: strings.Repeat("あ", 100),
		},
		{
			name:    "101文字は ErrInvalidTitle",
			state:   video.StateReady,
			title:   strings.Repeat("あ", 101),
			wantErr: video.ErrInvalidTitle,
		},
		{name: "空白だけは ErrInvalidTitle", state: video.StateReady, title: "   ", wantErr: video.ErrInvalidTitle},
		{name: "削除済みは ErrNotFound", state: video.StateDeleted, title: "新しい題", wantErr: video.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{
				ID: video.NewID(), Title: "元の題", State: tt.state, Revision: 2, UpdatedAt: created,
			})

			err := v.Rename(tt.title, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Rename() error = %v, want %v", err, tt.wantErr)
			}

			// 断ったときは何も変えない
			want := fmt.Sprintf("%q 印 false 版 2 %v", "元の題", created)
			if tt.wantErr == nil {
				want = fmt.Sprintf("%q 印 true 版 3 %v", tt.wantTitle, now)
			}

			got := fmt.Sprintf("%q 印 %v 版 %d %v", v.Title(), v.TitleEdited(), v.Revision(), v.UpdatedAt())
			if got != want {
				t.Errorf("Rename() の後 = %s, want %s", got, want)
			}
		})
	}
}

func TestVideo_Delete(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	group := video.NewDeleteGroupID()

	tests := []struct {
		name    string
		state   video.State
		wantErr error
	}{
		{name: "完了の動画に削除の印とまとまりを付ける", state: video.StateReady},
		{name: "作成中は ErrInvalidTransition", state: video.StateMaking, wantErr: video.ErrInvalidTransition},
		{name: "削除済みは ErrNotFound", state: video.StateDeleted, wantErr: video.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), State: tt.state, Revision: 2, UpdatedAt: created})

			err := v.Delete(group, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, want %v", err, tt.wantErr)
			}

			// 断ったときは何も変えない
			want := fmt.Sprintf("%s %v %q 版 2 %v", tt.state, time.Time{}, "", created)
			if tt.wantErr == nil {
				want = fmt.Sprintf("deleted %v %q 版 3 %v", now, group, now)
			}

			got := fmt.Sprintf(
				"%s %v %q 版 %d %v",
				v.State(),
				v.DeletedAt(),
				v.DeleteGroupID(),
				v.Revision(),
				v.UpdatedAt(),
			)
			if got != want {
				t.Errorf("Delete() の後 = %s, want %s", got, want)
			}
		})
	}
}

func TestCleanupCutoff(t *testing.T) {
	t.Parallel()

	deletedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		// afterMs は、削除してから今までのミリ秒
		afterMs int64
		want    bool
	}{
		{name: "30日の1ミリ秒前は対象にしない（元に戻せる）", afterMs: 2592000000 - 1, want: false},
		{name: "ちょうど30日は対象にする", afterMs: 2592000000, want: true},
		{name: "30日の1ミリ秒後も対象にする", afterMs: 2592000000 + 1, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			now := deletedAt.Add(time.Duration(tt.afterMs) * time.Millisecond)

			got := !deletedAt.After(video.CleanupCutoff(now))
			if got != tt.want {
				t.Errorf("削除した時刻 <= CleanupCutoff(今) = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVideo_Restore(t *testing.T) {
	t.Parallel()

	deleted := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	deadline := deleted.Add(2592000000 * time.Millisecond)
	group := video.NewDeleteGroupID()

	tests := []struct {
		name    string
		state   video.State
		now     time.Time
		wantErr error
	}{
		{name: "期限の1ミリ秒前は元に戻せる", state: video.StateDeleted, now: deadline.Add(-time.Millisecond)},
		{name: "期限と等しいときは ErrExpired", state: video.StateDeleted, now: deadline, wantErr: video.ErrExpired},
		{
			name:    "期限の後は ErrExpired",
			state:   video.StateDeleted,
			now:     deadline.Add(time.Millisecond),
			wantErr: video.ErrExpired,
		},
		{name: "完了は ErrInvalidTransition", state: video.StateReady, now: deleted, wantErr: video.ErrInvalidTransition},
		{
			name:    "作成中は ErrInvalidTransition",
			state:   video.StateMaking,
			now:     deleted,
			wantErr: video.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := video.Record{ID: video.NewID(), State: tt.state, Revision: 3, UpdatedAt: deleted}
			if tt.state == video.StateDeleted {
				rec.DeletedAt = deleted
				rec.DeleteGroupID = group
			}

			v := video.Reconstruct(rec)

			err := v.Restore(tt.now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Restore() error = %v, want %v", err, tt.wantErr)
			}

			// 断ったときは何も変えない
			want := fmt.Sprintf("%s %v %q 版 3 %v", tt.state, rec.DeletedAt, rec.DeleteGroupID, deleted)
			if tt.wantErr == nil {
				want = fmt.Sprintf("ready %v %q 版 4 %v", time.Time{}, "", tt.now)
			}

			got := fmt.Sprintf(
				"%s %v %q 版 %d %v",
				v.State(),
				v.DeletedAt(),
				v.DeleteGroupID(),
				v.Revision(),
				v.UpdatedAt(),
			)
			if got != want {
				t.Errorf("Restore() の後 = %s, want %s", got, want)
			}
		})
	}
}

func TestVideo_RestoreDeadline(t *testing.T) {
	t.Parallel()

	deleted := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	v := video.Reconstruct(video.Record{State: video.StateDeleted, DeletedAt: deleted})

	// 設計書の「削除の30日は2592000000ミリ秒」
	want := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	if got := v.RestoreDeadline(); !got.Equal(want) {
		t.Errorf("RestoreDeadline() = %v, want %v", got, want)
	}
}

func TestParseDeleteGroupID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    video.DeleteGroupID
		wantErr error
	}{
		{
			name:  "大文字の UUID は小文字にそろえる",
			input: "0F8FAD5B-D9CB-469F-A165-70867728950E",
			want:  "0f8fad5b-d9cb-469f-a165-70867728950e",
		},
		{name: "UUID でなければ ErrInvalidDeleteGroupID", input: "abc", wantErr: video.ErrInvalidDeleteGroupID},
		{name: "空は ErrInvalidDeleteGroupID", input: "", wantErr: video.ErrInvalidDeleteGroupID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := video.ParseDeleteGroupID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseDeleteGroupID() error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseDeleteGroupID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    video.ID
		wantErr error
	}{
		{
			name:  "小文字の UUID はそのまま ID になる",
			input: "0f8fad5b-d9cb-469f-a165-70867728950e",
			want:  video.ID("0f8fad5b-d9cb-469f-a165-70867728950e"),
		},
		{
			name:  "大文字の UUID は小文字にそろえる",
			input: "0F8FAD5B-D9CB-469F-A165-70867728950E",
			want:  video.ID("0f8fad5b-d9cb-469f-a165-70867728950e"),
		},
		{name: "空なら ErrInvalidVideoID", input: "", wantErr: video.ErrInvalidVideoID},
		{name: "UUID の形でなければ ErrInvalidVideoID", input: "../index.html", wantErr: video.ErrInvalidVideoID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := video.ParseID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("ParseID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVideo_Playable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state video.State
		want  bool
	}{
		{name: "完了なら再生できる", state: video.StateReady, want: true},
		{name: "作成中なら再生できない", state: video.StateMaking, want: false},
		{name: "削除済みなら再生できない", state: video.StateDeleted, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: project.NewID(), State: tt.state})
			if got := v.Playable(); got != tt.want {
				t.Errorf("Playable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVideo_Cut(t *testing.T) {
	t.Parallel()

	parent := video.NewID()

	tests := []struct {
		name   string
		cut    *video.Cut
		want   video.Cut
		wantOK bool
	}{
		{name: "元の動画は切り出し元を持たない", cut: nil, want: video.Cut{}, wantOK: false},
		{
			name:   "派生は親と切り出し点と用語を返す",
			cut:    &video.Cut{ParentID: parent, TimeMs: 134000, Term: "io.Reader"},
			want:   video.Cut{ParentID: parent, TimeMs: 134000, Term: "io.Reader"},
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: project.NewID(), Cut: tt.cut})

			got, ok := v.Cut()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Cut() = %+v, %v, want %+v, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestReconstruct_CopiesCut(t *testing.T) {
	t.Parallel()

	cut := &video.Cut{ParentID: video.NewID(), TimeMs: 1000, Term: "EOF"}
	v := video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: project.NewID(), Cut: cut})
	cut.Term = "書き換えた"

	if got, _ := v.Cut(); got.Term != "EOF" {
		t.Errorf("Cut().Term = %q, want %q（渡した値を後から書き換えても動画は変わらない）", got.Term, "EOF")
	}
}

func TestVideo_MarkMP4Exported(t *testing.T) {
	t.Parallel()

	updated := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	before := int64(1)

	tests := []struct {
		name    string
		state   video.State
		mp4     *int64
		want    string
		wantErr error
	}{
		{name: "初めて書き出すと今の内容の版になる", state: video.StateReady, want: "3 true"},
		{name: "前の書き出しの版を今の内容の版に変える", state: video.StateReady, mp4: &before, want: "3 true"},
		{
			name:    "作成中は ErrInvalidTransition で変えない",
			state:   video.StateMaking,
			want:    "0 false",
			wantErr: video.ErrInvalidTransition,
		},
		{
			name:    "削除済みは ErrInvalidTransition で変えない",
			state:   video.StateDeleted,
			mp4:     &before,
			want:    "1 true",
			wantErr: video.ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{
				ID:              video.NewID(),
				State:           tt.state,
				ContentRevision: 3,
				MP4Revision:     tt.mp4,
				Revision:        2,
				UpdatedAt:       updated,
			})

			err := v.MarkMP4Exported()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("MarkMP4Exported() error = %v, want %v", err, tt.wantErr)
			}

			// 版と最後に変えた時刻は、書き出しでは変えない
			rev, ok := v.MP4Revision()
			got := fmt.Sprintf("%d %v", rev, ok)

			if got != tt.want || v.Revision() != 2 || !v.UpdatedAt().Equal(updated) {
				t.Errorf(
					"MarkMP4Exported() の後 = %s 版 %d %v, want %s 版 2 %v",
					got,
					v.Revision(),
					v.UpdatedAt(),
					tt.want,
					updated,
				)
			}
		})
	}
}

// ナレーションを作った声を参照の形で記録し、版と最後に変えた時刻は変えない（完了か声の作り直しが同じ書き込みで変える）。
func TestVideo_NarrateWith(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sel  voice.Selection
		want string
	}{
		{name: "VOICEVOX の話者", sel: voice.FromSettings("voicevox:8", ""), want: "voicevox:8"},
		{name: "形の合わない参照は、選び方と同じく代わりの話者になる", sel: voice.FromSettings("bad", ""), want: "voicevox:3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, Revision: 4})
			v.NarrateWith(tt.sel)

			if v.Voice() != tt.want || v.Revision() != 4 || !v.UpdatedAt().IsZero() {
				t.Errorf("Voice() = %q 版 %d %v, want %q 版 4", v.Voice(), v.Revision(), v.UpdatedAt(), tt.want)
			}
		})
	}
}
