package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// formatNames は、書き出しの形式の、失敗の要約と知らせに出す名前。
var formatNames = map[request.Format]string{
	request.FormatMP4:  "MP4",
	request.FormatPPTX: "PowerPoint",
}

// runExport は、書き出しの依頼の形式ごとに、motion-deck の書き出しの命令を動画のフォルダに対して直接実行する
// （設計書の「MP4とPowerPointに書き出す」の3。作成の AI を通さない）。命令の出力はログに残す。
// 命令が0以外で終わったときと、PCアプリが止まって失敗にするときは、それより前に書き出せた形式のファイルは残して
// ログに場所を書く（設計書の「異常・競合・中断」の「片方の形式だけ成功した場合も依頼は失敗とし、できたファイルは残して」）。
// MP4 を書き出せたら、その場で動画の最後に MP4 を書き出したときの内容の版を写すので、後の形式が失敗しても写したまま残る
// （設計書の手順3「MP4を書き出したら、videos.mp4_revisionを今の内容の版にする」）。
// 書きかけのファイルは命令のつなぎが消すので、取り消しと失敗で前に書き出したファイルを壊さない。
func (w *QueueWorker) runExport(ctx context.Context, r *request.Request) outcome {
	p, err := w.records.Projects.FindByID(ctx, r.ProjectID())
	if err != nil {
		return failed(fmt.Sprintf("プロジェクトを読めない: %v", err))
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return failed(fmt.Sprintf("動画を読めない: %v", err))
	}

	// 失敗の後に動画を削除してからもう一度試したときは、書き出さない（書き出せるのは完了の動画だけ）
	if v.State() != video.StateReady {
		return failed("動画が完了していないか削除されたため書き出せない")
	}

	folder := filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName()))
	outputs := make([]string, 0, len(r.Formats()))

	for _, f := range r.Formats() {
		out := f.OutputPath(folder)

		text, runErr := w.export(ctx, f, folder, out)

		if ctx.Err() != nil {
			if errors.Is(context.Cause(ctx), ErrRequestCanceled) {
				return outcome{kind: outcomeCanceled, summary: summaryCanceled}
			}

			w.logExported(ctx, r.ID(), outputs)

			return failed(summaryShutdown)
		}

		if runErr != nil {
			w.logExportFailure(ctx, r.ID(), runErr, outputs)

			return failed(formatNames[f] + "を書き出せない: " + lastLine(runErr.Error()))
		}

		w.logQuietly(ctx, r.ID(), requestlog.LevelInfo, text)

		outputs = append(outputs, out)

		if f != request.FormatMP4 {
			continue
		}

		// MP4 のファイルはもうできているので、この後に取り消しや停止が来ても版は写す（finish の saveCtx と同じ扱い）
		if err = w.markMP4Exported(context.WithoutCancel(ctx), v); err != nil {
			w.logExportFailure(ctx, r.ID(), err, outputs)

			return failed("MP4を書き出したことを記録できない: " + lastLine(err.Error()))
		}
	}

	return outcome{kind: outcomeDone, outputs: outputs, title: v.Title()}
}

// export は、形式 f の書き出しの命令（MP4 は render、PowerPoint は pptx）を実行し、出力の末尾を返す。
func (w *QueueWorker) export(ctx context.Context, f request.Format, folder, out string) (string, error) {
	switch f {
	case request.FormatMP4:
		return w.clients.Commands.RenderMP4(ctx, folder, out)
	case request.FormatPPTX:
		return w.clients.Commands.RenderPPTX(ctx, folder, out)
	default:
		return "", fmt.Errorf("%w: %s", request.ErrInvalidFormats, f)
	}
}

// logExportFailure は、書き出しの命令の失敗の出力と、それより前に書き出せたファイルの場所をログに残す。
func (w *QueueWorker) logExportFailure(ctx context.Context, id request.ID, err error, done []string) {
	w.logQuietly(ctx, id, requestlog.LevelError, err.Error())
	w.logExported(ctx, id, done)
}

// logExported は、失敗にする書き出しの依頼で、それまでに書き出せたファイルがあれば場所をログに残す。
func (w *QueueWorker) logExported(ctx context.Context, id request.ID, done []string) {
	if len(done) > 0 {
		w.logQuietly(ctx, id, requestlog.LevelInfo, "書き出せたファイル: "+strings.Join(done, "、"))
	}
}

// markMP4Exported は、MP4 を書き出し終えた動画 v の、最後に MP4 を書き出したときの内容の版を、書き出しを始めたときの
// 内容の版にして保存する。記録に書けなければ誤りを返す（書き出しの依頼が作成中の間は動画の削除を断るので、動画は残っている）。
func (w *QueueWorker) markMP4Exported(ctx context.Context, v *video.Video) error {
	if err := v.MarkMP4Exported(); err != nil {
		return fmt.Errorf("mark mp4 exported: %w", err)
	}

	if err := w.records.Videos.UpdateMP4Revision(ctx, v); err != nil {
		return fmt.Errorf("update mp4 revision: %w", err)
	}

	return nil
}

// logQuietly は、命令の出力をログに書く。書けなくても書き出しの結果は変わらないので、誤りは捨てる。
func (w *QueueWorker) logQuietly(ctx context.Context, id request.ID, level requestlog.Level, message string) {
	if strings.TrimSpace(message) == "" {
		return
	}

	//nolint:errcheck // 命令の出力の記録で、書けずに落ちても書き出しの結果は変わらない
	_ = w.appendLog(context.WithoutCancel(ctx), id, level, message)
}

// settleExport は、書き出しを終えた依頼を、出力の場所を持たせて完了にする（設計書の「MP4とPowerPointに書き出す」の4）。
// 動画の MP4 の内容の版は、MP4 を書き出した直後に runExport が写している。
func (w *QueueWorker) settleExport(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if err := r.CompleteExport(o.outputs, now); err != nil {
		return err
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo, "書き出した: "+strings.Join(o.outputs, "、"))
}

// noticeExported は、書き出しを終えたら、終わったことと書き出したファイルの場所を PC の画面に知らせる
// （設計書の「MP4とPowerPointに書き出す」の4）。書き出しでないか、完了でなければ何もしない。
func (w *QueueWorker) noticeExported(ctx context.Context, r *request.Request, o outcome) {
	if o.kind != outcomeDone || r.Kind() != request.KindExport {
		return
	}

	w.notifier.Notice(ctx, fmt.Sprintf("「%s」を書き出しました。%s", o.title, strings.Join(o.outputs, "、")), nil)
}

// lastLine は、s の空でない最後の行を返す。命令の失敗の理由は出力の最後に出るので、失敗の要約に使う。
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")

	return strings.TrimSpace(lines[len(lines)-1])
}
