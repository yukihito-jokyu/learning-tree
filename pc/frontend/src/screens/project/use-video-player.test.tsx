import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fakeVideoFrame } from "./video-fakes";
import { formatPlayTime, useVideoPlayer, videoSrc } from "./use-video-player";

const videoA = "0f8fad5b-d9cb-469f-a165-70867728950e";
const videoB = "7c9e6679-7425-40de-944b-e07fc1f90ae7";
const startMs = 12_500;
const laterMs = 30_000;
const helloWaitMs = 1000;
const readyWaitMs = 11_000;
const justBefore = 1;
const durationMs = 180_000;

// 再生の枠で開く動画
function target(id: string) {
  return { id, durationMs, contentRevision: 1, embedUrl: null };
}

type Player = { current: ReturnType<typeof useVideoPlayer> };

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  document.body.replaceChildren();
});

// 動画を選び、iframe を渡して読み込み終えたことにする
function openVideo(result: Player, videoId: string, at: number) {
  const fake = fakeVideoFrame();
  act(() => {
    result.current.play(target(videoId), at);
  });
  act(() => {
    result.current.frameRef(fake.frame);
    result.current.onLoad();
  });
  return fake;
}

// 動画を開き、中のつなぎの台本が名乗って再生の部品がそろったことにする
function openReady(result: Player, videoId: string, at: number) {
  const fake = openVideo(result, videoId, at);
  act(() => {
    fake.receive({ type: "motion:hello" });
    fake.receive({ type: "motion:ready" });
  });
  return fake;
}

describe("useVideoPlayer の開くとき", () => {
  it("選ぶ前は何も開かない", () => {
    const { result } = renderHook(() => useVideoPlayer({}));

    expect(result.current.status).toBe("idle");
    expect(result.current.src).toBeUndefined();
  });

  it("選ぶと動画の HTML を開き、中の台本が名乗ったら選んだ時刻から再生を頼む", () => {
    const { result } = renderHook(() => useVideoPlayer({}));

    const fake = openVideo(result, videoA, startMs);
    expect(result.current.status).toBe("loading");
    expect(result.current.src).toBe(videoSrc(videoA));
    expect(fake.sent).toEqual([]);

    act(() => {
      fake.receive({ type: "motion:hello" });
    });
    expect(fake.sent).toEqual([{ type: "motion:start", startMs }]);

    act(() => {
      fake.receive({ type: "motion:ready" });
    });
    expect(result.current.status).toBe("ready");
  });

  const failCases: Array<{ name: string; messages: unknown[]; waitMs: number; wantStatus: string }> = [
    {
      name: "中の台本が1秒名乗らなければ（中核が 404 を返した）読み込めなかったと示す",
      messages: [],
      waitMs: helloWaitMs,
      wantStatus: "failed",
    },
    {
      name: "名乗る前の1秒の間は読み込み中のまま",
      messages: [],
      waitMs: helloWaitMs - justBefore,
      wantStatus: "loading",
    },
    {
      name: "中の台本が再生の部品を見つけられなければ読み込めなかったと示す",
      messages: [{ type: "motion:hello" }, { type: "motion:failed" }],
      waitMs: 0,
      wantStatus: "failed",
    },
    {
      name: "名乗った後に再生の部品がそろわないまま11秒たてば読み込めなかったと示す",
      messages: [{ type: "motion:hello" }],
      waitMs: readyWaitMs,
      wantStatus: "failed",
    },
    {
      name: "そろった後は待ちの時間が過ぎても再生できるまま",
      messages: [{ type: "motion:hello" }, { type: "motion:ready" }],
      waitMs: readyWaitMs,
      wantStatus: "ready",
    },
  ];
  for (const tt of failCases) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVideoPlayer({}));
      const fake = openVideo(result, videoA, 0);

      act(() => {
        for (const message of tt.messages) {
          fake.receive(message);
        }
        vi.advanceTimersByTime(tt.waitMs);
      });

      expect(result.current.status).toBe(tt.wantStatus);
    });
  }
});

