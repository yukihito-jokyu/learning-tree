package relay

import (
	"net/http"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// unpair_self は空の payload を送り、空の result を受ける。鍵の誤りは device.ErrUnauthorized にする。
func TestClient_UnpairSelf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error
	}{
		{name: "外せたら誤りなし", status: http.StatusOK, body: `{"result":{}}`},
		{
			name:    "外してあれば UNAUTHORIZED",
			status:  http.StatusUnauthorized,
			body:    `{"code":"UNAUTHORIZED"}`,
			wantErr: device.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newOpServer(t, tt.status, tt.body)

			err := New(server.Client(), server.URL).UnpairSelf(t.Context(), testDevice())

			checkOpRequest(t, <-received, `{"op":"unpair_self","payload":{}}`)
			checkOpError(t, err, tt.wantErr, "", "")
		})
	}
}
