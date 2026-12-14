import type * as React from "react";
import { timeOfX } from "@learning-tree/ui/lib/band-map-scale";

// 押した位置を帯の中の時刻にする（押した位置 ÷ 帯の長さ の割合。始まりの画像に重なる所も同じ）。キーボードで押したとき
// （detail が 0）は始まりから
function playAt(event: React.MouseEvent<HTMLButtonElement>, lengthMs: number): number {
  if (event.detail === 0) {
    return 0;
  }
  const rect = event.currentTarget.getBoundingClientRect();
  return timeOfX(event.clientX - rect.left, rect.width, lengthMs);
}

type Box = { x: number; y: number; width: number; height: number };

type BandMapBandButtonProps = {
  // 読み上げる名前
  label: string;
  // 押せる箱。帯の左端と幅で、高さは帯が細くても 24px 以上にして帯の中心に合わせる
  box: Box;
  lengthMs: number;
  onPlay: (atMs: number) => void;
};

// 帯を押して再生するボタン。押した位置の時刻から再生する。画面の画像より後に描き、画像に重なる所でもフォーカスの輪が見え、
// 押せるようにする（画像は飾りで、帯の押せる範囲を狭めない。人が決めた（2026-12-14、会話で答えた））
export function BandMapBandButton({ label, box, lengthMs, onPlay }: BandMapBandButtonProps) {
  return (
    <foreignObject x={box.x} y={box.y} width={box.width} height={box.height}>
      <button
        type="button"
        aria-label={label}
        className="block size-full cursor-pointer rounded-[6px] outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
        onClick={(event) => {
          onPlay(playAt(event, lengthMs));
        }}
      />
    </foreignObject>
  );
}
