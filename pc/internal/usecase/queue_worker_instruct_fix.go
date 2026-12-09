package usecase

import (
	"context"
	"fmt"
	"slices"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
)

// runInstructFix は、指示での手直しを、直す動画のフォルダを作業の場所にした、依頼の作成の AI の新しいセッションで行う
// （設計書の「動画の中身を手直しする」の5）。始める前に動画のフォルダの写しを .lt-backup/<依頼のID>/ に作る
// （同じ節の「異常・競合・中断」。完了しなければ finish が写しで戻す）。作り終えたら、画面での手直しの反映と同じく
// デッキを検査してから長さを読む（検査のエラーが残れば失敗にし、写しで戻す）。
func (w *QueueWorker) runInstructFix(ctx context.Context, shutdown <-chan struct{}, r *request.Request) outcome {
	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return failed(fmt.Sprintf("プロジェクトを読めない: %v", err))
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return failed(fmt.Sprintf("動画を読めない: %v", err))
	}

	if v.State() != video.StateReady {
		return failed("動画が完了していないか削除されたため手直しできない")
	}

	folder := videoFolder(v, p)

	if err = w.clients.Files.Backup(ctx, folder, r.BackupPath(p.FolderPath())); err != nil {
		return failed("動画のフォルダの写しを作れない: " + osReason(err))
	}

	o := w.promptAgent(ctx, shutdown, r, agentWork{cwd: folder, folder: folder, voice: p.Voice()})
	if o.kind != outcomeDone {
		return o
	}

	o = w.inspectFixed(ctx, r.ID(), folder)
	if o.kind == outcomeDone {
		o.narration = w.deckVoice(ctx, r.ID(), folder)
	}

	return o
}

// deckVoice は、指示で直したデッキのシーンごとの声の記録（motion.voice）を読み、全てのシーンが同じ声なら、完了にするときに
// 動画へ記録する声として返す（指示そのものは声を変えないが、作成の AI が deck_voice で作り直した声は記録に合わせる）。
// 読めないか、声の記録が無いシーンがあるか、声がシーンでそろっていなければ、ログに残して nil を返す（前の記録のまま）。
// そろっていないときの扱いは人が決めた（2026-12-09、PR #246 の質問で答えた）。
func (w *QueueWorker) deckVoice(ctx context.Context, id request.ID, folder string) *voice.Selection {
	voices, err := w.clients.Decks.NarrationVoices(ctx, folder)
	if err != nil {
		w.logQuietly(ctx, id, requestlog.LevelWarn, "シーンの声の記録を読めないため、動画の声の記録を変えない: "+err.Error())

		return nil
	}

	differs := func(v string) bool { return v != voices[0] }
	if len(voices) == 0 || voices[0] == "" || slices.ContainsFunc(voices, differs) {
		w.logQuietly(ctx, id, requestlog.LevelWarn, "シーンの声がそろっていないため、動画の声の記録を変えない")

		return nil
	}

	sel, err := voice.NewSelectionFromRef(voices[0], voice.DefaultVoicevoxURL)
	if err != nil {
		w.logQuietly(ctx, id, requestlog.LevelWarn, "シーンの声の記録が読めない形のため、動画の声の記録を変えない: "+voices[0])

		return nil
	}

	return &sel
}
