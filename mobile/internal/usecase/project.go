package usecase

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// ProjectOutput は、スマホのプロジェクトの一覧の1件。ProjectSummary と同じ項目。
type ProjectOutput struct {
	ID                      string
	Name                    string
	Description             string
	VideoCount              int64
	Making                  bool
	DefaultRootTemplateID   string
	DefaultDeriveTemplateID string
}

// ProjectListOutput は、PC のプロジェクトの一覧（最近開いた順）。
type ProjectListOutput struct {
	Items []ProjectOutput
}

// ProjectUsecase は、PC のプロジェクトを見る操作（ui.md の「スマホアプリ プロジェクトと動画」）。
type ProjectUsecase struct {
	store DeviceStore
	pc    PCClient
}

// NewProjectUsecase は ProjectUsecase を作る。
func NewProjectUsecase(store DeviceStore, pc PCClient) *ProjectUsecase {
	return &ProjectUsecase{store: store, pc: pc}
}

// List は、PC のプロジェクトを list_projects で全て読む。つないでいなければ device.ErrNotPaired を返し、送らない。
func (uc *ProjectUsecase) List(ctx context.Context) (*ProjectListOutput, error) {
	read := func(d *device.Device, cursor string) (listPage[ProjectSummary], error) {
		return uc.pc.ListProjects(ctx, d, ListProjectsParams{Cursor: cursor})
	}

	items, err := listAll(
		ctx,
		uc.store,
		"list projects",
		read,
		func(p ProjectSummary) ProjectOutput { return ProjectOutput(p) },
	)
	if err != nil {
		return nil, err
	}

	return &ProjectListOutput{Items: items}, nil
}
