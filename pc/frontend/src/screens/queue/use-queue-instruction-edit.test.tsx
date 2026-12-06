import { useQuery } from "@tanstack/react-query";
import { act, cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { requestListQueryOptions } from "../../queries/request";
import {
  answerList,
  answerUpdate,
  appError,
  queryWrapper,
  queuedRequest,
  resetFakes,
  shownToasts,
  updateCalls,
} from "./queue-fakes";
import { instructionRuleText, useQueueInstructionEdit } from "./use-queue-instruction-edit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const waiting = queuedRequest({ id: "w", queuePosition: 2, revision: 3, instruction: "元の指示文" });
const running = queuedRequest({ id: "r", state: "running", queuePosition: 1, instruction: "作成中の指示文" });

type Edit = ReturnType<typeof useQueueInstructionEdit>;

const settle = () =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, 0);
  });

async function renderEdit(selectedId: string) {
  const latest: { current: Edit | null } = { current: null };
  // フックを呼び、欄と送るボタンと、閉じた後の誤りの文だけを置く
  function Editor({ request }: { request: RequestResponse }) {
    const edit = useQueueInstructionEdit({ request });
    latest.current = edit;
    const { dialogOpen, text, textRef, closedError, bannerRef } = edit;
    return (
      <div>
        {dialogOpen ? (
          <div>
            <textarea ref={textRef} aria-label="AIへの指示文" value={text} readOnly />
            <button type="button">保存する</button>
          </div>
        ) : null}
        {closedError === null ? null : (
          <div ref={bannerRef} tabIndex={-1} aria-label="誤り">
            {closedError.title}
          </div>
        )}
      </div>
    );
  }
  // 画面と同じく一覧を TanStack Query で読む。送った後の読み直し（onSettled）で、選んでいる依頼もそれに替わる
  function Harness() {
    const { data } = useQuery(requestListQueryOptions());
    const selected = data?.find((request) => request.id === selectedId);
    if (selected === undefined) {
      return null;
    }
    return <Editor request={selected} />;
  }
  render(<Harness />, { wrapper: queryWrapper().wrapper });
  await waitFor(() => {
    expect(latest.current).not.toBeNull();
  });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const step = async (run: (edit: Edit) => void) => {
    await act(async () => {
      run(hook());
      await settle();
      await settle();
    });
  };
  const resend = async () => {
    document.querySelector<HTMLButtonElement>("button")?.focus();
    await step((edit) => {
      void edit.submit();
    });
  };
  // 開いて文を書き、保存するボタンにフォーカスを置いて送る
  const save = async (text: string) => {
    await step((edit) => {
      edit.open();
    });
    await step((edit) => {
      edit.changeText(text);
    });
    await resend();
  };
  return { hook, step, save, resend };
}

// フォーカスの行き先の名前。欄と誤りの文は aria-label、ボタンは見える文、どこにも無ければ body
function focusName(): string {
  const focused = document.activeElement;
  if (focused === null || focused === document.body) {
    return "body";
  }
  return focused.getAttribute("aria-label") ?? focused.textContent;
}

describe("useQueueInstructionEdit の開くとき", () => {
  const cases: Array<{ name: string; selectedId: string; wantEditable: boolean; wantOpen: boolean; wantText: string }> =
    [
      {
        name: "待ちの依頼は、今の指示文で開く",
        selectedId: "w",
        wantEditable: true,
        wantOpen: true,
        wantText: "元の指示文",
      },
      { name: "作成中の依頼は直せず、開かない", selectedId: "r", wantEditable: false, wantOpen: false, wantText: "" },
    ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([running, waiting]);
      const { hook, step } = await renderEdit(tt.selectedId);

      await step((edit) => {
        edit.open();
      });

      expect(hook().editable).toBe(tt.wantEditable);
      expect(hook().dialogOpen).toBe(tt.wantOpen);
      expect(hook().text).toBe(tt.wantText);
    });
  }
});

