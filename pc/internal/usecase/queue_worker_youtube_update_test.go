package usecase

import (
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// updatedID は、設定を変えるテストの YouTube の動画の ID。
const updatedID youtubeupload.ID = "dQw4w9WgXcQ"

func TestQueueWorker_drain_youtubeUpdate(t *testing.T) {
	t.Parallel()

	changedBefore := workerNow.Add(-time.Hour)

	tests := []struct {
		name string
		// from は youtube_uploads の行の公開の設定。空なら行が無い
		from    youtubeupload.Privacy
		change  request.YouTubeChange
		prepare func(run *workerRun)

		wantState   request.State
		wantSummary string
		// wantSent は YouTube に送った値（nil なら送らない）
		wantSent    []YouTubeVideoChange
		wantPrivacy youtubeupload.Privacy
		wantChanged time.Time
		// wantTitle は記録した YouTube の題（空なら記録していない）
		wantTitle string
	}{
		{
			name:        "限定公開の動画を非公開にし、公開の設定と変えた時刻を記録して完了にする",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: workerNow,
		},
		{
			name:        "非公開の動画を限定公開に戻す",
			from:        youtubeupload.PrivacyPrivate,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyUnlisted},
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "unlisted"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: workerNow,
		},
		{
			name:        "もう非公開の動画に送り直しても、同じ値を送って完了にし、変えた時刻は変えない",
			from:        youtubeupload.PrivacyPrivate,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: changedBefore,
		},
		{
			name:        "題だけを変えたら、公開の設定の記録は変えずに完了にする",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Title: "chan<- と <-ch"},
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Title: "chan＜- と ＜-ch"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
			wantTitle: "chan＜- と ＜-ch",
		},
		{
			name:        "非公開にする依頼で YouTube に動画が無ければ、隠す動画が無いので記録を変えずに完了にする",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeVideoNotFound },
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
		},
		{
			name:        "限定公開に戻す依頼で YouTube に動画が無ければ失敗にする",
			from:        youtubeupload.PrivacyPrivate,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyUnlisted},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeVideoNotFound },
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeVideoNotFound,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "unlisted"}},
			wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: changedBefore,
		},
		{
			name:        "非公開にする依頼で持ち主でない（別のアカウントの動画）なら、隠せないので記録を変えずに完了にする",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeNotOwner },
			wantState:   request.StateDone,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
		},
		{
			name:        "限定公開に戻す依頼で持ち主でなければ失敗にする",
			from:        youtubeupload.PrivacyPrivate,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyUnlisted},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeNotOwner },
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeNotOwner,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "unlisted"}},
			wantPrivacy: youtubeupload.PrivacyPrivate, wantChanged: changedBefore,
		},
		{
			name:        "答えが届かなければ失敗にし、記録は変えない（もう一度試すと送り直す）",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeResultUnknown },
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeUpdateUnknown,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
		},
		{
			name:        "1日の上限に当たれば失敗にする",
			from:        youtubeupload.PrivacyUnlisted,
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			prepare:     func(run *workerRun) { run.update.err = ErrYouTubeQuotaExceeded },
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeQuota,
			wantSent:    []YouTubeVideoChange{{ID: updatedID.String(), Privacy: "private"}},
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
		},
		{
			name:   "許可が切れていれば、送らずに失敗にする",
			from:   youtubeupload.PrivacyUnlisted,
			change: request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			prepare: func(run *workerRun) {
				run.youtube.refreshErr = ErrYouTubeAuthRequired
			},
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeAuth,
			wantPrivacy: youtubeupload.PrivacyUnlisted, wantChanged: changedBefore,
		},
		{
			name:        "YouTube に上げた動画の記録が無ければ、送らずに失敗にする",
			change:      request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate},
			wantState:   request.StateFailed,
			wantSummary: summaryYouTubeUploadMissing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, r := newUpdateRun(t, tt.from, tt.change, changedBefore)
			if tt.prepare != nil {
				tt.prepare(run)
			}

			run.w.drain(t.Context())

			got := run.requests.get(r.ID())
			if got.State() != tt.wantState || got.ErrorSummary() != tt.wantSummary {
				t.Fatalf("依頼 = %q %q, want %q %q", got.State(), got.ErrorSummary(), tt.wantState, tt.wantSummary)
			}

			if sent := run.update.sent(); !slices.Equal(sent, tt.wantSent) {
				t.Errorf("送った値 = %+v, want %+v", sent, tt.wantSent)
			}

			checkYouTubePrivacy(t, run, tt.wantPrivacy, tt.wantChanged)
			checkYouTubeTitle(t, run, tt.wantTitle)

			// 設定を変え終えたら、題だけの変更か限定公開に戻した公開の処理の run が進むか、公開の処理役に見てもらう
			if got, want := run.publisher.count > 0, tt.wantState == request.StateDone; got != want {
				t.Errorf("公開の処理役を起こした = %v, want %v", got, want)
			}
		})
	}
}

