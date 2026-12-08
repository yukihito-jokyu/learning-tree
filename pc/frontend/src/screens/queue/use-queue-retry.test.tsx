import { cleanup } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerList, answerRetry, appError, queuedRequest, resetFakes, retryCalls, shownToasts } from "./queue-fakes";
import {
  failedRequest,
  focusName,
  installDialog,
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

const retryButtons = () => [...document.querySelectorAll("button")].filter((b) => b.textContent === "もう一度試す");

function openLog() {
  [...document.querySelectorAll("button")].find((b) => b.textContent === "ログを見る")?.click();
}

// 答えを返さずに待たせる
function holdForever() {
  // 何もしない（resolve も reject も呼ばない）
}

// 絞り込みを「失敗」にする
function chooseFailedFilter() {
  [...document.querySelectorAll("label")].find((label) => label.textContent === "失敗")?.click();
}

// ログを開いたときの「もう一度試す」の数（右の枠の下の操作と、ログの下）
const retryButtonsWithLog = 2;

// ブラウザと同じく、押したボタンにフォーカスを置いてから押す。index は上から何番目の「もう一度試す」か
function pressRetry(index = 0) {
  const target = retryButtons()[index];
  target?.focus();
  target?.click();
}

// 試した後の、待ちの最後に戻った失敗の依頼
const retriedRequest: RequestResponse = {
  ...failedRequest,
  state: "waiting",
  queuePosition: 3,
  revision: 1,
  errorSummary: null,
};

// 失敗した派生の作成の依頼
const failedDerive: RequestResponse = { ...failedRequest, kind: "derive_create" };

describe("もう一度試すの出し方", () => {
  // 失敗した依頼にだけ出す（設計書の「failedだけを許可する」）
  const cases: Array<{ name: string; state: string; want: number }> = [
    { name: "失敗には出す", state: "failed", want: 1 },
    { name: "待ちには出さない", state: "waiting", want: 0 },
    { name: "作成中には出さない", state: "running", want: 0 },
    { name: "取り消し中には出さない", state: "canceling", want: 0 },
    { name: "完了には出さない", state: "done", want: 0 },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([queuedRequest({ id: "x", title: "行列", state: tt.state })]);
      await renderCancel("x");

      expect(retryButtons()).toHaveLength(tt.want);
    });
  }

  it("ログを開くと、ログの下にも出す", async () => {
    answerList([failedRequest]);
    await renderCancel("f");

    await step(openLog);

    expect(retryButtons()).toHaveLength(retryButtonsWithLog);
    expect(document.querySelector("#queue-log ~ button")?.textContent).toBe("もう一度試す");
  });
});

// 「もう一度試す」を押したときの答えと、その後の知らせ・フォーカス・文
const retryCases: Array<{
  name: string;
  answer: unknown;
  // 試す依頼。省けば元の動画の作成の失敗（failedRequest）
  request?: RequestResponse;
  // 送った後の一覧
  after: readonly RequestResponse[];
  // 送る前に絞り込みを「失敗」にするか
  failedFilter?: boolean;
  wantToasts: string[];
  wantFocus: string;
  wantText?: string;
  // 出してはいけない文
  notWantText?: string;
}> = [
  {
    name: "試せたら知らせ、依頼は待ちの最後に移ってボタンが無くなるので、右の枠の題へ移る",
    answer: { queuePosition: 3 },
    after: [runningRequest, waitingRequest, retriedRequest],
    wantToasts: ["「固有値」をもう一度キューに入れました"],
    wantFocus: detailTitleId,
    wantText: "待ち 2番目",
  },
  {
    name: "絞り込みが「失敗」で一覧が空になったら、画面の見出しへ移る",
    answer: { queuePosition: 3 },
    after: [runningRequest, waitingRequest, retriedRequest],
    failedFilter: true,
    wantToasts: ["「固有値」をもう一度キューに入れました"],
    wantFocus: screenTitleId,
  },
  {
    name: "もう待ちに戻っていたら（STATE_CONFLICT）、作成キューの中身の上に「状態が変わりました」を出し、その文へ移る",
    answer: appError("STATE_CONFLICT", "waiting"),
    after: [retriedRequest],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "状態が変わりました。",
  },
  {
    name: "読んだ後にほかで取り消されていたら（REVISION_CONFLICT）も、「状態が変わりました」を出す",
    answer: appError("REVISION_CONFLICT"),
    after: [],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "状態が変わりました。",
  },
  {
    name: "依頼が無かったら（REQUEST_NOT_FOUND）も、「状態が変わりました」を出す",
    answer: appError("REQUEST_NOT_FOUND"),
    after: [],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "状態が変わりました。",
  },
  {
    name: "元の動画の作成の対象の動画が削除されていたら（PARENT_DELETED）、「動画が削除されています」を出し、その文へ移る",
    answer: appError("PARENT_DELETED"),
    after: [failedRequest],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "戻せないときは、この依頼を取り消してください。",
    notWantText: "切り出し元",
  },
  {
    name: "派生の作成の切り出し元が削除されていたら（PARENT_DELETED）、「切り出し元の動画が削除されています」を出す",
    answer: appError("PARENT_DELETED"),
    request: failedDerive,
    after: [failedDerive],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "切り出し元の動画が削除されています。",
  },
  {
    name: "保存できなかったら、その誤りを出し、その文へ移る",
    answer: appError("SAVE_FAILED"),
    after: [failedRequest],
    wantToasts: [],
    wantFocus: "誤り",
    wantText: "保存できませんでした。",
  },
];

describe("もう一度試す", () => {
  for (const tt of retryCases) {
    it(tt.name, async () => {
      answerList([tt.request ?? failedRequest], tt.after);
      answerRetry(tt.answer);
      await renderCancel("f");
      if (tt.failedFilter === true) {
        await step(chooseFailedFilter);
      }

      await step(() => {
        pressRetry();
      });

      expect(retryCalls).toEqual([{ requestId: "f" }]);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(focusName()).toBe(tt.wantFocus);
      if (tt.wantText !== undefined) {
        expect(document.body.textContent).toContain(tt.wantText);
      }
      if (tt.notWantText !== undefined) {
        expect(document.body.textContent).not.toContain(tt.notWantText);
      }
    });
  }

  it("ログの下のボタンからも試せる", async () => {
    answerList([failedRequest], [retriedRequest]);
    answerRetry({ queuePosition: 3 });
    await renderCancel("f");
    await step(openLog);

    await step(() => {
      pressRetry(1);
    });

    expect(retryCalls).toEqual([{ requestId: "f" }]);
    expect(shownToasts).toEqual(["「固有値」をもう一度キューに入れました"]);
    expect(retryButtons()).toHaveLength(0);
  });

  it("押すと、前に出ていた誤りを消す", async () => {
    answerList([failedRequest]);
    answerRetry(appError("SAVE_FAILED"));
    await renderCancel("f");
    await step(() => {
      pressRetry();
    });
    expect(document.body.textContent).toContain("保存できませんでした。");

    answerRetry(new Promise<never>(holdForever));
    await step(() => {
      pressRetry();
    });

    expect(document.body.textContent).not.toContain("保存できませんでした。");
    expect(retryButtons()[0]?.disabled).toBe(true);
  });
});
