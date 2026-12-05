package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// reasonNoProjectsRoot は、作業フォルダが決まっていないときに FOLDER_FAILED に入れる理由。
// 作業フォルダが決まるまでは画面がほかの画面を開かないので、ふつうは起きない。
const reasonNoProjectsRoot = "projects_root is not set"

// CreateProjectInput は、プロジェクトを作るときの入力。
type CreateProjectInput struct {
	Name        string
	Description string
}

// UpdateProjectInput は、プロジェクトの名前と説明を直すときの入力。ExpectedRevision は画面が持っている版。
type UpdateProjectInput struct {
	ProjectID        string
	Name             string
	Description      string
	ExpectedRevision int64
}

// PreviewDeleteProjectInput は、削除の前に本数を数えるときの入力（設計書の「プロジェクトを削除する」の confirm=false）。
type PreviewDeleteProjectInput struct {
	ProjectID string
}

// DeleteProjectInput は、プロジェクトを削除するときの入力（設計書の「プロジェクトを削除する」の confirm=true）。
type DeleteProjectInput struct {
	ProjectID string
}

// PreviewDeleteProjectOutput は、削除すると一緒に消える元の動画と派生の本数。
type PreviewDeleteProjectOutput struct {
	RootCount    int64
	DerivedCount int64
}

// ProjectOutput は、プロジェクトの一覧と画面に出す値と版。
type ProjectOutput struct {
	ID          string
	Name        string
	Description string
	Revision    int64
	CreatedAt   time.Time
	OpenedAt    time.Time
}

// ProjectListOutput は、プロジェクトの一覧。
type ProjectListOutput struct {
	Items []ProjectOutput
}

// ProjectUsecase はプロジェクトの操作。
type ProjectUsecase struct {
	projects        ProjectRepository
	settings        AppSettingRepository
	folders         FolderClient
	folderDeletions FolderDeletionRepository
	tx              TxManager
	now             func() time.Time
}

// NewProjectUsecase は ProjectUsecase を作る。
func NewProjectUsecase(
	projects ProjectRepository,
	settings AppSettingRepository,
	folders FolderClient,
	folderDeletions FolderDeletionRepository,
	tx TxManager,
) *ProjectUsecase {
	return &ProjectUsecase{
		projects:        projects,
		settings:        settings,
		folders:         folders,
		folderDeletions: folderDeletions,
		tx:              tx,
		now:             time.Now,
	}
}

// Create は、プロジェクトを作って保存する（設計書の「プロジェクトを作る・直す」の op=create）。
// 検査は、文字数、フォルダの作成、の順に行う。作業フォルダの下に ID のフォルダを作ってから行を足し、
// 行を足せなかったら作ったフォルダを消し、それも消せなければ、後で消すフォルダ（folder_deletions）に入れて次の起動で消す。
// ただし、中身があって消せなかったとき（fs.ErrExist）は、利用者のファイルを消さないよう、後で消すフォルダにも入れない。
func (uc *ProjectUsecase) Create(ctx context.Context, in CreateProjectInput) (*ProjectOutput, error) {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	projectsRoot, defaultVoice := findSetting(
		settings,
		appsetting.KeyProjectsRoot,
	), findSetting(
		settings,
		appsetting.KeyDefaultVoice,
	)

	p, err := project.New(in.Name, in.Description, projectsRoot, defaultVoice, uc.now())
	if err != nil {
		return nil, err
	}

	if projectsRoot == "" {
		return nil, &FolderError{Reason: reasonNoProjectsRoot}
	}

	if err := uc.folders.Create(ctx, p.FolderPath()); err != nil {
		return nil, &FolderError{Reason: osReason(err)}
	}

	if err := uc.projects.Create(ctx, p); err != nil {
		err = fmt.Errorf("create project: %w", err)
		if rmErr := uc.folders.Remove(ctx, p.FolderPath()); rmErr != nil {
			rmErr = fmt.Errorf("remove project folder: %w", rmErr)

			// 中身があって消せなかったときは、利用者のファイルかもしれないので、後で中身ごと消す印も付けない
			if errors.Is(rmErr, fs.ErrExist) {
				return nil, errors.Join(err, rmErr)
			}

			return nil, errors.Join(err, rmErr, uc.scheduleFolderDeletion(ctx, p.FolderPath()))
		}

		return nil, err
	}

	out := newProjectOutput(p)

	return &out, nil
}

// Update は、プロジェクトの名前と説明を直して保存する（設計書の「プロジェクトを作る・直す」の op=update）。
// 設計書の検査順（ID の形・文字数 → revision）のとおり、入力だけで決まる検査を先にし、
// その後に1つのトランザクションの中で、取る、版を比べる、直す、保存する、の順に行う。
// 画面が持っている版と保存した版が違えば、直さずに ErrRevisionConflict を返す。
func (uc *ProjectUsecase) Update(ctx context.Context, in UpdateProjectInput) (*ProjectOutput, error) {
	id, parseErr := project.ParseID(in.ProjectID)
	if parseErr != nil {
		return nil, parseErr
	}

	if err := project.ValidateNameAndDescription(in.Name, in.Description); err != nil {
		return nil, err
	}

	var out ProjectOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		p, err := uc.projects.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find project: %w", err)
		}

		if p.Revision() != in.ExpectedRevision {
			return ErrRevisionConflict
		}

		if err := p.Update(in.Name, in.Description, uc.now()); err != nil {
			return err
		}

		if err := uc.projects.Update(ctx, p); err != nil {
			return fmt.Errorf("update project: %w", err)
		}

		out = newProjectOutput(p)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// List は、すべてのプロジェクトを最近開いた順に返す（設計書の「記録を読み取る」の op=projects）。
