import { beforeEach, describe, expect, it, vi } from "vitest";
import { recordProjectOpened } from "./project";

const opened: unknown[] = [];
let openError: Error | null = null;

vi.mock("../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  ProjectService: {
    Open: (request: unknown) => {
      opened.push(request);
      return openError === null ? Promise.resolve() : Promise.reject(openError);
    },
  },
}));

beforeEach(() => {
  opened.length = 0;
  openError = null;
});

describe("recordProjectOpened", () => {
  it.each([
    { name: "開いたプロジェクトの ID を送る", error: null },
    { name: "記録できなくても失敗を投げない", error: new Error("SAVE_FAILED") },
  ])("$name", async ({ error }) => {
    openError = error;
    await expect(recordProjectOpened("p1")).resolves.toBeUndefined();
    expect(opened).toEqual([{ projectId: "p1" }]);
  });
});
