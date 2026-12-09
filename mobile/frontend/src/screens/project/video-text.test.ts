import { describe, expect, it } from "vitest";
import { projectMeta, videoBadge, videoMeta } from "./video-text";

describe("videoMeta（動画の一覧の行の補足）", () => {
  const cases: Array<{
    name: string;
    video: { state: string; term: string | null; cutTimeMs: number | null; durationMs: number };
    want: string;
  }> = [
    {
      name: "元の動画は長さだけ",
      video: { state: "ready", term: null, cutTimeMs: null, durationMs: 504_000 },
      want: "8:24",
    },
    {
      name: "派生はどこから来たかと長さ",
      video: { state: "ready", term: "io.Reader", cutTimeMs: 134_000, durationMs: 220_000 },
      want: "「io.Reader」02:14 から · 3:40",
    },
    {
      name: "60分を超える切り出し点も分で数える",
      video: { state: "ready", term: "EOF", cutTimeMs: 3_725_000, durationMs: 60_000 },
      want: "「EOF」62:05 から · 1:00",
    },
    {
      name: "秒の端数は切り捨てる",
      video: { state: "ready", term: null, cutTimeMs: null, durationMs: 59_999 },
      want: "0:59",
    },
    {
      name: "作成中の派生は長さを出さない",
      video: { state: "making", term: "Scanner", cutTimeMs: 130_000, durationMs: 0 },
      want: "「Scanner」02:10 から",
    },
    {
      name: "作成中の元の動画は何も出さない",
      video: { state: "making", term: null, cutTimeMs: null, durationMs: 0 },
      want: "",
    },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(videoMeta(tt.video)).toBe(tt.want);
    });
  }
});

describe("videoBadge（動画の行の札）", () => {
  const cases: Array<{ name: string; video: { state: string; failed: boolean }; want: string | null }> = [
    { name: "完了は札なし", video: { state: "ready", failed: false }, want: null },
    { name: "作成中", video: { state: "making", failed: false }, want: "making" },
    { name: "作成の依頼が失敗した作成中は失敗", video: { state: "making", failed: true }, want: "failed" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(videoBadge(tt.video)).toBe(tt.want);
    });
  }
});

describe("projectMeta（プロジェクトの行の補足）", () => {
  const cases: Array<{ name: string; videoCount: number; want: string }> = [
    { name: "動画の本数", videoCount: 12, want: "動画 12本" },
    { name: "まだ無い", videoCount: 0, want: "動画 0本" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(projectMeta({ videoCount: tt.videoCount })).toBe(tt.want);
    });
  }
});
