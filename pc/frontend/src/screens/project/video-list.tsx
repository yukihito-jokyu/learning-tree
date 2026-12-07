import { Badge } from "@learning-tree/ui/components/badge";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { formatPlayTime } from "./use-video-player";
import type { WatchedSpan } from "./use-watched-range";
import { WatchedBand } from "./watched-band";

type VideoListProps = {
  videos: VideoResponse[];
  // 再生の枠で開いている動画の ID
  playingId: string | undefined;
  // 動画の再生した範囲（保存した範囲とこの画面で見た範囲をまとめたもの）
  watchedOf: (video: VideoResponse) => WatchedSpan[];
  onPlay: (video: VideoResponse) => void;
};

function totalMs(spans: WatchedSpan[]): number {
  return spans.reduce((sum, span) => sum + span.endMs - span.startMs, 0);
}

// プロジェクトの動画を作った順に並べ、選ぶと始まりから再生する。帯のマップ（#51）ができたら、帯を選ぶ形に置き換える。
// 完了の動画には帯と再生した部分を出し、再生した長さを文字でも示す。作成中の動画は再生できないので、押せる行にしない
export function VideoList({ videos, playingId, watchedOf, onPlay }: VideoListProps) {
  if (videos.length === 0) {
    return (
      <EmptyState
        icon={<PlayIcon className="size-8" />}
        title="まだ動画がありません。"
        description="「動画を作る」から作ると、ここに並びます。"
      />
    );
  }
  return (
    <section aria-label="動画" className="overflow-hidden rounded-xl border border-border bg-card">
      <h2 className="px-4.5 py-3 text-subheading">動画</h2>
      <ul className="flex flex-col">
        {videos.map((video) => (
          <li key={video.id} className="border-t border-border">
            {video.state === "ready" ? (
              <button
                type="button"
                className="flex min-h-14 w-full items-center gap-3 px-4.5 py-2 text-left transition-colors duration-120 ease-standard outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
                onClick={() => {
                  onPlay(video);
                }}
              >
                <PlayIcon className="size-5.5" />
                <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <span className="truncate text-body font-bold">{video.title}</span>
                  <WatchedBand durationMs={video.durationMs} watched={watchedOf(video)} />
                </span>
                <span className="text-caption text-muted-foreground">
                  {`再生 ${formatPlayTime(totalMs(watchedOf(video)))} / ${formatPlayTime(video.durationMs)}`}
                </span>
                {video.id === playingId ? <Badge>再生中</Badge> : null}
              </button>
            ) : (
              <div className="flex min-h-14 items-center gap-3 px-4.5 py-2 text-muted-foreground">
                <PlayIcon className="size-5.5" />
                <span className="min-w-0 flex-1 truncate text-body font-bold">{video.title}</span>
                <Badge kind="warning">作成中</Badge>
              </div>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
