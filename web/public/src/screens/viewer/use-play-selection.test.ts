import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { usePlaySelection } from "./use-play-selection";
import type { ViewerSearch } from "./viewer-search";

afterEach(cleanup);

// フックを動かし、住所へ移した問い合わせを順に残す
function renderSelection() {
  const searches: Array<Required<ViewerSearch>> = [];
  const { result } = renderHook(() =>
    usePlaySelection((search) => {
      searches.push(search);
    }),
  );
  return { searches, result };
}

describe("usePlaySelection", () => {
  const cases: Array<{
    name: string;
    picks: Array<{ videoId: string; atMs: number }>;
    wantSearches: Array<Required<ViewerSearch>>;
    wantPlays: number;
  }> = [
    { name: "選ぶ前は0回", picks: [], wantSearches: [], wantPlays: 0 },
    {
      name: "選んだ動画と時刻を住所の問い合わせへ移す",
      picks: [{ videoId: "a", atMs: 134_000 }],
      wantSearches: [{ v: "a", t: 134_000 }],
      wantPlays: 1,
    },
    {
      name: "同じ切り出し点をもう一度選んでも数を増やし、枠を作り直せるようにする",
      picks: [
        { videoId: "a", atMs: 134_000 },
        { videoId: "a", atMs: 134_000 },
      ],
      wantSearches: [
        { v: "a", t: 134_000 },
        { v: "a", t: 134_000 },
      ],
      wantPlays: 2,
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { searches, result } = renderSelection();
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
