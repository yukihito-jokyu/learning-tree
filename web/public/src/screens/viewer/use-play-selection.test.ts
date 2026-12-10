import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { usePlaySelection } from "./use-play-selection";
import type { ViewerSearch } from "./viewer-search";

afterEach(cleanup);

// フックを動かし、住所へ移した問い合わせを順に残す。current は今の住所の問い合わせ
function renderSelection(current: ViewerSearch) {
  const searches: Array<Required<ViewerSearch>> = [];
  const { result } = renderHook(() =>
    usePlaySelection(current, (search) => {
      searches.push(search);
    }),
  );
  return { searches, result };
}

describe("usePlaySelection", () => {
  const cases: Array<{
    name: string;
    current: ViewerSearch;
    picks: Array<{ videoId: string; atMs: number }>;
    wantSearches: Array<Required<ViewerSearch>>;
    wantPlays: number;
  }> = [
    { name: "選ぶ前は0回", current: {}, picks: [], wantSearches: [], wantPlays: 0 },
    {
      name: "今と違う動画と時刻は住所の問い合わせへ移し、数は増やさない（枠は住所が変わって作り直す）",
      current: { v: "a", t: 0 },
      picks: [{ videoId: "a", atMs: 134_000 }],
      wantSearches: [{ v: "a", t: 134_000 }],
      wantPlays: 0,
    },
    {
      name: "今の住所と同じ切り出し点を選んだら、住所は変えずに数を増やし、枠を作り直せるようにする",
      current: { v: "a", t: 134_000 },
      picks: [
        { videoId: "a", atMs: 134_000 },
        { videoId: "a", atMs: 134_000 },
      ],
      wantSearches: [],
      wantPlays: 2,
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { searches, result } = renderSelection(tt.current);
      for (const pick of tt.picks) {
        act(() => {
          result.current.select(pick.videoId, pick.atMs);
        });
      }
      expect(searches).toStrictEqual(tt.wantSearches);
      expect(result.current.plays).toBe(tt.wantPlays);
    });
  }
});
