package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// GetVideoImageInput は、動画の画面の画像を読む入力（設計書の「記録を読み取る」の op=image の video_id と image_kind）。
type GetVideoImageInput struct {
	VideoID string
	Kind    string
}

// VideoImageOutput は、画面の画像（幅480ピクセルの JPEG）。
type VideoImageOutput struct {
	JPEG []byte
}

// imageSpot は、1本の動画の1種類の画面の画像の、名前・置き場所と撮り方。
// 置き場所は、その動画のフォルダの out/stills/ の下（人が決めた（2026-12-08、PR #221 の質問で答えた））。
// 撮るデッキは、始まりなら自分、切り出し点なら切り出し元のフォルダで、atMs はそのデッキの中の時刻。
type imageSpot struct {
	videoID video.ID
	kind    video.ImageKind
	name    string
	path    string
	folder  string
	deck    string
	atMs    int64
}

// imageKinds は、1本の動画が持てる画面の画像の種類。
var imageKinds = [...]video.ImageKind{video.ImageStart, video.ImageCut}

// imageSpots は、プロジェクトの削除していない動画（videos）が持てる画面の画像を、動画の順と imageKinds の順に返す。
// 画像は完了の動画だけが持ち、切り出し点は切り出し元が一覧にあって完了のときだけ持つ（video.Video.ImageName）。
func imageSpots(p *project.Project, videos []*video.Video) []imageSpot {
	byID := make(map[video.ID]*video.Video, len(videos))
	for _, v := range videos {
		byID[v.ID()] = v
	}

	var spots []imageSpot

	for _, v := range videos {
		cut, derived := v.Cut()

		for _, kind := range imageKinds {
			var parent *video.Video
			if derived {
				parent = byID[cut.ParentID]
			}

			name, ok := v.ImageName(kind, parent)
			if !ok {
				continue
			}

			spot := imageSpot{
				videoID: v.ID(),
				kind:    kind,
				name:    name,
				path:    imagePath(p, v, name),
				folder:  videoFolder(v, p),
				deck:    videoFolder(v, p),
			}
			if kind == video.ImageCut {
				spot.deck, spot.atMs = videoFolder(parent, p), cut.TimeMs
			}

			spots = append(spots, spot)
		}
	}

	return spots
}

// imagePath は、動画 v の画面の画像 name の絶対パスを返す。
func imagePath(p *project.Project, v *video.Video, name string) string {
	return filepath.Join(videoFolder(v, p), "out", "stills", name)
}

// GetImage は、動画の始まりか切り出し点の画面の画像を返す（設計書の「記録を読み取る」の op=image）。
// 検査は、動画の ID の形、画像の種類、動画の有無（削除済みは無いとする）、画像の有無、の順にする。
// 画像がまだ無いとき（作成中・撮る前・撮れなかった・元の動画の切り出し点）も、対象が無いとして video.ErrNotFound を返す。
func (uc *VideoUsecase) GetImage(ctx context.Context, in GetVideoImageInput) (*VideoImageOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	kind, err := video.ParseImageKind(in.Kind)
	if err != nil {
		return nil, err
	}

	v, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	var parent *video.Video
	if cut, ok := v.Cut(); ok && kind == video.ImageCut {
		parent, err = uc.videos.FindByID(ctx, cut.ParentID)
		if err != nil && !errors.Is(err, video.ErrNotFound) {
			return nil, fmt.Errorf("find parent video: %w", err)
		}
	}

	name, ok := v.ImageName(kind, parent)
	if !ok {
		return nil, video.ErrNotFound
	}

	p, err := uc.projects.FindByID(ctx, v.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	data, ok, err := uc.images.ReadImage(ctx, imagePath(p, v, name))
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}

	if !ok {
		return nil, video.ErrNotFound
	}

	return &VideoImageOutput{JPEG: data}, nil
}

// listImages は、一覧（op=map）の動画に、持っている画面の画像の名前を付ける。足りない画像があれば、画面の画像の処理役に
// 撮るよう頼む（人が決めた（2026-12-08、PR #221 の質問で答えた）。前からある完了の動画と、撮れなかった画像と、付け替えや手直しで名前が変わった
// 画像を、マップを読んだときに撮り直す）。画像があるかを確かめられないときは、無いとして題を出し、処理役に任せる。
func (uc *VideoUsecase) listImages(
	ctx context.Context,
	p *project.Project,
	videos []*video.Video,
	items []VideoOutput,
) {
	index := make(map[video.ID]int, len(items))
	for i, v := range videos {
		index[v.ID()] = i
	}

	missing := false

	for _, s := range imageSpots(p, videos) {
		if has, err := uc.images.HasImage(ctx, s.path); err != nil || !has {
			missing = true

			continue
		}

		item := &items[index[s.videoID]]
		if s.kind == video.ImageStart {
			item.StartImage = s.name
		} else {
			item.CutImage = s.name
		}
	}

	if missing {
		uc.imageWaker.WantImages(p.ID().String())
	}
}