const saveCases: Array<{
  name: string;
  text: string;
  answer: unknown;
  // 送った後の読み直しで中核が返す一覧。null なら変わらない
  listAfter: RequestResponse[] | null;
  wantCalls: unknown[];
  wantToasts: string[];
  wantOpen: boolean;
  wantText: string;
  wantFieldError: string | undefined;
  wantError: string | null;
  wantClosedError: string | null;
  // null なら見ない（閉じたときに開いたボタンへ戻すのは dialog の close に任せている）
  wantFocus: string | null;
}> = [
  {
    name: "成功したら、開いたときの版と書いた文を送り、Toast を出して閉じる",
    text: "直した指示文",
    answer: { revision: 4, queuePosition: 2 },
    listAfter: null,
    wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }],
    wantToasts: ["指示文を直しました"],
    wantOpen: false,
    wantText: "",
    wantFieldError: undefined,
    wantError: null,
    wantClosedError: null,
    wantFocus: null,
  },
  {
    name: "空白だけなら中核を呼ばず、欄の下に決まりを出して欄へ移る（入力検査「1文字以上」）",
    text: "  \n ",
    answer: null,
    listAfter: null,
    wantCalls: [],
    wantToasts: [],
    wantOpen: true,
    wantText: "  \n ",
    wantFieldError: instructionRuleText,
    wantError: null,
    wantClosedError: null,
    wantFocus: "AIへの指示文",
  },
  {
    name: "中核の REQUEST_INVALID_INSTRUCTION（4000文字を超えた）は欄の下に出して欄へ移る",
    text: "長すぎる指示文",
    answer: appError("REQUEST_INVALID_INSTRUCTION"),
    listAfter: null,
    wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "長すぎる指示文" }],
    wantToasts: [],
    wantOpen: true,
    wantText: "長すぎる指示文",
    wantFieldError: instructionRuleText,
    wantError: null,
    wantClosedError: null,
    wantFocus: "AIへの指示文",
  },
  {
    name: "処理役が先に取り出した STATE_CONFLICT は閉じ、「状態が変わりました」を残してその文へ移る",
    text: "直した指示文",
    answer: appError("STATE_CONFLICT", "running"),
    listAfter: [
      { ...running, state: "done" },
      { ...waiting, state: "running", revision: 4 },
    ],
    wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }],
    wantToasts: [],
    wantOpen: false,
    wantText: "",
    wantFieldError: undefined,
    wantError: null,
    wantClosedError: "状態が変わりました。",
    wantFocus: "誤り",
  },
  {
    name: "別の画面で指示文が直された REVISION_CONFLICT は、読み直した文に替え、フォーカスはボタンに残る",
    text: "直した指示文",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, instruction: "スマホで直した指示文" }],
    wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }],
    wantToasts: [],
    wantOpen: true,
    wantText: "スマホで直した指示文",
    wantFieldError: undefined,
    wantError: "別の画面で変わりました。",
    wantClosedError: null,
    wantFocus: "保存する",
  },
  {
    name: "並べ替えで版だけが進んだ REVISION_CONFLICT は、書いた文を残す",
    text: "直した指示文",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, queuePosition: 5 }],
    wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }],
    wantToasts: [],
    wantOpen: true,
    wantText: "直した指示文",
    wantFieldError: undefined,
    wantError: "別の画面で変わりました。",
    wantClosedError: null,
    wantFocus: "保存する",
  },
];

describe("useQueueInstructionEdit の保存するとき", () => {
  for (const tt of saveCases) {
    it(tt.name, async () => {
      answerList([running, waiting], tt.listAfter);
      answerUpdate(tt.answer);
      const { hook, save } = await renderEdit("w");

      await save(tt.text);

      expect(updateCalls).toEqual(tt.wantCalls);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().dialogOpen).toBe(tt.wantOpen);
      expect(hook().text).toBe(tt.wantText);
      expect(hook().fieldError).toBe(tt.wantFieldError);
      expect(hook().error?.title ?? null).toBe(tt.wantError);
      expect(hook().closedError?.title ?? null).toBe(tt.wantClosedError);
      if (tt.wantFocus !== null) {
        expect(focusName()).toBe(tt.wantFocus);
      }
    });
  }
});

describe("useQueueInstructionEdit の送り直し", () => {
  it("REVISION_CONFLICT の後に送り直すと、読み直した版で送る", async () => {
    answerList([running, waiting], [running, { ...waiting, revision: 4, queuePosition: 5 }]);
    answerUpdate(appError("REVISION_CONFLICT"));
    const { hook, save, resend } = await renderEdit("w");

    await save("直した指示文");
    answerUpdate({ revision: 5, queuePosition: 5 });
    await resend();

    expect(updateCalls).toEqual([
      { requestId: "w", expectedRevision: 3, instruction: "直した指示文" },
      { requestId: "w", expectedRevision: 4, instruction: "直した指示文" },
    ]);
    expect(hook().dialogOpen).toBe(false);
    expect(shownToasts).toEqual(["指示文を直しました"]);
  });

  it("答えが返るまでは、続けて押しても1回しか送らず、閉じない", async () => {
    answerList([running, waiting]);
    const resolvers: Array<(value: unknown) => void> = [];
    answerUpdate(
      new Promise((resolve) => {
        resolvers.push(resolve);
      }),
    );
    const { hook, step, save, resend } = await renderEdit("w");

    await save("直した指示文");
    expect(hook().pending).toBe(true);
    await resend();
    await step((edit) => {
      edit.close();
    });
    expect(hook().dialogOpen).toBe(true);

    await act(async () => {
      resolvers[0]?.({ revision: 4, queuePosition: 2 });
      await settle();
      await settle();
    });

    expect(updateCalls).toEqual([{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }]);
    expect(hook().dialogOpen).toBe(false);
  });
});
