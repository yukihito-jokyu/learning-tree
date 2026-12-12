import type { BandMapCut } from "@learning-tree/ui/map/band-map";
import type { FoldPlace } from "@learning-tree/ui/lib/band-map-fold-place";
import { cutTimeBox } from "@learning-tree/ui/lib/band-map-fold-place";
import { cn } from "@learning-tree/ui/lib/utils";
import { BandMapFoldButton } from "@learning-tree/ui/map/band-map-fold";

// 押す的の最小（WCAG 2.2 の 2.5.8 の 24×24 CSS px）と、切り出し点のフォーカスの輪（focus-ring の 2px と、離す 2px）が
// foreignObject に切られないよう、箱を周りに広げる幅
const minTarget = 24;
const focusRingSpace = 4;
// 切り出し点から寄せた開き閉じのボタンへの引き出し線の太さ（枝の線と同じ）
const lineWidth = 2;
// 真ん中を求めるときに割る数
const sides = 2;

type BandMapCutButtonProps = {
  cut: BandMapCut;
  // 切り出し点の x と、帯の中心と下端の y
  x: number;
  mid: number;
  bottom: number;
  // 開き閉じのボタンの置き場所（foldPlaces で決める。開き閉じが無ければ null）
  place: FoldPlace | null;
  onPlay: () => void;
};

// 切り出し点のボタン。選んでいる切り出し点は輪の縁を濃い青（brand-edge）・地をブランドの青で塗り、色だけに頼らないよう
// aria-current を付ける。押せる所は切り出し点に重ねた輪（18px）とその周りの 24px だけにし、輪の右の帯は帯のボタンが受ける。
// 時刻の文は押せない文として、輪の右下（帯の下、枝の線の右）に出す。枝の開き閉じがあれば、そのボタンを place の位置（ふだんは
// 切り出し点の真下）に置き（Tab では切り出し点の次に移る）、時刻の文はその右に出す（置き方は cutTimeBox）。
// 近い切り出し点でボタンを寄せたときは、輪からボタンへ引き出し線を引き、どの切り出し点の印かを見て分かるようにする
export function BandMapCutButton({ cut, x, mid, bottom, place, onPlay }: BandMapCutButtonProps) {
  const time = cutTimeBox(x, bottom, place);
  return (
    <>
      {place === null || place.x === x ? null : (
        <line
          x1={x}
          y1={mid}
          x2={place.x}
          y2={time.foldY}
          strokeWidth={lineWidth}
          className="pointer-events-none stroke-muted-foreground"
        />
      )}
      <foreignObject x={time.x} y={time.y} width={time.width} height={time.height} className="pointer-events-none">
        <span aria-hidden="true" className="text-caption font-bold text-link">
          {cut.time}
        </span>
      </foreignObject>
      {/* 箱は輪の分だけ広げ、広げた所は押せない（下の帯が受ける）。押せるのはボタンの 24px だけ */}
      <foreignObject
        x={x - minTarget / sides - focusRingSpace}
        y={mid - minTarget / sides - focusRingSpace}
        width={minTarget + focusRingSpace * sides}
        height={minTarget + focusRingSpace * sides}
        className="pointer-events-none"
      >
        <button
          type="button"
          aria-label={cut.label}
          aria-current={cut.selected ? "true" : undefined}
          className="pointer-events-auto m-1 flex size-6 cursor-pointer items-center justify-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          onClick={onPlay}
        >
          <span
            aria-hidden="true"
            className={cn(
              "size-4.5 rounded-full border-3 ring-2 ring-card",
              cut.selected ? "border-brand-edge bg-primary" : "border-primary bg-card",
            )}
          />
        </button>
      </foreignObject>
      {cut.fold === null || place === null ? null : <BandMapFoldButton fold={cut.fold} x={place.x} y={time.foldY} />}
    </>
  );
}
