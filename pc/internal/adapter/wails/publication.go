package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// publicationUsecase は PublicationService が使う、プロジェクトの公開の操作。
type publicationUsecase interface {
	List(ctx context.Context) (*usecase.PublicationListOutput, error)
	Publish(ctx context.Context, in usecase.PublishPublicationInput) (*usecase.PublishPublicationOutput, error)
	Unpublish(ctx context.Context, in usecase.UnpublishPublicationInput) (*usecase.UnpublishPublicationOutput, error)
}

// PublicationService は、画面から呼ぶプロジェクトの公開の操作（公開の設計の画面「Web公開の管理」）。
type PublicationService struct {
	uc publicationUsecase
}

// NewPublicationService は PublicationService を作る。
func NewPublicationService(uc publicationUsecase) *PublicationService {
	return &PublicationService{uc: uc}
}

// List は、全てのプロジェクトの公開を返す。
func (s *PublicationService) List(ctx context.Context) ([]PublicationResponse, error) {
	out, err := s.uc.List(ctx)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	items := make([]PublicationResponse, 0, len(out.Items))
	for _, o := range out.Items {
		items = append(items, PublicationResponse{
			ProjectID:       o.ProjectID,
			ProjectName:     o.ProjectName,
			State:           o.State,
			Scope:           o.Scope,
			RootVideoIDs:    o.RootVideoIDs,
			Viewer:          o.Viewer,
			HasPassphrase:   o.HasPassphrase,
			PageURL:         o.PageURL,
			LastReflectedAt: millisOrNil(o.LastReflectedAt),
			PendingCount:    o.PendingCount,
			StopStalled:     o.StopStalled,
		})
	}

	return items, nil
}

// Publish は、公開する・反映する（公開の設計の「公開する・反映する」）。
func (s *PublicationService) Publish(
	ctx context.Context, req PublishPublicationRequest,
) (*PublishPublicationResponse, error) {
	out, err := s.uc.Publish(ctx, usecase.PublishPublicationInput{
		ProjectID:       req.ProjectID,
		Scope:           req.Scope,
		RootVideoIDs:    req.RootVideoIDs,
		Viewer:          req.Viewer,
		RenewPassphrase: req.RenewPassphrase,
	})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	resp := &PublishPublicationResponse{RunID: out.RunID, RequestCount: out.RequestCount}
	if out.Passphrase != "" {
		resp.Passphrase = &out.Passphrase
	}

	return resp, nil
}

// Unpublish は、公開をやめる（公開の設計の「公開をやめる」）。画面で確かめてから呼ぶ。
func (s *PublicationService) Unpublish(
	ctx context.Context, req UnpublishPublicationRequest,
) (*UnpublishPublicationResponse, error) {
	out, err := s.uc.Unpublish(ctx, usecase.UnpublishPublicationInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &UnpublishPublicationResponse{RunID: out.RunID}, nil
}
