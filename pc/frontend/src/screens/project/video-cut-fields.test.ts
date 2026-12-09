import { describe, expect, it } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { cutTimeError, cuttable, formatCutPreview, parentChanged, parseCutInput } from "./video-cut-fields";
import { appError } from "./video-fakes";

// 切り出し元の長さ（3分5秒）
const durationMs = 185_000;

function video(fields: Partial<VideoResponse> = {}): VideoResponse {
  return {
    id: "v1",
    parentVideoId: null,
    cutTimeMs: null,
    term: null,
    title: "第3回 io",
    state: "ready",
    durationMs,
    needsCutCheck: false,
    watched: null,
    failed: false,
    revision: 1,
    collapsed: false,
    startImage: null,
    cutImage: null,
    contentRevision: 1,
    embedUrl: null,
    ...fields,
  };
}

describe("parseCutInput", () => {
  const cases: Array<{ text: string; want: number | null }> = [
    { text: "0:00", want: 0 },
    { text: " 3:04 ", want: 184_000 },
    { text: "12:59", want: 779_000 },
    { text: "3:60", want: null },
    { text: "3:4", want: null },
    { text: "184", want: null },
    { text: "-1:00", want: null },
    { text: "", want: null },
  ];
  it.each(cases)("「$text」は $want", ({ text, want }) => {
    expect(parseCutInput(text)).toBe(want);
  });
});

describe("cutTimeError", () => {
  const cases: Array<{ name: string; text: string; want: string | null }> = [
    { name: "0:00 は通る", text: "0:00", want: null },
    { name: "長さ未満の最後の秒は通る", text: "3:04", want: null },
    {
      name: "長さちょうどは落ち、入れられる範囲を示す",
      text: "3:05",
      want: "0:00〜3:04 の分:秒で入れてください。",
    },
    {
      name: "形が違えば落ちる",
      text: "三分",
      want: "0:00〜3:04 の分:秒で入れてください。",
    },
  ];
  it.each(cases)("$name", ({ text, want }) => {
    expect(cutTimeError(text, durationMs)).toBe(want);
  });
});

describe("formatCutPreview", () => {
  const cases: Array<{ ms: number; want: string }> = [
    { ms: 0, want: "00:00" },
    { ms: 310_999, want: "05:10" },
    { ms: 3_600_000, want: "60:00" },
  ];
  it.each(cases)(
    "中核の {時刻} と同じく、分:秒の2けたずつにして秒より細かい分は切り捨てる（$ms は $want）",
    ({ ms, want }) => {
      expect(formatCutPreview(ms)).toBe(want);
    },
  );
});

describe("cuttable", () => {
  const cases: Array<{ name: string; video: VideoResponse | undefined; want: boolean }> = [
    { name: "完了で長さのある動画は切り出せる", video: video(), want: true },
    { name: "派生からも切り出せる", video: video({ parentVideoId: "v0", cutTimeMs: 1, term: "io" }), want: true },
    { name: "作成中は切り出せない", video: video({ state: "making", durationMs: 0 }), want: false },
    { name: "長さが 0 なら切り出せない", video: video({ durationMs: 0 }), want: false },
    { name: "動画を開いていなければ切り出せない", video: undefined, want: false },
  ];
  it.each(cases)("$name", ({ video: v, want }) => {
    expect(cuttable(v)).toBe(want);
  });
});

describe("parentChanged", () => {
  const cases: Array<{ code: string; want: boolean }> = [
    { code: "STATE_CONFLICT", want: true },
    { code: "VIDEO_NOT_FOUND", want: true },
    { code: "VIDEO_INVALID_TERM", want: false },
    { code: "INTERNAL", want: false },
  ];
  it.each(cases)("$code は $want", ({ code, want }) => {
    expect(parentChanged(appError(code))).toBe(want);
  });
});
