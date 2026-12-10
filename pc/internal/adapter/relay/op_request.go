package relay

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// templateLister は、テンプレートの一覧を読む usecase（設計書の「記録を読み取る」の op=templates）。
type templateLister interface {
	List(ctx context.Context) (*usecase.TemplateListOutput, error)
}

// requestCreator は、作成キューに入れる依頼を作る usecase（設計書の「作成キューに入れる依頼を作る」）。
type requestCreator interface {
	Create(ctx context.Context, in usecase.CreateRequestInput) (*usecase.CreateRequestOutput, error)
}

const (
	// templateStateSaved は、スマホに返すテンプレートの状態（設計書の op=templates の「スマホには保存済みだけを返す」）。
	templateStateSaved = "saved"

	// kindRoot・kindDerive は、create_request の kind と list_templates の template_kind の値（元の動画と派生）。
	kindRoot   = "root"
	kindDerive = "derive"

	// fieldKind・fieldAgent は、create_request の依頼の種類と作成の AI の項目。
	fieldKind  = "kind"
	fieldAgent = "agent"
	// fieldTemplateID は、create_request のテンプレートの項目。
	fieldTemplateID = "template_id"
)

// createRequestKeys は、create_request の kind ごとに受ける payload の項目（設計書の「作成キューに入れる依頼を作る」の要求の項目。
// kind に関係しない項目と model は受けない）。agent は無しか null なら PC の設定の既定にする。instruct_fix は #80 の画面が使う。
var createRequestKeys = map[string][]string{
	kindRoot:       {fieldKind, fieldProjectID, fieldTemplateID, "title", "description", fieldAgent},
	kindDerive:     {fieldKind, fieldProjectID, fieldTemplateID, "parent_video_id", "cut_time_ms", "term", fieldAgent},
	"instruct_fix": {fieldKind, fieldProjectID, "video_id", "instruction", fieldAgent},
}

// createdItem は、create_request の result。duplicate は、同じスマホが同じ client_request_id で前に頼んだ依頼を返したか
// （設計書の duplicate を success の result の項目で返す。人が決めた（2026-12-10、PR #270 の質問で答えた））。
type createdItem struct {
	RequestID string `json:"request_id"`
	VideoID   string `json:"video_id"`
	Duplicate bool   `json:"duplicate"`
}

// createRequest は、スマホから頼んだ依頼を作る（設計書の「スマホの操作を取り次ぐ」の create_request）。payload は kind ごとの項目で、
// スマホの ID と client_request_id を付けて PC の画面と同じ usecase に渡す。検査は、client_request_id、kind、kind ごとの項目の形の順。
func createRequest(ctx context.Context, ops Ops, m opMessage) (any, error) {
	if m.ClientRequestID == nil {
		return nil, &fieldError{field: "client_request_id"}
	}

	var head struct {
		Kind *string `json:"kind"`
	}

	if json.Unmarshal(m.Payload, &head) != nil || head.Kind == nil {
		return nil, &fieldError{field: fieldKind}
	}

	keys, ok := createRequestKeys[*head.Kind]
	if !ok {
		return nil, &fieldError{field: fieldKind}
	}

	fields, err := readPayload(m.Payload, keys...)
	if err != nil {
		return nil, err
	}

	in := usecase.CreateRequestInput{Kind: *head.Kind, DeviceID: m.DeviceID, ClientRequestID: *m.ClientRequestID}
	if err = readCreateFields(fields, &in); err != nil {
		return nil, err
	}

	out, err := ops.Requests.Create(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	return createdItem{RequestID: out.RequestID, VideoID: out.VideoID, Duplicate: out.Duplicate}, nil
}

// readCreateFields は、kind ごとの必須の文字列と、cut_time_ms・agent を in に読む。必須の欠落・null・型違いは、その項目を field にする。
func readCreateFields(fields map[string]json.RawMessage, in *usecase.CreateRequestInput) error {
	required := map[string]*string{
		fieldProjectID:    &in.ProjectID,
		fieldTemplateID:   &in.TemplateID,
		"title":           &in.Title,
		"description":     &in.Description,
		"parent_video_id": &in.ParentVideoID,
		"term":            &in.Term,
		"video_id":        &in.VideoID,
		"instruction":     &in.Instruction,
	}

	for _, key := range createRequestKeys[in.Kind] {
		dst, ok := required[key]
		if !ok {
			continue
		}

		value, err := readString(fields, key)
		if err != nil {
			return err
		}

		*dst = value
	}

	if in.Kind == kindDerive {
		var cut int64
		if raw, ok := fields["cut_time_ms"]; !ok || json.Unmarshal(raw, &cut) != nil || string(raw) == jsonNull {
			return &fieldError{field: "cut_time_ms"}
		}

		in.CutTimeMs = &cut
	}

	if raw, ok := fields[fieldAgent]; ok && string(raw) != jsonNull {
		var agent string
		if json.Unmarshal(raw, &agent) != nil {
			return &fieldError{field: fieldAgent}
		}

		in.Agent = &agent
	}

	return nil
}

// templateItem は、list_templates の1件（スマホの頼む画面のテンプレートの選択に要る列。本文・版・使った回数は返さない。
// 人が決めた（2026-12-10、PR #270 の質問で答えた））。
type templateItem struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	LengthLabel string `json:"length_label"`
	IsDefault   bool   `json:"is_default"`
}

// listTemplates は、保存済みのテンプレートを PC の画面の一覧と同じ順（最後に保存した順）で返す（設計書の「記録を読み取る」の
// op=templates）。payload は template_kind（root か derive で絞る）と cursor。
func listTemplates(ctx context.Context, ops Ops, m opMessage) (any, error) {
	fields, err := readPayload(m.Payload, "template_kind", "cursor")
	if err != nil {
		return nil, err
	}

	kind, err := readTemplateKind(fields)
	if err != nil {
		return nil, err
	}

	cursor, err := readCursor(fields)
	if err != nil {
		return nil, err
	}

	out, err := ops.Templates.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}

	items := []templateItem{}

	for _, t := range out.Items {
		if t.State != templateStateSaved || (kind != "" && t.Kind != kind) {
			continue
		}

		items = append(items, templateItem{
			ID:          t.ID,
			Kind:        t.Kind,
			Name:        t.Name,
			Description: t.Description,
			LengthLabel: t.LengthLabel,
			IsDefault:   t.IsDefault,
		})
	}

	return pageOf(items, cursor), nil
}

// readTemplateKind は、list_templates の template_kind を読む。無ければ空（絞らない）、ほかは root か derive だけを受ける。
func readTemplateKind(fields map[string]json.RawMessage) (string, error) {
	if _, ok := fields["template_kind"]; !ok {
		return "", nil
	}

	kind, err := readString(fields, "template_kind")
	if err != nil || (kind != kindRoot && kind != kindDerive) {
		return "", &fieldError{field: "template_kind"}
	}

	return kind, nil
}
