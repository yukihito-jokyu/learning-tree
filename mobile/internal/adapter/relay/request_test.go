package relay

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const testClientRequestID = "22222222-2222-4222-8222-222222222222"

// create_request は kind ごとの項目と client_request_id を送り、作った依頼の答えを読む（設計書の「スマホの操作を取り次ぐ」）。
func TestClient_CreateRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		params   usecase.CreateRequestParams
		status   int
		body     string
		wantBody string
		want     *usecase.CreateRequestResult
		wantCode string
	}{
		{
			name: "元の動画は題と解説する内容を送り、AI が空なら送らない",
			params: usecase.CreateRequestParams{
				ClientRequestID: testClientRequestID, Kind: "root", ProjectID: "p1", TemplateID: "t1",
				Title: "固有値", Description: "2行2列",
			},
			status: http.StatusOK,
			body:   `{"result":{"request_id":"rq","video_id":"vd","duplicate":false}}`,
			wantBody: `{"op":"create_request","client_request_id":"` + testClientRequestID + `","payload":` +
				`{"kind":"root","project_id":"p1","template_id":"t1","title":"固有値","description":"2行2列"}}`,
			want: &usecase.CreateRequestResult{RequestID: "rq", VideoID: "vd"},
		},
		{
			name: "派生は切り出し元・時刻・用語と、選んだ AI を送る",
			params: usecase.CreateRequestParams{
				ClientRequestID: testClientRequestID, Kind: "derive", ProjectID: "p1", TemplateID: "t1",
				ParentVideoID: "v1", CutTimeMs: 0, Term: "io.Copy", Agent: "codex",
			},
			status: http.StatusOK,
			body:   `{"result":{"request_id":"rq","video_id":"vd","duplicate":true}}`,
			wantBody: `{"op":"create_request","client_request_id":"` + testClientRequestID + `","payload":` +
				`{"kind":"derive","project_id":"p1","template_id":"t1","parent_video_id":"v1","cut_time_ms":0,` +
				`"term":"io.Copy","agent":"codex"}}`,
			want: &usecase.CreateRequestResult{RequestID: "rq", VideoID: "vd", Duplicate: true},
		},
		{
			name: "409 は PC が断ったコードを返す",
			params: usecase.CreateRequestParams{
				ClientRequestID: testClientRequestID, Kind: "root", ProjectID: "p1", TemplateID: "t1", Title: "t",
			},
			status: http.StatusConflict,
			body:   `{"code":"AGENT_OFFLINE","detail":null}`,
			wantBody: `{"op":"create_request","client_request_id":"` + testClientRequestID + `","payload":` +
				`{"kind":"root","project_id":"p1","template_id":"t1","title":"t","description":""}}`,
			wantCode: "AGENT_OFFLINE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newOpServer(t, tt.status, tt.body)

			got, err := New(server.Client(), server.URL).CreateRequest(t.Context(), testDevice(), tt.params)

			checkOpRequest(t, <-received, tt.wantBody)
			checkOpError(t, err, nil, tt.wantCode, "")

			if tt.wantCode == "" && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// 知らない kind は送らずに形の誤りにする。
func TestClient_CreateRequestUnknownKind(t *testing.T) {
	t.Parallel()

	_, err := New(http.DefaultClient, "https://relay.invalid").
		CreateRequest(t.Context(), testDevice(), usecase.CreateRequestParams{Kind: "export"})
	checkOpError(t, err, usecase.ErrInvalidInput, "", "")
}

func TestClient_ListTemplates(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{"result":{"items":[`+
		`{"id":"d1","kind":"derive","name":"用語","description":"1本で","length_label":"1分","is_default":true}`+
		`],"next_cursor":"100"}}`)

	got, err := New(server.Client(), server.URL).
		ListTemplates(t.Context(), testDevice(), usecase.ListTemplatesParams{Kind: "derive"})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}

	checkOpRequest(t, <-received, `{"op":"list_templates","payload":{"template_kind":"derive"}}`)

	want := []usecase.TemplateSummary{
		{ID: "d1", Kind: "derive", Name: "用語", Description: "1本で", LengthLabel: "1分", IsDefault: true},
	}
	if !slices.Equal(got.Items, want) || got.NextCursor != "100" {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}
