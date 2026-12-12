package youtubeupload_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

const maxIDLength = 64

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    youtubeupload.ID
		wantErr error
	}{
		{name: "YouTube の 11 文字の ID を通す", input: "dQw4w9WgXcQ", want: "dQw4w9WgXcQ"},
		{name: "「-」と「_」を通す", input: "a-b_c", want: "a-b_c"},
		{
			name:  "上限ちょうどの長さを通す",
			input: strings.Repeat("a", maxIDLength),
			want:  youtubeupload.ID(strings.Repeat("a", maxIDLength)),
		},
		{name: "空なら ErrInvalidYouTubeVideoID", input: "", wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
		{
			name:    "上限 + 1 の長さなら ErrInvalidYouTubeVideoID",
			input:   strings.Repeat("a", maxIDLength+1),
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{
			name:    "住所の区切りを含めば ErrInvalidYouTubeVideoID",
			input:   "abc/def",
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{
			name:    "HTML の記号を含めば ErrInvalidYouTubeVideoID",
			input:   `a"><b`,
			wantErr: youtubeupload.ErrInvalidYouTubeVideoID,
		},
		{name: "全角の英字を含めば ErrInvalidYouTubeVideoID", input: "ａｂｃ", wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := youtubeupload.ParseID(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Fatalf("ParseID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	v := video.Reconstruct(video.Record{
		ID: video.NewID(), ProjectID: project.NewID(), State: video.StateReady, ContentRevision: 3,
	})

	u, err := youtubeupload.New("dQw4w9WgXcQ", v.ID(), v.ProjectID(), 3, now)
	if err != nil {
		t.Fatal(err)
	}

	want := youtubeupload.Record{
		ID:              "dQw4w9WgXcQ",
		VideoID:         v.ID(),
		ProjectID:       v.ProjectID(),
		ContentRevision: 3,
		Privacy:         youtubeupload.PrivacyUnlisted,
		Current:         true,
		UploadedAt:      now,
	}

	got := youtubeupload.Record{
		ID:               u.ID(),
		VideoID:          u.VideoID(),
		ProjectID:        u.ProjectID(),
		ContentRevision:  u.ContentRevision(),
		Privacy:          u.Privacy(),
		Current:          u.Current(),
		UploadedAt:       u.UploadedAt(),
		PrivacyChangedAt: u.PrivacyChangedAt(),
	}
	if got != want {
		t.Fatalf("New() = %+v, want %+v", got, want)
	}
}

// 形の違う ID と、範囲の外の内容の版は断る。
func TestNew_invalid(t *testing.T) {
	t.Parallel()

	v := video.Reconstruct(video.Record{ID: video.NewID(), ProjectID: project.NewID(), State: video.StateReady})

	tests := []struct {
		name     string
		id       youtubeupload.ID
		revision int64
		wantErr  error
	}{
		{name: "空の ID", id: "", revision: 1, wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
		{name: "住所に入れられない文字の ID", id: "a<b", revision: 1, wantErr: youtubeupload.ErrInvalidYouTubeVideoID},
		{name: "版が 0", id: "dQw4w9WgXcQ", revision: 0, wantErr: youtubeupload.ErrInvalidContentRevision},
		{
			name: "版が上限を超える", id: "dQw4w9WgXcQ", revision: youtubeupload.MaxContentRevision + 1,
			wantErr: youtubeupload.ErrInvalidContentRevision,
		},
		{name: "版が上限ちょうどなら作れる", id: "dQw4w9WgXcQ", revision: youtubeupload.MaxContentRevision},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u, err := youtubeupload.New(tt.id, v.ID(), v.ProjectID(), tt.revision, time.Time{})
			if !errors.Is(err, tt.wantErr) || (err == nil) != (u != nil) {
				t.Fatalf("New() = %v, %v, want %v", u, err, tt.wantErr)
			}
		})
	}
}

func TestYouTubeUpload_Embeddable(t *testing.T) {
	t.Parallel()

	v := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})
	other := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})

	tests := []struct {
		name     string
		privacy  youtubeupload.Privacy
		current  bool
		revision int64
		v        *video.Video
		want     bool
	}{
		{
			name:     "今の行で限定公開で版が等しければ埋め込む",
			privacy:  youtubeupload.PrivacyUnlisted,
			current:  true,
			revision: 2,
			v:        v,
			want:     true,
		},
		{name: "非公開なら埋め込まない", privacy: youtubeupload.PrivacyPrivate, current: true, revision: 2, v: v},
		{name: "前の行なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: false, revision: 2, v: v},
		{name: "上げた後に中身を直した（版が古い）なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 1, v: v},
		{name: "別の動画の行なら埋め込まない", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 2, v: other},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := youtubeupload.Reconstruct(youtubeupload.Record{
				ID:              "dQw4w9WgXcQ",
				VideoID:         v.ID(),
				ContentRevision: tt.revision,
				Privacy:         tt.privacy,
				Current:         tt.current,
			})

			if got := u.Embeddable(tt.v); got != tt.want {
				t.Fatalf("Embeddable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestYouTubeUpload_Outdated(t *testing.T) {
	t.Parallel()

	v := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})
	other := video.Reconstruct(video.Record{ID: video.NewID(), State: video.StateReady, ContentRevision: 2})

	tests := []struct {
		name     string
		privacy  youtubeupload.Privacy
		current  bool
		revision int64
		v        *video.Video
		want     bool
	}{
		{
			name:     "今の行で限定公開で、上げた後に中身を直した（版が古い）なら true",
			privacy:  youtubeupload.PrivacyUnlisted,
			current:  true,
			revision: 1,
			v:        v,
			want:     true,
		},
		{name: "版が等しい（埋め込める）なら false", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 2, v: v},
		{name: "非公開なら false", privacy: youtubeupload.PrivacyPrivate, current: true, revision: 1, v: v},
		{name: "前の行なら false", privacy: youtubeupload.PrivacyUnlisted, current: false, revision: 1, v: v},
		{name: "別の動画の行なら false", privacy: youtubeupload.PrivacyUnlisted, current: true, revision: 1, v: other},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := youtubeupload.Reconstruct(youtubeupload.Record{
				ID:              "dQw4w9WgXcQ",
				VideoID:         v.ID(),
				ContentRevision: tt.revision,
				Privacy:         tt.privacy,
				Current:         tt.current,
			})

			if got := u.Outdated(tt.v); got != tt.want {
				t.Fatalf("Outdated() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestYouTubeUpload_ChangePrivacy(t *testing.T) {
	t.Parallel()

	uploaded := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	changed := uploaded.Add(time.Hour)
	now := uploaded.Add(2 * time.Hour)

	tests := []struct {
		name        string
		from        youtubeupload.Privacy
		changedAt   time.Time
		to          youtubeupload.Privacy
		wantPrivacy youtubeupload.Privacy
		wantChanged time.Time
		wantErr     error
	}{
		{
			name: "限定公開を非公開にし、変えた時刻を今にする", from: youtubeupload.PrivacyUnlisted,
			to: youtubeupload.PrivacyPrivate, wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: now,
		},
		{
			name: "非公開を限定公開に戻す", from: youtubeupload.PrivacyPrivate, changedAt: changed,
			to: youtubeupload.PrivacyUnlisted, wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: now,
		},
		{
			name: "もう同じ設定なら時刻も変えない", from: youtubeupload.PrivacyPrivate, changedAt: changed,
			to: youtubeupload.PrivacyPrivate, wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: changed,
		},
		{
			name: "限定公開でも非公開でもなければ ErrInvalidPrivacy", from: youtubeupload.PrivacyUnlisted,
			to: "public", wantErr: youtubeupload.ErrInvalidPrivacy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := youtubeupload.Reconstruct(youtubeupload.Record{
				ID: "abc", VideoID: video.NewID(), ProjectID: project.NewID(), ContentRevision: 1,
				Privacy: tt.from, Current: true, UploadedAt: uploaded, PrivacyChangedAt: tt.changedAt,
			})

			err := u.ChangePrivacy(tt.to, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ChangePrivacy() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if u.Privacy() != tt.from {
					t.Fatalf("失敗したのに公開の設定が %q に変わった", u.Privacy())
				}

				return
			}

			if u.Privacy() != tt.wantPrivacy || !u.PrivacyChangedAt().Equal(tt.wantChanged) {
				t.Fatalf("ChangePrivacy() = %q %v, want %q %v",
					u.Privacy(), u.PrivacyChangedAt(), tt.wantPrivacy, tt.wantChanged)
			}
		})
	}
}

// TestYouTubeUpload_ChangeTitle は、YouTube に送った題を記録し、空か 100 文字を超える題を断ることを確かめる
// （反映の後に題を変えても、YouTube の題と比べて題を変える依頼を作るため。PR #253 の見直しの指摘4）。
func TestYouTubeUpload_ChangeTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		title     string
		wantTitle string
		wantErr   error
	}{
		{name: "送った題を記録する", title: "chan＜- と ＜-ch", wantTitle: "chan＜- と ＜-ch"},
		{name: "100 文字ちょうどは記録する", title: strings.Repeat("あ", 100), wantTitle: strings.Repeat("あ", 100)},
		{name: "空なら ErrInvalidTitle", title: "", wantTitle: "前の題", wantErr: youtubeupload.ErrInvalidTitle},
		{
			name: "101 文字なら ErrInvalidTitle", title: strings.Repeat("あ", 101), wantTitle: "前の題",
			wantErr: youtubeupload.ErrInvalidTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := youtubeupload.Reconstruct(youtubeupload.Record{
				ID: "abc", VideoID: video.NewID(), ProjectID: project.NewID(), ContentRevision: 1,
				Privacy: youtubeupload.PrivacyUnlisted, Current: true, Title: "前の題",
			})

			if err := u.ChangeTitle(tt.title); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ChangeTitle() error = %v, wantErr %v", err, tt.wantErr)
			}

			if u.Title() != tt.wantTitle {
				t.Errorf("Title() = %q, want %q", u.Title(), tt.wantTitle)
			}
		})
	}
}
