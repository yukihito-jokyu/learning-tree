import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";
import { layoutBandRows } from "@learning-tree/ui/lib/band-map-layout";
import type { LayoutVideo } from "./layout-videos";
import { playTime } from "./play-time";

type ViewerBandMapProps = {
  slug: string;
  items: LayoutVideo[];
  // 再生の枠で開いている動画
  playingId: string;
  // 帯か切り出し点が選ばれた。videoId の動画を atMs から再生する
  onPlay: (videoId: string, atMs: number) => void;
};

// 画像は「公開ページの画像を取る」の住所をそのまま img に書く（public の rules 3）
function imageSrc(slug: string, hash: string | null): string | null {
  return hash === null ? null : `/pub/images/${slug}/${hash}`;
}

// 見るだけの帯のマップ（設計書の項目「マップ」と操作「切り出し点を選ぶとその時刻から再生する」）。共通の部品の BandMap に、
// 「…」・枝の開き閉じ・見た範囲を持たない帯を渡す（見るだけで、端末に何も残さないため）。
// 狭い幅でも同じマップを枠の中で横に送って見せる（人が決めた（2026-12-10、PR #267 の質問で答えた））
export function ViewerBandMap({ slug, items, playingId, onPlay }: ViewerBandMapProps) {
  const lanes: BandMapLane[] = layoutBandRows(items).map((row) => {
    const { video } = row.video;
    return {
      id: video.id,
      parentId: row.depth === 0 ? null : video.parent_video_id,
      depth: row.depth,
      offsetMs: row.offsetMs,
      lengthMs: row.lengthMs,
      making: false,
      playing: video.id === playingId,
      watched: [],
      headMs: null,
      cuts: row.cuts.map((cut) => {
        const child = cut.video.video;
        const time = playTime(child.cut_time_ms ?? 0);
        return {
          id: child.id,
          atMs: cut.atMs,
          time,
          label: `「${video.title}」を「${child.term ?? ""}」の ${time} から再生する`,
          fold: null,
          // 切り出し点の画面の画像は派生が持つ。無ければ用語を出す
          image: { src: imageSrc(slug, child.cut_image_hash), text: child.term ?? "" },
          // 再生の枠で開いている派生の切り出し元を、選んでいる切り出し点にする（人が決めた（2026-12-12、issue #307 の質問で答えた））
          selected: child.id === playingId,
        };
      }),
      header: <span className="min-w-0 truncate text-label font-bold">{video.title}</span>,
      menu: null,
      playLabel: `「${video.title}」を再生する`,
      image: { src: imageSrc(slug, video.start_image_hash), text: video.title },
    };
  });
  return (
    <section aria-label="帯のマップ" className="overflow-hidden rounded-xl border border-border bg-card">
      <BandMap lanes={lanes} onPlay={onPlay} />
    </section>
  );
}
