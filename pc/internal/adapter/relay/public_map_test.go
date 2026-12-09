package relay

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const testSlug publication.Slug = "abcdefghijkl"

// sent は、差し替えの取り次ぎ役が受けた要求。
type sent struct {
	method, path, query, auth, contentType string
	body                                   []byte
}

func TestPublicMapClient_Answers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		answer  string
		wantErr error
		// wantRevision は、STALE の答えから読んだ取り次ぎ役の今の revision
		wantRevision int64
	}{
		{name: "200 は成功", status: http.StatusOK, answer: `{"revision":1}`},
		{
			name:    "409 の STALE は、取り次ぎ役の今の revision を持つ ErrPublicMapStale",
			status:  http.StatusConflict,
			answer:  `{"code":"STALE","revision":7}`,
			wantErr: usecase.ErrPublicMapStale, wantRevision: 7,
		},
		{
			name:    "400 の FAILED は失敗",
			status:  http.StatusBadRequest,
			answer:  `{"code":"FAILED","field":"map"}`,
			wantErr: errPublicMapFailed,
		},
		{
			name:    "401 は鍵が合わない（配備の命令で作り直すまで通らない）",
			status:  http.StatusUnauthorized,
			answer:  `{"code":"UNAUTHORIZED"}`,
			wantErr: usecase.ErrPublicMapUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv, _ := newPublicServer(t, tt.status, tt.answer)
			cred := relaycredential.Reconstruct(srv.URL, testPCID, testKey)
			c := NewPublicMapClient(srv.Client())

			err := c.PutMap(t.Context(), cred, testSlug, usecase.PublicMap{Revision: 1, Viewer: publication.ViewerLink})
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil) != (err == nil) {
				t.Errorf("PutMap error = %v, want %v", err, tt.wantErr)
			}

			stale, got := errors.AsType[*usecase.PublicMapStaleError](err)
			if got != (tt.wantRevision != 0) || (got && stale.Revision != tt.wantRevision) {
				t.Errorf("STALE の revision = %+v, want %d", stale, tt.wantRevision)
			}
		})
	}
}

// 公開の情報の本文が取り次ぎ役の項目（snake_case、元の動画の切り出し元と無い画像は null、合言葉は16進）になることを確かめる。
func TestPublicMapClient_PutMap(t *testing.T) {
	t.Parallel()

	srv, got := newPublicServer(t, http.StatusOK, `{"revision":3}`)
	cred := relaycredential.Reconstruct(srv.URL, testPCID, testKey)
	root, child := video.NewID(), video.NewID()
	phrase := publication.ReconstructPassphrase([]byte{0xab}, 100000, []byte{0x01, 0x02})

	err := NewPublicMapClient(srv.Client()).PutMap(t.Context(), cred, testSlug, usecase.PublicMap{
		Revision: 3, Viewer: publication.ViewerPassphrase, Passphrase: &phrase, Name: "Go",
		Videos: []usecase.PublicMapVideo{
			{ID: root, Title: "chan", DurationMs: 60000, YouTubeVideoID: "yt1", StartImageHash: "aa"},
			{
				ID: child, Title: "select", ParentVideoID: root, CutTimeMs: 1000, Term: "select", DurationMs: 30000,
				YouTubeVideoID: "yt2", CutImageHash: "bb",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	r := (*got)[0]
	if r.method != http.MethodPut || r.path != "/pc/maps/"+testSlug.String() || r.auth != "Bearer "+testKey ||
		r.contentType != "application/json" {
		t.Fatalf("要求 = %s %s（%s・%s）", r.method, r.path, r.auth, r.contentType)
	}

	want := `{"revision":3,"viewer":"passphrase","passphrase":{"salt":"ab","iterations":100000,"hash":"0102"},` +
		`"map":{"name":"Go","videos":[` +
		`{"id":"` + root.String() + `","title":"chan","parent_video_id":null,"cut_time_ms":null,"term":null,` +
		`"duration_ms":60000,"youtube_video_id":"yt1","start_image_hash":"aa","cut_image_hash":null},` +
		`{"id":"` + child.String() + `","title":"select",` +
		`"parent_video_id":"` + root.String() + `","cut_time_ms":1000,` +
		`"term":"select","duration_ms":30000,"youtube_video_id":"yt2","start_image_hash":null,"cut_image_hash":"bb"}]}}`

	var gotJSON, wantJSON any
	if err := json.Unmarshal(r.body, &gotJSON); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("本文 = %s\nwant %s", r.body, want)
	}
}

// 画像は本体の SHA-256 の住所に JPEG で置き、削除は revision を付けて送ることを確かめる。
func TestPublicMapClient_PutImageAndDelete(t *testing.T) {
	t.Parallel()

	srv, got := newPublicServer(t, http.StatusOK, `{}`)
	cred := relaycredential.Reconstruct(srv.URL, testPCID, testKey)
	c := NewPublicMapClient(srv.Client())
	jpeg := []byte("jpeg")
	sum := sha256.Sum256(jpeg)

	if err := c.PutImage(t.Context(), cred, testSlug, jpeg); err != nil {
		t.Fatal(err)
	}

	if err := c.DeleteMap(t.Context(), cred, testSlug, 4); err != nil {
		t.Fatal(err)
	}

	img, del := (*got)[0], (*got)[1]
	if img.method != http.MethodPut || img.path != "/pc/images/"+testSlug.String()+"/"+hex.EncodeToString(sum[:]) ||
		img.contentType != "image/jpeg" || !bytes.Equal(img.body, jpeg) {
		t.Errorf("画像の要求 = %s %s（%s）", img.method, img.path, img.contentType)
	}

	if del.method != http.MethodDelete || del.path != "/pc/maps/"+testSlug.String() || del.query != "revision=4" ||
		del.auth != "Bearer "+testKey {
		t.Errorf("削除の要求 = %s %s?%s（%s）", del.method, del.path, del.query, del.auth)
	}
}

func newPublicServer(t *testing.T, status int, answer string) (*httptest.Server, *[]sent) {
	t.Helper()

	var got []sent

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}

		got = append(got, sent{
			method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"),
			contentType: r.Header.Get("Content-Type"), body: body,
		})

		w.WriteHeader(status)

		if _, err := io.WriteString(w, answer); err != nil {
			t.Errorf("write answer: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	return srv, &got
}
