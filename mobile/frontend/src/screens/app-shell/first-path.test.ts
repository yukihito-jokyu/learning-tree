import { beforeEach, describe, expect, it, vi } from "vitest";
import { firstPath } from "./first-path";

// DeviceService.Get の答え。Error なら失敗として返す
let deviceAnswer: unknown = null;

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", () => ({
  DeviceService: {
    Get: () => (deviceAnswer instanceof Error ? Promise.reject(deviceAnswer) : Promise.resolve(deviceAnswer)),
  },
}));

beforeEach(() => {
  deviceAnswer = null;
});

describe("firstPath（最初に開く画面）", () => {
  it.each([
    { name: "つないでいればプロジェクトの一覧", answer: { paired: true }, want: "/projects" },
    { name: "まだつないでいなければ設定", answer: { paired: false }, want: "/settings" },
    { name: "答えが無ければ設定", answer: null, want: "/settings" },
    {
      name: "端末の保管を読めなければ設定",
      answer: new Error("INTERNAL", { cause: { code: "INTERNAL" } }),
      want: "/settings",
    },
  ])("$name", async ({ answer, want }) => {
    deviceAnswer = answer;
    expect(await firstPath()).toBe(want);
  });
});
