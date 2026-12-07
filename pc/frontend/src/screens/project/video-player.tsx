import { Button } from "@learning-tree/ui/components/button";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { PauseIcon } from "@learning-tree/ui/icons/pause";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { VideoPlayer as Player } from "./use-video-player";
import { formatPlayTime } from "./use-video-player";

type VideoPlayerProps = {
  player: Player;
  // 開いている動画。題と長さを出す
  video: VideoResponse | undefined;
};

// 再生の枠（ui.md の「ツリー（帯のマップと再生の枠）」）。動画の HTML を同じオリジンの iframe で開き、下に再生の操作と位置を出す。
// 判断は use-video-player.ts にあり、ここは見せるだけ
export function VideoPlayer({ player, video }: VideoPlayerProps) {
  const { frameKey, src, status, positionMs, playing, frameRef, onLoad, togglePlay } = player;
  return (
    <section
      aria-label="再生"
      className="flex w-full max-w-3xl min-w-0 flex-col overflow-hidden rounded-xl border border-border bg-card"
    >
      <div className="relative aspect-video bg-muted">
        {src === undefined || status === "failed" ? null : (
          <iframe
            key={frameKey}
            ref={frameRef}
            src={src}
            title={video === undefined ? "動画" : video.title}
            allow="autoplay; fullscreen"
            sandbox="allow-scripts"
            className="size-full border-0"
            onLoad={onLoad}
          />
        )}
        {status === "idle" ? (
          <p className="absolute inset-0 flex items-center justify-center p-6 text-body text-muted-foreground">
            動画を選ぶと、ここで再生します。
          </p>
        ) : null}
        {status === "failed" ? (
          <div
            role="alert"
            className="absolute inset-0 flex flex-col items-center justify-center gap-2 p-6 text-center"
          >
            <CircleAlertIcon className="size-8 text-destructive" />
            <p className="text-body font-bold">動画を読み込めませんでした。</p>
            <p className="text-caption text-muted-foreground">
              動画のフォルダが消えたか、作りかけの可能性があります。作成キューで作り直してください。
            </p>
          </div>
        ) : null}
      </div>
      <div className="flex items-center gap-3 border-t border-border px-3 py-2">
        <Button variant="outline" disabled={status !== "ready"} onClick={togglePlay}>
          {playing ? <PauseIcon /> : <PlayIcon />}
          {playing ? "一時停止する" : "再生する"}
        </Button>
        <span className="mr-auto text-body font-bold">
          {video === undefined ? "" : `${formatPlayTime(positionMs)} / ${formatPlayTime(video.durationMs)}`}
        </span>
        {video === undefined ? null : (
          <span className="truncate text-caption text-muted-foreground">{video.title}</span>
        )}
      </div>
    </section>
  );
}
