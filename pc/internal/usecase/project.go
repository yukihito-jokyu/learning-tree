package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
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
	projects ProjectRepository
	settings AppSettingRepository
	folders  FolderClient
	tx       TxManager
	now      func() time.Time
}

// NewProjectUsecase は ProjectUsecase を作る。
func NewProjectUsecase(
	projects ProjectRepository,
	settings AppSettingRepository,
	folders FolderClient,
	tx TxManager,
) *ProjectUsecase {
	return &ProjectUsecase{projects: projects, settings: settings, folders: folders, tx: tx, now: time.Now}
}

// Create は、プロジェクトを作って保存する（設計書の「プロジェクトを作る・直す」の op=create）。
// 検査は、文字数、フォルダの作成、の順に行う。作業フォルダの下に ID のフォルダを作ってから行を足し、
// 行を足せなかったら作ったフォルダを消す。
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
			return nil, errors.Join(err, fmt.Errorf("remove project folder: %w", rmErr))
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
