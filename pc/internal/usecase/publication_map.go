package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// PublicMapClients は、取り次ぎ役に公開の情報を置くのに使う外とのつなぎ。公開の処理役と30日後の掃除が使う。
// Images は、帯に重ねる始まりと切り出し点の画面の画像（幅480ピクセルの JPEG）を読むのに使う。
type PublicMapClients struct {
	Maps        PublicMapClient
	Credentials PublicMapCredentials
	Images      ImageClient
	// Turn は、取り次ぎ役の公開の情報を置く・消す順番。公開の処理役・30日後の掃除・プロジェクトの削除（削除中にする）で同じものを使う
	Turn *PublicMapTurn
}

// PublicMapTurn は、取り次ぎ役の公開の情報を置く・消す流れを1本ずつにする順番（PR #253 の見直しの指摘）。公開の処理役と
// 30日後の掃除とプロジェクトの削除は別の流れで動くので、同じ次の revision を取り合って、取り次ぎ役と記録が食い違わないよう、
// revision を読んでから記録をコミットするまでを、この順番の中で行う。アプリに1つだけ置く（人が決めた（2026-12-09、PR #253 の質問で答えた））。
type PublicMapTurn struct {
	mu sync.Mutex
}

// Exclusive は、順番が来るまで待ってから fn を呼ぶ。t が nil なら待たずに呼ぶ（順番の要らないテストのため）。
func (t *PublicMapTurn) Exclusive(fn func() error) error {
	if t == nil {
		return fn()
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	return fn()
}

// mapEntry は、公開の情報に載せる動画1本と、載せる YouTube の動画・題・内容の版。
type mapEntry struct {
	video          *video.Video
	youtubeVideoID youtubeupload.ID
	// title は公開ページに出す題、sentTitle は YouTube に送った題（最後に反映した題として記録する。記録していなければ空）
	title           string
	sentTitle       string
	contentRevision int64
}

// putPublicMap は、entries の動画の画像を1枚ずつ置き、全て置けてから公開の情報を pub.NextMapRevision() で置く
// （公開の設計の「公開する・反映する・公開をやめる」の4と9）。置いた revision を返す。videos はプロジェクトの削除していない
// 動画で、切り出し点の画像を撮った切り出し元を探すのに使う。まだ撮っていない画像は載せない（ハッシュを空にする）。
func putPublicMap(ctx context.Context, clients PublicMapClients, in publicMapInput) (int64, error) {
	pub, proj := in.pub, in.proj

	cred, err := clients.Credentials.FindRelay(ctx)
	if err != nil {
		return 0, fmt.Errorf("find relay credential: %w", err)
	}

	images := &imagePutter{clients: clients, cred: cred, slug: pub.Slug(), put: map[string]bool{}}
	paths := imagePathsOf(proj, in.videos)
	items := make([]PublicMapVideo, 0, len(in.entries))

	for _, e := range in.entries {
		item, itemErr := images.mapVideo(ctx, e, paths[e.video.ID()])
		if itemErr != nil {
			return 0, itemErr
		}

		items = append(items, item)
	}

	m := PublicMap{Revision: pub.NextMapRevision(), Viewer: pub.Viewer(), Name: proj.Name(), Videos: items}
	if phrase, ok := pub.Passphrase(); ok && pub.Viewer() == publication.ViewerPassphrase {
		m.Passphrase = &phrase
	}

	err = clients.Maps.PutMap(ctx, cred, pub.Slug(), m)

	// 取り次ぎ役により新しい公開の情報があれば（置けた答えが届かずに記録の版が遅れたときなど）、答えの今の版の次の版で
	// 1回だけ置き直す（人が決めた（2026-12-09、PR #253 の質問で答えた））
	if stale, ok := errors.AsType[*PublicMapStaleError](err); ok {
		m.Revision = stale.Revision + 1
		err = clients.Maps.PutMap(ctx, cred, pub.Slug(), m)
	}

	if err != nil {
		return 0, fmt.Errorf("put public map: %w", err)
	}

	return m.Revision, nil
}

// deletePublicMap は、取り次ぎ役から pub の公開の情報と画像を消し、消した revision を返す（公開の設計の「公開の情報を置く・消す」の
// DELETE。公開をやめる処理役が使い、削除中のプロジェクトもここで消す）。revision は次に置く版にし、置いてある公開の情報より古い削除として断られない
// ようにする。それでも STALE なら（置けた答えが届かずに記録の版が遅れたときなど）、取り次ぎ役が答えた今の版で消し直す（人が決めた
// （2026-12-09、PR #253 の質問で答えた））。資格情報が無ければ relaycredential.ErrNotFound で包んで返す。
func deletePublicMap(
	ctx context.Context, maps PublicMapClient, creds PublicMapCredentials, pub *publication.Publication,
) (int64, error) {
	cred, err := creds.FindRelay(ctx)
	if err != nil {
		return 0, fmt.Errorf("find relay credential: %w", err)
	}

	revision := pub.NextMapRevision()
	err = maps.DeleteMap(ctx, cred, pub.Slug(), revision)

	if stale, ok := errors.AsType[*PublicMapStaleError](err); ok {
		revision = stale.Revision
		err = maps.DeleteMap(ctx, cred, pub.Slug(), revision)
	}

	if err != nil {
		return 0, fmt.Errorf("delete public map: %w", err)
	}

	return revision, nil
}

// publicMapInput は、putPublicMap が置く公開の情報の元。videos はプロジェクトの削除していない動画、entries は載せる動画。
type publicMapInput struct {
	pub     *publication.Publication
	proj    *project.Project
	videos  []*video.Video
	entries []mapEntry
}

// imagePaths は、動画1本の始まりと切り出し点の画像のファイル。撮れない画像は空。
type imagePaths struct {
	start, cut string
}

// imagePathsOf は、videos の動画ごとの画像のファイルを返す。
func imagePathsOf(proj *project.Project, videos []*video.Video) map[video.ID]imagePaths {
	paths := make(map[video.ID]imagePaths, len(videos))

	for _, s := range imageSpots(proj, videos) {
		p := paths[s.videoID]

		switch s.kind {
		case video.ImageStart:
			p.start = s.path
		case video.ImageCut:
			p.cut = s.path
		}

		paths[s.videoID] = p
	}

	return paths
}

// imagePutter は、1回の公開の情報の画像を取り次ぎ役に置く。put は、この回にもう置いた画像のハッシュで、同じ画像を2回送らない。
type imagePutter struct {
	clients PublicMapClients
	cred    *relaycredential.Credential
	slug    publication.Slug
	put     map[string]bool
}

// mapVideo は、e の画像を置いて、公開の情報に載せる動画1本にする。
func (p *imagePutter) mapVideo(ctx context.Context, e mapEntry, paths imagePaths) (PublicMapVideo, error) {
	item := PublicMapVideo{
		ID:             e.video.ID(),
		Title:          e.title,
		DurationMs:     e.video.DurationMs(),
		YouTubeVideoID: e.youtubeVideoID,
	}

	if cut, ok := e.video.Cut(); ok {
		item.ParentVideoID, item.CutTimeMs, item.Term = cut.ParentID, cut.TimeMs, cut.Term
	}

	var err error

	if item.StartImageHash, err = p.image(ctx, paths.start); err != nil {
		return PublicMapVideo{}, err
	}

	if item.CutImageHash, err = p.image(ctx, paths.cut); err != nil {
		return PublicMapVideo{}, err
	}

	return item, nil
}

// image は、path の画像を読んで取り次ぎ役に置き、その SHA-256 の16進を返す。path が空か画像がまだ無ければ空を返す。
func (p *imagePutter) image(ctx context.Context, path string) (string, error) {
	if path == "" {
		return "", nil
	}

	data, ok, err := p.clients.Images.ReadImage(ctx, path)
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}

	if !ok {
		return "", nil
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])

	if !p.put[hash] {
		if err := p.clients.Maps.PutImage(ctx, p.cred, p.slug, data); err != nil {
			return "", fmt.Errorf("put image: %w", err)
		}

		p.put[hash] = true
	}

	return hash, nil
}
