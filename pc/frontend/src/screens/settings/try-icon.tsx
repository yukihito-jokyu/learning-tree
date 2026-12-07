import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { PlayIcon } from "@learning-tree/ui/icons/play";

// 「聞く」「試しに聞く」の印。読ませている間は web/ui の Button の pending と同じ回転の印にし、
// そうでなければ play のときだけ再生の印を出す（デザインの Voice.dc.html の「試しに聞く」）
export function TryIcon({ trying, play }: { trying: boolean; play: boolean }) {
  if (trying) {
    return <LoaderCircleIcon className="size-5 animate-spin" />;
  }
  return play ? <PlayIcon /> : null;
}
