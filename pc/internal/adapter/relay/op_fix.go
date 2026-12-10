package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// videoFixer は、手直しの中身を読み、画面で直した文を保存する usecase（設計書の「記録を読み取る」の op=fix_content と
// 「手直しを保存する（画面で直す）」）。
type videoFixer interface {
	ListFixContent(ctx context.Context, in usecase.ListFixContentVideoInput) (*usecase.VideoFixContentOutput, error)
	Update(ctx context.Context, in usecase.UpdateVideoInput) (*usecase.UpdateVideoOutput, error)
}

// fieldVideoID は、get_fix_content と save_fix の動画の項目。
const fieldVideoID = "video_id"

// fixElementItem は、get_fix_content の要素の1つ（PC の画面の VideoFixElementResponse と同じ項目。kind は text・code・narration）。
type fixElementItem struct {
	ElementID string `json:"element_id"`
	Kind      string `json:"kind"`
	Value     string `json:"value"`
}

// fixSceneItem は、get_fix_content の場面の1つ。
type fixSceneItem struct {
	SceneID    string           `json:"scene_id"`
	Texts      []fixElementItem `json:"texts"`
	Narrations []fixElementItem `json:"narrations"`
}

// fixContentItem は、get_fix_content の result（設計書の op=fix_content の「場面の配列と内容の版」。一覧ではないので
// cursor で分けない）。
type fixContentItem struct {
	ContentRevision int64          `json:"content_revision"`
	Scenes          []fixSceneItem `json:"scenes"`
}

// savedFixItem は、save_fix の result（設計書の saved。request_id は文字だけの直しなら null）。
type savedFixItem struct {
	ContentRevision int64   `json:"content_revision"`
	RequestID       *string `json:"request_id"`
}

// fixEditItem は、save_fix の edits の要素（設計書の scene_id・target・element_id・value）。欠けを見分けるためにポインタで読む。
type fixEditItem struct {
	SceneID   *string `json:"scene_id"`
	Target    *string `json:"target"`
	ElementID *string `json:"element_id"`
	Value     *string `json:"value"`
}

// getFixContent は、完了の動画の場面ごとの文字とナレーションの文と内容の版を返す（設計書の「記録を読み取る」の op=fix_content。
// payload は video_id だけ）。
func getFixContent(ctx context.Context, ops Ops, m opMessage) (any, error) {
	fields, err := readPayload(m.Payload, fieldVideoID)
	if err != nil {
		return nil, err
	}

	videoID, err := readString(fields, fieldVideoID)
	if err != nil {
		return nil, err
	}

	out, err := ops.Fixes.ListFixContent(ctx, usecase.ListFixContentVideoInput{VideoID: videoID})
	if err != nil {
		return nil, fmt.Errorf("list fix content: %w", err)
	}

	scenes := make([]fixSceneItem, 0, len(out.Scenes))
	for _, s := range out.Scenes {
		scenes = append(scenes, fixSceneItem{
			SceneID:    s.SceneID,
			Texts:      newFixElementItems(s.Texts),
			Narrations: newFixElementItems(s.Narrations),
		})
	}

	return fixContentItem{ContentRevision: out.ContentRevision, Scenes: scenes}, nil
}

func newFixElementItems(elements []usecase.VideoFixElementOutput) []fixElementItem {
	items := make([]fixElementItem, 0, len(elements))
	for _, e := range elements {
		items = append(items, fixElementItem(e))
	}

	return items
}

// saveFix は、スマホで直した文を保存する（設計書の「手直しを保存する（画面で直す）」）。payload は video_id・
// expected_content_revision・edits で、スマホの ID を付けて PC の画面と同じ usecase に渡す（usecase が作成の AI の接続を
// 境界の検査より先に確かめる）。検査は、client_request_id、項目の形の順。送り直しは内容の版が進んでいて REVISION_CONFLICT になる。
func saveFix(ctx context.Context, ops Ops, m opMessage) (any, error) {
	if m.ClientRequestID == nil {
		return nil, &fieldError{field: "client_request_id"}
	}

	fields, err := readPayload(m.Payload, fieldVideoID, "expected_content_revision", "edits")
	if err != nil {
		return nil, err
	}

	in := usecase.UpdateVideoInput{DeviceID: m.DeviceID}
	if in.VideoID, err = readString(fields, fieldVideoID); err != nil {
		return nil, err
	}

	raw, ok := fields["expected_content_revision"]
	if !ok || string(raw) == jsonNull || json.Unmarshal(raw, &in.ExpectedContentRevision) != nil {
		return nil, &fieldError{field: "expected_content_revision"}
	}

	if in.Edits, err = readEdits(fields["edits"]); err != nil {
		return nil, err
	}

	out, err := ops.Fixes.Update(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("save fix: %w", err)
	}

	return savedFixItem{ContentRevision: out.ContentRevision, RequestID: nullIfEmpty(out.RequestID)}, nil
}

// readEdits は、save_fix の edits を読む。配列でない、要素に知らない項目がある、項目が欠けているか null なら、field を edits にして
// 断る。中身の検査（1件以上・target・文）は usecase が行う。
func readEdits(raw json.RawMessage) ([]usecase.VideoEditInput, error) {
	var items []fixEditItem

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if raw == nil || dec.Decode(&items) != nil || items == nil {
		return nil, &fieldError{field: "edits"}
	}

	edits := make([]usecase.VideoEditInput, 0, len(items))
	for _, e := range items {
		if e.SceneID == nil || e.Target == nil || e.ElementID == nil || e.Value == nil {
			return nil, &fieldError{field: "edits"}
		}

		edits = append(edits, usecase.VideoEditInput{
			SceneID: *e.SceneID, Target: *e.Target, ElementID: *e.ElementID, Value: *e.Value,
		})
	}

	return edits, nil
}
