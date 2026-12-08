package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// runApplyFix は、画面での手直しでナレーションの文を直した動画の、声と時間の情報を motion-deck・local-tts の命令で作り直す
// （設計書の「動画の中身を手直しする」の4。作成の AI を通さない）。始める前に動画のフォルダの写しを
// .lt-backup/<依頼のID>/ に作る（同じ節の「異常・競合・中断」）。原稿が変わったシーンだけを作り直し、検査を通してから長さを読む。
func (w *QueueWorker) runApplyFix(ctx context.Context, r *request.Request) outcome {
	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return failed(fmt.Sprintf("プロジェクトを読めない: %v", err))
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return failed(fmt.Sprintf("動画を読めない: %v", err))
	}

	if v.State() != video.StateReady {
		return failed("動画が完了していないか削除されたため声を作り直せない")
	}

	folder := videoFolder(v, p)

	if err = w.clients.Files.Backup(ctx, folder, r.BackupPath(p.FolderPath())); err != nil {
		return failed("動画のフォルダの写しを作れない: " + osReason(err))
	}

	settings, err := w.records.Settings.List(ctx)
	if err != nil {
		return failed(fmt.Sprintf("設定を読めない: %v", err))
	}

	sel := voice.FromSettings(p.Voice(), findSetting(settings, appsetting.KeyVoicevoxURL))
	n := deckNarrator{
		decks: w.clients.Decks,
		tts:   w.clients.TTS,
		now:   w.now,
		logStep: func(name, output string) {
			w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, name+": "+output)
		},
	}

	res, err := n.narrate(ctx, sel, folder)
	if o, stopped := stoppedOutcome(ctx); stopped {
		return o
	}

	if err != nil {
		w.logQuietly(ctx, r.ID(), requestlog.LevelError, err.Error())

		return failed("声を作り直せない: " + lastLine(err.Error()))
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, narrationText(res.made, res.scenes, ""))

	return w.inspectFixed(ctx, r.ID(), folder)
}

// inspectFixed は、作り直したデッキを検査して長さを読む。検査のエラーが残れば失敗にする（設計書の確認条件の
// 「checkのエラーは0件になる」）。
func (w *QueueWorker) inspectFixed(ctx context.Context, id request.ID, folder string) outcome {
	check, err := w.clients.Decks.CheckDeck(ctx, folder)
	if o, stopped := stoppedOutcome(ctx); stopped {
		return o
	}

	if err != nil {
		w.logQuietly(ctx, id, requestlog.LevelError, err.Error())

		return failed("作り直した動画の検査が通らない: " + lastLine(err.Error()))
	}

	w.logQuietly(ctx, id, requestlog.LevelInfo, "check: "+check)

	got, err := w.clients.Commands.InspectVideo(ctx, folder)
	if err != nil {
		return failed("作り直した動画の長さを読めない: " + err.Error())
	}

	return outcome{kind: outcomeDone, durationMs: got.DurationMs}
}

// stoppedOutcome は、実行の ctx が止まっていれば、取り消しか終了の結果と true を返す。
func stoppedOutcome(ctx context.Context) (outcome, bool) {
	if ctx.Err() == nil {
		return outcome{}, false
	}

	if errors.Is(context.Cause(ctx), ErrRequestCanceled) {
		return outcome{kind: outcomeCanceled, summary: summaryCanceled}, true
	}

	return failed(summaryShutdown), true
}

// settleApplyFix は、声を作り直した依頼を完了にし、動画の内容の版を1増やして長さを書く。長さが変わったら、その動画の子の派生に
// 切り出し点を確かめてほしい印を付ける（設計書の「動画の中身を手直しする」の4と6）。
func (w *QueueWorker) settleApplyFix(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return fmt.Errorf("find video: %w", err)
	}

	changed, err := v.MarkVoiceRemade(o.durationMs, now)
	if err != nil {
		return err
	}

	if err = w.records.Fixes.UpdateContent(ctx, v); err != nil {
		return fmt.Errorf("update content: %w", err)
	}

	if changed {
		if err = w.records.Fixes.MarkCutCheckNeeded(ctx, v.ID(), now); err != nil {
			return fmt.Errorf("mark cut check: %w", err)
		}
	}

	if err = r.Complete(now); err != nil {
		return err
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo, "声を作り直した")
}

