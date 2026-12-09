package wails

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// videoPathPrefix は、再生の枠で開く動画のファイルの住所の頭。/videos/<動画の ID>/<動画のフォルダの中のパス> で配る。
// 答えは sandbox で別のオリジンにして配り、画面は枠の中を直に読まずに motion-bridge.js と postMessage でやり取りする。
const videoPathPrefix = "/videos/"

// runtimePathPrefix は、画面が中核を呼ぶ Wails の受け口の住所の頭。
const runtimePathPrefix = "/wails/"

// runtimeCallPath は、bindings とイベントの呼び出しを受ける Wails の受け口。
const runtimeCallPath = "/wails/runtime"

// runtimeClientHeader は、画面の @wailsio/runtime が中核の呼び出しにいつも付ける見出し。
const runtimeClientHeader = "x-wails-client-id"

// videoSecurityPolicy は、動画の答えに付ける Content-Security-Policy。iframe の sandbox 属性が外れたり、
// 動画の住所が枠の外で開かれたりしても、動画は別のオリジンで動き、fetch・sendBeacon・WebSocket で外へ送れない。
// 台本と画像と音声は動画のフォルダから読めるように、script-src などは絞らない。
const videoSecurityPolicy = "sandbox allow-scripts; connect-src 'none'"

// videoEntry は動画の入口のファイル。再生の枠のつなぎ（motion-bridge.js）を差し込んで配る。
const videoEntry = "index.html"

// motionBridge は、再生の枠と motion-deck の再生の部品を postMessage でつなぐ台本。動画の index.html の </body> の前に差し込む。
// 再生の枠は sandbox で別のオリジンにし、作成の AI が作った動画の HTML から画面の中核の呼び出しへ届かないようにしてあるので、
// 画面は動画の中を直に読まずに、この台本とやり取りする。
//
//go:embed motion-bridge.js
var motionBridge []byte

// videoUsecase は VideoService と VideoFileHandler が使う、動画の操作。
type videoUsecase interface {
	Get(ctx context.Context, in usecase.GetVideoInput) (*usecase.VideoOutput, error)
	List(ctx context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error)
	Rename(ctx context.Context, in usecase.RenameVideoInput) (*usecase.VideoOutput, error)
	PreviewDelete(ctx context.Context, in usecase.PreviewDeleteVideoInput) (*usecase.PreviewDeleteVideoOutput, error)
	Delete(ctx context.Context, in usecase.DeleteVideoInput) (*usecase.DeleteVideoOutput, error)
	Restore(ctx context.Context, in usecase.RestoreVideoInput) (*usecase.RestoreVideoOutput, error)
	ListDeleted(ctx context.Context, in usecase.ListDeletedVideoInput) (*usecase.DeletedVideoListOutput, error)
	Reparent(ctx context.Context, in usecase.ReparentVideoInput) (*usecase.VideoOutput, error)
	Export(ctx context.Context, in usecase.ExportVideoInput) (*usecase.ExportVideoOutput, error)
	GetImage(ctx context.Context, in usecase.GetVideoImageInput) (*usecase.VideoImageOutput, error)
}

// videoFixUsecase は VideoService が使う、画面での手直し（設計書の「動画の中身を手直しする」）。
type videoFixUsecase interface {
	ListFixContent(ctx context.Context, in usecase.ListFixContentVideoInput) (*usecase.VideoFixContentOutput, error)
	Update(ctx context.Context, in usecase.UpdateVideoInput) (*usecase.UpdateVideoOutput, error)
}

// VideoService は、画面から呼ぶ動画の操作。embedRoot は、YouTube の埋め込みだけのページを配る 127.0.0.1 の受け口の根
// （http://127.0.0.1:<ポート>）で、一覧の embedUrl を作るのに使う。
type VideoService struct {
	uc        videoUsecase
	fix       videoFixUsecase
	embedRoot string
}

// VideoFileHandler は、完了の動画の HTML と、それが読むファイルを、動画のフォルダから画面に配る。
// Wails の AssetOptions.Middleware に渡す（設計書の「動画を再生し再生した範囲を記録する」の1）。
type VideoFileHandler struct {
	uc videoUsecase
}

