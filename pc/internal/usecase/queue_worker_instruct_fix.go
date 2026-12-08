package usecase

import (
	"context"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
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

	return w.inspectFixed(ctx, r.ID(), folder)
}
