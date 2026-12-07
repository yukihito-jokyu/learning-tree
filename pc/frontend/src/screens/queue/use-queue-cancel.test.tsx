import { cleanup } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerCancel, answerList, appError, cancelCalls, queuedRequest, resetFakes, shownToasts } from "./queue-fakes";
import {
  dialogOpen,
  installDialog,
  failedRequest,
  focusName,
  press,
  button,
  renderCancel,
  runningRequest,
  step,
  waitingRequest,
} from "./queue-cancel-harness";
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

beforeAll(installDialog);

beforeEach(resetFakes);
afterEach(cleanup);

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
