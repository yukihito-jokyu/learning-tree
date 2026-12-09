import { Badge } from "@learning-tree/ui/components/badge";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { PauseIcon } from "@learning-tree/ui/icons/pause";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { VideoPlayer as Player } from "./use-video-player";
import { formatPlayTime } from "./use-video-player";

type VideoPlayerProps = {
  player: Player;
  // 開いている動画。枠の題と長さに使う
  video: VideoResponse | undefined;
};

// 種類の札の文。切り出し元を持つ動画は派生
function kindOf(video: VideoResponse): string {
  return video.parentVideoId === null ? "元の動画" : "派生";
}

// 再生のボタンの名前。Tooltip の文と同じにする
function playLabel(playing: boolean): string {
  return playing ? "一時停止する" : "再生する";
}

// 読み込めなかったときの補足。YouTube の埋め込みと動画の HTML で、確かめてほしいことが違う
function failedHint(embedded: boolean): string {
  return embedded
    ? "YouTube に上げた動画です。ネットにつながっているか確かめてから、もう一度選んでください。"
    : "動画のフォルダが消えたか、作りかけの可能性があります。作成キューで作り直してください。";
}

// 再生の枠（ui.md の「ツリー（帯のマップと再生の枠）」）。動画の HTML を sandbox の iframe で別のオリジンにして開き、
// 画面は中を直に読まずに、中核が差し込む motion-bridge.js と postMessage でやり取りする。YouTube に今の版が上がっている動画は、
// 中核が 127.0.0.1 で配る埋め込みのページを開く（YouTube が要るので sandbox を付けない）。下に再生の操作と位置と種類の札を出す。
// 判断は use-video-player.ts にあり、ここは見せるだけ
export function VideoPlayer({ player, video }: VideoPlayerProps) {
  const { frameKey, src, embedded, status, positionMs, playing, frameRef, onLoad, togglePlay } = player;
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
            sandbox={embedded ? undefined : "allow-scripts"}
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
            <p className="text-caption text-muted-foreground">{failedHint(embedded)}</p>
          </div>
        ) : null}
      </div>
      <div className="flex items-center gap-3 border-t border-border px-3 py-2">
        {/* デザインの st-iconbtn。web/ui にアイコンだけのボタンの部品が無いので、Menu の開くボタンと同じ形で書く。
            枠の左端にあり、枠の外は切れるので、吹き出しは左端にそろえる */}
        <Tooltip label={playLabel(playing)} align="start">
          <button
            type="button"
            aria-label={playLabel(playing)}
            disabled={status !== "ready"}
            className="flex size-11 items-center justify-center rounded-sm text-foreground outline-none transition-colors duration-120 ease-standard hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card disabled:pointer-events-none disabled:opacity-50"
            onClick={togglePlay}
          >
            {playing ? <PauseIcon /> : <PlayIcon />}
          </button>
        </Tooltip>
        <span className="mr-auto text-body font-bold">
          {video === undefined ? "" : `${formatPlayTime(positionMs)} / ${formatPlayTime(video.durationMs)}`}
        </span>
        {/* 種類の札。切り出し元を持つ動画は派生 */}
        {video === undefined ? null : <Badge>{kindOf(video)}</Badge>}
      </div>
    </section>
  );
}
