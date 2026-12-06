import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { useLayoutEffect } from "react";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { Dialog } from "@learning-tree/ui/components/dialog";

// jsdom は dialog の showModal と close を持たないので、仕様のフォーカスの動きだけをまねたものを置く。
// showModal は開く前の場所を覚えて最初のボタンへ、close は覚えた場所へフォーカスを戻す。
// 開いた dialog を DOM から外したときは、仕様と同じく何もしない（フォーカスは body へ落ちる）
const openers = new WeakMap<HTMLDialogElement, Element | null>();
// close を呼んだとき、dialog がまだ DOM の中にあったか
const closedWhileConnected: boolean[] = [];

function showModal(this: HTMLDialogElement) {
  openers.set(this, document.activeElement);
  this.setAttribute("open", "");
  this.querySelector("button")?.focus();
}

function close(this: HTMLDialogElement) {
  closedWhileConnected.push(this.isConnected);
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

afterEach(() => {
  cleanup();
  closedWhileConnected.length = 0;
});

type Handlers = { onConfirm: () => void; onCancel: () => void };

function renderDialog(
  props: { open?: boolean; pending?: boolean; confirmDisabled?: boolean; cancelLabel?: string } = {},
) {
  const handlers: Handlers = { onConfirm: vi.fn<() => void>(), onCancel: vi.fn<() => void>() };
  const view = render(
    <Dialog
      open={props.open ?? true}
      title="「線形代数」を削除しますか？"
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={props.pending}
      confirmDisabled={props.confirmDisabled}
      cancelLabel={props.cancelLabel}
      {...handlers}
    >
      元に戻せません。
    </Dialog>,
  );
  return { ...view, handlers };
}

// when が true になった描画の layout effect で、前にある dialog へ close を送る
function CloseArrives({ when }: { when: boolean }) {
  useLayoutEffect(() => {
    if (when) {
      document.querySelector("dialog")?.dispatchEvent(new Event("close"));
    }
  }, [when]);
  return null;
}

describe("Dialog の見た目", () => {
  it("晴天の Dialog の地・角丸・幅・背後で、題を名前に、本文を説明にした alertdialog として開く", () => {
    renderDialog();
    const dialog = screen.getByRole("alertdialog", {
      name: "「線形代数」を削除しますか？",
      description: "元に戻せません。",
    });
    expect(dialog.hasAttribute("open")).toBe(true);
    for (const name of ["bg-card", "rounded-2xl", "max-w-110", "p-6", "z-40", "backdrop:bg-scrim"]) {
      expect(dialog.classList).toContain(name);
    }
    expect(screen.getByText("元に戻せません。").classList).toContain("text-muted-foreground");
  });

  it.each([
    { name: "ボタンは右寄せで、左が「やめる」、右が実行", cancelLabel: undefined, wantCancel: "やめる" },
    { name: "cancelLabel を渡すと、左の文を替える", cancelLabel: "このまま残る", wantCancel: "このまま残る" },
  ])("$name", ({ cancelLabel, wantCancel }) => {
    renderDialog({ cancelLabel });
    const buttons = screen.getAllByRole("button");
    expect(buttons.map((button) => button.textContent)).toStrictEqual([wantCancel, "削除する"]);
    expect(buttons[0]?.parentElement?.classList).toContain("justify-end");
    expect(buttons[1]?.dataset.variant).toBe("destructive");
  });

  it("confirmLabel を渡さないと、実行のボタンを出さずに「やめる」だけにする", () => {
    render(
      <Dialog open title="既定のテンプレートは削除できません" onCancel={vi.fn<() => void>()}>
        先に別のテンプレートを既定にしてください。
      </Dialog>,
    );
    expect(screen.getAllByRole("button").map((button) => button.textContent)).toStrictEqual(["やめる"]);
  });

  it("open が false なら開かない", () => {
    renderDialog({ open: false });
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
});

describe("Dialog の操作", () => {
  it.each([
    { name: "実行を押すと onConfirm を呼ぶ", label: "削除する", want: "onConfirm" as const },
    { name: "「やめる」を押すと onCancel を呼ぶ", label: "やめる", want: "onCancel" as const },
  ])("$name", async ({ label, want }) => {
    const user = userEvent.setup();
    const { handlers } = renderDialog();
    await user.click(screen.getByRole("button", { name: label }));
    expect(handlers[want]).toHaveBeenCalledTimes(1);
  });

  it.each([
    { name: "Esc で onCancel を呼び、閉じるかは使う側に任せる", pending: false, wantCalls: 1 },
    { name: "実行している間は Esc でも閉じない", pending: true, wantCalls: 0 },
  ])("$name", ({ pending, wantCalls }) => {
    const { handlers } = renderDialog({ pending });
    const dialog = screen.getByRole("alertdialog");
    const event = new Event("cancel", { cancelable: true });
    fireEvent(dialog, event);
    expect(event.defaultPrevented).toBe(true);
    expect(handlers.onCancel).toHaveBeenCalledTimes(wantCalls);
    expect(dialog.hasAttribute("open")).toBe(true);
  });

  // Chromium は、間に操作の無い2回目の Esc の cancel を取り消せない形で送り、ブラウザが dialog を閉じて close を送る。
  // 実行している間に cancel が来て、close が届くまでに実行が終わっているかどうかで分ける。cancel と close の両方の呼び出しを数える
  it.each([
    {
      name: "実行が終わってから close が届いたら、onCancel で閉じたことを伝える",
      pendingAtClose: false,
      wantCalls: 1,
      wantOpen: false,
    },
    {
      name: "実行している間にブラウザが閉じたら、開き直して答えの Banner が見えるようにする",
      pendingAtClose: true,
      wantCalls: 0,
      wantOpen: true,
    },
  ])("$name", ({ pendingAtClose, wantCalls, wantOpen }) => {
    const { rerender, handlers } = renderDialog({ pending: true });
    const dialog = screen.getByRole("alertdialog");
    fireEvent(dialog, new Event("cancel", { cancelable: false }));
    dialog.removeAttribute("open");
    rerender(
      <Dialog open title="題" confirmLabel="削除する" pending={pendingAtClose} {...handlers}>
        本文
      </Dialog>,
    );
    fireEvent(dialog, new Event("close"));
    expect(handlers.onCancel).toHaveBeenCalledTimes(wantCalls);
    expect(dialog.hasAttribute("open")).toBe(wantOpen);
  });

  it("close が届いたときにもう開き直していれば onCancel を呼ばない", () => {
    const { handlers } = renderDialog();
    const dialog = screen.getByRole("alertdialog");
    fireEvent(dialog, new Event("close"));
    expect(handlers.onCancel).not.toHaveBeenCalled();
    expect(dialog.hasAttribute("open")).toBe(true);
  });

  // 閉じた後の close の知らせが、開き直して描き終わった後、effect より先に届く場面。後ろの部品の layout effect で送る
  it("閉じてすぐ open を true に戻し、前の close の知らせが後から届いても、開いたままで onCancel を呼ばない", () => {
    const onCancel = vi.fn<() => void>();
    function Reopen({ open, closeArrives }: { open: boolean; closeArrives: boolean }) {
      return (
        <>
          <Dialog open={open} title="題" confirmLabel="削除する" onConfirm={vi.fn<() => void>()} onCancel={onCancel}>
            本文
          </Dialog>
          <CloseArrives when={closeArrives} />
        </>
      );
    }
    const { rerender } = render(<Reopen open closeArrives={false} />);
    rerender(<Reopen open={false} closeArrives={false} />);
    rerender(<Reopen open closeArrives />);
    expect(onCancel).not.toHaveBeenCalled();
    expect(screen.getByRole("alertdialog").hasAttribute("open")).toBe(true);
  });

  it("open を false にして閉じたときの close では onCancel を呼ばない", () => {
    const { rerender, handlers } = renderDialog();
    rerender(
      <Dialog open={false} title="題" confirmLabel="削除する" {...handlers}>
        本文
      </Dialog>,
    );
    fireEvent(screen.getByRole("alertdialog", { hidden: true }), new Event("close"));
    expect(handlers.onCancel).not.toHaveBeenCalled();
  });

  it.each([
    { name: "実行している間は両方のボタンを押せない", pending: true, confirmDisabled: false, want: [true, true] },
    { name: "まだ実行できないときは実行だけを押せない", pending: false, confirmDisabled: true, want: [false, true] },
  ])("$name", ({ pending, confirmDisabled, want }) => {
    renderDialog({ pending, confirmDisabled });
    const disabled = screen.getAllByRole("button").map((button) => button.hasAttribute("disabled"));
    expect(disabled).toStrictEqual(want);
  });

  it("open を false にすると閉じる", () => {
    const { rerender, handlers } = renderDialog();
    rerender(
      <Dialog open={false} title="題" confirmLabel="削除する" {...handlers}>
        本文
      </Dialog>,
    );
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
});

// 開く前の場所（削除のボタン）と、出し入れできる Dialog
function Screen({ dialogShown, open }: { dialogShown: boolean; open: boolean }) {
  return (
    <>
      <button type="button">削除</button>
      {dialogShown ? (
        <Dialog
          open={open}
          title="題"
          confirmLabel="削除する"
          onConfirm={vi.fn<() => void>()}
          onCancel={vi.fn<() => void>()}
        >
          本文
        </Dialog>
      ) : null}
    </>
  );
}

describe("Dialog を閉じた後のフォーカス", () => {
  it.each([
    { name: "open を false にすると、開く前の場所へフォーカスを戻す", next: { dialogShown: true, open: false } },
    {
      name: "開いたまま外しても、DOM から外す前に close を通して、開く前の場所へフォーカスを戻す",
      next: { dialogShown: false, open: true },
    },
  ])("$name", ({ next }) => {
    const { rerender } = render(<Screen dialogShown={false} open={false} />);
    const opener = screen.getByRole("button", { name: "削除" });
    opener.focus();

    rerender(<Screen dialogShown open />);
    expect(document.activeElement?.textContent).toBe("やめる");

    rerender(<Screen {...next} />);
    expect(closedWhileConnected).toStrictEqual([true]);
    expect(document.activeElement).toBe(opener);
  });
});
