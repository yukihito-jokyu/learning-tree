import { useState } from "react";
import type { ViewerSearch } from "./viewer-search";

// マップで動画と時刻を選んだときの判断。今の住所と違う動画か時刻なら、住所の問い合わせ（v・t）へ移す（住所が変わるので
// 再生の枠は作り直される）。今の住所と同じなら、住所は変わらないので選んだ回数を数え、それを再生の枠の key に足して
// その時刻から再生し直す。両方を同時にすると、住所が届く前に前の動画で枠を1回むだに作り直すので、どちらか一方にする
// （人が決めた（2026-12-10、PR #267 の質問で答えた）。PR #267 の2回目の見直しの指摘6で直した）
export function usePlaySelection(current: ViewerSearch, onNavigate: (search: Required<ViewerSearch>) => void) {
  const [plays, setPlays] = useState(0);
  const select = (videoId: string, atMs: number) => {
    if (current.v === videoId && current.t === atMs) {
      setPlays((count) => count + 1);
      return;
    }
    onNavigate({ v: videoId, t: atMs });
  };
  return { plays, select };
}
