package usecase

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestQueueWorker_drain_applyFix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		durationMs int64
		ssmlErr    error
		videoState video.State
		wantState  request.State
		// wantContent は動画の内容の版、wantCutCheck は子の派生に印を付けたか、wantRestored は写しで戻したか
		wantContent  int64
		wantCutCheck bool
		wantRestored bool
		wantSummary  string
	}{
		{
			name: "長さが同じなら内容の版を1増やして完了にし、写しを消す", durationMs: 183000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4,
		},
		{
			name: "長さが変わったら子の派生に切り出し点を確かめてほしい印を付ける", durationMs: 190000,
			videoState: video.StateReady, wantState: request.StateDone, wantContent: 4, wantCutCheck: true,
		},
		{
			name: "声を作れなければ失敗にし、写しで動画のフォルダを戻す", durationMs: 183000,
			ssmlErr: &StepError{Output: "local-tts が止まった"}, videoState: video.StateReady,
			wantState: request.StateFailed, wantContent: 3, wantRestored: true,
			wantSummary: "声を作り直せない: speak scene intro: usecase: step failed: local-tts が止まった",
		},
		{
			name: "動画が削除されていたら作らずに失敗にする", durationMs: 183000, videoState: video.StateDeleted,
			wantState: request.StateFailed, wantContent: 3,
			wantSummary: "動画が完了していないか削除されたため声を作り直せない",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 作成の AI とつながっていなくても、画面での手直しの反映は取り出す（作成の AI を通さない）
			run, _ := newWorkerRun(t)
			run.agents.connected[agentconnection.AgentClaudeCode] = false

			record := video.Record{
				ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
				CreatedAt: workerNow, UpdatedAt: workerNow,
			}

			r, err := request.NewApplyFix(
				request.ApplyFix{Video: video.Reconstruct(record), QueuePosition: 1},
				workerNow,
			)
			if err != nil {
				t.Fatal(err)
			}

			record.State = tt.videoState
			run.videos.videos = []*video.Video{video.Reconstruct(record)}
			run.requests.requests = []*request.Request{r}
			run.commands.inspection = &VideoInspection{DurationMs: tt.durationMs}
			run.decks.ssml = []DeckSSML{{Scene: "intro", SSML: "<speak>直した文です。</speak>"}}
			run.tts.ssmlErr = tt.ssmlErr

			folder := filepath.Join(run.project.FolderPath(), "videos", "v1")
			run.files.files[filepath.Join(folder, "index.html")] = []byte("前の動画")

			run.w.drain(t.Context())

			checkApplyFix(t, run, r, record.ID, applyFixWant{
				state: tt.wantState, content: tt.wantContent, cutCheck: tt.wantCutCheck,
				restored: tt.wantRestored, summary: tt.wantSummary, folder: folder,
			})
		})
	}
}

func TestQueueWorker_Run_restoresLeftBackups(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		state        request.State
		wantRestored bool
	}{
		{name: "失敗した依頼の写しで動画のフォルダを戻す", state: request.StateFailed, wantRestored: true},
		{name: "作成中のまま止まった依頼は失敗にして写しで戻す", state: request.StateRunning, wantRestored: true},
		{name: "完了した依頼の写しは消す", state: request.StateDone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, _ := newWorkerRun(t)
			v := video.Reconstruct(video.Record{
				ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 183000, ContentRevision: 3,
			})
			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: run.project.ID(), VideoID: v.ID(), Kind: request.KindApplyFix,
				Origin: request.OriginPC, State: tt.state, QueuePosition: 1,
			})
			run.videos.videos = []*video.Video{v}
			run.requests.requests = []*request.Request{r}

			folder := filepath.Join(run.project.FolderPath(), "videos", "v1")
			backup := r.BackupPath(run.project.FolderPath())
			run.files.files[filepath.Join(folder, "index.html")] = []byte("直しかけ")
			run.files.backups[backup] = map[string][]byte{filepath.Join(folder, "index.html"): []byte("前の動画")}

			if err := run.w.failLeftRunning(t.Context()); err != nil {
				t.Fatal(err)
			}

			run.w.restoreLeftBackups(t.Context())

			restored := slices.Equal(run.files.restored, []string{folder})
			if restored != tt.wantRestored {
				t.Errorf("restored = %v, want %v", run.files.restored, tt.wantRestored)
			}

			if !tt.wantRestored && !slices.Contains(run.folders.removedAll, backup) {
				t.Errorf("removedAll = %v, want %s", run.folders.removedAll, backup)
			}

			if tt.wantRestored && string(run.files.files[filepath.Join(folder, "index.html")]) != "前の動画" {
				t.Errorf("index.html = %s, want 前の動画", run.files.files[filepath.Join(folder, "index.html")])
			}
		})
	}
}

