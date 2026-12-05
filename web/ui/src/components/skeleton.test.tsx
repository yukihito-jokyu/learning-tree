import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Skeleton } from "@learning-tree/ui/components/skeleton";

const justBeforeMs = 299;
const showDelayMs = 300;

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("Skeleton", () => {
  it.each([
    // flow:#109/E9
    { name: "0.3秒たつ前はまだ見えない", elapsedMs: justBeforeMs, wantVisible: false },
    // flow:#109/E10
    { name: "0.3秒たったあとは見えて明滅する", elapsedMs: showDelayMs, wantVisible: true },
  ])("$name", ({ elapsedMs, wantVisible }) => {
    const { container } = render(<Skeleton className="h-6 w-40" />);
    act(() => {
      vi.advanceTimersByTime(elapsedMs);
    });
    const skeleton = container.querySelector("[data-slot=skeleton]");
    expect(skeleton?.classList.contains("invisible")).toBe(!wantVisible);
    expect(skeleton?.classList).toContain("bg-muted");
    expect(skeleton?.classList).toContain("animate-pulse");
  });
});
