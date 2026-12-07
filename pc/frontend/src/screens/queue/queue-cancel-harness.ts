import { createElement } from "react";
import { useQuery } from "@tanstack/react-query";
import { act, render, waitFor } from "@testing-library/react";
import { expect } from "vitest";
import { requestListQueryOptions } from "../../queries/request";
import { QueueContent } from "./queue-content";
import { queryWrapper, queuedRequest } from "./queue-fakes";
import { detailTitleId, screenTitleId } from "./use-queue-cancel";

// use-queue-cancel.test.tsx と use-queue-cancel-notice.test.tsx で使う、本物の作成キューの中身を動かす台。
// bindings と showToast の差し替え（vi.mock）はテストのファイルが置く

// jsdom は dialog の showModal と close を持たないので、仕様のフォーカスの動きだけをまねる（web/ui の dialog.test.tsx と同じ）。
// showModal は開く前の場所を覚えて最初のボタン（やめる）へ、close は覚えた場所が残っていればそこへフォーカスを戻す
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

// 仕様のフォーカスの動きだけをまねた showModal と close を、dialog に入れる（テストの beforeAll で呼ぶ）
export function installDialog() {
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = close;
}

const settle = () =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, 0);
  });

export const step = async (run: () => void) => {
  await act(async () => {
    run();
    await settle();
    await settle();
  });
};

// 台の依頼の id から題を引く
const titles: Record<string, string> = { f: "固有値", w: "行列", r: "内積", x: "行列" };
const titleOf = (id: string) => titles[id] ?? id;

// 画面と同じく一覧を読み、見出しと作成キューの中身を置く台（台のファイルを .ts にし、部品だけを書き出すファイルの決まりから外す）
function Harness() {
  const { data } = useQuery(requestListQueryOptions());
  return createElement(
    "div",
    null,
    createElement("h1", { id: screenTitleId, tabIndex: -1 }, "作成キュー"),
    data === undefined ? null : createElement(QueueContent, { requests: data }),
  );
}

// 台を描き、selectedId を渡すとその行を押して選ぶ。
// 渡さなければ画面と同じく先頭の行が選ばれ、読み直しで並びが替わると右の枠も先頭の行に替わる
export async function renderCancel(selectedId?: string) {
  render(createElement(Harness), { wrapper: queryWrapper().wrapper });
  await waitFor(() => {
    expect(document.querySelector("aside h2")).not.toBeNull();
  });
  if (selectedId !== undefined) {
    await step(() => {
      [...document.querySelectorAll("tbody tr")]
        .find((tr) => tr.textContent.includes(titleOf(selectedId)))
        ?.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
  }
}

export function button(name: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll("button")].find((b) => b.textContent === name);
}

// ブラウザと同じく、押したボタンにフォーカスを置いてから押す
export function press(name: string) {
  const target = button(name);
  target?.focus();
  target?.click();
}

export const dialogOpen = () => document.querySelector("dialog")?.hasAttribute("open") === true;

// フォーカスの行き先。見出しは id、ボタンは見える文、誤りの文は Banner の題、どこにも無ければ body
export function focusName(): string {
  const focused = document.activeElement;
  if (focused === null || focused === document.body) {
    return "body";
  }
  if (focused.id === screenTitleId || focused.id === detailTitleId) {
    return focused.id;
  }
  return focused.tagName === "BUTTON" ? (focused.textContent ?? "") : "誤り";
}

export const failedRequest = queuedRequest({ id: "f", title: "固有値", state: "failed", errorSummary: "止まった" });
export const waitingRequest = queuedRequest({ id: "w", title: "行列", state: "waiting", queuePosition: 2 });
export const runningRequest = queuedRequest({ id: "r", title: "内積", state: "running", queuePosition: 1 });
