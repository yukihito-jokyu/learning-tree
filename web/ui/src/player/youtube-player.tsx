import { cn } from "@learning-tree/ui/lib/utils";

type YouTubePlayerProps = {
  // YouTube の動画の ID（英数字と「-」「_」）
  videoId: string;
  // 枠の名前（動画の題）。読み上げに使う
  title: string;
  className?: string;
};

// YouTube の埋め込みの再生の枠（rules 5）。住所と allow と referrerPolicy は、YouTube の「動画を埋め込む」の埋め込みコード
// （https://support.google.com/youtube/answer/171780）と IFrame Player API の資料
// （https://developers.google.com/youtube/iframe_api_reference）の形にする。YouTube は埋め込みに送り元の Referer を求める
// （https://developers.google.com/youtube/terms/required-minimum-functionality）ので、送り元のオリジンを送る。
// スマホアプリは画面のオリジンから youtube.com を直に開く。Android の WebView で再生できるかは端末で確かめていない
// （PC は 127.0.0.1 で配る埋め込みのページから開く。人が決めた（2026-12-09、PR #260 の質問で答えた））
// sandbox は PC の埋め込みの枠と同じ許可にする。枠の中は youtube.com のオリジンなので、allow-same-origin を付けても画面には触れない。
// 全画面と、YouTube で開くための別の窓だけを足し、画面全体の移動は許さない
const sandbox = "allow-scripts allow-same-origin allow-presentation allow-popups";

export function YouTubePlayer({ videoId, title, className }: YouTubePlayerProps) {
  return (
    <div
      data-slot="youtube-player"
      className={cn("aspect-video w-full overflow-hidden rounded-lg bg-muted", className)}
    >
      <iframe
        className="size-full border-0"
        src={`https://www.youtube.com/embed/${encodeURIComponent(videoId)}`}
        title={title}
        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
        referrerPolicy="strict-origin-when-cross-origin"
        sandbox={sandbox}
        allowFullScreen
      />
    </div>
  );
}
