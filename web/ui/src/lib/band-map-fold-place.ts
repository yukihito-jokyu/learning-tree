// 枝の開き閉じのボタン（BandMapFoldButton）の大きさ（デザインの BandMapD の 28px の印。size-7）
const foldSize = 28;
// 隣り合うボタンの間。フォーカスの輪（focus-ring の 2px と、離す 2px）が隣のボタンに隠れない幅
const foldGap = 4;
// 切り出し点の時刻の文の箱。帯の下から gap 空け、開き閉じのボタンが無いときは輪の右下（切り出し点から offset 右）に置く
const cutTime = { gap: 4, offset: 6, width: 64, height: 20 } as const;
// 時刻の文を出す幅の下限。これより狭いと「1:02:03」が切れるので、文を出さない
const minTimeWidth = 48;
// 真ん中を求めるときに割る数
const sides = 2;

// 枝の開き閉じのボタンの置き場所。x はボタンの中心、timeWidth は右に出す時刻の文の箱の幅（0 なら出さない）
export type FoldPlace = { x: number; timeWidth: number };

// 同じ帯の開き閉じのボタンの置き場所を、時刻の順に並んだ切り出し点の位置（id と x）から決める。ふだんは切り出し点の真下に置き、
// 切り出し点が近くて前のボタンと重なるときは、前のボタンの右に寄せる（押せる幅を 28px のまま保つ。WCAG 2.2 の 2.5.8 の 24px を
// 下回らない）。時刻の文は次のボタンの手前までの幅にし、その幅が下限より狭いときは出さない（時刻は切り出し点の読み上げる名前と、
// 派生の帯の上の行でも読める）
export function foldPlaces(cuts: ReadonlyArray<{ id: string; x: number }>): Map<string, FoldPlace> {
  const centers: number[] = [];
  for (const cut of cuts) {
    const before = centers.at(-1);
    centers.push(before === undefined ? cut.x : Math.max(cut.x, before + foldSize + foldGap));
  }
  const places = new Map<string, FoldPlace>();
  for (const [index, cut] of cuts.entries()) {
    const center = centers[index] ?? cut.x;
    const next = centers[index + 1];
    const room = next === undefined ? cutTime.width : next - foldSize - foldGap - center - cutTime.gap;
    const width = Math.min(room, cutTime.width);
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
