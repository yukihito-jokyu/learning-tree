import { useQuery } from "@tanstack/react-query";
import { act, cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Button } from "@learning-tree/ui/components/button";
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
    const { dialogOpen, text, textRef, closedError, bannerRef, saveButtonRef, saving, empty, emptyNoteId } = edit;
    return (
      <div>
        {dialogOpen ? (
          <div>
            <textarea ref={textRef} aria-label="AIへの指示文" value={text} readOnly />
            {/* 画面と同じ web/ui の Button。送っている間と空のときは disabled になる */}
            <Button
              ref={saveButtonRef}
              type="submit"
              pending={saving}
              disabled={empty}
              aria-describedby={empty ? emptyNoteId : undefined}
            >
              保存する
            </Button>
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
  // 保存するボタンにフォーカスを置いて送る。ブラウザは、フォーカスのある要素が disabled になるとフォーカスを外して body に
  // 落とす。jsdom はそうしないので、送っている間にボタンが disabled になったら外して、実物と同じにする
  const resend = async () => {
    document.querySelector<HTMLButtonElement>("button")?.focus();
    await act(async () => {
      void hook().submit();
      await settle();
      const focused = document.activeElement;
      if (focused instanceof HTMLButtonElement && focused.disabled) {
        focused.blur();
      }
      await settle();
      await settle();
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
  // 直せる依頼だけ開く
  const cases: Array<{ name: string; selectedId: string; wantEditable: boolean; wantText: string }> = [
    { name: "待ちの依頼は、今の指示文で開く", selectedId: "w", wantEditable: true, wantText: "元の指示文" },
    { name: "作成中の依頼は直せず、開かない", selectedId: "r", wantEditable: false, wantText: "" },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([running, waiting]);
      const { hook, step } = await renderEdit(tt.selectedId);

      await step((edit) => {
        edit.open();
      });

      expect(hook().editable).toBe(tt.wantEditable);
      expect(hook().dialogOpen).toBe(tt.wantEditable);
      expect(hook().text).toBe(tt.wantText);
    });
  }
});

type SaveCase = {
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
  // 別の画面で直された指示文として見せるもの
  wantReloaded: string | null;
  wantClosedError: string | null;
  // null なら見ない（閉じたときに開いたボタンへ戻すのは dialog の close に任せている）
  wantFocus: string | null;
};

// 「直した指示文」を送って失敗し、モーダルが開いたまま書いた文が残る場面の既定
const failedSave: Omit<SaveCase, "name" | "answer" | "wantError"> = {
  text: "直した指示文",
  listAfter: null,
  wantCalls: [{ requestId: "w", expectedRevision: 3, instruction: "直した指示文" }],
  wantToasts: [],
  wantOpen: true,
  wantText: "直した指示文",
  wantFieldError: undefined,
  wantReloaded: null,
  wantClosedError: null,
  wantFocus: "保存する",
};

const saveCases: SaveCase[] = [
  {
    ...failedSave,
    name: "成功したら、開いたときの版と書いた文を送り、Toast を出して閉じる",
    answer: { revision: 4, queuePosition: 2 },
    wantToasts: ["指示文を直しました"],
    wantOpen: false,
    wantText: "",
    wantError: null,
    wantFocus: null,
  },
  {
    ...failedSave,
    name: "中核の REQUEST_INVALID_INSTRUCTION（4000文字を超えた）は欄の下に出して欄へ移る",
    answer: appError("REQUEST_INVALID_INSTRUCTION"),
    wantFieldError: instructionRuleText,
    wantError: null,
    wantFocus: "AIへの指示文",
  },
  {
    ...failedSave,
    name: "処理役が先に取り出した STATE_CONFLICT は閉じ、「状態が変わりました」を残してその文へ移る",
    answer: appError("STATE_CONFLICT", "running"),
    listAfter: [
      { ...running, state: "done" },
      { ...waiting, state: "running", revision: 4 },
    ],
    wantOpen: false,
    wantText: "",
    wantError: null,
    wantClosedError: "状態が変わりました。",
    wantFocus: "誤り",
  },
  {
    ...failedSave,
    name: "別の画面で指示文が直された REVISION_CONFLICT は、書いた文を残して読み直した文を見せ、フォーカスを保存するへ戻す",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, instruction: "スマホで直した指示文" }],
    wantError: "別の画面で指示文が直されました。",
    wantReloaded: "スマホで直した指示文",
  },
  {
    ...failedSave,
    name: "並べ替えで版だけが進んだ REVISION_CONFLICT は、共通の文を出し、フォーカスを保存するへ戻す",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, queuePosition: 5 }],
    wantError: "別の画面で変わりました。",
  },
  {
    ...failedSave,
    name: "保存できなかった（SAVE_FAILED）ときは Banner に出し、フォーカスを保存するへ戻す",
    answer: appError("SAVE_FAILED"),
    wantError: "保存できませんでした。",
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
      expect(hook().reloaded).toBe(tt.wantReloaded);
      expect(hook().closedError?.title ?? null).toBe(tt.wantClosedError);
      if (tt.wantFocus !== null) {
        expect(focusName()).toBe(tt.wantFocus);
      }
    });
  }
});

describe("useQueueInstructionEdit の空のとき", () => {
  it("空白だけなら保存するを押せず、押せない理由の文に結び、押しても中核を呼ばない", async () => {
    answerList([running, waiting]);
    const { hook, step, resend } = await renderEdit("w");

    await step((edit) => {
      edit.open();
    });
    await step((edit) => {
      edit.changeText("  \n ");
    });
    await resend();

    const button = document.querySelector<HTMLButtonElement>("button");
    expect(hook().empty).toBe(true);
    expect(button?.disabled).toBe(true);
    expect(button?.getAttribute("aria-describedby")).toBe(hook().emptyNoteId);
    expect(updateCalls).toEqual([]);
  });
});

describe("useQueueInstructionEdit の送り直し", () => {
  it("別の画面で直された REVISION_CONFLICT の後に送り直すと、読み直した版と書いた文で送る", async () => {
    answerList([running, waiting], [running, { ...waiting, revision: 4, instruction: "スマホで直した指示文" }]);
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
    expect(hook().saving).toBe(true);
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
