import { describe, expect, it } from "vitest";
import type { BandLayoutRow, BandLayoutVideo } from "@learning-tree/ui/lib/band-map-layout";
import { derivedVideos, layoutBandRows } from "@learning-tree/ui/lib/band-map-layout";

// 元の動画 r（504秒）から c1（134秒）・c2（240秒）・c3（420秒）を切り出し、c1 から g1（130秒）を切り出した
const videos: BandLayoutVideo[] = [
  { id: "r", parentId: null, cutTimeMs: null, durationMs: 504_000 },
  { id: "c2", parentId: "r", cutTimeMs: 240_000, durationMs: 245_000 },
  { id: "c1", parentId: "r", cutTimeMs: 134_000, durationMs: 220_000 },
  { id: "g1", parentId: "c1", cutTimeMs: 130_000, durationMs: 150_000 },
  { id: "c3", parentId: "r", cutTimeMs: 420_000, durationMs: 120_000 },
];

function placement(rows: Array<BandLayoutRow<BandLayoutVideo>>) {
  return rows.map((row) => ({ id: row.video.id, depth: row.depth, offsetMs: row.offsetMs, lengthMs: row.lengthMs }));
}

describe("帯のマップの並べ方", () => {
  it("元の動画を上に置き、派生を切り出し点の遅い順に深さ優先で下へ並べ、切り出し点の真下から始める", () => {
    expect(placement(layoutBandRows(videos))).toStrictEqual([
      { id: "r", depth: 0, offsetMs: 0, lengthMs: 504_000 },
      { id: "c3", depth: 1, offsetMs: 420_000, lengthMs: 120_000 },
      { id: "c2", depth: 1, offsetMs: 240_000, lengthMs: 245_000 },
      { id: "c1", depth: 1, offsetMs: 134_000, lengthMs: 220_000 },
      { id: "g1", depth: 2, offsetMs: 264_000, lengthMs: 150_000 },
    ]);
  });

  it("帯の切り出し点は早い順に並べ、親の長さを超える切り出し点は親の右端に止める", () => {
    const rows = layoutBandRows([
      { id: "r", parentId: null, cutTimeMs: null, durationMs: 100_000 },
      { id: "a", parentId: "r", cutTimeMs: 150_000, durationMs: 10_000 },
      { id: "b", parentId: "r", cutTimeMs: 20_000, durationMs: 10_000 },
    ]);
    expect(rows[0]?.cuts.map((cut) => ({ id: cut.video.id, atMs: cut.atMs }))).toStrictEqual([
      { id: "b", atMs: 20_000 },
      { id: "a", atMs: 100_000 },
    ]);
  });

  it("親が一覧に無い派生は元の動画と同じく上の段から置く", () => {
    const rows = layoutBandRows([{ id: "x", parentId: "missing", cutTimeMs: 5000, durationMs: 10_000 }]);
    expect(placement(rows)).toStrictEqual([{ id: "x", depth: 0, offsetMs: 0, lengthMs: 10_000 }]);
  });

  it("動画が無ければ段も無い", () => {
    expect(layoutBandRows([])).toStrictEqual([]);
  });
});

describe("切り出した派生の一覧", () => {
  it.each([
    { name: "親から切り出した派生を切り出し点の早い順に返す", parentId: "r", want: ["c1", "c2", "c3"] },
    { name: "派生の無い動画は空", parentId: "c3", want: [] },
  ])("$name", ({ parentId, want }) => {
    expect(derivedVideos(videos, parentId).map((item) => item.id)).toStrictEqual(want);
  });
});
