import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerWatched, appError, queryWrapper, resetFakes, savedRanges } from "./video-fakes";
import { mergeSpans, useWatchedRange } from "./use-watched-range";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  WatchedRangeService: (await import("./video-fakes")).fakeWatchedRangeService,
  VideoService: { List: () => Promise.resolve(null) },
}));

const projectId = "6ba7b810-9dad-41d1-80b4-00c04fd430c8";
const videoA = "0f8fad5b-d9cb-469f-a165-70867728950e";
const videoB = "7c9e6679-7425-40de-944b-e07fc1f90ae7";
const durationMs = 60_000;
const stepMs = 500;

type Hook = { current: ReturnType<typeof useWatchedRange> };
// 届く位置
type Position = { videoId: string; ms: number; playing: boolean };
// 範囲（ミリ秒）
type Span = { startMs: number; endMs: number };

beforeEach(() => {
  resetFakes();
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function renderWatched() {
  const { wrapper } = queryWrapper();
  return renderHook(() => useWatchedRange(projectId), { wrapper }).result;
}

// 位置が0.5秒ごとに届いたことにし、送った保存の答えまで待つ
async function receive(result: Hook, positions: Position[]) {
  await act(async () => {
    for (const { videoId, ms, playing } of positions) {
      vi.advanceTimersByTime(stepMs);
      result.current.observe(videoId, durationMs, ms, playing);
    }
    await vi.advanceTimersByTimeAsync(0);
  });
}

// span の始まりから終わりまで0.5秒ずつ再生した位置
function played(videoId: string, span: Span): Position[] {
  const out: Position[] = [];
  for (let ms = span.startMs; ms <= span.endMs; ms += stepMs) {
    out.push({ videoId, ms, playing: true });
  }
  return out;
}

function stopped(videoId: string, ms: number): Position {
  return { videoId, ms, playing: false };
}

function sent(videoId: string, span: Span) {
  return { projectId, videoId, ...span };
}

function video(fields: Partial<VideoResponse> = {}): VideoResponse {
  return {
    id: videoA,
    parentVideoId: null,
    cutTimeMs: null,
    term: null,
    title: "第1回",
    state: "ready",
    durationMs,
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

const first = { startMs: 10_000, endMs: 12_000 };
const pausedAt = 12_400;
const later = { startMs: 30_000, endMs: 31_000 };
const opening = { startMs: 0, endMs: 1000 };
const nearEnd = { startMs: 59_000, endMs: durationMs };
const fiveSeconds = { startMs: 0, endMs: 6000 };
const fractional = { start: 1000.4, end: 1500.6 };

describe("useWatchedRange の送るとき", () => {
  const cases: Array<{ name: string; positions: Position[]; want: unknown[] }> = [
    {
      name: "一時停止したら、続けて見た範囲を送る",
      positions: [...played(videoA, first), stopped(videoA, pausedAt)],
      want: [sent(videoA, { startMs: first.startMs, endMs: pausedAt })],
    },
    {
      name: "見続けている間は5秒ごとに、そこまでの範囲を送る",
      positions: played(videoA, fiveSeconds),
      want: [sent(videoA, { startMs: 0, endMs: 5000 })],
    },
    {
      name: "別の時刻へ飛んだら（移動）、前の範囲を送り、飛んだ先から数え直す",
      positions: [...played(videoA, opening), ...played(videoA, later), stopped(videoA, later.endMs)],
      want: [sent(videoA, opening), sent(videoA, later)],
    },
    {
      name: "戻ったら（移動）、前の範囲を送る",
      positions: [...played(videoA, later), ...played(videoA, opening), stopped(videoA, opening.endMs)],
      want: [sent(videoA, later), sent(videoA, opening)],
    },
    {
      name: "動画の長さを超える位置は記録に書かない",
      positions: [
        ...played(videoA, nearEnd),
        { videoId: videoA, ms: durationMs + stepMs, playing: true },
        stopped(videoA, durationMs),
      ],
      want: [sent(videoA, nearEnd)],
    },
    {
      name: "NaN・負の数・Infinity・大きすぎる値は記録に書かない",
      positions: [
        { videoId: videoA, ms: opening.startMs, playing: true },
        { videoId: videoA, ms: Number.NaN, playing: true },
        { videoId: videoA, ms: -stepMs, playing: true },
        { videoId: videoA, ms: Number.POSITIVE_INFINITY, playing: true },
        { videoId: videoA, ms: Number.MAX_VALUE, playing: true },
        stopped(videoA, opening.endMs),
      ],
      want: [sent(videoA, opening)],
    },
    {
      name: "整数でない位置はミリ秒に丸める",
      positions: [{ videoId: videoA, ms: fractional.start, playing: true }, stopped(videoA, fractional.end)],
      want: [sent(videoA, { startMs: 1000, endMs: 1501 })],
    },
    {
      name: "止まったまま届いた位置は範囲にしない",
      positions: [stopped(videoA, opening.endMs), stopped(videoA, opening.endMs)],
      want: [],
    },
    {
      name: "別の動画に移ったら、前の動画の範囲をその動画で送る",
      positions: [...played(videoA, opening), ...played(videoB, opening), stopped(videoB, opening.endMs)],
      want: [sent(videoA, opening), sent(videoB, opening)],
    },
  ];
  for (const tt of cases) {
    it(tt.name, async () => {
      const result = renderWatched();

      await receive(result, tt.positions);

      expect(savedRanges).toEqual(tt.want);
    });
  }

  it("閉じるときに、今見ている範囲を送る", async () => {
    const result = renderWatched();
    await receive(result, played(videoA, opening));

    await act(async () => {
      result.current.leave();
      await vi.advanceTimersByTimeAsync(0);
    });

    expect(savedRanges).toEqual([sent(videoA, opening)]);
  });

  it("送れなかった範囲は残し、次に送るときにまとめて送り直す", async () => {
    const result = renderWatched();
    const next = { startMs: opening.endMs, endMs: 2000 };
    answerWatched(appError("SAVE_FAILED"));
    await receive(result, [...played(videoA, opening), stopped(videoA, opening.endMs)]);

    answerWatched(null);
    await receive(result, [...played(videoA, next), stopped(videoA, next.endMs)]);

    expect(savedRanges).toEqual([sent(videoA, opening), sent(videoA, { startMs: opening.startMs, endMs: next.endMs })]);
  });
});

describe("useWatchedRange の帯に見せる範囲", () => {
  it("保存した範囲に、この画面で見た範囲（今見ている範囲を含む）を足してまとめる", async () => {
    const result = renderWatched();

    const watching = { startMs: 20_000, endMs: 21_000 };
    const start = { startMs: 0, endMs: 5000 };
    const after = { startMs: 21_000, endMs: 25_000 };
    await receive(result, played(videoA, watching));

    expect(result.current.watchedOf(video({ watched: [start, after] }))).toEqual([
      start,
      { startMs: watching.startMs, endMs: after.endMs },
    ]);
    expect(result.current.watchedOf(video({ id: videoB }))).toEqual([]);
  });
});

describe("mergeSpans", () => {
  const cases: Array<{ name: string; spans: Array<{ startMs: number; endMs: number }>; want: unknown[] }> = [
    { name: "無ければ空", spans: [], want: [] },
    {
      name: "始まりの順に並べ、重なりと隣り合うものをまとめる",
      spans: [
        { startMs: 30, endMs: 40 },
        { startMs: 0, endMs: 10 },
        { startMs: 10, endMs: 20 },
        { startMs: 15, endMs: 18 },
      ],
      want: [
        { startMs: 0, endMs: 20 },
        { startMs: 30, endMs: 40 },
      ],
    },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(mergeSpans(tt.spans)).toEqual(tt.want);
    });
  }
});
