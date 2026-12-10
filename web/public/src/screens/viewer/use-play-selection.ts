import { useState } from "react";
import type { ViewerSearch } from "./viewer-search";

// マップで動画と時刻を選んだときの判断。選んだ動画と時刻は住所の問い合わせ（v・t）へ移し、選んだ回数を数える。
// 回数を再生の枠の key に足すので、同じ切り出し点をもう一度選んで住所が変わらないときも、その時刻から再生し直す
export function usePlaySelection(onNavigate: (search: Required<ViewerSearch>) => void) {
  const [plays, setPlays] = useState(0);
  const select = (videoId: string, atMs: number) => {
    setPlays((count) => count + 1);
    onNavigate({ v: videoId, t: atMs });
  };
  return { plays, select };
}
