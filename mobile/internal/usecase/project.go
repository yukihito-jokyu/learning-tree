package usecase

import (
	"context"
	"fmt"
)

// ProjectOutput は、スマホのプロジェクトの一覧の1件。
type ProjectOutput struct {
	ID          string
	Name        string
	Description string
	VideoCount  int64
	Making      bool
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
	d, err := uc.store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	items, err := readAllPages(func(cursor string) ([]ProjectSummary, string, error) {
		res, listErr := uc.pc.ListProjects(ctx, d, ListProjectsParams{Cursor: cursor})
		if listErr != nil {
			return nil, "", fmt.Errorf("list projects: %w", forgetIfUnauthorized(ctx, uc.store, listErr))
		}

		return res.Items, res.NextCursor, nil
	}, func(p ProjectSummary) string { return p.ID })
	if err != nil {
		return nil, err
	}

	out := &ProjectListOutput{Items: make([]ProjectOutput, 0, len(items))}
	for _, p := range items {
		out.Items = append(out.Items, ProjectOutput(p))
	}

	return out, nil
}
