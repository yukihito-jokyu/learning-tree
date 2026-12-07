import { cleanup } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerCancel, answerList, appError, resetFakes, shownToasts } from "./queue-fakes";
import {
  dialogOpen,
  installDialog,
  focusName,
  press,
  renderCancel,
  runningRequest,
  step,
  waitingRequest,
} from "./queue-cancel-harness";
import { screenTitleId } from "./use-queue-cancel";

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

  // 知らせが消えるのは、行を選んだとき・絞り込みを変えたとき・確かめを開き直したとき・「閉じる」を押したとき（ui.md の「作成キュー」）
  const done = { ...runningRequest, state: "done", revision: 2 };
  const clearCases: Array<{
    name: string;
    list: readonly RequestResponse[];
    answer: Error;
    after: readonly RequestResponse[];
    act: () => void;
    // 消した後のフォーカスの行き先。動かさないなら null
    wantFocus: string | null;
  }> = [
    {
      name: "行を選び直すと、知らせを消す",
      list: [runningRequest, waitingRequest],
      answer: appError("STATE_CONFLICT", "done"),
      after: [done, waitingRequest],
      act: () => {
        document.querySelector("tbody tr")?.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      },
      wantFocus: null,
    },
    {
      name: "絞り込みを変えると、右の枠の依頼が替わるので知らせを消す",
      list: [runningRequest, waitingRequest],
      answer: appError("STATE_CONFLICT", "done"),
      after: [done, waitingRequest],
      act: () => {
        document.querySelector<HTMLInputElement>('input[type="radio"][value="done"]')?.click();
      },
      wantFocus: null,
    },
    {
      name: "「閉じる」を押すと知らせを消し、画面の見出しへ移る",
      list: [runningRequest, waitingRequest],
      answer: appError("STATE_CONFLICT", "done"),
      after: [done, waitingRequest],
      act: () => {
        press("閉じる");
      },
      wantFocus: screenTitleId,
    },
    {
      name: "一覧が空でも「閉じる」で知らせを消せ、画面の見出しへ移る",
      list: [waitingRequest],
      answer: appError("REQUEST_NOT_FOUND"),
      after: [],
      act: () => {
        press("閉じる");
      },
      wantFocus: screenTitleId,
    },
  ];

  for (const tt of clearCases) {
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
      expect(document.body.textContent).toContain("状態が変わりました。");

      await step(tt.act);

      expect(document.body.textContent).not.toContain("状態が変わりました。");
      if (tt.wantFocus !== null) {
        expect(focusName()).toBe(tt.wantFocus);
      }
    });
  }
});
