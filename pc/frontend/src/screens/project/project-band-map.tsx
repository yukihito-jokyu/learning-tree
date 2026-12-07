import { Badge } from "@learning-tree/ui/components/badge";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import { cn } from "@learning-tree/ui/lib/utils";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { BandRow } from "./use-band-map";
import { useBandMap } from "./use-band-map";
import { formatPlayTime } from "./use-video-player";
import type { WatchedSpan } from "./use-watched-range";
import { VideoMenu } from "./video-menu";

type ProjectBandMapProps = {
  videos: VideoResponse[];
  // 再生の枠で開いている動画の ID と、その再生位置
  playingId: string | undefined;
  positionMs: number;
  // 動画の再生した範囲（保存した範囲とこの画面で見た範囲をまとめたもの）
  watchedOf: (video: VideoResponse) => WatchedSpan[];
  onPlay: (video: VideoResponse, startMs: number) => void;
  // 「…」の「名前を変える」が選ばれた
  onRename: (video: VideoResponse) => void;
  // 「…」の「別の動画に付け替える」が選ばれた
  onReparent: (video: VideoResponse) => void;
  // 「…」の「MP4を書き出す」が選ばれた
  onExport: (video: VideoResponse) => void;
  // 「…」の「削除する」が選ばれた
  onDelete: (video: VideoResponse) => void;
};

function totalMs(spans: readonly WatchedSpan[]): number {
  return spans.reduce((sum, span) => sum + span.endMs - span.startMs, 0);
}

// 再生した長さと動画の長さの文（「再生 2:00 / 10:00」）。再生した部分を帯の色だけでなく文でも示す（rules 10.4）
function watchedText(video: VideoResponse, watched: readonly WatchedSpan[]): string {
  return `再生 ${formatPlayTime(totalMs(watched))} / ${formatPlayTime(video.durationMs)}`;
}

// 帯の上の行の、再生した長さか作成の状態。作成の依頼が失敗していれば「失敗」、まだ作っていれば「作成中」
function LaneState({ video, watched }: { video: VideoResponse; watched: readonly WatchedSpan[] }) {
  if (video.state === "ready") {
    return <span className="shrink-0 text-caption text-muted-foreground">{watchedText(video, watched)}</span>;
  }
  return video.failed ? (
    <Badge kind="destructive" className="shrink-0">
      失敗
    </Badge>
  ) : (
    <Badge kind="warning" className="shrink-0">
      作成中
    </Badge>
  );
}

// 帯の上の行。切り出し元（元の動画か、どの用語の何秒からか）、題、長さか作成の状態、確かめてほしい印、再生中の札。
// 行が狭いときは題だけを省略の印で切り（全文は title で見せる）、切り出し元・状態・札は切らない（人が決めた（2026-12-07、PR #201））
function LaneHeader({ row, playing, watched }: { row: BandRow; playing: boolean; watched: readonly WatchedSpan[] }) {
  const { video } = row;
  const root = video.parentVideoId === null || row.depth === 0;
  return (
    <>
      {root ? (
        <span className="shrink-0 text-caption font-bold text-muted-foreground">元の動画</span>
      ) : (
        <span className="shrink-0 text-caption font-bold text-link">{`「${video.term ?? ""}」${formatPlayTime(video.cutTimeMs ?? 0)} から`}</span>
      )}
      <span title={video.title} className={cn("min-w-0 truncate", root ? "text-subheading" : "text-label font-bold")}>
        {video.title}
      </span>
      <LaneState video={video} watched={watched} />
      {video.needsCutCheck ? (
        <Badge kind="warning" className="shrink-0">
          切り出し点を確かめてください
        </Badge>
      ) : null}
      {playing ? <Badge className="shrink-0">再生中</Badge> : null}
    </>
  );
}

// プロジェクトの帯のマップ（ui.md の「ツリー（帯のマップと再生の枠）」）。並べ方は useBandMap が決め、ここは帯の上の文と
// 読み上げる名前と「…」を組んで共通の部品の BandMap に渡す。帯を押すとその時刻から、切り出し点を押すと親の動画をその時刻から再生する
export function ProjectBandMap({
  videos,
  playingId,
  positionMs,
  watchedOf,
  onPlay,
  onRename,
  onReparent,
  onExport,
  onDelete,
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
  const derivedCount = rows.filter((row) => row.depth > 0).length;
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
      cuts: row.cuts.map(({ video: child, atMs }) => {
        const time = formatPlayTime(child.cutTimeMs ?? 0);
        return {
          id: child.id,
          atMs,
          time,
          label: `「${video.title}」を「${child.term ?? ""}」の ${time} から再生する`,
        };
      }),
      header: <LaneHeader row={row} playing={playing} watched={watched} />,
      menu: (
        <VideoMenu video={video} onRename={onRename} onReparent={onReparent} onExport={onExport} onDelete={onDelete} />
      ),
      playLabel: video.state === "ready" ? `「${video.title}」を再生する（${watchedText(video, watched)}）` : null,
    };
  });
  return (
    <section aria-label="帯のマップ" className="overflow-hidden rounded-xl border border-border bg-card">
      <p className="border-b border-border px-5 py-3 text-caption text-muted-foreground">
        {`派生 ${derivedCount}本 · 帯の太さは階層、青は見終わった部分`}
      </p>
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
