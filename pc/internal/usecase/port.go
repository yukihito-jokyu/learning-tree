// Package usecase は、画面とスマホから呼ぶ処理の手順を書く。外とのやりとりは port.go の interface を通す。
package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// AppSettingRepository はアプリの設定の記録。
type AppSettingRepository interface {
	List(ctx context.Context) ([]*appsetting.AppSetting, error)
	Save(ctx context.Context, s *appsetting.AppSetting) error
}

// FolderClient は OS のフォルダを調べ、作り、消す。
type FolderClient interface {
	// CheckWritable は、path が既存のフォルダで書き込めるかを調べ、そうでなければエラーを返す。
	CheckWritable(ctx context.Context, path string) error
	// Create は、path のフォルダを新しく作る。親のフォルダが無いときと、path がもうあるときはエラーを返す。
	Create(ctx context.Context, path string) error
	// Remove は、Create で作った空のフォルダを消す。中身があるときは消さずに、fs.ErrExist を包んだエラーを返す。
	Remove(ctx context.Context, path string) error
	// RemoveAll は、path のフォルダを中身ごと消す。path が無いときは何もせず、エラーも返さない。
	RemoveAll(ctx context.Context, path string) error
}

// FolderDeletionRepository は、記録を消した後にまだ消していないフォルダの記録。
type FolderDeletionRepository interface {
	Create(ctx context.Context, d *folderdeletion.FolderDeletion) error
	// List は、すべての行を記録した順に、保存した値のまま返す。パスを確かめるのは読む側（folderdeletion.Reconstruct）。
	List(ctx context.Context) ([]folderdeletion.Record, error)
	// RecordFailure は、path の行の消せなかった回数を1増やす（上限に達していたら増やさない）。
	// 行が無ければ folderdeletion.ErrNotFound を返す。
	RecordFailure(ctx context.Context, path string) error
	// Delete は、path の行を消す。行が無ければ folderdeletion.ErrNotFound を返す。
	Delete(ctx context.Context, path string) error
}

// TxManager は書き込みを1つのトランザクションにまとめる。
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// ProjectRepository はプロジェクトの記録。
type ProjectRepository interface {
	Create(ctx context.Context, p *project.Project) error
	// FindByID は ID でプロジェクトを取る。なければ project.ErrNotFound を返す。
	FindByID(ctx context.Context, id project.ID) (*project.Project, error)
	// Update は、保存した版が p.Revision() - 1 のときだけ名前・説明・版・最後に変えた時刻を書き換える。
	// 版が違えば ErrRevisionConflict を返す。
	Update(ctx context.Context, p *project.Project) error
	// List は、すべてのプロジェクトを最近開いた順に返す。
	List(ctx context.Context) ([]*project.Project, error)
	// Delete は、ID のプロジェクトの行を消す。行が無ければ project.ErrNotFound を返す。
	Delete(ctx context.Context, id project.ID) error
}
