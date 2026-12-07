import { useQuery } from "@tanstack/react-query";
import { act, cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { requestListQueryOptions } from "../../queries/request";
import { QueueContent } from "./queue-content";
import {
  answerCancel,
  answerList,
  appError,
  cancelCalls,
  queryWrapper,
  queuedRequest,
  resetFakes,
  shownToasts,
} from "./queue-fakes";
import { detailTitleId, screenTitleId } from "./use-queue-cancel";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => {
  const fakes = await import("./queue-fakes");
  return {
    RequestService: fakes.fakeRequestService,
    AgentConnectionService: fakes.fakeAgentConnectionService,
    RequestLogService: fakes.fakeRequestLogService,
  };
});
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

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

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = close;
});

beforeEach(resetFakes);
afterEach(cleanup);

const settle = () =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, 0);
  });

const step = async (run: () => void) => {
  await act(async () => {
    run();
    await settle();
    await settle();
  });
};

// 台の依頼の id から題を引く
const titles: Record<string, string> = { f: "固有値", w: "行列", r: "内積", x: "行列" };
const titleOf = (id: string) => titles[id] ?? id;

// 画面と同じく一覧を読み、見出しと作成キューの中身を置く台
function Harness() {
  const { data } = useQuery(requestListQueryOptions());
  return (
    <div>
      <h1 id={screenTitleId} tabIndex={-1}>
        作成キュー
      </h1>
      {data === undefined ? null : <QueueContent requests={data} />}
    </div>
  );
}

// 台を描き、selectedId を渡すとその行を押して選ぶ。
// 渡さなければ画面と同じく先頭の行が選ばれ、読み直しで並びが替わると右の枠も先頭の行に替わる
async function renderCancel(selectedId?: string) {
  render(<Harness />, { wrapper: queryWrapper().wrapper });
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

function button(name: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll("button")].find((b) => b.textContent === name);
}

// ブラウザと同じく、押したボタンにフォーカスを置いてから押す
function press(name: string) {
  const target = button(name);
  target?.focus();
  target?.click();
}

const dialogOpen = () => document.querySelector("dialog")?.hasAttribute("open") === true;

// フォーカスの行き先。見出しは id、ボタンは見える文、誤りの文は Banner の題、どこにも無ければ body
function focusName(): string {
  const focused = document.activeElement;
  if (focused === null || focused === document.body) {
    return "body";
  }
  if (focused.id === screenTitleId || focused.id === detailTitleId) {
    return focused.id;
  }
  return focused.tagName === "BUTTON" ? (focused.textContent ?? "") : "誤り";
}

const failedRequest = queuedRequest({ id: "f", title: "固有値", state: "failed", errorSummary: "止まった" });
const waitingRequest = queuedRequest({ id: "w", title: "行列", state: "waiting", queuePosition: 2 });
const runningRequest = queuedRequest({ id: "r", title: "内積", state: "running", queuePosition: 1 });

describe("QueueCancel の出し方", () => {
  // 待ち・作成中・失敗にだけ出す（設計書の「waiting・running・failed・cancelingで許可する」。取り消し中は止まるのを待つだけ）
  const cases: Array<{ name: string; state: string; want: boolean }> = [
    { name: "待ちには出す", state: "waiting", want: true },
    { name: "作成中には出す", state: "running", want: true },
    { name: "失敗には出す", state: "failed", want: true },
    { name: "取り消し中には出さない", state: "canceling", want: false },
    { name: "完了には出さない", state: "done", want: false },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([queuedRequest({ id: "x", title: "行列", state: tt.state })]);
      await renderCancel("x");

      expect(button("依頼を取り消す") !== undefined).toBe(tt.want);
    });
  }
});

describe("QueueCancel の確かめ", () => {
  const cases: Array<{ name: string; request: RequestResponse; wantBody: string }> = [
    {
      name: "作成中は、作りかけの場面が消えて元に戻せないことを示す",
      request: runningRequest,
      wantBody: "作りかけの場面は消えます。元に戻せません。",
    },
    {
      name: "待ちは、キューから外れて元に戻せないことを示す",
      request: waitingRequest,
      wantBody: "キューから外します。元に戻せません。",
    },
    {
      name: "失敗も、キューから外れて元に戻せないことを示す",
      request: failedRequest,
      wantBody: "キューから外します。元に戻せません。",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([tt.request]);
      await renderCancel(tt.request.id);

      await step(() => {
        press("依頼を取り消す");
      });

      const dialog = document.querySelector("dialog");
      expect(dialogOpen()).toBe(true);
      expect(dialog?.querySelector("h2")?.textContent).toBe(`「${tt.request.title}」の依頼を取り消しますか`);
      expect(dialog?.textContent).toContain(tt.wantBody);
      // 「取り消す」ではなく「やめる」へ先に移る（ui.md の「フォーカスとキーボード操作」）
      expect(focusName()).toBe("やめる");

      // やめると、送らずに閉じて「依頼を取り消す」へ戻る
      await step(() => {
        press("やめる");
      });

      expect(dialogOpen()).toBe(false);
      expect(cancelCalls).toEqual([]);
      expect(focusName()).toBe("依頼を取り消す");
    });
  }
});

