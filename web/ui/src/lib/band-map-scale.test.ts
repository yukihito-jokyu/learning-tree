import { describe, expect, it } from "vitest";
import type { ScaleLane } from "@learning-tree/ui/lib/band-map-scale";
import { bandWidth, placeBands, timeOfX, xOfTime } from "@learning-tree/ui/lib/band-map-scale";

describe("帯の長さ", () => {
  it.each([
    { name: "0:13 の動画（派生の無い短い動画）は下限の 640px", lengthMs: 13_000, want: 640 },
    { name: "0:25 の動画は下限の 640px", lengthMs: 25_000, want: 640 },
    { name: "0:28 の派生も下限の 640px", lengthMs: 28_000, want: 640 },
    { name: "5:20 の動画は 1秒 2px でちょうど下限", lengthMs: 320_000, want: 640 },
    { name: "8:24 の動画は 1秒 2px の 1008px（デザインの BandMapD と同じ）", lengthMs: 504_000, want: 1008 },
    { name: "長さの分からない 0 の動画も下限で出す", lengthMs: 0, want: 640 },
  ])("$name", ({ lengthMs, want }) => {
    expect(bandWidth(lengthMs)).toBe(want);
  });
});

describe("時刻の当てはめ", () => {
  it.each([
    { name: "0:25 の 0:10 は帯の 4割", atMs: 10_000, lengthMs: 25_000, width: 640, want: 256 },
    { name: "8:24 の 2:14 は 268px", atMs: 134_000, lengthMs: 504_000, width: 1008, want: 268 },
    { name: "始まりは帯の左端", atMs: 0, lengthMs: 25_000, width: 640, want: 0 },
    { name: "終わりは帯の右端", atMs: 25_000, lengthMs: 25_000, width: 640, want: 640 },
    { name: "長さを超える時刻は右端に止める", atMs: 30_000, lengthMs: 25_000, width: 640, want: 640 },
    { name: "長さが 0 の動画は左端", atMs: 1000, lengthMs: 0, width: 640, want: 0 },
  ])("時刻から x：$name", ({ atMs, lengthMs, width, want }) => {
    expect(xOfTime(atMs, lengthMs, width)).toBe(want);
  });

  it.each([
    { name: "始まりの画像に重なる所（64px）も、その割合の時刻", x: 64, width: 640, lengthMs: 25_000, want: 2500 },
    { name: "帯の真ん中は長さの半分", x: 320, width: 640, lengthMs: 25_000, want: 12_500 },
    { name: "帯の左の外は始まりに止める", x: -10, width: 640, lengthMs: 25_000, want: 0 },
    { name: "帯の右の外は終わりに止める", x: 700, width: 640, lengthMs: 25_000, want: 25_000 },
    { name: "ミリ秒に丸める", x: 1, width: 640, lengthMs: 25_000, want: 39 },
    { name: "幅が 0 の帯は始まり", x: 10, width: 0, lengthMs: 25_000, want: 0 },
  ])("x から時刻：$name", ({ x, width, lengthMs, want }) => {
    expect(timeOfX(x, width, lengthMs)).toBe(want);
  });
});

// 人の画面と同じ並び：0:25 の元の動画 a の 0:10 から切り出した 0:28 の派生 a1 と、派生の無い 0:13 の元の動画 b
const shortLanes: ScaleLane[] = [
  { id: "a", parentId: null, lengthMs: 25_000, cuts: [{ id: "a1", atMs: 10_000 }] },
  { id: "a1", parentId: "a", lengthMs: 28_000, cuts: [] },
  { id: "b", parentId: null, lengthMs: 13_000, cuts: [] },
];

describe("帯の置き場所", () => {
  it.each([
    {
      name: "派生は親の帯の上の切り出し点（0:25 の 0:10 なので 640px の 4割）から始め、派生の無い動画も下限の長さで出す",
      lanes: shortLanes,
      want: [
        ["a", { x: 0, width: 640 }],
        ["a1", { x: 256, width: 640 }],
        ["b", { x: 0, width: 640 }],
      ],
    },
    {
      name: "派生の派生は、親の派生の帯の上の切り出し点から始める",
      lanes: [
        { id: "r", parentId: null, lengthMs: 504_000, cuts: [{ id: "c", atMs: 134_000 }] },
        { id: "c", parentId: "r", lengthMs: 220_000, cuts: [{ id: "g", atMs: 110_000 }] },
        { id: "g", parentId: "c", lengthMs: 150_000, cuts: [] },
      ],
      want: [
        ["r", { x: 0, width: 1008 }],
        ["c", { x: 268, width: 640 }],
        ["g", { x: 588, width: 640 }],
      ],
    },
    {
      name: "親の段が無い、または親の帯に切り出し点の無い段は、親の左端（親も無ければ 0）から始める",
      lanes: [
        { id: "r", parentId: null, lengthMs: 25_000, cuts: [] },
        { id: "nocut", parentId: "r", lengthMs: 25_000, cuts: [] },
        { id: "orphan", parentId: "missing", lengthMs: 25_000, cuts: [] },
      ],
      want: [
        ["r", { x: 0, width: 640 }],
        ["nocut", { x: 0, width: 640 }],
        ["orphan", { x: 0, width: 640 }],
      ],
    },
  ])("$name", ({ lanes, want }) => {
    expect(placeBands(lanes).map(({ lane, band }) => [lane.id, band])).toStrictEqual(want);
  });
});
