import { useEffect, useRef } from "react";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";

// jsdom は dialog の showModal と close を持たないので、仕様のフォーカスの動きだけをまねたものを置く。
// showModal は開く前の場所を覚えて最初のボタンへ、close は覚えた場所へフォーカスを戻す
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

type Props = { open?: boolean; closeDisabled?: boolean; closeButton?: boolean; description?: string };

function renderDialog(props: Props = {}) {
  const onClose = vi.fn<() => void>();
  const view = render(
    <FormDialog
      open={props.open ?? true}
      title="新しいプロジェクト"
      description={props.description}
      closeButton={props.closeButton}
      closeDisabled={props.closeDisabled}
      onClose={onClose}
      className="max-w-140"
    >
      <input aria-label="名前" />
    </FormDialog>,
  );
  return { ...view, onClose };
}

describe("FormDialog の見た目", () => {
  it("晴天の Dialog と同じ地・角丸・背後で、題を名前に、説明を説明にした dialog として開く", () => {
    renderDialog({ description: "作ったら、そのままマップを開きます。" });
    const dialog = screen.getByRole("dialog", {
      name: "新しいプロジェクト",
      description: "作ったら、そのままマップを開きます。",
    });
    expect(dialog.hasAttribute("open")).toBe(true);
    for (const name of ["bg-card", "rounded-2xl", "p-6", "z-40", "backdrop:bg-scrim", "max-w-140"]) {
      expect(dialog.classList).toContain(name);
    }
  });

  it.each([
    { name: "説明が無ければ説明を結ばない", closeButton: false, wantClose: false },
    { name: "closeButton なら右上に「閉じる」を出す", closeButton: true, wantClose: true },
  ])("$name", ({ closeButton, wantClose }) => {
    renderDialog({ closeButton });
    expect(screen.getByRole("dialog").hasAttribute("aria-describedby")).toBe(false);
    expect(screen.queryByRole("button", { name: "閉じる" }) !== null).toBe(wantClose);
  });

  it("open が false なら開かない", () => {
    renderDialog({ open: false });
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("FormDialog の操作", () => {
  it.each([
    { name: "Esc で onClose を呼び、閉じるかは使う側に任せる", closeDisabled: false, wantCalls: 1 },
    { name: "closeDisabled の間は Esc でも閉じない", closeDisabled: true, wantCalls: 0 },
  ])("$name", ({ closeDisabled, wantCalls }) => {
    const { onClose } = renderDialog({ closeDisabled });
    const dialog = screen.getByRole("dialog");
    const event = new Event("cancel", { cancelable: true });
    fireEvent(dialog, event);
    expect(event.defaultPrevented).toBe(true);
    expect(onClose).toHaveBeenCalledTimes(wantCalls);
    expect(dialog.hasAttribute("open")).toBe(true);
  });

  // Chromium は、間に操作の無い2回目の Esc の cancel を取り消せない形で送り、ブラウザが dialog を閉じて close を送る
  it.each([
    {
      name: "送っていないときにブラウザが閉じたら、onClose で閉じたことを伝える",
      closeDisabled: false,
      wantCalls: 1,
      wantOpen: false,
    },
    {
      name: "送っている間にブラウザが閉じたら、開き直して答えの Banner が見えるようにする",
      closeDisabled: true,
      wantCalls: 0,
      wantOpen: true,
    },
  ])("$name", ({ closeDisabled, wantCalls, wantOpen }) => {
    const { onClose } = renderDialog({ closeDisabled });
    const dialog = screen.getByRole("dialog");
    fireEvent(dialog, new Event("cancel", { cancelable: false }));
    dialog.removeAttribute("open");
    onClose.mockClear();
    fireEvent(dialog, new Event("close"));
    expect(onClose).toHaveBeenCalledTimes(wantCalls);
    expect(dialog.hasAttribute("open")).toBe(wantOpen);
  });

  it("close が届いたときにもう開き直していれば onClose を呼ばない", () => {
    const { onClose } = renderDialog();
    const dialog = screen.getByRole("dialog");
    fireEvent(dialog, new Event("close"));
    expect(onClose).not.toHaveBeenCalled();
    expect(dialog.hasAttribute("open")).toBe(true);
  });

  it("open を false にして閉じたときの close では onClose を呼ばない", () => {
    const { rerender, onClose } = renderDialog();
    rerender(
      <FormDialog open={false} title="新しいプロジェクト" onClose={onClose}>
        <input aria-label="名前" />
      </FormDialog>,
    );
    fireEvent(screen.getByRole("dialog", { hidden: true }), new Event("close"));
    expect(onClose).not.toHaveBeenCalled();
  });

  it.each([
    { name: "「閉じる」を押すと onClose を呼ぶ", closeDisabled: false, wantCalls: 1 },
    { name: "closeDisabled の間は「閉じる」を押せない", closeDisabled: true, wantCalls: 0 },
  ])("$name", async ({ closeDisabled, wantCalls }) => {
    const user = userEvent.setup();
    const { onClose } = renderDialog({ closeButton: true, closeDisabled });
    await user.click(screen.getByRole("button", { name: "閉じる" }));
    expect(onClose).toHaveBeenCalledTimes(wantCalls);
  });
});

// 開いたら自分の effect で名前の欄へフォーカスを移す中身
function NameField() {
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    ref.current?.focus();
  }, []);
  return <input ref={ref} aria-label="名前" />;
}

function Screen({ dialogShown, open }: { dialogShown: boolean; open: boolean }) {
  return (
    <>
      <button type="button">プロジェクトを作る</button>
      {dialogShown ? (
        <FormDialog open={open} title="題" closeButton onClose={vi.fn<() => void>()}>
          <NameField />
        </FormDialog>
      ) : null}
    </>
  );
}

describe("FormDialog のフォーカス", () => {
  it.each([
    { name: "open を false にすると、開く前の場所へフォーカスを戻す", next: { dialogShown: true, open: false } },
    { name: "開いたまま外しても、開く前の場所へフォーカスを戻す", next: { dialogShown: false, open: true } },
  ])("開くと中の欄が移したフォーカスが残り、$name", ({ next }) => {
    const { rerender } = render(<Screen dialogShown={false} open={false} />);
    const opener = screen.getByRole("button", { name: "プロジェクトを作る" });
    opener.focus();

    rerender(<Screen dialogShown open />);
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "名前" }));

    rerender(<Screen {...next} />);
    expect(document.activeElement).toBe(opener);
  });
});
