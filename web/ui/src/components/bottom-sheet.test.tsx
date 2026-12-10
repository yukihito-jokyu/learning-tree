import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { Badge } from "@learning-tree/ui/components/badge";
import { BottomSheet } from "@learning-tree/ui/components/bottom-sheet";

// jsdom は dialog の showModal と close を持たないので、開け閉めの属性とフォーカスの戻りだけをまねたものを置く
const openers = new WeakMap<HTMLDialogElement, Element | null>();

function showModal(this: HTMLDialogElement) {
  openers.set(this, document.activeElement);
  this.setAttribute("open", "");
  this.querySelector("button")?.focus();
}

function close(this: HTMLDialogElement) {
  this.removeAttribute("open");
  const opener = openers.get(this);
  if (opener instanceof HTMLElement && opener.isConnected) {
    opener.focus();
  }
}

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = close;
});

afterEach(cleanup);

function renderSheet(props: { open?: boolean; closeDisabled?: boolean } = {}) {
  const onClose = vi.fn<() => void>();
  render(
    <BottomSheet
      open={props.open ?? true}
      title="io.Copyのしくみ"
      badge={<Badge kind="destructive">失敗</Badge>}
      closeDisabled={props.closeDisabled}
      onClose={onClose}
    >
      <button type="button">もう一度試す</button>
    </BottomSheet>,
  );
  return { onClose };
}

describe("BottomSheet の見た目", () => {
  it("題を名前にした dialog として、下に上だけ角丸の地で開き、取っ手・札・題・中身の順に並べる", () => {
    renderSheet();
    const sheet = screen.getByRole("dialog", { name: "io.Copyのしくみ" });
    expect(sheet.hasAttribute("open")).toBe(true);
    for (const name of ["bg-card", "rounded-t-2xl", "backdrop:bg-scrim", "z-40", "mt-auto", "mb-0", "w-full"]) {
      expect(sheet.classList).toContain(name);
    }
    expect(sheet.textContent).toBe("失敗io.Copyのしくみもう一度試す");
    expect(sheet.querySelector("[data-slot=bottom-sheet-handle]")?.getAttribute("aria-hidden")).toBe("true");
  });

  it("open が false なら開かない", () => {
    renderSheet({ open: false });
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("BottomSheet の操作", () => {
  it.each([
    { name: "Esc で onClose を呼び、閉じるかは使う側に任せる", closeDisabled: false, wantCalls: 1 },
    { name: "closeDisabled の間は Esc でも閉じない", closeDisabled: true, wantCalls: 0 },
  ])("$name", ({ closeDisabled, wantCalls }) => {
    const { onClose } = renderSheet({ closeDisabled });
    const sheet = screen.getByRole("dialog");
    const event = new Event("cancel", { cancelable: true });
    fireEvent(sheet, event);
    expect(event.defaultPrevented).toBe(true);
    expect(onClose).toHaveBeenCalledTimes(wantCalls);
  });

  it("ブラウザが閉じたら（2回目の Esc など）onClose で閉じたことを伝える", () => {
    const { onClose } = renderSheet();
    const sheet = screen.getByRole("dialog");
    sheet.removeAttribute("open");
    fireEvent(sheet, new Event("close"));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