// NewVideoService は VideoService を作る。embedRoot は EmbedHandler を回す 127.0.0.1 の受け口の根（http://127.0.0.1:<ポート>）。
func NewVideoService(uc videoUsecase, fix videoFixUsecase, embedRoot string) *VideoService {
	return &VideoService{uc: uc, fix: fix, embedRoot: embedRoot}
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

	res := newVideoListResponse(out, s.embedRoot)

	return &res, nil
}

// GetImage は、動画の始まりか切り出し点の画面の画像を Base64 で返す（設計書の「記録を読み取る」の op=image）。
// 画像がまだ無いときは VIDEO_NOT_FOUND を返し、画面は画像の場所に題を出す。
func (s *VideoService) GetImage(ctx context.Context, req GetVideoImageRequest) (*VideoImageResponse, error) {
	out, err := s.uc.GetImage(ctx, usecase.GetVideoImageInput{VideoID: req.VideoID, Kind: req.Kind})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	return &VideoImageResponse{JPEG: base64.StdEncoding.EncodeToString(out.JPEG)}, nil
}

// Rename は動画の題を変える（設計書の「動画の題を変える」）。
func (s *VideoService) Rename(ctx context.Context, req RenameVideoRequest) (*RenameVideoResponse, error) {
	in := usecase.RenameVideoInput{VideoID: req.VideoID, Title: req.Title, ExpectedRevision: req.ExpectedRevision}

	out, err := s.uc.Rename(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &RenameVideoResponse{Revision: out.Revision}, nil
}

// PreviewDelete は、動画を削除すると一緒に消える本数を数える（設計書の「動画を削除する」の confirm=false）。
func (s *VideoService) PreviewDelete(
	ctx context.Context,
	req PreviewDeleteVideoRequest,
) (*PreviewDeleteVideoResponse, error) {
	out, err := s.uc.PreviewDelete(ctx, usecase.PreviewDeleteVideoInput{VideoID: req.VideoID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &PreviewDeleteVideoResponse{DescendantCount: out.DescendantCount}, nil
}

// Delete は、動画とその子孫を削除する（設計書の「動画を削除する」の confirm=true）。
func (s *VideoService) Delete(ctx context.Context, req DeleteVideoRequest) (*DeleteVideoResponse, error) {
	out, err := s.uc.Delete(ctx, usecase.DeleteVideoInput{VideoID: req.VideoID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &DeleteVideoResponse{DeleteGroupID: out.DeleteGroupID, DeletedCount: out.DeletedCount}, nil
}

// Restore は、削除のまとまりの動画を全て元に戻す（設計書の「削除した動画を元に戻す」）。
func (s *VideoService) Restore(ctx context.Context, req RestoreVideoRequest) (*RestoreVideoResponse, error) {
	out, err := s.uc.Restore(ctx, usecase.RestoreVideoInput{DeleteGroupID: req.DeleteGroupID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &RestoreVideoResponse{RestoredCount: out.RestoredCount}, nil
}

// ListDeleted は、プロジェクトの元に戻せる削除のまとまりを返す（設計書の「記録を読み取る」の op=deleted_videos）。
func (s *VideoService) ListDeleted(
	ctx context.Context,
	req ListDeletedVideoRequest,
) (*DeletedVideoListResponse, error) {
	out, err := s.uc.ListDeleted(ctx, usecase.ListDeletedVideoInput{ProjectID: req.ProjectID})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackInternal)
	}

	res := newDeletedVideoListResponse(out)

	return &res, nil
}

// Reparent は、派生の切り出し元を付け替える（設計書の「切り出し元を付け替える」）。
func (s *VideoService) Reparent(ctx context.Context, req ReparentVideoRequest) (*ReparentVideoResponse, error) {
	in := usecase.ReparentVideoInput{
		VideoID:          req.VideoID,
		ParentVideoID:    req.NewParentVideoID,
		CutTimeMs:        req.NewCutTimeMs,
		ExpectedRevision: req.ExpectedRevision,
	}

	out, err := s.uc.Reparent(ctx, in)
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &ReparentVideoResponse{Revision: out.Revision}, nil
}

// Export は、完了の動画の書き出しの依頼を作成キューに入れる（設計書の「書き出しを頼む」）。
func (s *VideoService) Export(ctx context.Context, req ExportVideoRequest) (*ExportVideoResponse, error) {
	out, err := s.uc.Export(ctx, usecase.ExportVideoInput{VideoID: req.VideoID, Formats: req.Formats})
	if err != nil {
		return nil, toAppError(ctx, err, fallbackSaveFailed)
	}

	return &ExportVideoResponse{RequestID: out.RequestID}, nil
}

// GuardRuntime は、画面以外から Wails の受け口への要求を 403 で断る。sandbox の再生の枠の動画の HTML が、
// fetch・sendBeacon・<img>・<link>・枠の移動で中核の呼び出しを送っても届かないようにする。
// Wails の部品のいちばん外側の AssetOptions.Middleware に付ける。
//   - /wails/runtime は、POST でないか x-wails-client-id が空なら断る。Wails v3.1.0 は GET の住所の object・method・args でも
//     bindings を呼ぶが、画面の呼び出しはいつも見出し付きの POST で、img・link・移動・no-cors の要求は見出しを付けられない
//     （付けると CORS になり Origin: null が付く）。macOS の WKWebView は Origin も Sec-Fetch-Site も付けないので、これが主な守り
//   - /wails/ の下は、Origin が null か Sec-Fetch-Site が cross-site なら断る（その見出しを付ける画面のため）
func GuardRuntime(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, runtimePathPrefix) && (fromOtherOrigin(r) || notScreenCall(r)) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)

			return
		}

		next.ServeHTTP(w, r)
	})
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
	w.Header().Set("Content-Security-Policy", videoSecurityPolicy)
	w.Header().Set("X-Content-Type-Options", "nosniff")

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

// fromOtherOrigin は、要求が画面と別のオリジンから来たかを返す。sandbox の枠は Origin を null で送る。
func fromOtherOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == "null" || r.Header.Get("Sec-Fetch-Site") == "cross-site"
}

