import { useQuery } from "@tanstack/react-query";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { requestListQueryOptions } from "../../queries/request";
import {
  answerList,
  answerReorder,
  appError,
  queryWrapper,
  queuedRequest,
  reorderCalls,
  resetFakes,
  shownToasts,
} from "./queue-fakes";
import type { ReorderDirection } from "./use-queue-reorder";
import { reorderEdges, useQueueReorder } from "./use-queue-reorder";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

// 作成中の下に、待ちの3件と失敗の1件が並ぶ
const running = queuedRequest({ id: "run", state: "running", queuePosition: 1 });
const first = queuedRequest({ id: "a", queuePosition: 2, revision: 3 });
const failed = queuedRequest({ id: "f", state: "failed", queuePosition: 3 });
const middle = queuedRequest({ id: "b", queuePosition: 4, revision: 5 });
const last = queuedRequest({ id: "c", queuePosition: 6 });
const queue = [last, running, middle, failed, first];

type Reorder = ReturnType<typeof useQueueReorder>;

const settle = () =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, 0);
  });

async function renderReorder(selectedId: string) {
  const latest: { current: Reorder | null } = { current: null };
  // 選んだ依頼にフックを呼び、押すボタンと誤りの文だけを置く
  function Reorderer({ requests, request }: { requests: readonly RequestResponse[]; request: RequestResponse }) {
    const reorder = useQueueReorder({ requests, request });
    latest.current = reorder;
    const { waiting, controlsRef, error, bannerRef } = reorder;
    return (
      <div>
        {waiting ? (
          <div ref={controlsRef}>
            <button type="button">順番を1つ上げる</button>
            <button type="button">順番を1つ下げる</button>
          </div>
        ) : null}
        {error === null ? null : (
          <div ref={bannerRef} tabIndex={-1} aria-label="誤り">
            {error.title}
          </div>
        )}
      </div>
    );
  }
  // 画面と同じく一覧を TanStack Query で読む。押した後の読み直し（onSettled）で一覧が変わると、選んでいる依頼もそれに替わる
  function Harness() {
    const { data } = useQuery(requestListQueryOptions());
    const selected = data?.find((request) => request.id === selectedId);
    if (data === undefined || selected === undefined) {
      return null;
    }
    return <Reorderer requests={data} request={selected} />;
  }
  render(<Harness />, { wrapper: queryWrapper().wrapper });
  // 一覧の読み込みを待つ
  await waitFor(() => {
    expect(latest.current).not.toBeNull();
  });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  // 押す向きのボタンにフォーカスを置いて押し、読み直しと答えを待つ
  const press = async (direction: ReorderDirection) => {
    screen.queryByRole("button", { name: direction === "up" ? "順番を1つ上げる" : "順番を1つ下げる" })?.focus();
    await act(async () => {
      if (direction === "up") {
        hook().moveUp();
      } else {
        hook().moveDown();
      }
      await settle();
      await settle();
    });
  };
  return { hook, press };
}

// フォーカスの行き先の名前。ボタンは見える文、誤りの文は「誤り」、どこにも無ければ body
function focusName(): string {
  const focused = document.activeElement;
  if (focused === null || focused === document.body) {
    return "body";
  }
  return focused.getAttribute("aria-label") ?? focused.textContent;
}

describe("reorderEdges", () => {
  const cases: Array<{ name: string; id: string; want: { canMoveUp: boolean; canMoveDown: boolean } }> = [
    { name: "待ちのいちばん上は、作成中を越えて上げられない", id: "a", want: { canMoveUp: false, canMoveDown: true } },
    {
      name: "間の失敗は数えず、待ちの真ん中は上げも下げもできる",
      id: "b",
      want: { canMoveUp: true, canMoveDown: true },
    },
    { name: "待ちのいちばん下は下げられない", id: "c", want: { canMoveUp: true, canMoveDown: false } },
    { name: "作成中はどちらにも動かせない", id: "run", want: { canMoveUp: false, canMoveDown: false } },
    { name: "失敗はどちらにも動かせない", id: "f", want: { canMoveUp: false, canMoveDown: false } },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      expect(reorderEdges(queue, tt.id)).toEqual(tt.want);
    });
  }
});