describe("useVideoPlayer の再生中", () => {
  it("中の台本が送る位置と再生中かを返す", () => {
    const { result } = renderHook(() => useVideoPlayer({}));
    const fake = openReady(result, videoA, 0);

    act(() => {
      fake.receive({ type: "motion:position", ms: laterMs, playing: true });
    });

    expect(result.current.positionMs).toBe(laterMs);
    expect(result.current.playing).toBe(true);
  });

  it("ほかの window から届いたものと、知らない形のものは受けない", () => {
    const { result } = renderHook(() => useVideoPlayer({}));
    const fake = openReady(result, videoA, 0);

    act(() => {
      globalThis.dispatchEvent(
        new MessageEvent("message", { data: { type: "motion:position", ms: laterMs, playing: true } }),
      );
      fake.receive({ type: "motion:position", ms: "30秒", playing: true });
      fake.receive("motion:failed");
    });

    expect(result.current.positionMs).toBe(0);
    expect(result.current.status).toBe("ready");
  });

  it("一時停止と再生の切り替えを中へ頼む", () => {
    const { result } = renderHook(() => useVideoPlayer({}));
    const fake = openReady(result, videoA, 0);

    act(() => {
      result.current.togglePlay();
    });

    expect(fake.sent.at(-1)).toEqual({ type: "motion:toggle" });
  });

  const againCases: Array<{ name: string; second: string; wantSent: unknown[]; wantStatus: string }> = [
    {
      name: "開いている動画をもう一度選ぶと、読み込み直さずにその時刻へ移す",
      second: videoA,
      wantSent: [
        { type: "motion:start", startMs: 0 },
        { type: "motion:start", startMs: laterMs },
      ],
      wantStatus: "ready",
    },
    {
      name: "別の動画を選ぶと、読み込み直す",
      second: videoB,
      wantSent: [{ type: "motion:start", startMs: 0 }],
      wantStatus: "loading",
    },
  ];
  for (const tt of againCases) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVideoPlayer({}));
      const fake = openReady(result, videoA, 0);
      const firstKey = result.current.frameKey;

      act(() => {
        result.current.play(target(tt.second), laterMs);
      });

      expect(fake.sent).toEqual(tt.wantSent);
      expect(result.current.status).toBe(tt.wantStatus);
      expect(result.current.frameKey === firstKey).toBe(tt.second === videoA);
    });
  }

  it("前の動画の待ちの時間は、別の動画を選んだら効かない", () => {
    const { result } = renderHook(() => useVideoPlayer({}));
    openVideo(result, videoA, 0);

    act(() => {
      result.current.play(target(videoB), 0);
    });
    act(() => {
      vi.advanceTimersByTime(helloWaitMs);
    });

    expect(result.current.status).toBe("loading");
  });
});

describe("useVideoPlayer の位置の値", () => {
  const brokenPositions = [
    { name: "NaN は位置にしない", ms: Number.NaN },
    { name: "負の数は位置にしない", ms: -startMs },
    { name: "Infinity は位置にしない", ms: Number.POSITIVE_INFINITY },
    { name: "-Infinity は位置にしない", ms: Number.NEGATIVE_INFINITY },
  ];
  for (const tt of brokenPositions) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVideoPlayer({}));
      const fake = openReady(result, videoA, 0);

      act(() => {
        fake.receive({ type: "motion:position", ms: laterMs, playing: true });
        fake.receive({ type: "motion:position", ms: tt.ms, playing: false });
      });

      expect(result.current.positionMs).toBe(laterMs);
      expect(result.current.playing).toBe(true);
    });
  }

  it("0 は位置にする", () => {
    const { result } = renderHook(() => useVideoPlayer({}));
    const fake = openReady(result, videoA, 0);

    act(() => {
      fake.receive({ type: "motion:position", ms: laterMs, playing: true });
      fake.receive({ type: "motion:position", ms: 0, playing: false });
    });

    expect(result.current.positionMs).toBe(0);
    expect(result.current.playing).toBe(false);
  });
});

describe("useVideoPlayer の使う側への知らせ", () => {
  it("枠から位置が届くたびに、開いている動画とその長さと位置を知らせる", () => {
    const positions: unknown[] = [];
    const { result } = renderHook(() =>
      useVideoPlayer({
        onPosition: (...args) => {
          positions.push(args);
        },
      }),
    );
    const fake = openReady(result, videoA, 0);

    act(() => {
      fake.receive({ type: "motion:position", ms: laterMs, playing: true });
      fake.receive({ type: "motion:ready" });
      fake.receive({ type: "motion:position", ms: Number.NaN, playing: false });
    });

    expect(positions).toEqual([[videoA, durationMs, laterMs, true]]);
  });

  const leaveCases: Array<{ name: string; next: () => { id: string; at: number } | null; wantLeaves: number }> = [
    { name: "同じ動画の別の時刻へ移る前に知らせる", next: () => ({ id: videoA, at: laterMs }), wantLeaves: 1 },
    {
      name: "別の動画を選ぶ前に知らせる（作り直した枠が外れたときも知らせる）",
      next: () => ({ id: videoB, at: 0 }),
      wantLeaves: 2,
    },
    { name: "枠が外れたら知らせる", next: () => null, wantLeaves: 1 },
  ];
  for (const tt of leaveCases) {
    it(tt.name, () => {
      let leaves = 0;
      const onLeave = () => {
        leaves += 1;
      };
      const { result } = renderHook(() => useVideoPlayer({ onLeave }));
      openReady(result, videoA, 0);
      // 初めに開いたときの知らせは数えない
      leaves = 0;

      const next = tt.next();
      act(() => {
        if (next === null) {
          result.current.frameRef(null);
        } else {
          result.current.play(target(next.id), next.at);
          if (next.id !== videoA) {
            result.current.frameRef(null);
          }
        }
      });

      expect(leaves).toBe(tt.wantLeaves);
    });
  }
});

describe("formatPlayTime", () => {
  const cases: Array<{ name: string; ms: number; want: string }> = [
    { name: "0は 0:00", ms: 0, want: "0:00" },
    { name: "秒は2桁にそろえる", ms: 5999, want: "0:05" },
    { name: "3分5秒は 3:05", ms: 185_000, want: "3:05" },
    { name: "60分を超えても分で数える", ms: 3_725_000, want: "62:05" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(formatPlayTime(tt.ms)).toBe(tt.want);
    });
  }
});
