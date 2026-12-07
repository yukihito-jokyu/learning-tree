package usecase

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestQueueWorker_drain_export(t *testing.T) {
	t.Parallel()

	// wantMP4 は動画の最後に MP4 を書き出したときの内容の版（「なし」はまだ）、wantLog はログのどこかに入っているはずの文
	tests := []struct {
		name      string
		renderErr error
		// cancel は、書き出しの間に依頼を取り消すか
		cancel bool
		want   exportCase
	}{
		{
			name: "MP4 を書き出して完了にし、場所を持たせ、内容の版を写して知らせる",
			want: exportCase{
				videoState:  video.StateReady,
				wantState:   request.StateDone,
				wantMP4:     "3",
				wantNotice:  true,
				wantRenders: 1,
				wantLog:     "info 書き出した: ",
			},
		},
		{
			name:      "命令が0以外で終わったら失敗にし、出力をログに残し、版は変えない",
			renderErr: &StepError{Output: "motion render: exit status 1\nffmpeg が失敗しました"},
			want: exportCase{
				videoState:  video.StateReady,
				wantState:   request.StateFailed,
				wantSummary: "MP4を書き出せない: ffmpeg が失敗しました",
				wantMP4:     "なし",
				wantRenders: 1,
				wantLog:     "error usecase: step failed: motion render: exit status 1",
			},
		},
		{
			name: "動画が削除されていたら書き出さずに失敗にする",
			want: exportCase{
				videoState:  video.StateDeleted,
				wantState:   request.StateFailed,
				wantSummary: "動画が完了していないか削除されたため書き出せない",
				wantMP4:     "なし",
			},
		},
		{
			name:   "書き出しの間に取り消すと取り消し済みにし、完了の動画は消さない",
			cancel: true,
			want: exportCase{
				videoState:  video.StateReady,
				wantState:   request.StateCanceled,
				wantMP4:     "なし",
				wantRenders: 1,
				wantLog:     "info 取り消した",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 作成の AI とつながっていなくても、書き出しは取り出す（設計書の確認 C006）
			run, _ := newWorkerRun(t)
			run.agents.connected[agentconnection.AgentClaudeCode] = false

			// 頼んだときは完了で、処理役が取り出すまでに tt.want.videoState に変わったことにする
			record := video.Record{
				ID:              video.NewID(),
				ProjectID:       run.project.ID(),
				Title:           "行列",
				FolderName:      "videos/v1",
				State:           video.StateReady,
				DurationMs:      183000,
				ContentRevision: 3,
				CreatedAt:       workerNow,
				UpdatedAt:       workerNow,
			}

			r, err := request.NewExport(
				request.Export{
					Video: video.Reconstruct(record), Formats: []request.Format{request.FormatMP4}, QueuePosition: 1,
				},
				workerNow,
			)
			if err != nil {
				t.Fatal(err)
			}

			record.State = tt.want.videoState
			v := video.Reconstruct(record)
			run.videos.videos = []*video.Video{v}
			run.requests.requests = []*request.Request{r}
			run.commands.renderOutput = "完了: out/v1.mp4"
			run.commands.renderErr = tt.renderErr

			if tt.cancel {
				run.commands.renderHook = func(context.Context) {
					cancelWhileRunning(t, run, r.ID())
				}
			}

			run.w.drain(t.Context())

			tt.want.check(t, run, v, r)
		})
	}
}

// exportCase は、TestQueueWorker_drain_export の1つの場合の期待。
type exportCase struct {
	videoState  video.State
	wantState   request.State
	wantSummary string
	wantMP4     string
	wantNotice  bool
	wantRenders int
	wantLog     string
}

// check は、依頼・書き出しの命令・動画・知らせ・ログを確かめる。
func (tt exportCase) check(t *testing.T, run *workerRun, v *video.Video, r *request.Request) {
	t.Helper()

	folder := filepath.Join(run.project.FolderPath(), "videos", "v1")
	out := filepath.Join(folder, "out", "v1.mp4")

	got := run.requests.get(r.ID())
	if got.State() != tt.wantState || got.ErrorSummary() != tt.wantSummary {
		t.Fatalf("依頼 = %q %q, want %q %q", got.State(), got.ErrorSummary(), tt.wantState, tt.wantSummary)
	}

	var wantOutputs []string
	if tt.wantState == request.StateDone {
		wantOutputs = []string{out}
	}

	if !slices.Equal(got.Outputs(), wantOutputs) {
		t.Errorf("書き出したファイル = %v, want %v", got.Outputs(), wantOutputs)
	}

	wantRenders := slices.Repeat([]string{folder + " -> " + out}, tt.wantRenders)
	if renders := run.commands.renders(); !slices.Equal(renders, wantRenders) {
		t.Errorf("書き出しの命令 = %v, want %v", renders, wantRenders)
	}

	checkExportedVideo(t, run, v, tt.videoState, tt.wantMP4)

	notice := "notice:「行列」を書き出しました。" + out
	if slices.Contains(run.notifier.calls, notice) != tt.wantNotice {
		t.Errorf("知らせ = %v, want 完了の知らせ %v", run.notifier.calls, tt.wantNotice)
	}

	if logs := strings.Join(run.logs.logs[r.ID()], "\n"); !strings.Contains(logs, tt.wantLog) {
		t.Errorf("ログ = %q, want %q を含む", logs, tt.wantLog)
	}

	if run.agents.promptsSent() != nil {
		t.Errorf("作成の AI に送った = %v, want 送らない", run.agents.promptsSent())
	}
}

// checkExportedVideo は、書き出しの後も動画が残り（状態を変えない）、最後に MP4 を書き出したときの内容の版が want かを確かめる。
func checkExportedVideo(t *testing.T, run *workerRun, v *video.Video, wantState video.State, want string) {
	t.Helper()

	if len(run.videos.videos) != 1 || len(run.videos.deleted) != 0 || len(run.folders.removedAll) != 0 {
		t.Fatalf(
			"動画 = %d 本、消した行 %v、消したフォルダ %v, want 残す",
			len(run.videos.videos),
			run.videos.deleted,
			run.folders.removedAll,
		)
	}

	saved := run.videos.videos[0]

	gotMP4 := "なし"
	if rev, ok := saved.MP4Revision(); ok {
		gotMP4 = strconv.FormatInt(rev, 10)
	}

	if saved.ID() != v.ID() || saved.State() != wantState || gotMP4 != want || saved.Revision() != v.Revision() {
		t.Errorf("動画 = %s %q MP4 %s 版 %d, want %q MP4 %s 版 %d",
			saved.ID(), saved.State(), gotMP4, saved.Revision(), wantState, want, v.Revision())
	}
}

// cancelWhileRunning は、作成中の依頼 id を、学習者の取り消しと同じく取り消し中にして保存し、処理役に止めるよう伝える。
func cancelWhileRunning(t *testing.T, run *workerRun, id request.ID) {
	t.Helper()

	r := copyRequest(run.requests.get(id))
	if err := r.Cancel(workerNow); err != nil {
		t.Errorf("Cancel() error = %v", err)

		return
	}

	if err := run.requests.UpdateState(t.Context(), r); err != nil {
		t.Errorf("UpdateState() error = %v", err)

		return
	}

	run.w.Cancel(id)
}