// 取り消しより先に YouTube に上げ終えていたら、取り消し済みにして上がった動画を記録し、非公開にする依頼を待ちの最後に入れる。
// まだ上がっていなければ、依頼を入れない。
func TestQueueWorker_drain_youtubeUploadCanceledHides(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		sends     []fakeSend
		wantHides []youtubeupload.ID
	}{
		{
			name:      "上げ終えていれば非公開にする依頼を入れる",
			sends:     []fakeSend{{id: updatedID.String()}},
			wantHides: []youtubeupload.ID{updatedID},
		},
		{name: "まだ届いていなければ入れない", sends: []fakeSend{{err: ErrYouTubeCanceled}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, r := newUploadRun(t, uploadCase{mp4Revision: 3, cancelAtSend: true})
			run.youtube.sends = tt.sends
			run.hides.maxPosition = 8

			run.w.drain(t.Context())

			if got := run.requests.get(r.ID()); got.State() != request.StateCanceled {
				t.Fatalf("依頼の状態 = %q, want canceled", got.State())
			}

			hides := make([]youtubeupload.ID, 0, len(run.hides.requests))

			for _, h := range run.hides.requests {
				change := h.YouTubeChange()
				if h.Kind() != request.KindYouTubeUpdate || !change.Hides() || h.VideoID() != r.VideoID() ||
					h.ProjectID() != r.ProjectID() || h.QueuePosition() != 9 || h.State() != request.StateWaiting {
					t.Errorf("入れた依頼 = %+v", h)
				}

				hides = append(hides, change.YouTubeVideoID)
			}

			if !slices.Equal(hides, tt.wantHides) {
				t.Errorf("非公開にする依頼 = %v, want %v", hides, tt.wantHides)
			}
		})
	}
}

// 非公開にする依頼を入れられなければ、取り消しを確定せずに記録の誤りとして知らせる（上げた動画の記録と依頼を一緒に残す）。
func TestQueueWorker_drain_youtubeUploadCanceledHideFailed(t *testing.T) {
	t.Parallel()

	run, r := newUploadRun(t, uploadCase{mp4Revision: 3, cancelAtSend: true})
	run.youtube.sends = []fakeSend{{id: updatedID.String()}}
	run.hides.createErr = errFake

	run.w.drain(t.Context())

	if got := run.requests.get(r.ID()); got.State() == request.StateCanceled {
		t.Fatalf("依頼の状態 = %q, want 取り消しを確定しない", got.State())
	}

	if calls := run.notifier.calls; !slices.ContainsFunc(
		calls,
		func(c string) bool { return c == "notice:"+noticeWorkerFailed },
	) {
		t.Errorf("知らせ = %v, want %q", calls, noticeWorkerFailed)
	}
}

// 設定を変える間に取り消しても、YouTube で変え終えていれば、取り消し済みにして公開の設定は記録する（YouTube と食い違わないように）。
func TestQueueWorker_drain_youtubeUpdateCanceled(t *testing.T) {
	t.Parallel()

	changedBefore := workerNow.Add(-time.Hour)
	run, r := newUpdateRun(
		t, youtubeupload.PrivacyUnlisted, request.YouTubeChange{Privacy: youtubeupload.PrivacyPrivate}, changedBefore,
	)
	run.update.hook = func() { cancelWhileRunning(t, run, r.ID()) }

	run.w.drain(t.Context())

	if got := run.requests.get(r.ID()); got.State() != request.StateCanceled {
		t.Fatalf("依頼の状態 = %q, want canceled", got.State())
	}

	checkYouTubePrivacy(t, run, youtubeupload.PrivacyPrivate, workerNow)
}

// newUpdateRun は、YouTube の動画 updatedID の行（公開の設定 from。空なら行を置かない）と、その設定を change に変える待ちの依頼を
// 置いた処理役を作る。依頼は、30日後の掃除が作ったものと同じく動画を持たない。
func newUpdateRun(
	t *testing.T, from youtubeupload.Privacy, change request.YouTubeChange, changedAt time.Time,
) (*workerRun, *request.Request) {
	t.Helper()

	run, _ := newWorkerRun(t)

	if from != "" {
		run.uploads.uploads = []*youtubeupload.YouTubeUpload{youtubeupload.Reconstruct(youtubeupload.Record{
			ID: updatedID, VideoID: "gone", ProjectID: run.project.ID(), ContentRevision: 1,
			Privacy: from, Current: true, UploadedAt: changedAt, PrivacyChangedAt: changedAt,
		})}
	}

	change.YouTubeVideoID = updatedID

	r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: run.project.ID(), Change: change, QueuePosition: 1,
	}, workerNow)
	if err != nil {
		t.Fatal(err)
	}

	run.requests.requests = []*request.Request{r}

	return run, r
}

// checkYouTubePrivacy は、updatedID の行の公開の設定と変えた時刻を確かめる。設定を変えても動画の中身は変わらないので、画面の画像を
// 撮るよう頼んでいないことも確かめる。
func checkYouTubePrivacy(t *testing.T, run *workerRun, wantPrivacy youtubeupload.Privacy, wantChanged time.Time) {
	t.Helper()

	privacy, changed := run.uploads.privacyOf(updatedID)
	if privacy != wantPrivacy || !changed.Equal(wantChanged) {
		t.Errorf("記録 = %q %v, want %q %v", privacy, changed, wantPrivacy, wantChanged)
	}

	if wanted := run.images.list(); len(wanted) != 0 {
		t.Errorf("画面の画像を頼んだ = %v, want 頼まない", wanted)
	}
}

// checkYouTubeTitle は、updatedID の行に記録した YouTube の題を確かめる（行が無ければ見ない）。
func checkYouTubeTitle(t *testing.T, run *workerRun, want string) {
	t.Helper()

	if u, err := run.uploads.FindByID(t.Context(), updatedID); err == nil && u.Title() != want {
		t.Errorf("記録した題 = %q, want %q", u.Title(), want)
	}
}