describe("QueueCancel の取り消す", () => {
  const cases: Array<{
    name: string;
    request: RequestResponse;
    answer: unknown;
    // 送った後の一覧
    after: readonly RequestResponse[];
    wantOpen: boolean;
    wantToasts: string[];
    wantFocus: string;
    wantText?: string;
  }> = [
    {
      name: "待ちをすぐ取り消せたら、閉じて知らせ、一覧から消えるので画面の見出しへ移る",
      request: waitingRequest,
      answer: { state: "canceled" },
      after: [runningRequest],
      wantOpen: false,
      wantToasts: ["「行列」の依頼を取り消しました"],
      wantFocus: screenTitleId,
    },
    {
      name: "失敗をすぐ取り消して一覧が空になっても、画面の見出しへ移る",
      request: failedRequest,
      answer: { state: "canceled" },
      after: [],
      wantOpen: false,
      wantToasts: ["「固有値」の依頼を取り消しました"],
      wantFocus: screenTitleId,
    },
    {
      name: "作成中は取り消し中になり、止まってから取り消し済みになることを知らせ、右の枠の題へ移る",
      request: runningRequest,
      answer: { state: "canceling" },
      after: [{ ...runningRequest, state: "canceling", revision: 1 }],
      wantOpen: false,
      wantToasts: ["「内積」の取り消しを始めました。作成が止まると取り消し済みになります"],
      wantFocus: detailTitleId,
    },
    {
      name: "完了していて取り消せなかったら（STATE_CONFLICT）、閉じて右の枠に「状態が変わりました」を残し、その文へ移る",
      request: runningRequest,
      answer: appError("STATE_CONFLICT", "done"),
      after: [{ ...runningRequest, state: "done", revision: 2 }],
      wantOpen: false,
      wantToasts: [],
      wantFocus: "誤り",
      wantText: "状態が変わりました。",
    },
    {
      name: "保存できなかったら、閉じずに Banner で出し、「やめる」へ移る",
      request: waitingRequest,
      answer: appError("SAVE_FAILED"),
      after: [waitingRequest],
      wantOpen: true,
      wantToasts: [],
      wantFocus: "やめる",
      wantText: "保存できませんでした。",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([tt.request], tt.after);
      answerCancel(tt.answer);
      await renderCancel(tt.request.id);

      await step(() => {
        press("依頼を取り消す");
      });
      await step(() => {
        press("取り消す");
      });

      expect(cancelCalls).toEqual([{ requestId: tt.request.id }]);
      expect(dialogOpen()).toBe(tt.wantOpen);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(focusName()).toBe(tt.wantFocus);
      if (tt.wantText !== undefined) {
        expect(document.body.textContent).toContain(tt.wantText);
      }
    });
  }
});

describe("QueueCancel の、断られて右の枠が替わったとき", () => {
  // 断られた時には一覧の読み直しが済んでいて、選んでいた依頼が並びの下へ移るか消え、右の枠が別の依頼に替わる（QueueCancel は作り直される）。
  // それでも「状態が変わりました」を作成キューの中身の上に出し、その文へフォーカスを移す
  const cases: Array<{
    name: string;
    list: readonly RequestResponse[];
    answer: Error;
    after: readonly RequestResponse[];
    // 断られた後の右の枠の題。右の枠が無ければ null
    wantDetail: string | null;
  }> = [
    {
      name: "確かめの間に作成が終わって STATE_CONFLICT なら、右の枠が先頭の待ちに替わっても誤りを出す",
      list: [runningRequest, waitingRequest],
      answer: appError("STATE_CONFLICT", "done"),
      after: [{ ...runningRequest, state: "done", revision: 2 }, waitingRequest],
      wantDetail: "行列",
    },
    {
      name: "ほかで先に取り消されて REQUEST_NOT_FOUND なら、一覧が空になっても誤りを出す",
      list: [waitingRequest],
      answer: appError("REQUEST_NOT_FOUND"),
      after: [],
      wantDetail: null,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList(tt.list, tt.after);
      answerCancel(tt.answer);
      await renderCancel();

      await step(() => {
        press("依頼を取り消す");
      });
      await step(() => {
        press("取り消す");
      });

      expect(dialogOpen()).toBe(false);
      expect(shownToasts).toEqual([]);
      expect(document.querySelector("aside h2")?.textContent ?? null).toBe(tt.wantDetail);
      expect(document.body.textContent).toContain("状態が変わりました。");
      expect(focusName()).toBe("誤り");
    });
  }

  it("行を選び直すと、誤りを消す", async () => {
    answerList([runningRequest, waitingRequest], [{ ...runningRequest, state: "done", revision: 2 }, waitingRequest]);
    answerCancel(appError("STATE_CONFLICT", "done"));
    await renderCancel();
    await step(() => {
      press("依頼を取り消す");
    });
    await step(() => {
      press("取り消す");
    });

    await step(() => {
      document.querySelector("tbody tr")?.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });

    expect(document.body.textContent).not.toContain("状態が変わりました。");
  });
});
