import type * as React from "react";

// 押した位置を帯の中の時刻にする。キーボードで押したとき（detail が 0）は始まりから
function playAt(event: React.MouseEvent<HTMLButtonElement>, lengthMs: number): number {
  if (event.detail === 0) {
    return 0;
  }
  const rect = event.currentTarget.getBoundingClientRect();
  const ratio = rect.width > 0 ? (event.clientX - rect.left) / rect.width : 0;
  return Math.round(Math.min(Math.max(ratio, 0), 1) * lengthMs);
}

type BandMapBandButtonProps = {
  // 読み上げる名前
  label: string;
  // 押せる箱。帯の左端と幅で、高さは帯が細くても 24px 以上にして帯の中心に合わせる
  box: { x: number; y: number; width: number; height: number };
  lengthMs: number;
  onPlay: (atMs: number) => void;
};

// 帯を押して再生するボタン。押した位置の時刻から再生する。始まりの画面の画像より後に描き、画像に重なる所でもフォーカスの輪が見え、
// 押せるようにする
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
