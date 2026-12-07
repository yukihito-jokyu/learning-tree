// Package watchedrange は、PC アプリで再生した範囲（表 watched_ranges の1行）を表す。
package watchedrange

import "github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"

const (
	// minStartMs は範囲の始まりの下限（動画の始まり）。
	minStartMs = 0
	// maxEndMs は範囲の終わりの上限。動画の長さの上限（24 時間）と同じにし、長さを読む前に桁違いの値を断る。
	maxEndMs = 24 * 60 * 60 * 1000
)

// WatchedRange は、1本の動画の中で再生した、始まりから終わりまでの範囲（ミリ秒）。終わりは始まりより後。
type WatchedRange struct {
	videoID video.ID
	startMs int64
	endMs   int64
}

// New は、動画 v の中の範囲を作る。始まりは 0 以上で終わり未満、終わりは動画の長さ以下でなければならない。
// 作成中の動画は長さが 0 なので、どの範囲も ErrInvalidEndMs になる。
func New(v *video.Video, startMs, endMs int64) (*WatchedRange, error) {
	if err := Validate(startMs, endMs); err != nil {
		return nil, err
	}

	if endMs > v.DurationMs() {
		return nil, ErrInvalidEndMs
	}

	return &WatchedRange{videoID: v.ID(), startMs: startMs, endMs: endMs}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(videoID video.ID, startMs, endMs int64) *WatchedRange {
	return &WatchedRange{videoID: videoID, startMs: startMs, endMs: endMs}
}

// Validate は、動画の長さを読む前に確かめられる範囲の値を確かめる（設計書の「表示の記録を保存する」の検査順の「範囲の値」）。
// 設計書の要求の項目どおり、始まりが 0 未満か終わり以上なら ErrInvalidStartMs（start_ms は「0以上でend_ms未満」）、
// 終わりが上限より大きければ ErrInvalidEndMs を返す。
func Validate(startMs, endMs int64) error {
	if startMs < minStartMs {
		return ErrInvalidStartMs
	}

	if endMs > maxEndMs {
		return ErrInvalidEndMs
	}

	if startMs >= endMs {
		return ErrInvalidStartMs
	}

	return nil
}

// Merge は、保存してある同じ動画の範囲のうち、r と重なるか隣り合うものを r と1つにまとめた範囲を返す
// （設計書の「動画を再生し再生した範囲を記録する」の4）。まとめた範囲は、取り込んだ範囲を全て含む。
func (r *WatchedRange) Merge(saved []*WatchedRange) *WatchedRange {
	merged := *r

	// 広げた範囲が、前に見送った範囲に届くことがあるので、広がらなくなるまで見直す
	for grown := true; grown; {
		grown = false

		for _, s := range saved {
			apart := s.videoID != r.videoID || s.startMs > merged.endMs || s.endMs < merged.startMs
			if apart || (s.startMs >= merged.startMs && s.endMs <= merged.endMs) {
				continue
			}

			merged.startMs = min(merged.startMs, s.startMs)
			merged.endMs = max(merged.endMs, s.endMs)
			grown = true
		}
	}

	return &merged
}

// VideoID は範囲を再生した動画を返す。
func (r *WatchedRange) VideoID() video.ID { return r.videoID }

// StartMs は範囲の始まり（ミリ秒）を返す。
func (r *WatchedRange) StartMs() int64 { return r.startMs }

// EndMs は範囲の終わり（ミリ秒）を返す。
func (r *WatchedRange) EndMs() int64 { return r.endMs }
