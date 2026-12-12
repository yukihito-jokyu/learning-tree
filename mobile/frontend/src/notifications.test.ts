import { QueryClient } from "@tanstack/react-query";
import type { QueryKey } from "@tanstack/react-query";
import { afterEach, describe, expect, it, vi } from "vitest";
import { subscribeNotifications } from "./notifications";

// 中核の知らせを、名前ごとの受け手に渡すだけの Events の差し替え
const handlers = new Map<string, Set<(event: { data: unknown }) => void>>();
vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, handler: (event: { data: unknown }) => void) => {
      const set = handlers.get(name) ?? new Set();
      set.add(handler);
      handlers.set(name, set);
      return () => {
        set.delete(handler);
      };
    },
  },
}));

function emit(name: string, data: unknown = {}): void {
  for (const handler of handlers.get(name) ?? []) {
    handler({ data });
  }
}

let unsubscribe: (() => void) | undefined;
afterEach(() => {
  unsubscribe?.();
  handlers.clear();
});

describe("subscribeNotifications", () => {
  it.each<{ name: string; event: string; want: QueryKey[] }>([
    { name: "作成の結果の知らせが届いたら、作成キューを取り直す", event: "push_received", want: [["request"]] },
    {
      // 宛先を置くときに鍵を断られると、中核は鍵を消すので、つないでいるかも取り直す（#318）
      name: "知らせの許可と宛先を中核が受け終えたら、お知らせの区画とつないでいるかを取り直す",
      event: "notify_changed",
      want: [["device"]],
    },
    { name: "知らない知らせでは何も取り直さない", event: "unknown_event", want: [] },
  ])("$name", ({ event, want }) => {
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries").mockResolvedValue();
    unsubscribe = subscribeNotifications(queryClient);

    emit(event, { kind: "done", title: "二分探索", request_id: "11111111-1111-4111-8111-111111111111" });

    expect(invalidate.mock.calls.map(([filters]) => filters?.queryKey)).toEqual(want);
  });

  it("購読を外したら、知らせが届いても取り直さない", () => {
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries").mockResolvedValue();
    subscribeNotifications(queryClient)();

    emit("push_received");
    emit("notify_changed");

    expect(invalidate).not.toHaveBeenCalled();
  });
});