// restoreUnsettledBackup は、画面での手直しの反映が失敗か取り消しで終わるときに、状態を確定する前に写しで動画のフォルダを
// 置き換える（写しも消える。設計書の「異常・競合・中断」）。確定するまでは依頼が作成中か取り消し中なので、画面の保存は断られ、
// 戻した後の中身に上書きされない。写しが無ければ（写しを作る前か途中で失敗した。途中の写しは一時の名前のまま消える）
// 何もしない。置き換えられなければ依頼のログに残して true を返す（写しは残り、画面の保存は写しがある間は断られ、
// 次の起動の回復で戻し直す。呼び出し元は確定の後に、開き直す道を知らせる）。画面での手直しの反映でなければ何もしない。
func (w *QueueWorker) restoreUnsettledBackup(ctx context.Context, r *request.Request, kind outcomeKind) bool {
	if r.Kind() != request.KindApplyFix || kind == outcomeDone || kind == outcomePostponed {
		return false
	}

	if err := w.applyBackup(ctx, r, false); err != nil {
		w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, "動画のフォルダを写しで戻せない: "+err.Error())

		return true
	}

	return false
}

// removeSettledBackup は、画面での手直しの反映を完了で確定した後に写しを消す。消せなければ依頼のログに残す（次の起動の回復で
// 消す）。画面での手直しの反映の完了でなければ何もしない。
func (w *QueueWorker) removeSettledBackup(ctx context.Context, r *request.Request, kind outcomeKind) {
	if r.Kind() != request.KindApplyFix || kind != outcomeDone {
		return
	}

	if err := w.applyBackup(ctx, r, true); err != nil {
		w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, "動画のフォルダの写しを消せない: "+err.Error())
	}
}

// applyBackup は、依頼 r の写しを、done なら消し、そうでなければ写しで動画のフォルダを置き換える。
func (w *QueueWorker) applyBackup(ctx context.Context, r *request.Request, done bool) error {
	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return fmt.Errorf("find project: %w", err)
	}

	backup := r.BackupPath(p.FolderPath())
	if done {
		return w.clients.Folders.RemoveAll(ctx, backup)
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return fmt.Errorf("find video: %w", err)
	}

	if _, err = w.clients.Files.RestoreBackup(ctx, backup, videoFolder(v, p)); err != nil {
		return fmt.Errorf("restore backup: %w", err)
	}

	return nil
}

// restoreLeftBackups は、起動の回復で、プロジェクトのフォルダの .lt-backup/ に残った写しを片付ける（設計書の
// 「戻す途中で止まったら、起動の回復で写しが残っていれば戻し直す（写しが正）」）。依頼が完了なら写しを消し、
// ほかなら写しで動画のフォルダを置き換える。依頼が無い写しは消す。片付けられなくても作成キューは止めず、画面に知らせる
// （写しは残るので、次の起動で戻し直す）。
func (w *QueueWorker) restoreLeftBackups(ctx context.Context) {
	if err := w.restoreBackups(ctx); err != nil {
		w.notifier.Notice(ctx, noticeBackupFailed, err)
	}
}

// restoreBackups は、全てのプロジェクトの残った写しを片付ける。
func (w *QueueWorker) restoreBackups(ctx context.Context) error {
	projects, err := w.records.Projects.List(ctx)
	if err != nil {
		return fmt.Errorf("list projects: %w", err)
	}

	for _, p := range projects {
		root := request.BackupRoot(p.FolderPath())

		names, listErr := w.clients.Files.ListBackups(ctx, root)
		if listErr != nil {
			return fmt.Errorf("list backups: %w", listErr)
		}

		for _, name := range names {
			if err = w.restoreLeftBackup(ctx, root, name); err != nil {
				return err
			}
		}
	}

	return nil
}

// restoreLeftBackup は、写しのフォルダ name を、その依頼の状態に合わせて片付ける。
func (w *QueueWorker) restoreLeftBackup(ctx context.Context, root, name string) error {
	id, err := request.ParseID(name)
	if err != nil {
		return nil //nolint:nilerr // アプリが作った写しでない名前のフォルダは、学習者のものかもしれないので触らない
	}

	r, err := w.records.Requests.FindByID(ctx, id)
	if errors.Is(err, request.ErrNotFound) {
		return w.clients.Folders.RemoveAll(ctx, filepath.Join(root, name))
	}

	if err != nil {
		return fmt.Errorf("find request: %w", err)
	}

	err = w.applyBackup(ctx, r, r.State() == request.StateDone)
	if errors.Is(err, video.ErrNotFound) {
		// 動画の行もフォルダも30日後の掃除で消えた後の写しは、戻す先が無いので消す
		return w.clients.Folders.RemoveAll(ctx, filepath.Join(root, name))
	}

	return err
}
