import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { showToast, Toast } from "@learning-tree/ui/components/toast";

// sonner は消すと決めてから、消える動きのぶん待って要素を外す
const unmountMs = 200;
const toastMs = 4000;
const toastWithActionMs = 6000;
const justBeforeMs = 100;

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function advance(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

describe("Toast の見た目", () => {
  // flow:#109/E12
  it("右下に、地 bg-foreground・文字 text-background・完了の印 text-toast-mark で出る", () => {
    const { container } = render(<Toast />);
    act(() => {
      showToast({ message: "保存しました" });
    });
    // sonner は知らせを次の時計の進みで画面に反映する
    advance(0);
    const message = screen.getByText("保存しました");
    const toast = message.closest("[data-sonner-toast]");
    for (const name of ["bg-foreground", "text-background"]) {
      expect(toast?.classList).toContain(name);
    }
    const icon = toast?.querySelector("[data-icon]");
    expect(icon?.classList).toContain("text-toast-mark");
    expect(icon?.querySelector("svg")).not.toBeNull();
    const toaster = container.ownerDocument.querySelector("[data-sonner-toaster]");
    expect(toaster instanceof HTMLElement ? toaster.dataset.xPosition : undefined).toBe("right");
    expect(toaster instanceof HTMLElement ? toaster.dataset.yPosition : undefined).toBe("bottom");
    expect(toaster?.classList).toContain("z-50!");
  });
});

describe("Toast の消えるまで", () => {
  it.each([
    // flow:#109/E13
    { name: "操作なしは4秒で消える", action: null, durationMs: toastMs },
    // flow:#109/E13
    {
      name: "操作付きは6秒で消える",
      action: { label: "元に戻す", onClick: vi.fn<() => void>() },
      durationMs: toastWithActionMs,
    },
  ])("$name", ({ action, durationMs }) => {
    render(<Toast />);
    act(() => {
      showToast(action === null ? { message: "削除しました" } : { message: "削除しました", action });
    });
    advance(durationMs - justBeforeMs);
    expect(screen.queryByText("削除しました")).not.toBeNull();
    advance(justBeforeMs + unmountMs);
    expect(screen.queryByText("削除しました")).toBeNull();
  });
});
