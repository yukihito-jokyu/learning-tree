import { describe, expect, it } from "vitest";
import { formatDate, formatDateWithYear, formatTime } from "@learning-tree/ui/lib/format";

describe("日付と時刻の形", () => {
  // 端末の時間帯で出すので、時間帯を付けない（端末の時間帯で読む）日時からミリ秒を作る
  const ms = new Date("2026-11-14T18:30:00").getTime();
  const morning = new Date("2026-11-14T09:05:00").getTime();

  it.each([
    { name: "日付は「11月14日(土)」", got: formatDate(ms), want: "11月14日(土)" },
    { name: "年の要る日付は「2026年11月14日(土)」", got: formatDateWithYear(ms), want: "2026年11月14日(土)" },
    { name: "時刻は24時間制の「18:30」", got: formatTime(ms), want: "18:30" },
    { name: "時の1桁には0を付けない", got: formatTime(morning), want: "9:05" },
  ])("$name", ({ got, want }) => {
    expect(got).toBe(want);
  });
});
