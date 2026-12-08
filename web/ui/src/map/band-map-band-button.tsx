import type * as React from "react";
import { startImageSize, startImageX } from "@learning-tree/ui/lib/band-map-image-place";

// 押した位置を帯の中の時刻にする。キーボードで押したとき（detail が 0）と、始まりの画像に重なる所（帯の左端から
// 始まりの画像の右端まで）を押したときは始まりから（1枚の画像のどこを押しても、始まりの画像を押したのと同じにする）
function playAt(
  event: React.MouseEvent<HTMLButtonElement>,
  lengthMs: number,
  box: Box,
  startImageRight: number,
): number {
  if (event.detail === 0) {
    return 0;
  }
  const rect = event.currentTarget.getBoundingClientRect();
  const ratio = rect.width > 0 ? Math.min(Math.max((event.clientX - rect.left) / rect.width, 0), 1) : 0;
  if (box.x + ratio * box.width < startImageRight) {
    return 0;
  }
  return Math.round(ratio * lengthMs);
}

type Box = { x: number; y: number; width: number; height: number };

type BandMapBandButtonProps = {
  // 読み上げる名前
  label: string;
  // 押せる箱。帯の左端と幅で、高さは帯が細くても 24px 以上にして帯の中心に合わせる
  box: Box;
  lengthMs: number;
  // 帯の深さ（始まりの画像の置き場所を決める）。始まりの画像の右端より左を押すと始まりから再生する
  depth: number;
  onPlay: (atMs: number) => void;
};

// 帯を押して再生するボタン。押した位置の時刻から再生する。始まりの画面の画像より後に描き、画像に重なる所でもフォーカスの輪が見え、
// 押せるようにする
export function BandMapBandButton({ label, box, lengthMs, depth, onPlay }: BandMapBandButtonProps) {
  return (
    <foreignObject x={box.x} y={box.y} width={box.width} height={box.height}>
      <button
        type="button"
        aria-label={label}
        className="block size-full cursor-pointer rounded-[6px] outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
        onClick={(event) => {
          onPlay(playAt(event, lengthMs, box, startImageX(box.x, depth) + startImageSize.width));
        }}
      />
    </foreignObject>
  );
}
