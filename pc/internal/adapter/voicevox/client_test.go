package voicevox

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_Speakers_redirect(t *testing.T) {
	t.Parallel()

	// 転送の先。ついていけば話者を返してしまう
	visited := make(chan struct{}, 1)
	outside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		visited <- struct{}{}

		if _, err := w.Write([]byte(`[{"name": "外", "styles": [{"name": "x", "id": 1}]}]`)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(outside.Close)

	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, outside.URL+speakersPath, http.StatusFound)
	}))
	t.Cleanup(local.Close)

	got, err := NewClient(&http.Client{Timeout: time.Second}).Speakers(t.Context(), local.URL)
	if !errors.Is(err, errStatus) {
		t.Fatalf("Speakers() = %+v, %v, want errStatus", got, err)
	}

	select {
	case <-visited:
		t.Error("転送の先へ GET した")
	default:
	}
}

func TestClient_Speakers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		down    bool
		want    []usecase.VoicevoxSpeaker
		wantErr error
	}{
		{
			name:   "話し声のスタイルだけを、キャラクターとスタイルの組にして返す",
			status: http.StatusOK,
			body: `[
				{"name": "四国めたん", "speaker_uuid": "a", "styles": [
					{"name": "ノーマル", "id": 2, "type": "talk"},
					{"name": "ハミング", "id": 3001, "type": "frame_decode"}
				]},
				{"name": "ずんだもん", "speaker_uuid": "b", "styles": [{"name": "ノーマル", "id": 3}]}
			]`,
			want: []usecase.VoicevoxSpeaker{
				{ID: 2, Name: "四国めたん", Style: "ノーマル"},
				{ID: 3, Name: "ずんだもん", Style: "ノーマル"},
			},
		},
		{name: "話者がいなければ空", status: http.StatusOK, body: `[]`, want: []usecase.VoicevoxSpeaker{}},
		{name: "200 でなければ失敗にする", status: http.StatusInternalServerError, body: `{}`, wantErr: errStatus},
		{name: "起動していなければ失敗にする", down: true, wantErr: syscall.ECONNREFUSED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			url := serve(t, speakersPath, tt.status, tt.body, tt.down)

			got, err := NewClient(&http.Client{Timeout: time.Second}).Speakers(t.Context(), url+"/")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Speakers() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Speakers() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestClient_Version(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		down    bool
		want    string
		wantErr error
	}{
		{name: "版の文字列を返す", status: http.StatusOK, body: `"0.25.0"`, want: "0.25.0"},
		{name: "200 でなければ失敗にする", status: http.StatusNotFound, body: `{}`, wantErr: errStatus},
		{name: "起動していなければ失敗にする", down: true, wantErr: syscall.ECONNREFUSED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			url := serve(t, versionPath, tt.status, tt.body, tt.down)

			got, err := NewClient(&http.Client{Timeout: time.Second}).Version(t.Context(), url+"/")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Version() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("Version() = %q, want %q", got, tt.want)
			}
		})
	}
}

// serve は、path に status と body で答える偽の VOICEVOX ENGINE を立て、その場所を返す。
// down なら立てた後すぐ止め、つながらない場所を返す。
func serve(t *testing.T, path string, status int, body string, down bool) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(w, r)

			return
		}

		w.WriteHeader(status)

		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))

	if down {
		srv.Close()
	} else {
		t.Cleanup(srv.Close)
	}

	return srv.URL
}
