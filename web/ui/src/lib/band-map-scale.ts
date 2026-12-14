// 帯の長さと、帯の上への時刻の当てはめ。帯の見た目の長さは画面の都合で決め、再生の時刻と切り出し点の時刻は、その帯の上に
// 秒の割合で当てはめる。画面の画像は飾りで、帯の長さ・押せる範囲・切り出し点の位置を変えない（人が決めた（2026-12-14、会話で答えた））

// 長い動画は 1秒を 2px で描く（デザインの BandMapD の尺）
const pxPerMs = 0.002;
// 帯の長さの下限。短い動画も派生の無い動画もこの長さで出し、始まりの画像（192px）の右に帯が 448px 見えるようにする。
// 切り出し点が動画の 3割より後なら、切り出し点は始まりの画像の右に出る
export const minBandWidth = 640;

// 帯の長さ（px）。下限より長い動画は秒数に比例させ、短い動画は下限で止める
export function bandWidth(lengthMs: number): number {
  return Math.max(minBandWidth, lengthMs * pxPerMs);
}

function clampRatio(ratio: number): number {
  return Math.min(Math.max(ratio, 0), 1);
}

// 帯の中の時刻を、帯の左端から測った x にする（時刻 ÷ 動画の長さ の割合。帯の外の時刻は端に止める）
export function xOfTime(atMs: number, lengthMs: number, width: number): number {
  return lengthMs > 0 ? width * clampRatio(atMs / lengthMs) : 0;
}

// 帯の左端から測った x を、帯の中の時刻（ミリ秒）にする（x ÷ 帯の長さ の割合）
export function timeOfX(x: number, width: number, lengthMs: number): number {
  return width > 0 ? Math.round(clampRatio(x / width) * lengthMs) : 0;
}

// 並べる帯1本。cuts はこの帯の切り出し点で、id は切り出した派生の段の id と同じ
export type ScaleLane = {
  id: string;
  parentId: string | null;
  lengthMs: number;
  cuts: ReadonlyArray<{ id: string; atMs: number }>;
};

// 帯の左端と長さ（px）
export type BandPlace = { x: number; width: number };

// 段ごとに帯の左端と長さ band を添えて、渡した順に返す。元の動画はマップの左端から始め、派生は親の帯の上の切り出し点の x から始める。
// lanes は親を子より先に渡す（上から並べる順）。親が無い、または親の帯に切り出し点が無い段は、親の左端（親も無ければ 0）から始める
export function placeBands<T extends ScaleLane>(lanes: readonly T[]): Array<{ lane: T; band: BandPlace }> {
  const placed = new Map<string, { lane: T; band: BandPlace }>();
  for (const lane of lanes) {
    const parent = lane.parentId === null ? undefined : placed.get(lane.parentId);
    let x = 0;
    if (parent !== undefined) {
      const cut = parent.lane.cuts.find((item) => item.id === lane.id);
      x = parent.band.x + (cut === undefined ? 0 : xOfTime(cut.atMs, parent.lane.lengthMs, parent.band.width));
    }
    placed.set(lane.id, { lane, band: { x, width: bandWidth(lane.lengthMs) } });
  }
  return [...placed.values()];
}