// 名前の検索と並べ替えは画面が行う（件数が少ないため全件を返す。data.md の索引の採用理由）。
func (uc *ProjectUsecase) List(ctx context.Context) (*ProjectListOutput, error) {
	projects, err := uc.projects.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	out := ProjectListOutput{Items: make([]ProjectOutput, 0, len(projects))}
	for _, p := range projects {
		out.Items = append(out.Items, newProjectOutput(p))
	}

	return &out, nil
}

// PreviewDelete は、削除すると一緒に消える元の動画と派生の本数を数える（設計書の「プロジェクトを削除する」の confirm=false）。
// 記録は変えない。
func (uc *ProjectUsecase) PreviewDelete(
	ctx context.Context,
	in PreviewDeleteProjectInput,
) (*PreviewDeleteProjectOutput, error) {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	if _, err := uc.projects.FindByID(ctx, id); err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	// 本数は、動画の表（videos）を作る issue で数える。今は動画を作れないので、どちらも 0
	return &PreviewDeleteProjectOutput{}, nil
}

// Delete は、プロジェクトを削除する（設計書の「プロジェクトを削除する」の confirm=true）。
// 1つのトランザクションで、行を消し、そのフォルダを後で消すフォルダ（folder_deletions）に入れる。
// 行の folder_path がこのプロジェクトのフォルダの形でなければ、何も消さずに folderdeletion.ErrInvalidPath を返す。
// 確定した後にフォルダを中身ごと消し、消せたら folder_deletions の行を消す。
// 進行中の依頼と公開の状態の検査は、依頼の表（requests）と公開の表（publications）を作る issue で足す。
func (uc *ProjectUsecase) Delete(ctx context.Context, in DeleteProjectInput) error {
	id, parseErr := project.ParseID(in.ProjectID)
	if parseErr != nil {
		return parseErr
	}

	var deletion *folderdeletion.FolderDeletion

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		p, err := uc.projects.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find project: %w", err)
		}

		// 中身ごと消すので、行の folder_path がこのプロジェクトのフォルダ（projects_root/<id>）の形でなければ、
		// 行もフォルダも消さずに止める（画面には SAVE_FAILED が返る）
		if filepath.Base(p.FolderPath()) != id.String() {
			return fmt.Errorf("check project folder %q: %w", p.FolderPath(), folderdeletion.ErrInvalidPath)
		}

		deletion, err = folderdeletion.New(p.FolderPath(), uc.now())
		if err != nil {
			return fmt.Errorf("check project folder %q: %w", p.FolderPath(), err)
		}

		if err := uc.projects.Delete(ctx, id); err != nil {
			return fmt.Errorf("delete project: %w", err)
		}

		if err := uc.folderDeletions.Create(ctx, deletion); err != nil {
			return fmt.Errorf("create folder deletion: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	// 記録の削除は確定している。フォルダを消せなかったときは folder_deletions の行が残り、次の起動で消し直す
	// （設計書の回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）ので、答えは成功にする
	_ = removeFolder(ctx, uc.folders, uc.folderDeletions, deletion) //nolint:errcheck // 確定の後の片付けで、失敗は次の起動で消し直すため

	return nil
}

// scheduleFolderDeletion は、path のフォルダを後で消すフォルダ（folder_deletions）に入れる。
func (uc *ProjectUsecase) scheduleFolderDeletion(ctx context.Context, path string) error {
	d, err := folderdeletion.New(path, uc.now())
	if err != nil {
		return err
	}

	if err := uc.folderDeletions.Create(ctx, d); err != nil {
		return fmt.Errorf("create folder deletion: %w", err)
	}

	return nil
}

func newProjectOutput(p *project.Project) ProjectOutput {
	return ProjectOutput{
		ID:          p.ID().String(),
		Name:        p.Name(),
		Description: p.Description(),
		Revision:    p.Revision(),
		CreatedAt:   p.CreatedAt(),
		OpenedAt:    p.OpenedAt(),
	}
}

// osReason は、フォルダの操作のエラーから OS の返した理由だけを取り出す。パスや包みの文は画面に出さない。
func osReason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return pathErr.Err.Error()
	}

	return err.Error()
}

// findSetting は、設定の一覧から key の値を返す。無ければ空。
func findSetting(settings []*appsetting.AppSetting, key appsetting.Key) string {
	for _, s := range settings {
		if s.Key() == key {
			return s.Value()
		}
	}

	return ""
}
