package relay

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// opRequestSeen は、取り次ぎ役の差し替えが受けた /api/op の1通。
type opRequestSeen struct {
	method        string
	path          string
	authorization string
	protocol      string
	body          any
}

// 取り次ぎ役の答えを mobile-implement の rules 5.3 の表で誤りに変えることを確かめる（設計書「スマホの操作を取り次ぐ」のエラーと終了値）。
func TestClient_ListProjects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		cursor   string
		status   int
		body     string
		wantBody string
		want     *usecase.ListProjectsResult
		wantErr  error
		wantCode string
		wantRej  string
	}{
		{
			name:   "200 の result を読み、続きの位置を返す",
			status: http.StatusOK,
			body: `{"result":{"items":[{"id":"p1","name":"Go","description":"標準","video_count":3,"making":true,` +
				`"default_root_template_id":"tr","default_derive_template_id":null}],"next_cursor":"100"}}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			want: &usecase.ListProjectsResult{
				Items: []usecase.ProjectSummary{
					{ID: "p1", Name: "Go", Description: "標準", VideoCount: 3, Making: true, DefaultRootTemplateID: "tr"},
				},
				NextCursor: "100",
			},
		},
		{
			name:     "続きの位置を payload の cursor で送り、null の next_cursor は空にする",
			cursor:   "100",
			status:   http.StatusOK,
			body:     `{"result":{"items":[],"next_cursor":null}}`,
			wantBody: `{"op":"list_projects","payload":{"cursor":"100"}}`,
			want:     &usecase.ListProjectsResult{Items: []usecase.ProjectSummary{}},
		},
		{
			name:     "401 UNAUTHORIZED",
			status:   http.StatusUnauthorized,
			body:     `{"code":"UNAUTHORIZED"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  device.ErrUnauthorized,
		},
		{
			name:     "400 INVALID_INPUT",
			status:   http.StatusBadRequest,
			body:     `{"code":"INVALID_INPUT","field":"op"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrInvalidInput,
		},
		{
			name:     "409 は PC が断ったコードと field を返す",
			status:   http.StatusConflict,
			body:     `{"code":"INVALID_INPUT","detail":{"field":"cursor"}}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantCode: "INVALID_INPUT",
			wantRej:  "cursor",
		},
		{
			name:     "409 の detail が null",
			status:   http.StatusConflict,
			body:     `{"code":"PROJECT_NOT_FOUND","detail":null}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantCode: "PROJECT_NOT_FOUND",
		},
		{
			name:     "503 PC_OFFLINE",
			status:   http.StatusServiceUnavailable,
			body:     `{"code":"PC_OFFLINE"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrPCOffline,
		},
		{
			name:     "504 RESULT_UNKNOWN",
			status:   http.StatusGatewayTimeout,
			body:     `{"code":"RESULT_UNKNOWN"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrResultUnknown,
		},
		{
			name:     "426 APP_UPDATE_REQUIRED",
			status:   http.StatusUpgradeRequired,
			body:     `{"code":"APP_UPDATE_REQUIRED"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrAppUpdateRequired,
		},
		{
			name:     "426 で表にないコードは答えないものとする",
			status:   http.StatusUpgradeRequired,
			body:     `{"code":"OTHER"}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrRelayUnavailable,
		},
		{
			name:     "JSON でない答え（Cloudflare の枠の切れなど）",
			status:   http.StatusServiceUnavailable,
			body:     `<html>error</html>`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrRelayUnavailable,
		},
		{
			name:     "200 で result が無い答え",
			status:   http.StatusOK,
			body:     `{}`,
			wantBody: `{"op":"list_projects","payload":{}}`,
			wantErr:  usecase.ErrRelayUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newOpServer(t, tt.status, tt.body)

			got, err := New(server.Client(), server.URL).
				ListProjects(t.Context(), testDevice(), usecase.ListProjectsParams{Cursor: tt.cursor})

			checkOpRequest(t, <-received, tt.wantBody)
			checkOpError(t, err, tt.wantErr, tt.wantCode, tt.wantRej)

			if tt.wantErr == nil && tt.wantCode == "" && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestClient_ListVideos(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{"result":{"items":[`+
		`{"id":"r1","title":"第1回","state":"ready","parent_video_id":null,"cut_time_ms":null,"term":null,`+
		`"duration_ms":420000,"depth":0,"failed":false,"youtube_video_id":"dQw4w9WgXcQ"},`+
		`{"id":"c1","title":"io.Readerとは","state":"making","parent_video_id":"r1","cut_time_ms":134000,`+
		`"term":"io.Reader",`+
		`"duration_ms":0,"depth":1,"failed":true,"youtube_video_id":null},`+
		`{"id":"r2","title":"第2回","state":"ready","parent_video_id":null,"cut_time_ms":null,"term":null,`+
		`"duration_ms":300000,"depth":0,"failed":false,"youtube_video_id":null,"youtube_outdated":true}],`+
		`"next_cursor":null}}`)

	got, err := New(server.Client(), server.URL).
		ListVideos(t.Context(), testDevice(), usecase.ListVideosParams{ProjectID: "p1"})
	if err != nil {
		t.Fatalf("ListVideos: %v", err)
	}

	checkOpRequest(t, <-received, `{"op":"list_videos","payload":{"project_id":"p1"}}`)

	want := []usecase.VideoSummary{
		{ID: "r1", Title: "第1回", State: "ready", DurationMs: 420000, YouTubeVideoID: "dQw4w9WgXcQ"},
		{
			ID:            "c1",
			Title:         "io.Readerとは",
			State:         "making",
			ParentVideoID: "r1",
			CutTimeMs:     134000,
			Term:          "io.Reader",
			Depth:         1,
			Failed:        true,
		},
		// 公開中に手直しして、前の内容の版だけが YouTube に上がっている。r1 と c1 のように項目が無ければ false
		{ID: "r2", Title: "第2回", State: "ready", DurationMs: 300000, YouTubeOutdated: true},
	}
	if !slices.Equal(got.Items, want) || got.NextCursor != "" {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// checkOpRequest は、/api/op に POST で、スマホの鍵を Bearer で、取り決めの版を LT-Protocol で付け、wantBody の本文を送ったことを確かめる。
func checkOpRequest(t *testing.T, seen opRequestSeen, wantBody string) {
	t.Helper()

	var want any
	if err := json.Unmarshal([]byte(wantBody), &want); err != nil {
		t.Fatalf("wantBody is not json: %v", err)
	}

	if seen.method != http.MethodPost || seen.path != "/api/op" || seen.authorization != "Bearer "+testDeviceToken ||
		seen.protocol != "1" || !reflect.DeepEqual(seen.body, want) {
		t.Errorf("request = %+v, want POST /api/op Bearer LT-Protocol 1 %s", seen, wantBody)
	}
}

// checkOpError は、エラーが wantErr か、PC が断ったコード wantCode と項目 wantRej であることを確かめる。
func checkOpError(t *testing.T, err, wantErr error, wantCode, wantRej string) {
	t.Helper()

	if wantCode != "" {
		rejected, ok := errors.AsType[*usecase.RejectedError](err)
		if !ok || rejected.Code != wantCode || rejected.Detail != wantRej {
			t.Fatalf("err = %v, want RejectedError %s %s", err, wantCode, wantRej)
		}

		return
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}

// newOpServer は、決めた状態値と本文で /api/op に答える取り次ぎ役の差し替えを立て、受けた1通を received に送る。
func newOpServer(t *testing.T, status int, body string) (*httptest.Server, <-chan opRequestSeen) {
	t.Helper()

	received := make(chan opRequestSeen, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen := opRequestSeen{
			method: r.Method, path: r.URL.Path, authorization: r.Header.Get("Authorization"),
			protocol: r.Header.Get("LT-Protocol"),
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}

		if err := json.Unmarshal(data, &seen.body); err != nil {
			t.Errorf("body is not json: %v", err)
		}

		received <- seen

		w.WriteHeader(status)

		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write body: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	return server, received
}

func testDevice() *device.Device {
	return device.Reconstruct(testDeviceID, testDeviceToken, "")
}
