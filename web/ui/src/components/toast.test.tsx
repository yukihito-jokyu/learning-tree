import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { toast } from "sonner";
import { showToast, Toast } from "@learning-tree/ui/components/toast";

// sonner は消すと決めてから、消える動きのぶん待って要素を外す
const unmountMs = 200;
const toastMs = 4000;
const toastWithActionMs = 6000;
const justBeforeMs = 100;

function advance(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

beforeEach(() => {
  vi.useFakeTimers();
});

// sonner は知らせを部品の外に持つので、次のテストへ残さないよう消してから外す
afterEach(() => {
  act(() => {
    toast.dismiss();
  });
  advance(unmountMs);
  cleanup();
  vi.useRealTimers();
});

describe("Toast の見た目", () => {
  // flow:#109/E12
  it("下の中央に、幅 480px・角丸 rounded-lg・地 bg-foreground・文字 text-background・完了の印 text-toast-mark で出る", () => {
    const { container } = render(<Toast />);
    act(() => {
      showToast({ message: "保存しました" });
    });
    // sonner は知らせを次の時計の進みで画面に反映する
    advance(0);
    const message = screen.getByText("保存しました");
    const toastElement = message.closest("[data-sonner-toast]");
    for (const name of ["bg-foreground", "text-background", "rounded-lg", "min-h-14"]) {
      expect(toastElement?.classList).toContain(name);
    }
    const icon = toastElement?.querySelector("[data-icon]");
    expect(icon?.classList).toContain("text-toast-mark");
    expect(icon?.querySelector("svg")).not.toBeNull();
    const toaster = container.ownerDocument.querySelector("[data-sonner-toaster]");
    expect(toaster instanceof HTMLElement ? toaster.dataset.xPosition : undefined).toBe("center");
    expect(toaster instanceof HTMLElement ? toaster.dataset.yPosition : undefined).toBe("bottom");
    expect(toaster?.classList).toContain("z-50!");
    expect(toaster instanceof HTMLElement ? toaster.style.getPropertyValue("--width") : undefined).toBe("480px");
  });

  it.each([
    { name: "操作が無ければ右端に「閉じる」を出し、押すと消える", action: undefined, label: "閉じる" },
    {
      name: "操作があれば「閉じる」の代わりに操作を出す",
      action: { label: "元に戻す", onClick: vi.fn<() => void>() },
      label: "元に戻す",
    },
  ])("$name", ({ action, label }) => {
    render(<Toast />);
    act(() => {
      showToast({ message: "削除しました", action });
    });
    advance(0);
    const buttons = screen.getAllByRole("button");
    expect(buttons.map((button) => button.textContent)).toStrictEqual([label]);
    act(() => {
      buttons[0]?.click();
    });
    advance(unmountMs);
    expect(screen.queryByText("削除しました")).toBeNull();
  });

  // #265。本文とボタンは1行の flex に並ぶので、ボタンが縮まず折れないことを、縮まない印と折り返さない印で確かめる
  it.each([
    { name: "本文が長くても「閉じる」は縮まず1行のまま", action: undefined },
    {
      name: "本文が長くても操作のボタンは縮まず1行のまま",
      action: { label: "元に戻す", onClick: vi.fn<() => void>() },
    },
  ])("$name", ({ action }) => {
    render(<Toast />);
    act(() => {
      showToast({
        message: "「とても長い名前のプロジェクト」を削除しています。YouTube の動画を非公開にし終えたら消えます",
        action,
      });
    });
    advance(0);
    const [button] = screen.getAllByRole("button");
    for (const name of ["shrink-0", "whitespace-nowrap"]) {
      expect(button?.classList).toContain(name);
    }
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
