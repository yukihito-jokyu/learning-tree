package youtube

import (
	"net/http"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_Refresh(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		google     fakeGoogle
		want       string
		wantErr    error
		wantReason string
	}{
		{
			name: "更新用の鍵をアクセスの鍵に換える",
			google: fakeGoogle{
				exchangeStatus: http.StatusOK,
				exchangeBody:   `{"access_token":"new-access","expires_in":3599}`,
			},
			want: "new-access",
		},
		{
			name:    "鍵が失効していれば ErrYouTubeAuthRequired",
			google:  fakeGoogle{exchangeStatus: http.StatusBadRequest, exchangeBody: `{"error":"invalid_grant"}`},
			wantErr: usecase.ErrYouTubeAuthRequired,
		},
		{
			name:    "クライアントが消されていれば ErrYouTubeAuthRequired",
			google:  fakeGoogle{exchangeStatus: http.StatusUnauthorized, exchangeBody: `{"error":"invalid_client"}`},
			wantErr: usecase.ErrYouTubeAuthRequired,
		},
		{
			name: "ほかの断りは状態の番号を付けて失敗にする",
			google: fakeGoogle{
				exchangeStatus: http.StatusInternalServerError,
				exchangeBody:   `{"error":"server_error"}`,
			},
			wantReason: "token refresh: status 500 (server_error)",
		},
		{
			name:       "アクセスの鍵が無ければ失敗にする",
			google:     fakeGoogle{exchangeStatus: http.StatusOK, exchangeBody: `{}`},
			wantReason: "token refresh: no access token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			google := tt.google
			c := NewClient(http.DefaultClient, google.serve(t), nil)

			client, err := youtubeaccount.NewClient("client-id", "client-secret")
			if err != nil {
				t.Fatal(err)
			}

			got, err := c.Refresh(t.Context(), client, "the-refresh")

			assertYouTubeErr(t, err, tt.wantErr, tt.wantReason)

			if got != tt.want {
				t.Errorf("Refresh() = %q, want %q", got, tt.want)
			}

			form := google.exchange
			if form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "the-refresh" ||
				form.Get("client_id") != "client-id" || form.Get("client_secret") != "client-secret" {
				t.Errorf("token request = %v", form)
			}
		})
	}
}
