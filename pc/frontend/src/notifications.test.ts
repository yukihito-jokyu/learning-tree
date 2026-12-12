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
    {
      name: "スマホが自分を外したら、つないだスマホの一覧を取り直す",
      event: "device_unpaired",
      want: [["device"]],
    },
    { name: "スマホを新しくつないだら、つないだスマホの一覧を取り直す", event: "device_paired", want: [["device"]] },
    { name: "知らない知らせでは何も取り直さない", event: "unknown_event", want: [] },
  ])("$name", ({ event, want }) => {
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries").mockResolvedValue();
    unsubscribe = subscribeNotifications(queryClient);

    emit(event, { device_id: "11111111-1111-4111-8111-111111111111" });

    expect(invalidate.mock.calls.map(([filters]) => filters?.queryKey)).toEqual(want);
  });
});
