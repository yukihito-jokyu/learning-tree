package wails

import (
	"context"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// ListFixContent は、完了の動画の場面ごとの文字とナレーションの文と内容の版を返す（設計書の「記録を読み取る」の
// op=fix_content）。
func (s *VideoService) ListFixContent(
	ctx context.Context,
	req ListFixContentVideoRequest,
) (*VideoFixContentResponse, error) {
	out, err := s.fix.ListFixContent(ctx, usecase.ListFixContentVideoInput{VideoID: req.VideoID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	scenes := make([]VideoFixSceneResponse, 0, len(out.Scenes))
	for _, sc := range out.Scenes {
		scenes = append(scenes, VideoFixSceneResponse{
			SceneID:    sc.SceneID,
			Texts:      newVideoFixElementResponses(sc.Texts),
			Narrations: newVideoFixElementResponses(sc.Narrations),
		})
	}

	return &VideoFixContentResponse{ContentRevision: out.ContentRevision, Scenes: scenes}, nil
}

// Update は、画面で直した場面の文字とナレーションの文を保存する（設計書の「手直しを保存する（画面で直す）」）。
func (s *VideoService) Update(ctx context.Context, req UpdateVideoRequest) (*UpdateVideoResponse, error) {
	edits := make([]usecase.VideoEditInput, 0, len(req.Edits))
	for _, e := range req.Edits {
		edits = append(edits, usecase.VideoEditInput{
			SceneID: e.SceneID, Target: e.Target, ElementID: e.ElementID, Value: e.Value,
		})
	}

	out, err := s.fix.Update(ctx, usecase.UpdateVideoInput{
		VideoID: req.VideoID, ExpectedContentRevision: req.ExpectedContentRevision, Edits: edits,
	})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	res := &UpdateVideoResponse{ContentRevision: out.ContentRevision}
	if out.RequestID != "" {
		res.RequestID = &out.RequestID
	}

	return res, nil
}

func newVideoFixElementResponses(elements []usecase.VideoFixElementOutput) []VideoFixElementResponse {
	out := make([]VideoFixElementResponse, 0, len(elements))
	for _, el := range elements {
		out = append(out, VideoFixElementResponse{ElementID: el.ElementID, Kind: el.Kind, Value: el.Value})
	}

	return out
}
