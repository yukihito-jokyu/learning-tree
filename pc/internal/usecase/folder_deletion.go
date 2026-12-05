package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
)

// FolderDeletionUsecase は、記録を消した後にまだ消していないフォルダの操作。
type FolderDeletionUsecase struct {
	folders   FolderClient
	deletions FolderDeletionRepository
}

// NewFolderDeletionUsecase は FolderDeletionUsecase を作る。
func NewFolderDeletionUsecase(folders FolderClient, deletions FolderDeletionRepository) *FolderDeletionUsecase {
	return &FolderDeletionUsecase{folders: folders, deletions: deletions}
}

// Retry は、後で消すと記録したフォルダを1つずつ消し直す。起動のときに1回呼ぶ
// （設計書の回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）。
// 消せなかったフォルダは回数を1増やして残し、次の起動で再び消す。消せなかった理由はまとめて返す。
// パスがプロジェクトのフォルダの形でない行（CheckRemovable が弾く行）も、消さずに回数を1増やして残し、
// 理由（folderdeletion.ErrInvalidPath）を返す。起動のログに出し、人が記録を確かめられるようにする。
func (uc *FolderDeletionUsecase) Retry(ctx context.Context) error {
	deletions, err := uc.deletions.List(ctx)
	if err != nil {
		return fmt.Errorf("list folder deletions: %w", err)
	}

	errs := make([]error, 0, len(deletions))
	for _, d := range deletions {
		errs = append(errs, removeFolder(ctx, uc.folders, uc.deletions, d))
	}

	return errors.Join(errs...)
}

// removeFolder は、d のフォルダを中身ごと消し、消せたら行を消す。
// 消してよいパスでないときと、消せなかったときは、回数を1増やして行を残す。
// 行を消せなかったときも、次の起動で無いフォルダを消すことになり（RemoveAll は無いフォルダで失敗しない）、そこで行が消える。
func removeFolder(
	ctx context.Context,
	folders FolderClient,
	deletions FolderDeletionRepository,
	d *folderdeletion.FolderDeletion,
) error {
	if err := d.CheckRemovable(); err != nil {
		return recordFailure(ctx, deletions, d, fmt.Errorf("check folder deletion %q: %w", d.Path(), err))
	}

	if err := folders.RemoveAll(ctx, d.Path()); err != nil {
		return recordFailure(ctx, deletions, d, fmt.Errorf("retry folder deletion: %w", err))
	}

	if err := deletions.Delete(ctx, d.Path()); err != nil {
		return fmt.Errorf("delete folder deletion: %w", err)
	}

	return nil
}

// recordFailure は、d の消せなかった回数を1増やして保存し、cause を返す。保存できなければ、その失敗も合わせて返す。
func recordFailure(
	ctx context.Context,
	deletions FolderDeletionRepository,
	d *folderdeletion.FolderDeletion,
	cause error,
) error {
	d.RecordFailure()

	if err := deletions.Update(ctx, d); err != nil {
		return errors.Join(cause, fmt.Errorf("update folder deletion: %w", err))
	}

	return cause
}
