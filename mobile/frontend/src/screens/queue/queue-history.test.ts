import { createHashHistory } from "@tanstack/react-router";
import type { RouterHistory } from "@tanstack/react-router";
import { afterEach, describe, expect, it } from "vitest";
import { needsQueueBelow, stackQueueBelowSheet } from "./queue-history";

const requestId = "0b5a3f4e-8a51-4f7e-9a49-6c1f2f0d8e11";

describe("needsQueueBelow", () => {
  it.each<{ name: string; path: string; search: string; firstEntry: boolean; want: boolean }>([
    {
      name: "知らせで起こして依頼の枠から始まったら、一覧を下に積む",
      path: "/queue",
      search: `?requestId=${requestId}`,
      firstEntry: true,
      want: true,
    },
    {
      name: "完了の知らせでキューの一覧から始まったら、積まない",
      path: "/queue",
      search: "",
      firstEntry: true,
      want: false,
    },
    { name: "ふだんの起動（最初の住所）では積まない", path: "/", search: "", firstEntry: true, want: false },
    {
      name: "ほかの画面の検索の値に requestId があっても積まない",
      path: "/projects",
      search: `?requestId=${requestId}`,
      firstEntry: true,
      want: false,
    },
    {
      name: "履歴の状態がもうある項目（開いている間に押した）では積まない",
      path: "/queue",
      search: `?requestId=${requestId}`,
      firstEntry: false,
      want: false,
    },
  ])("$name", ({ path, search, firstEntry, want }) => {
    expect(needsQueueBelow(path, search, firstEntry)).toBe(want);
  });
});

// jsdom の本物の履歴の上で、知らせで起こしたときの住所から始める
function start(hash: string): { firstEntry: boolean; length: number } {
  globalThis.history.replaceState(null, "", `/${hash}`);
  return { firstEntry: globalThis.history.state === null, length: globalThis.history.length };
}

describe("stackQueueBelowSheet", () => {
  let history: RouterHistory | undefined;
  afterEach(() => {
    history?.destroy();
    history = undefined;
  });

  it("依頼の枠の下にキューの一覧を積み、戻るで一覧に戻る", async () => {
    const before = start(`#/queue?requestId=${requestId}`);
    history = createHashHistory();
    stackQueueBelowSheet(history, before.firstEntry);

    expect(globalThis.location.hash).toBe(`#/queue?requestId=${requestId}`);
    expect(globalThis.history.length).toBe(before.length + 1);
    expect(history.canGoBack()).toBe(true);

    const popped = new Promise((resolve) => {
      globalThis.addEventListener("popstate", resolve, { once: true });
    });
    history.back();
    await popped;
    expect(globalThis.location.hash).toBe("#/queue");
  });

  it("キューの一覧から始まったら、履歴を変えない", () => {
    const before = start("#/queue");
    history = createHashHistory();
    stackQueueBelowSheet(history, before.firstEntry);

    expect(globalThis.location.hash).toBe("#/queue");
    expect(globalThis.history.length).toBe(before.length);
    expect(history.canGoBack()).toBe(false);
  });
});
