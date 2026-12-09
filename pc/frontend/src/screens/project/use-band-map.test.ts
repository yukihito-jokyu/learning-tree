import { renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { layoutBands, makingLengthMs, useBandMap } from "./use-band-map";

function video(id: string, fields: Partial<VideoResponse> = {}): VideoResponse {
  return {
    id,
    parentVideoId: null,
    cutTimeMs: null,
    term: null,
    title: id,
    state: "ready",
    durationMs: 500_000,
    needsCutCheck: false,
    watched: [],
    failed: false,
    revision: 0,
    collapsed: false,
    startImage: null,
    cutImage: null,
    contentRevision: 1,
    embedUrl: null,
    ...fields,
  };
}

function derived(id: string, parent: string, cutTimeMs: number, fields: Partial<VideoResponse> = {}): VideoResponse {
  return video(id, { parentVideoId: parent, cutTimeMs, term: `${id}の用語`, durationMs: 200_000, ...fields });
}

// 切り出し点の時刻
const earlyCutMs = 134_000;
const lateCutMs = 420_000;
const cutMs = 100_000;
const grandCutMs = 30_000;
const makingCutMs = 10_000;
const orphanCutMs = 50_000;
const anotherCutMs = 1000;
const beyondCutMs = 600_000;

// 段ごとの「ID 階層 始まり 長さ 切り出し点の ID」
function summary(videos: VideoResponse[]): string[] {
  return layoutBands(videos).map(
    (row) =>
      `${row.video.id} ${row.depth} ${row.offsetMs} ${row.lengthMs} [${row.cuts.map((cut) => `${cut.video.id}@${cut.atMs}+${cut.branchCount}`).join(",")}]`,
  );
}

describe("layoutBands", () => {
  it.each([
    { name: "動画が無ければ段も無い", videos: [], want: [] },
    {
      name: "元の動画は作った順に左端から置く",
      videos: [video("r1"), video("r2", { durationMs: 100_000 })],
      want: ["r1 0 0 500000 []", "r2 0 0 100000 []"],
    },
    {
      name: "派生は親の下に、切り出し点の遅い順に並べ、親の切り出し点から始める",
      videos: [video("r"), derived("early", "r", earlyCutMs), derived("late", "r", lateCutMs)],
      want: ["r 0 0 500000 [early@134000+1,late@420000+1]", "late 1 420000 200000 []", "early 1 134000 200000 []"],
    },
    {
      name: "派生の派生は深さ優先でたどり、始まりは親の始まりに切り出し点を足した所",
      videos: [video("r"), derived("c", "r", cutMs), derived("g", "c", grandCutMs), video("r2")],
      want: ["r 0 0 500000 [c@100000+2]", "c 1 100000 200000 [g@30000+1]", "g 2 130000 200000 []", "r2 0 0 500000 []"],
    },
    {
      name: "長さが分からない作成中の動画は既定の長さにする",
      videos: [video("r"), derived("m", "r", makingCutMs, { state: "making", durationMs: 0 })],
      want: ["r 0 0 500000 [m@10000+1]", `m 1 10000 ${makingLengthMs} []`],
    },
    {
      name: "切り出し点が親の長さを超える派生は、切り出し点と帯の始まりを親の帯の右端に止める",
      videos: [video("r"), derived("beyond", "r", beyondCutMs, { needsCutCheck: true })],
      want: ["r 0 0 500000 [beyond@500000+1]", "beyond 1 500000 200000 []"],
    },
    {
      name: "閉じた枝の先の派生とそこから先の派生は並べず、切り出し点は親の帯に残して隠れる本数を数える",
      videos: [
        video("r"),
        derived("c", "r", cutMs, { collapsed: true }),
        derived("g", "c", grandCutMs),
        derived("late", "r", lateCutMs),
      ],
      want: ["r 0 0 500000 [c@100000+2,late@420000+1]", "late 1 420000 200000 []"],
    },
    {
      name: "派生の派生の枝を閉じても、その親の派生は並べる",
      videos: [video("r"), derived("c", "r", cutMs), derived("g", "c", grandCutMs, { collapsed: true })],
      want: ["r 0 0 500000 [c@100000+2]", "c 1 100000 200000 [g@30000+1]"],
    },
    {
      name: "親が一覧に無い派生は元の動画と同じに置く",
      videos: [derived("orphan", "gone", orphanCutMs)],
      want: ["orphan 0 0 200000 []"],
    },
  ])("$name", ({ videos, want }) => {
    expect(summary(videos)).toEqual(want);
  });
});

describe("useBandMap", () => {
  it("同じ一覧なら同じ段を返し、一覧が替われば並べ直す", () => {
    const first = [video("r")];
    const { result, rerender } = renderHook(({ videos }) => useBandMap(videos), { initialProps: { videos: first } });
    const before = result.current;
    rerender({ videos: first });
    expect(result.current).toBe(before);
    rerender({ videos: [video("r"), derived("c", "r", anotherCutMs)] });
    expect(result.current.map((row) => row.video.id)).toEqual(["r", "c"]);
  });
});
