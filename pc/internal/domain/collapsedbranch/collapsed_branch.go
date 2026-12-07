// Package collapsedbranch は、マップで折りたたんでいる枝（表 collapsed_branches の1行）を表す。
package collapsedbranch

import (
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// CollapsedBranch は、マップで閉じている1本の枝。枝は親の帯の切り出し点から派生の帯へ出る線で、
// videoID はその枝の先の派生。閉じると、その派生と、そこから先の派生を隠す（要件定義の「枝を折りたたむ・開く」）。
type CollapsedBranch struct {
	projectID project.ID
	videoID   video.ID
}

// New は、派生 v へ出る枝を作る。元の動画には枝が無いので ErrInvalidVideoID を返す。
func New(v *video.Video) (*CollapsedBranch, error) {
	if _, ok := v.Cut(); !ok {
		return nil, ErrInvalidVideoID
	}

	return &CollapsedBranch{projectID: v.ProjectID(), videoID: v.ID()}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(projectID project.ID, videoID video.ID) *CollapsedBranch {
	return &CollapsedBranch{projectID: projectID, videoID: videoID}
}

// RootBranches は、videos のうち、元の動画から出る枝（親が元の動画の派生へ出る枝）を全て返す（「すべて閉じる」）。
// これらを閉じると、どの派生もマップから隠れる。videos は同じプロジェクトの削除していない動画とする。
func RootBranches(videos []*video.Video) []*CollapsedBranch {
	roots := make(map[video.ID]bool, len(videos))

	for _, v := range videos {
		if _, ok := v.Cut(); !ok {
			roots[v.ID()] = true
		}
	}

	var out []*CollapsedBranch

	for _, v := range videos {
		if cut, ok := v.Cut(); ok && roots[cut.ParentID] {
			out = append(out, &CollapsedBranch{projectID: v.ProjectID(), videoID: v.ID()})
		}
	}

	return out
}

// ProjectID は枝のあるプロジェクトを返す。
func (b *CollapsedBranch) ProjectID() project.ID { return b.projectID }

// VideoID は枝の先の派生を返す。
func (b *CollapsedBranch) VideoID() video.ID { return b.videoID }
