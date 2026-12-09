import { YouTubePlayer } from "@learning-tree/ui/player/youtube-player";
import type { LayoutVideo } from "./layout-videos";
import { playTime } from "./play-time";

type ViewerPlayerProps = {
  current: LayoutVideo;
  // 再生している動画が派生なら、その親
  parent: LayoutVideo | undefined;
  // 選んで始める時刻（ミリ秒）。無ければ始まりで止めて待つ
  startMs: number | undefined;
};

// 再生の枠と、再生している動画の題とつながり。選んだ時刻が変わったら枠を読み込み直して、その時刻から再生する
export function ViewerPlayer({ current, parent, startMs }: ViewerPlayerProps) {
  const { video } = current;
  return (
    <section aria-label="再生" className="flex flex-col gap-2">
      <YouTubePlayer
        key={`${video.id}-${String(startMs)}`}
        videoId={video.youtube_video_id}
        title={video.title}
        startMs={startMs}
      />
      <h2 className="text-heading break-words">{video.title}</h2>
      {parent === undefined ? null : (
        <p className="text-label text-muted-foreground">
          {`「${parent.video.title}」の ${playTime(video.cut_time_ms ?? 0)} から切り出した「${video.term ?? ""}」の動画です。`}
        </p>
      )}
    </section>
  );
}
