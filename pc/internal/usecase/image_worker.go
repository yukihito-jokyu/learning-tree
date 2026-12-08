package usecase

import (
	"context"
	"slices"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// ImageWorker は、帯に重ねる始まりと切り出し点の画面の画像を、頼まれたプロジェクトごとに後ろで撮る処理役
// （設計書の「帯のマップを示し、枝を折りたたむ」の5。人が決めた（2026-12-08、PR #221 の質問で答えた））。アプリに1つだけ置く。
// 撮るのは、まだ無い画像だけにする。画像の名前は写る中身から決まるので（video.Video.ImageName）、何度頼まれても
// 同じ画像を撮り直さず、付け替え・手直しで名前が変わった画像だけを撮る。撮るのは作成キューの外で、依頼の状態とログは変えない。
type ImageWorker struct {
	videos   VideoRepository
	projects ProjectRepository
	images   ImageClient
	notifier Notifier
	wake     chan struct{}

	mu sync.Mutex
	// pending は、頼まれた順のプロジェクトの ID。同じプロジェクトは1つにまとめる。
	pending []string
	// failed は、撮れなかった画像の置き場所。アプリを開いている間は撮り直さず（読むたびに撮り直してブラウザを何度も起こさない）、
	// 次に起動してからマップを読んだときにもう一度撮る。
	failed map[string]bool
}

var _ ImageWaker = (*ImageWorker)(nil)

// NewImageWorker は ImageWorker を作る。
func NewImageWorker(
	videos VideoRepository,
	projects ProjectRepository,
	images ImageClient,
	notifier Notifier,
) *ImageWorker {
	return &ImageWorker{
		videos:   videos,
		projects: projects,
		images:   images,
		notifier: notifier,
		wake:     make(chan struct{}, 1),
		failed:   map[string]bool{},
	}
}

// WantImages は、projectID のプロジェクトの足りない画像を撮るよう頼み、処理役を起こしてすぐ戻る。
func (w *ImageWorker) WantImages(projectID string) {
	w.mu.Lock()
	if !slices.Contains(w.pending, projectID) {
		w.pending = append(w.pending, projectID)
	}
	w.mu.Unlock()

	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run は、起こされるたびに、頼まれたプロジェクトの足りない画像を順に撮る。ctx が止まると、撮っている命令を止めて戻る。
func (w *ImageWorker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-w.wake:
		}

		for {
			projectID, ok := w.next()
			if !ok || ctx.Err() != nil {
				break
			}

			w.fill(ctx, projectID)
		}
	}
}

// next は、頼まれたプロジェクトを1つ取り出す。
func (w *ImageWorker) next() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.pending) == 0 {
		return "", false
	}

	id := w.pending[0]
	w.pending = w.pending[1:]

	return id, true
}

// fill は、プロジェクトの足りない画像を、撮るデッキごとに1回の命令でまとめて撮り、1枚でも置けたらマップが変わったことを知らせる。
// 撮れなかったデッキの画像は failed に入れ、ほかのデッキは続けて撮る。記録を読めないとき（プロジェクトが消えたときも）は
// 何もせずに戻り、次に頼まれたときにもう一度読む。画像は題の代わりに見せるだけのものなので、失敗を学習者に知らせない。
func (w *ImageWorker) fill(ctx context.Context, projectID string) {
	id, err := project.ParseID(projectID)
	if err != nil {
		return
	}

	p, err := w.projects.FindByID(ctx, id)
	if err != nil {
		return
	}

	videos, err := w.videos.ListByProject(ctx, id)
	if err != nil {
		return
	}

	decks, shots := w.missing(ctx, imageSpots(p, videos))

	taken := false

	for _, deck := range decks {
		if err := w.images.TakeImages(ctx, deck, shots[deck]); err != nil {
			if ctx.Err() != nil {
				break
			}

			w.markFailed(shots[deck])

			continue
		}

		taken = true
	}

	if taken {
		w.notifier.MapChanged(context.WithoutCancel(ctx), projectID)
	}
}

// missing は、まだ無く、撮れなかったことも無い画像を、撮るデッキの順と、デッキごとの撮る画面にまとめて返す。
// 画像があるかを確かめられないときは、無いとして撮る。
func (w *ImageWorker) missing(ctx context.Context, spots []imageSpot) ([]string, map[string][]ImageShot) {
	var decks []string

	shots := map[string][]ImageShot{}

	for _, s := range spots {
		if w.hasFailed(s.path) {
			continue
		}

		if has, err := w.images.HasImage(ctx, s.path); err == nil && has {
			continue
		}

		if _, ok := shots[s.deck]; !ok {
			decks = append(decks, s.deck)
		}

		shots[s.deck] = append(shots[s.deck], ImageShot{AtMs: s.atMs, Folder: s.folder, Out: s.path})
	}

	return decks, shots
}

func (w *ImageWorker) hasFailed(path string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.failed[path]
}

func (w *ImageWorker) markFailed(shots []ImageShot) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, s := range shots {
		w.failed[s.Out] = true
	}
}
