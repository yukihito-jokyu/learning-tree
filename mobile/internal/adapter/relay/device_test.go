package relay

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

const (
	testDeviceID    = "3f2b8c1e-5d4a-4b6f-9c7e-1a2b3c4d5e6f"
	testDeviceToken = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ0123-_6"
	testDeviceName  = "Android（アプリ）"
)

// receivedRequest は、取り次ぎ役の差し替えが受けた1通。
type receivedRequest struct {
	method      string
	path        string
	contentType string
	protocol    string
	body        map[string]any
}

func TestClient_Pair(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		body       string
		wantDevice *device.Device
		wantErr    error
	}{
		{
			name:       "つないだらスマホの ID と鍵を返す",
			status:     http.StatusOK,
			body:       `{"device_id":"` + testDeviceID + `","device_token":"` + testDeviceToken + `"}`,
			wantDevice: device.Reconstruct(testDeviceID, testDeviceToken, ""),
		},
		{
			name:    "400 INVALID_INPUT",
			status:  http.StatusBadRequest,
			body:    `{"code":"INVALID_INPUT","field":"code"}`,
			wantErr: usecase.ErrInvalidInput,
		},
		{
			name:    "409 CODE_INVALID",
			status:  http.StatusConflict,
			body:    `{"code":"CODE_INVALID"}`,
			wantErr: device.ErrCodeInvalid,
		},
		{
			name:    "409 DEVICE_LIMIT",
			status:  http.StatusConflict,
			body:    `{"code":"DEVICE_LIMIT"}`,
			wantErr: device.ErrDeviceLimit,
		},
		{
			name:    "426 APP_UPDATE_REQUIRED",
			status:  http.StatusUpgradeRequired,
			body:    `{"code":"APP_UPDATE_REQUIRED"}`,
			wantErr: usecase.ErrAppUpdateRequired,
		},
		{
			name:    "409 で表にないコードは答えないものとする",
			status:  http.StatusConflict,
			body:    `{"code":"OTHER"}`,
			wantErr: usecase.ErrRelayUnavailable,
		},
		{
			name:    "JSON でない答え（Cloudflare の枠の切れなど）",
			status:  http.StatusServiceUnavailable,
			body:    `<html>error</html>`,
			wantErr: usecase.ErrRelayUnavailable,
		},
		{name: "200 で JSON でない答え", status: http.StatusOK, body: `ok`, wantErr: usecase.ErrRelayUnavailable},
		{
			name:    "200 で ID が UUID でない答え",
			status:  http.StatusOK,
			body:    `{"device_id":"x","device_token":"` + testDeviceToken + `"}`,
			wantErr: usecase.ErrRelayUnavailable,
		},
		{
			name:    "200 で鍵の形が違う答え",
			status:  http.StatusOK,
			body:    `{"device_id":"` + testDeviceID + `","device_token":"short"}`,
			wantErr: usecase.ErrRelayUnavailable,
		},
	}

	// 取り次ぎ役は未知のキーを断るので、送るのは code と device_name の2つだけ。取り決めの版は見出しで送る
	wantRequest := receivedRequest{
		method:      http.MethodPost,
		path:        "/api/pair",
		contentType: "application/json",
		protocol:    "1",
		body:        map[string]any{"code": "482913", "device_name": testDeviceName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newRelayServer(t, tt.status, tt.body)

			got, err := New(server.Client(), server.URL+"/").Pair(t.Context(), "482913", testDeviceName)

			req := <-received
			if req.method != wantRequest.method || req.path != wantRequest.path ||
				req.contentType != wantRequest.contentType || req.protocol != wantRequest.protocol ||
				!maps.Equal(req.body, wantRequest.body) {
				t.Errorf("request = %+v, want %+v", req, wantRequest)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && *got != *tt.wantDevice {
				t.Errorf("device = %+v, want %+v", got, tt.wantDevice)
			}
		})
	}
}

func TestClient_Pair_noRelay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		base func(t *testing.T) string
	}{
		{name: "住所が空なら送らない", base: func(*testing.T) string { return "" }},
		{
			name: "つながらない",
			base: func(t *testing.T) string {
				t.Helper()

				server := httptest.NewServer(http.NotFoundHandler())
				server.Close()

				return server.URL
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(http.DefaultClient, tt.base(t)).Pair(t.Context(), "482913", testDeviceName)
			if !errors.Is(err, usecase.ErrRelayUnavailable) {
				t.Fatalf("err = %v, want %v", err, usecase.ErrRelayUnavailable)
			}
		})
	}
}

func TestClient_Pair_tooLarge(t *testing.T) {
	t.Parallel()

	server, received := newRelayServer(t, http.StatusOK, `{}`)

	// 1KiB を超える1通は送らない
	_, err := New(server.Client(), server.URL).Pair(t.Context(), "482913", strings.Repeat("a", maxPairBytes))
	if !errors.Is(err, errTooLarge) {
		t.Fatalf("err = %v, want %v", err, errTooLarge)
	}

	if len(received) != 0 {
		t.Errorf("sent %d requests, want 0", len(received))
	}
}

// newRelayServer は、決めた状態値と本文で答える取り次ぎ役の差し替えを立て、受けた1通を received に送る。
func newRelayServer(t *testing.T, status int, body string) (*httptest.Server, <-chan receivedRequest) {
	t.Helper()

	received := make(chan receivedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := receivedRequest{
			method:      r.Method,
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			protocol:    r.Header.Get("LT-Protocol"),
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}

		if err := json.Unmarshal(data, &got.body); err != nil {
			t.Errorf("body is not json: %v", err)
		}

		received <- got

		w.WriteHeader(status)

		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write body: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	return server, received
}
