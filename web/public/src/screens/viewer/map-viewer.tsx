import { useNavigate, useSearch } from "@tanstack/react-router";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import { derivedVideos } from "@learning-tree/ui/lib/band-map-layout";
import type { MapResponse } from "../../schemas/map";
import { layoutVideos } from "./layout-videos";
import { VideoLists } from "./video-lists";
import { ViewerHeader } from "./viewer-header";
import { ViewerPlayer } from "./viewer-player";
import { ViewerBandMap } from "./viewer-band-map";

type MapViewerProps = {
  slug: string;
  map: MapResponse["map"];
};

// 動画とマップ（デザインの WebViewer。BandMapD を見るだけで開いたもの。狭い幅は WebPhone）。上に「学習ツリーで公開中」と「見るだけ」と
// プロジェクトの名前、その下に再生の枠とつながる動画の一覧を並べ（狭い幅では縦に積む）、いちばん下に帯のマップを置く。
// 再生する動画と時刻は住所の問い合わせ（v・t）に置き、無ければ最初の元の動画を始まりで止めて待つ。
// デザインの検索・元の動画の選択・線だけと画面も表示・すべて開く／閉じるは、設計書の項目に無いので出さない（作業役の案（人の確認待ち、#89））
export function MapViewer({ slug, map }: MapViewerProps) {
  const search = useSearch({ from: "/p/$slug/" });
  const navigate = useNavigate({ from: "/p/$slug/" });
  const items = layoutVideos(map.videos);
  const current = items.find((video) => video.id === search.v) ?? items.find((video) => video.parentId === null);

  if (current === undefined) {
    return (
      <div className="flex flex-col gap-6">
        <ViewerHeader name={map.name} />
        <EmptyState
          icon={<PlayIcon className="size-8" />}
          title="公開中の動画はまだありません。"
          description="持ち主が動画を公開すると、ここで見られます。"
        />
      </div>
    );
  }

  const parent = items.find((video) => video.id === current.parentId);
  const siblings =
    parent === undefined ? [] : derivedVideos(items, parent.id).filter((video) => video.id !== current.id);
  return (
    <div className="flex flex-col gap-6">
      <ViewerHeader name={map.name} />
      <div className="grid grid-cols-1 gap-6 desktop:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <ViewerPlayer current={current} parent={parent} startMs={search.v === current.id ? search.t : undefined} />
        <VideoLists
          slug={slug}
          derived={derivedVideos(items, current.id).map((video) => video.video)}
          siblings={siblings.map((video) => video.video)}
          parent={parent === undefined ? undefined : { video: parent.video, atMs: current.cutTimeMs ?? 0 }}
        />
      </div>
      <ViewerBandMap
        slug={slug}
        items={items}
        playingId={current.id}
        onPlay={(videoId, atMs) => {
          void navigate({ search: { v: videoId, t: atMs } });
        }}
      />
    </div>
  );
}
