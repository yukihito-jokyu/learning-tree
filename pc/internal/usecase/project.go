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

// ProjectOutput は、保存したプロジェクトの ID と版。
type ProjectOutput struct {
	ID       string
	Revision int64
}

// ProjectUsecase はプロジェクトの操作。
type ProjectUsecase struct {
	projects ProjectRepository
	settings AppSettingRepository
	folders  FolderClient
	now      func() time.Time
}

// NewProjectUsecase は ProjectUsecase を作る。
func NewProjectUsecase(
	projects ProjectRepository,
	settings AppSettingRepository,
	folders FolderClient,
) *ProjectUsecase {
	return &ProjectUsecase{projects: projects, settings: settings, folders: folders, now: time.Now}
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

	return &ProjectOutput{ID: p.ID().String(), Revision: p.Revision()}, nil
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