// 失敗の反映は、写しで動画のフォルダを戻してから状態を確定する。確定してから戻すと、その間に画面の保存が通り
// （失敗の依頼は保存を止めない）、直後の戻しで直した文が消えるため（PR #220 の見直しの2）。
func TestQueueWorker_drain_applyFixRestoresBeforeCommit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		ssmlErr    error
		inspectErr error
	}{
		{name: "声を作れなかったとき", ssmlErr: &StepError{Output: "local-tts が止まった"}},
		{name: "長さを読めなかったとき", inspectErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, _ := newWorkerRun(t)
			record := video.Record{
				ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
				CreatedAt: workerNow, UpdatedAt: workerNow,
			}

			r, err := request.NewApplyFix(
				request.ApplyFix{Video: video.Reconstruct(record), QueuePosition: 1},
				workerNow,
			)
			if err != nil {
				t.Fatal(err)
			}

			run.videos.videos = []*video.Video{video.Reconstruct(record)}
			run.requests.requests = []*request.Request{r}
			run.commands.inspection = &VideoInspection{DurationMs: 183000}
			run.commands.inspectErr = tt.inspectErr
			run.decks.ssml = []DeckSSML{{Scene: "intro", SSML: "<speak>直した文です。</speak>"}}
			run.tts.ssmlErr = tt.ssmlErr

			var stateAtRestore request.State

			run.files.restoreHook = func() {
				got, findErr := run.requests.FindByID(t.Context(), r.ID())
				if findErr == nil {
					stateAtRestore = got.State()
				}
			}

			run.w.drain(t.Context())

			got, err := run.requests.FindByID(t.Context(), r.ID())
			if err != nil {
				t.Fatal(err)
			}

			if stateAtRestore != request.StateRunning || got.State() != request.StateFailed {
				t.Errorf("戻したときの状態 = %q・後の状態 = %s, want running の間に戻し、その後 failed", stateAtRestore, got.State())
			}
		})
	}
}

// 処理役が写しで戻せなかったときは、状態を確定した後に知らせる。写しが残る間は画面の保存を断るので、抜ける道
// （PCアプリを開き直す）を示すため（PR #220 の2回目の見直しの2）。
func TestQueueWorker_drain_applyFixRestoreFailed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		restoreErr error
		wantNotice bool
	}{
		{name: "戻せなければ知らせる", restoreErr: errFake, wantNotice: true},
		{name: "戻せたら知らせない"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			run, _ := newWorkerRun(t)
			record := video.Record{
				ID: video.NewID(), ProjectID: run.project.ID(), Title: "行列", FolderName: "videos/v1",
				State: video.StateReady, DurationMs: 183000, ContentRevision: 3, Revision: 5,
				CreatedAt: workerNow, UpdatedAt: workerNow,
			}

			r, err := request.NewApplyFix(
				request.ApplyFix{Video: video.Reconstruct(record), QueuePosition: 1},
				workerNow,
			)
			if err != nil {
				t.Fatal(err)
			}

			run.videos.videos = []*video.Video{video.Reconstruct(record)}
			run.requests.requests = []*request.Request{r}
			run.decks.ssml = []DeckSSML{{Scene: "intro", SSML: "<speak>直した文です。</speak>"}}
			run.tts.ssmlErr = &StepError{Output: "local-tts が止まった"}
			run.files.restoreErr = tt.restoreErr

			run.w.drain(t.Context())

			noticed := slices.ContainsFunc(run.notifier.calls, func(c string) bool {
				return strings.Contains(c, noticeBackupFailed)
			})
			if noticed != tt.wantNotice {
				t.Errorf("知らせ = %v, want 戻せなかった知らせ %v", run.notifier.calls, tt.wantNotice)
			}
		})
	}
}

// applyFixWant は、画面での手直しの反映を1本処理した後の期待。
type applyFixWant struct {
	state    request.State
	content  int64
	cutCheck bool
	restored bool
	summary  string
	folder   string
	// voice は、指示での手直しの後に記録に残る動画の声
	voice string
}

// checkApplyFix は、依頼の状態と要約・動画の内容の版・子の派生の印・写しの片付けを確かめる。
func checkApplyFix(t *testing.T, run *workerRun, r *request.Request, id video.ID, want applyFixWant) {
	t.Helper()

	got, err := run.requests.FindByID(t.Context(), r.ID())
	if err != nil {
		t.Fatal(err)
	}

	if got.State() != want.state || got.ErrorSummary() != want.summary {
		t.Errorf("request = %s %q, want %s %q", got.State(), got.ErrorSummary(), want.state, want.summary)
	}

	v, err := run.videos.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	if v.ContentRevision() != want.content {
		t.Errorf("ContentRevision() = %d, want %d", v.ContentRevision(), want.content)
	}

	// 声を作り直して完了にしたら、作り直した声（プロジェクトの voicevox:8）を記録する。指示での手直しは、シーンの声の記録で決まる
	remade := want.state == request.StateDone && r.Kind() == request.KindApplyFix

	wantVoice := map[bool]string{true: "voicevox:8"}[remade]
	if r.Kind() == request.KindInstructFix {
		wantVoice = want.voice
	}

	if v.Voice() != wantVoice {
		t.Errorf("ナレーションの声 = %q, want %q", v.Voice(), wantVoice)
	}

	if (len(run.videos.cutChecked) > 0) != want.cutCheck {
		t.Errorf("cutChecked = %v, want %v", run.videos.cutChecked, want.cutCheck)
	}

	backup := r.BackupPath(run.project.FolderPath())

	if want.restored != slices.Equal(run.files.restored, []string{want.folder}) {
		t.Errorf("restored = %v, want %v", run.files.restored, want.restored)
	}

	if want.state == request.StateDone && !slices.Contains(run.folders.removedAll, backup) {
		t.Errorf("removedAll = %v, want %s", run.folders.removedAll, backup)
	}
}
