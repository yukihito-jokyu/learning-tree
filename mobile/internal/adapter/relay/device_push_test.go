package relay

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// testFCM は FCM のトークンの形の値。
const testFCM = "fcm:registration_x-y.z0123"

// /api/push に PUT で、スマホの鍵と取り決めの版を付けて、設計書の3つの項目だけを送る。答えの saved は項目を持たない。
func TestClient_RegisterPush(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error
	}{
		{name: "置けたら誤りなし", status: http.StatusOK, body: `{}`},
		{
			name:    "401 UNAUTHORIZED",
			status:  http.StatusUnauthorized,
			body:    `{"code":"UNAUTHORIZED"}`,
			wantErr: device.ErrUnauthorized,
		},
		{
			name:    "400 INVALID_INPUT",
			status:  http.StatusBadRequest,
			body:    `{"code":"INVALID_INPUT","field":"fcm_token"}`,
			wantErr: usecase.ErrInvalidInput,
		},
		{
			name:    "426 APP_UPDATE_REQUIRED",
			status:  http.StatusUpgradeRequired,
			body:    `{"code":"APP_UPDATE_REQUIRED"}`,
			wantErr: usecase.ErrAppUpdateRequired,
		},
		{
			name:    "まだ窓口の無い取り次ぎ役（404 NOT_FOUND）は答えないものとする",
			status:  http.StatusNotFound,
			body:    `{"code":"NOT_FOUND"}`,
			wantErr: usecase.ErrRelayUnavailable,
		},
	}

	wantBody := map[string]any{"fcm_token": testFCM, "notify_done": true, "notify_failed": false}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newOpServer(t, tt.status, tt.body)

			p := usecase.RegisterPushParams{PushToken: testFCM, NotifyDone: true, NotifyFailed: false}
			err := New(server.Client(), server.URL).RegisterPush(t.Context(), testDevice(), p)

			seen := <-received
			if seen.method != http.MethodPut || seen.path != "/api/push" ||
				seen.authorization != "Bearer "+testDeviceToken || seen.protocol != "1" ||
				!reflect.DeepEqual(seen.body, any(wantBody)) {
				t.Errorf("request = %+v, want PUT /api/push Bearer LT-Protocol 1 %v", seen, wantBody)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_RegisterPush_tooLarge(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{}`)

	// 4KiB を超える1通は送らない
	p := usecase.RegisterPushParams{PushToken: strings.Repeat("a", maxPushBytes)}

	err := New(server.Client(), server.URL).RegisterPush(t.Context(), testDevice(), p)
	if !errors.Is(err, errTooLarge) {
		t.Fatalf("err = %v, want %v", err, errTooLarge)
	}

	if len(received) != 0 {
		t.Errorf("sent %d requests, want 0", len(received))
	}
}
