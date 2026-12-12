import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useBandMap } from "./use-band-map";
import { LaneHeader } from "./project-lane-header";
import { ProjectMapSummary } from "./project-map-summary";
import { formatPlayTime } from "./use-video-player";
import type { WatchedSpan } from "./use-watched-range";
import { watchedText } from "./use-watched-range";
import { VideoMenu } from "./video-menu";

type ProjectBandMapProps = {
  videos: VideoResponse[];
  // 再生の枠で開いている動画の ID と、その再生位置
  playingId: string | undefined;
  positionMs: number;
  // 動画の再生した範囲（保存した範囲とこの画面で見た範囲をまとめたもの）
  watchedOf: (video: VideoResponse) => WatchedSpan[];
  onPlay: (video: VideoResponse, startMs: number) => void;
  // 動画の始まり（start）と切り出し点（cut）の画面の画像の住所。まだ無ければ null（useVideoImages）
  imageOf: (videoId: string, kind: "start" | "cut") => string | null;
  // 「…」の「名前を変える」が選ばれた
  onRename: (video: VideoResponse) => void;
  // 「…」の「別の動画に付け替える」が選ばれた
  onReparent: (video: VideoResponse) => void;
  // 「…」の「MP4・PowerPointを書き出す」が選ばれた
  onExport: (video: VideoResponse) => void;
  // 「…」の「手直しする」が選ばれた
  onFix: (video: VideoResponse) => void;
  // 「…」の「削除する」が選ばれた
  onDelete: (video: VideoResponse) => void;
  // 切り出し点の下の印で、その派生へ出る枝の開き閉じが押された（video は枝の先の派生）
  onToggleBranch: (video: VideoResponse) => void;
  // 「すべて閉じる」が押された
  onCollapseAll: () => void;
  // 開き閉じを保存できなかったときの誤りの文
  branchError: Parameters<typeof ProjectMapSummary>[0]["branchError"];
};

// 枝の開き閉じのボタンの読み上げる名前と Tooltip の文。切り出し点の時刻を添える（近い切り出し点では帯の下の時刻の文を出さず、
// 閉じた枝は派生の帯の上の行も隠れるので、時刻を目で見られる所を残す）。閉じているときは隠れている本数を添える
// （要件定義の「隠れた本数が分かる」）
function foldLabel(child: VideoResponse, time: string, branchCount: number): string {
  const branch = `「${child.term ?? ""}」（${time}）の枝を`;
  return child.collapsed ? `${branch}開く（隠れている派生 ${branchCount}本）` : `${branch}閉じる`;
}

// プロジェクトの帯のマップ（ui.md の「ツリー（帯のマップと再生の枠）」）。並べ方は useBandMap が決め、ここは帯の上の文と
// 読み上げる名前と「…」と枝の開き閉じを組んで共通の部品の BandMap に渡す。帯を押すとその時刻から、切り出し点を押すと親の動画を
// その時刻から再生する。上の行に派生の本数と表示中の本数、「すべて閉じる」を出す。帯の始まりと切り出し点には画面の画像を重ねる
export function ProjectBandMap({
  videos,
  playingId,
  positionMs,
  watchedOf,
  imageOf,
  onPlay,
  onRename,
  onReparent,
  onExport,
  onFix,
  onDelete,
  onToggleBranch,
  onCollapseAll,
  branchError,
}: ProjectBandMapProps) {
  const rows = useBandMap(videos);
  if (rows.length === 0) {
    return (
      <EmptyState
        icon={<PlayIcon className="size-8" />}
        title="まだ動画がありません。"
        description="「動画を作る」から作ると、ここに帯が並びます。"
      />
    );
  }
  // 元の動画は隠れないので、派生の本数は一覧の本数から元の動画の段を引いた数、表示中は段の数から引いた数
  const rootCount = rows.filter((row) => row.depth === 0).length;
  const derivedCount = videos.length - rootCount;
  const shownCount = rows.length - rootCount;
  const lanes: BandMapLane[] = rows.map((row) => {
    const { video } = row;
    const playing = video.id === playingId;
    const watched = watchedOf(video);
    return {
      id: video.id,
      parentId: row.depth === 0 ? null : video.parentVideoId,
      depth: row.depth,
      offsetMs: row.offsetMs,
      lengthMs: row.lengthMs,
      making: video.state !== "ready",
      playing,
      watched,
      headMs: playing ? positionMs : null,
      // 位置と再生の時刻は親の長さで止めた atMs、時刻の文と名前は記録の切り出し点（派生の帯の上の行と同じ時刻）
      cuts: row.cuts.map(({ video: child, atMs, branchCount }) => {
        const time = formatPlayTime(child.cutTimeMs ?? 0);
        return {
          id: child.id,
          atMs,
          time,
          label: `「${video.title}」を「${child.term ?? ""}」の ${time} から再生する`,
          fold: {
            collapsed: child.collapsed,
            hiddenCount: branchCount,
            label: foldLabel(child, time, branchCount),
            onToggle: () => {
              onToggleBranch(child);
            },
          },
          // 切り出し点の画面の画像は派生が持つ。まだ無ければ用語を出す
          image: { src: imageOf(child.id, "cut"), text: child.term ?? "" },
          // 再生の枠で開いている派生の切り出し元を、選んでいる切り出し点にする（人が決めた（2026-12-12、issue #307 の質問で答えた））
          selected: child.id === playingId,
        };
      }),
      header: <LaneHeader row={row} playing={playing} watched={watched} />,
      menu: (
        <VideoMenu
          video={video}
          onRename={onRename}
          onReparent={onReparent}
          onExport={onExport}
          onFix={onFix}
          onDelete={onDelete}
        />
      ),
      playLabel: video.state === "ready" ? `「${video.title}」を再生する（${watchedText(video, watched)}）` : null,
      // 始まりの画面の画像。まだ無ければ（作成中・撮る前・撮れなかった）動画の題を出す（F011）
      image: { src: imageOf(video.id, "start"), text: video.title },
    };
  });
  return (
    <section aria-label="帯のマップ" className="overflow-hidden rounded-xl border border-border bg-card">
      <ProjectMapSummary
        derivedCount={derivedCount}
        shownCount={shownCount}
        onCollapseAll={onCollapseAll}
        branchError={branchError}
      />
      <BandMap
        lanes={lanes}
        onPlay={(videoId, atMs) => {
          const video = videos.find((item) => item.id === videoId);
          if (video !== undefined) {
            onPlay(video, atMs);
          }
        }}
      />
    </section>
  );
}
