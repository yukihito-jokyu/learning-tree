import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { ChevIcon } from "@learning-tree/ui/icons/chev";

// 切り出し点から派生の帯へ出る枝の開き閉じ。collapsed は閉じているか、hiddenCount は閉じると隠れる帯の本数（枝の先の派生と、
// そこから先の派生）、label は開き閉じのボタンの読み上げる名前と Tooltip の文、onToggle は押したとき
export type BandMapFold = { collapsed: boolean; hiddenCount: number; label: string; onToggle: () => void };

// ボタンの大きさ（デザインの BandMapD の 28px の印。size-7）
const foldSize = 28;
// フォーカスの輪（focus-ring の 2px と、離す 2px）が foreignObject に切られないよう、箱を周りに広げる幅
const ringSpace = 4;
// 真ん中を求めるときに割る数
const sides = 2;

// 枝の開き閉じのボタン。x はボタンの中心（ふだんは切り出し点の位置。近い切り出し点と重なるときの寄せ方は foldPlaces）、
// y はボタンの上端（帯の下）で、枝の線に重ねて置く。
// 開いているときは下向きの矢印、閉じているときは隠れている本数（「+3」）を出す。
// 枠は枝の線と同じ muted-foreground にする（切り出し点のそばに黒を使わない。設計書の「マップの色」）
export function BandMapFoldButton({ fold, x, y }: { fold: BandMapFold; x: number; y: number }) {
  return (
    <foreignObject
      x={x - foldSize / sides - ringSpace}
      y={y - ringSpace}
      width={foldSize + ringSpace * sides}
      height={foldSize + ringSpace * sides}
      className="pointer-events-none"
    >
      <Tooltip label={fold.label} side="bottom" className="pointer-events-auto m-1">
        <button
          type="button"
          aria-label={fold.label}
          aria-expanded={!fold.collapsed}
          className="flex size-7 cursor-pointer items-center justify-center rounded-sm border-2 border-muted-foreground bg-card text-caption font-bold text-foreground outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          onClick={fold.onToggle}
        >
          {fold.collapsed ? (
            <span aria-hidden="true">{`+${fold.hiddenCount}`}</span>
          ) : (
            <ChevIcon className="size-4 rotate-90" />
          )}
        </button>
      </Tooltip>
    </foreignObject>
  );
}
