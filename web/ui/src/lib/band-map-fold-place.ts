// 枝の開き閉じのボタン（BandMapFoldButton）の大きさ（デザインの BandMapD の 28px の印。size-7）
const foldSize = 28;
// 隣り合うボタンの間と、ボタンの外に広げるフォーカスの輪（focus-ring の 2px と、離す 2px）の幅
const foldGap = 4;
// 切り出し点の時刻の文の箱。帯の下から gap 空け、開き閉じのボタンが無いときは輪の右下（切り出し点から offset 右）に置く
const cutTime = { gap: 4, offset: 6, width: 64, height: 20 } as const;
// 時刻の文を出す幅の下限。これより狭いと「1:02:03」が切れるので、文を出さない
const minTimeWidth = 48;
// 真ん中を求めるときに割る数
const sides = 2;

// 枝の開き閉じのボタンの置き場所。x はボタンの中心、timeWidth は右に出す時刻の文の箱の幅（0 なら出さない）
export type FoldPlace = { x: number; timeWidth: number };

// 同じ帯の開き閉じのボタンの置き場所を、時刻の順に並んだ切り出し点の位置（id と x）と、描ける右端（right。マップの SVG の幅より
// 内側）から決める。ふだんは切り出し点の真下に置き、切り出し点が近くて前のボタンと重なるときは、前のボタンの右に寄せる。寄せて
// 右端を超えるときは、終わりのボタンから左へ詰める。どちらも押せる幅を 28px のまま保つ（WCAG 2.2 の 2.5.8 の 24px を下回らない）。
// 時刻の文は次のボタン（終わりのボタンは右端）の手前までの幅にし、その幅が下限より狭いときは出さない（時刻はボタンの名前と
// Tooltip にもある）
export function foldPlaces(cuts: ReadonlyArray<{ id: string; x: number }>, right: number): Map<string, FoldPlace> {
  const centers: number[] = [];
  for (const cut of cuts) {
    const before = centers.at(-1);
    centers.push(before === undefined ? cut.x : Math.max(cut.x, before + foldSize + foldGap));
  }
  let limit = right - foldSize / sides - foldGap;
  for (let index = centers.length - 1; index >= 0; index -= 1) {
    const center = Math.min(centers[index] ?? limit, limit);
    centers[index] = center;
    limit = center - foldSize - foldGap;
  }
  const places = new Map<string, FoldPlace>();
  for (const [index, cut] of cuts.entries()) {
    const center = centers[index] ?? cut.x;
    const next = centers[index + 1];
    const end = next === undefined ? right : next - foldSize / sides - foldGap;
    const width = Math.min(end - center - foldSize / sides - cutTime.gap, cutTime.width);
    places.set(cut.id, { x: center, timeWidth: width >= minTimeWidth ? width : 0 });
  }
  return places;
}

// 帯の下端（bottom）から、開き閉じのボタンの上端と、切り出し点の時刻の文の箱を決める。開き閉じがあれば（place）、文はボタンの右に、
// ボタンの上下の真ん中にそろえて置く。無ければ切り出し点（cutX）の輪の右下に置く
export function cutTimeBox(cutX: number, bottom: number, place: FoldPlace | null) {
  const foldY = bottom + cutTime.gap;
  if (place === null) {
    return { foldY, x: cutX + cutTime.offset, y: foldY, width: cutTime.width, height: cutTime.height };
  }
  return {
    foldY,
    x: place.x + foldSize / sides + cutTime.gap,
    y: foldY + (foldSize - cutTime.height) / sides,
    width: place.timeWidth,
    height: cutTime.height,
  };
}

// 枝の線の道筋（SVG の path の d）。親の帯の下端（parentBottom）から派生の帯（child の左端 x・上端 y・中心 mid・幅 width）へ引く。
// 開き閉じのボタンがあれば（place）、線はボタンの下の中心から出す。寄せたボタンでも、どの印の枝かが線で分かるようにするため。
// ボタンの真下に派生の帯があればそこへ下ろし、無ければ帯の中心の高さまで下ろしてから、横に帯の近いほうの端へつなぐ
export function branchPath(
  parentBottom: number,
  child: { x: number; y: number; mid: number; width: number },
  place: FoldPlace | null,
): string {
  if (place === null) {
    return `M${child.x} ${parentBottom}V${child.y}`;
  }
  const start = `M${place.x} ${parentBottom + cutTime.gap + foldSize}`;
  const right = child.x + child.width;
  if (place.x >= child.x && place.x <= right) {
    return `${start}V${child.y}`;
  }
  return `${start}V${child.mid}H${place.x < child.x ? child.x : right}`;
}
