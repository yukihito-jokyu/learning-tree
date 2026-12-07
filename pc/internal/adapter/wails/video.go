package wails

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// videoPathPrefix は、再生の枠で開く動画のファイルの住所の頭。/videos/<動画の ID>/<動画のフォルダの中のパス> で配る。
// 画面と同じオリジンで配るので、画面は再生の枠の中の window.__motionPlayer を読める（設計書の要約6の試作）。
const videoPathPrefix = "/videos/"

// videoEntry は動画の入口のファイル。再生の枠のつなぎ（motion-bridge.js）を差し込んで配る。
const videoEntry = "index.html"

// motionBridge は、再生の枠と motion-deck の再生の部品を postMessage でつなぐ台本。動画の index.html の </body> の前に差し込む。
// 再生の枠は sandbox で別のオリジンにし、作成の AI が作った動画の HTML から画面の中核の呼び出しへ届かないようにしてあるので、
// 画面は動画の中を直に読まずに、この台本とやり取りする。
//
//go:embed motion-bridge.js
var motionBridge []byte

// videoUsecase は VideoService と VideoFileHandler が使う、動画の読み取り。
type videoUsecase interface {
	Get(ctx context.Context, in usecase.GetVideoInput) (*usecase.VideoOutput, error)
	List(ctx context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error)
}

// VideoService は、画面から呼ぶ動画の読み取り。
type VideoService struct {
	uc videoUsecase
}

// VideoFileHandler は、完了の動画の HTML と、それが読むファイルを、動画のフォルダから画面に配る。
// Wails の AssetOptions.Middleware に渡す（設計書の「動画を再生し再生した範囲を記録する」の1）。
type VideoFileHandler struct {
	uc videoUsecase
}

// NewVideoService は VideoService を作る。
func NewVideoService(uc videoUsecase) *VideoService {
	return &VideoService{uc: uc}
}

// NewVideoFileHandler は VideoFileHandler を作る。
func NewVideoFileHandler(uc videoUsecase) *VideoFileHandler {
	return &VideoFileHandler{uc: uc}
}

// List は、プロジェクトの削除していない動画を作った順に返す（設計書の「記録を読み取る」の op=map）。
func (s *VideoService) List(ctx context.Context, req ListVideoRequest) (*VideoListResponse, error) {
	out, err := s.uc.List(ctx, usecase.ListVideoInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newVideoListResponse(out)

	return &res, nil
}

// Middleware は、/videos/ の下の住所を動画のフォルダから配り、ほかの住所は next に渡す。
func (h *VideoFileHandler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, videoPathPrefix)
		if !ok {
			next.ServeHTTP(w, r)

			return
		}

		h.serve(w, r, rest)
	})
}

// serve は、<動画の ID>/<パス> のファイルを返す。入口の index.html には再生の枠のつなぎを差し込む。パスは動画のフォルダの外へ出られない（os.Root）。
// 動画が無い・完了でない・ファイルが無いときは 404 にする。再生の枠は、読み込めないことを枠の中に文字で示す。
func (h *VideoFileHandler) serve(w http.ResponseWriter, r *http.Request, rest string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	id, name, _ := strings.Cut(rest, "/")

	out, err := h.uc.Get(r.Context(), usecase.GetVideoInput{VideoID: id})
	if err != nil {
		if _, known := usecase.DescribeError(err, fallbackInternal); !known {
			slog.ErrorContext(r.Context(), "unexpected error", "error", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

			return
		}

		http.NotFound(w, r)

		return
	}

	root, err := os.OpenRoot(out.Folder)
	if err != nil {
		http.NotFound(w, r)

		return
	}
	defer root.Close()

	f, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		http.NotFound(w, r)

		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)

		return
	}

	if name != videoEntry {
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)

		return
	}

	page, err := io.ReadAll(f)
	if err != nil {
		http.NotFound(w, r)

		return
	}

	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(withMotionBridge(page)))
}

// withMotionBridge は、page の最後の </body> の前に、再生の枠のつなぎを差し込む。</body> が無ければ末尾に足す。
func withMotionBridge(page []byte) []byte {
	script := append(append([]byte("<script>\n"), motionBridge...), "</script>\n"...)

	at := bytes.LastIndex(bytes.ToLower(page), []byte("</body>"))
	if at < 0 {
		return append(page, script...)
	}

	out := make([]byte, 0, len(page)+len(script))
	out = append(out, page[:at]...)
	out = append(out, script...)

	return append(out, page[at:]...)
}