// notScreenCall は、/wails/runtime への要求が、画面の呼び出しの形（x-wails-client-id 付きの POST）でないかを返す。
func notScreenCall(r *http.Request) bool {
	return r.URL.Path == runtimeCallPath && (r.Method != http.MethodPost || r.Header.Get(runtimeClientHeader) == "")
}

// withMotionBridge は、page の最後の </body> の前に、再生の枠のつなぎを差し込む。</body> が無ければ末尾に足す。
func withMotionBridge(page []byte) []byte {
	script := append(append([]byte("<script>\n"), motionBridge...), "</script>\n"...)

	at := lastIndexASCIIFold(page, []byte("</body>"))
	if at < 0 {
		return append(page, script...)
	}

	out := make([]byte, 0, len(page)+len(script))
	out = append(out, page[:at]...)
	out = append(out, script...)

	return append(out, page[at:]...)
}

// lastIndexASCIIFold は、page の中で最後に sep が現れる位置を、ASCII の英字の大小を区別せずに返す。無ければ -1。
// bytes.ToLower は Ω（U+2126）や K（U+212A）でバイトの長さが変わり位置がずれるので、元の page をそのまま比べる。
func lastIndexASCIIFold(page, sep []byte) int {
	for at := len(page) - len(sep); at >= 0; at-- {
		if equalASCIIFold(page[at:at+len(sep)], sep) {
			return at
		}
	}

	return -1
}

// equalASCIIFold は、同じ長さの a と b が、ASCII の英字の大小を除いて同じかを返す。
func equalASCIIFold(a, b []byte) bool {
	for i := range a {
		if lowerASCII(a[i]) != lowerASCII(b[i]) {
			return false
		}
	}

	return true
}

// lowerASCII は、ASCII の大文字を小文字にし、ほかのバイトはそのまま返す。
func lowerASCII(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + ('a' - 'A')
	}

	return c
}