describe("useQueueReorder の押したとき", () => {
  const cases: Array<{
    name: string;
    selectedId: string;
    direction: ReorderDirection;
    answer: unknown;
    // 押した後の読み直しで中核が返す一覧。null なら変わらない
    listAfter: RequestResponse[] | null;
    wantCalls: unknown[];
    wantToasts: string[];
    wantError: string | null;
    wantFocus: string;
  }> = [
    {
      name: "成功したら、画面の版と向きを送り、Toast を出し、フォーカスはボタンに残る",
      selectedId: "b",
      direction: "up",
      answer: { revision: 6, queuePosition: 2 },
      listAfter: null,
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "up" }],
      wantToasts: ["並べ替えました"],
      wantError: null,
      wantFocus: "順番を1つ上げる",
    },
    {
      name: "いちばん上で上げるを押しても、中核を呼ばない",
      selectedId: "a",
      direction: "up",
      answer: null,
      listAfter: null,
      wantCalls: [],
      wantToasts: [],
      wantError: null,
      wantFocus: "順番を1つ上げる",
    },
    {
      name: "いちばん下で下げるを押しても、中核を呼ばない",
      selectedId: "c",
      direction: "down",
      answer: null,
      listAfter: null,
      wantCalls: [],
      wantToasts: [],
      wantError: null,
      wantFocus: "順番を1つ下げる",
    },
    {
      name: "待ちのまま端になった STATE_CONFLICT は「状態が変わりました」と示し、フォーカスはボタンに残る",
      selectedId: "b",
      direction: "down",
      answer: appError("STATE_CONFLICT", "waiting"),
      listAfter: [running, first, middle, failed, { ...last, state: "running" }],
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "down" }],
      wantToasts: [],
      wantError: "状態が変わりました。",
      wantFocus: "順番を1つ下げる",
    },
    {
      name: "REVISION_CONFLICT は共通の文で示し、フォーカスはボタンに残る（押し直せる）",
      selectedId: "b",
      direction: "down",
      answer: appError("REVISION_CONFLICT"),
      listAfter: null,
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "down" }],
      wantToasts: [],
      wantError: "別の画面で変わりました。",
      wantFocus: "順番を1つ下げる",
    },
    {
      name: "選んだ依頼そのものを処理役が先に取り出したら、読み直しでボタンが消えても誤りを残し、誤りの文へ移る",
      selectedId: "a",
      direction: "down",
      answer: appError("STATE_CONFLICT", "running"),
      listAfter: [{ ...running, state: "done" }, { ...first, state: "running", revision: 4 }, failed, middle, last],
      wantCalls: [{ requestId: "a", expectedRevision: 3, direction: "down" }],
      wantToasts: [],
      wantError: "状態が変わりました。",
      wantFocus: "誤り",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList(queue, tt.listAfter);
      answerReorder(tt.answer);
      const { hook, press } = await renderReorder(tt.selectedId);

      await press(tt.direction);

      expect(reorderCalls).toEqual(tt.wantCalls);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().error?.title ?? null).toBe(tt.wantError);
      expect(focusName()).toBe(tt.wantFocus);
    });
  }
});

describe("useQueueReorder の送っている間", () => {
  it("答えが返るまでは、続けて押しても1回しか送らない", async () => {
    answerList(queue);
    // 答えを決める関数を、テストが後で呼べるように残す
    const resolvers: Array<(value: unknown) => void> = [];
    answerReorder(
      new Promise((resolve) => {
        resolvers.push(resolve);
      }),
    );
    const { hook, press } = await renderReorder("b");

    await press("down");
    expect(hook().pending).toBe(true);
    await press("down");
    await press("up");

    await act(async () => {
      resolvers[0]?.({ revision: 6, queuePosition: 6 });
      await settle();
      await settle();
    });

    expect(reorderCalls).toEqual([{ requestId: "b", expectedRevision: 5, direction: "down" }]);
    expect(hook().pending).toBe(false);
    expect(shownToasts).toEqual(["並べ替えました"]);
  });
});
