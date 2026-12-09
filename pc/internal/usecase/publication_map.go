package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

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
}

// mapEntry は、公開の情報に載せる動画1本と、載せる YouTube の動画・題・内容の版。
type mapEntry struct {
	video           *video.Video
	youtubeVideoID  youtubeupload.ID
	title           string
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
		item, err := images.mapVideo(ctx, e, paths[e.video.ID()])
		if err != nil {
			return 0, err
		}

		items = append(items, item)
	}

	m := PublicMap{Revision: pub.NextMapRevision(), Viewer: pub.Viewer(), Name: proj.Name(), Videos: items}
	if phrase, ok := pub.Passphrase(); ok && pub.Viewer() == publication.ViewerPassphrase {
		m.Passphrase = &phrase
	}

	if err := clients.Maps.PutMap(ctx, cred, pub.Slug(), m); err != nil {
		return 0, fmt.Errorf("put public map: %w", err)
	}

	return m.Revision, nil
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
