import { cn } from "@learning-tree/ui/lib/utils";

type YouTubePlayerProps = {
  // YouTube の動画の ID（英数字と「-」「_」）
  videoId: string;
  // 枠の名前（動画の題）。読み上げに使う
  title: string;
  // 始める時刻（ミリ秒）。渡したときは、押して選んだ時刻からなので自動で再生する。渡さなければ始まりで止めて待つ
  startMs?: number;
  className?: string;
};

const msPerSecond = 1000;

// 埋め込みの住所。start は始める秒（整数）、autoplay=1 は読み込んだら再生する（YouTube の「埋め込みプレーヤーのパラメータ」
// https://developers.google.com/youtube/player_parameters）
function embedSrc(videoId: string, startMs: number | undefined): string {
  const base = `https://www.youtube.com/embed/${encodeURIComponent(videoId)}`;
  if (startMs === undefined) {
    return base;
  }
  return `${base}?start=${String(Math.floor(startMs / msPerSecond))}&autoplay=1`;
}

// YouTube の埋め込みの再生の枠（rules 5）。住所と allow と referrerPolicy は、YouTube の「動画を埋め込む」の埋め込みコード
// （https://support.google.com/youtube/answer/171780）と IFrame Player API の資料
// （https://developers.google.com/youtube/iframe_api_reference）の形にする。YouTube は埋め込みに送り元の Referer を求める
// （https://developers.google.com/youtube/terms/required-minimum-functionality）ので、送り元のオリジンを送る。
// スマホアプリは画面のオリジンから youtube.com を直に開く。Android の WebView で再生できるかは端末で確かめていない
// （PC は 127.0.0.1 で配る埋め込みのページから開く。人が決めた（2026-12-09、PR #260 の質問で答えた））
// sandbox は PC の埋め込みの枠と同じ許可にする。枠の中は youtube.com のオリジンなので、allow-same-origin を付けても画面には触れない。
// 全画面と、YouTube で開くための別の窓だけを足し、画面全体の移動は許さない
const sandbox = "allow-scripts allow-same-origin allow-presentation allow-popups";

export function YouTubePlayer({ videoId, title, startMs, className }: YouTubePlayerProps) {
  return (
    <div
      data-slot="youtube-player"
      className={cn("aspect-video w-full overflow-hidden rounded-lg bg-muted", className)}
    >
      <iframe
        className="size-full border-0"
        src={embedSrc(videoId, startMs)}
        title={title}
        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
        referrerPolicy="strict-origin-when-cross-origin"
        sandbox={sandbox}
        allowFullScreen
      />
    </div>
  );
}
