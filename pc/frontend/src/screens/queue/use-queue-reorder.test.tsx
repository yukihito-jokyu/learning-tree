import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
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

// フックを呼び、押すボタンと誤りの文だけを置く。選んでいる依頼は rerender で替えられる（読み直しで状態が変わる場面）
function renderReorder(request: RequestResponse) {
  const latest: { current: Reorder | null } = { current: null };
  function Harness({ selected }: { selected: RequestResponse }) {
    latest.current = useQueueReorder({ requests: queue, request: selected });
    const { waiting, error, bannerRef } = latest.current;
    return (
      <div>
        <h2>選んだ依頼</h2>
        {waiting ? <button type="button">順番を1つ下げる</button> : null}
        {error === null ? null : (
          <div ref={bannerRef} tabIndex={-1} aria-label="誤り">
            {error.title}
          </div>
        )}
      </div>
    );
  }
  const view = render(<Harness selected={request} />, { wrapper: queryWrapper().wrapper });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  // ボタンにフォーカスを置いて押し、答えを待つ
  const press = async (direction: ReorderDirection) => {
    screen.queryByRole("button", { name: "順番を1つ下げる" })?.focus();
    await act(async () => {
      if (direction === "up") {
        hook().moveUp();
      } else {
        hook().moveDown();
      }
      await new Promise<void>((resolve) => {
        setTimeout(resolve, 0);
      });
    });
  };
  const reselect = (next: RequestResponse) => {
    view.rerender(<Harness selected={next} />);
  };
  return { hook, press, reselect };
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
    request: RequestResponse;
    direction: ReorderDirection;
    answer: unknown;
    wantCalls: unknown[];
    wantToasts: string[];
    wantError: string | null;
  }> = [
    {
      name: "成功したら、画面の版と向きを送り、Toast を出す",
      request: middle,
      direction: "up",
      answer: { revision: 6, queuePosition: 2 },
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "up" }],
      wantToasts: ["並べ替えました"],
      wantError: null,
    },
    {
      name: "いちばん上で上げるを押しても、中核を呼ばない",
      request: first,
      direction: "up",
      answer: null,
      wantCalls: [],
      wantToasts: [],
      wantError: null,
    },
    {
      name: "いちばん下で下げるを押しても、中核を呼ばない",
      request: last,
      direction: "down",
      answer: null,
      wantCalls: [],
      wantToasts: [],
      wantError: null,
    },
    {
      name: "STATE_CONFLICT は「状態が変わりました」と示し、Toast を出さない",
      request: middle,
      direction: "down",
      answer: appError("STATE_CONFLICT", "waiting"),
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "down" }],
      wantToasts: [],
      wantError: "状態が変わりました。",
    },
    {
      name: "REVISION_CONFLICT は共通の文で示す",
      request: middle,
      direction: "down",
      answer: appError("REVISION_CONFLICT"),
      wantCalls: [{ requestId: "b", expectedRevision: 5, direction: "down" }],
      wantToasts: [],
      wantError: "別の画面で変わりました。",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerReorder(tt.answer);
      const { hook, press } = renderReorder(tt.request);

      await press(tt.direction);

      expect(reorderCalls).toEqual(tt.wantCalls);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().error?.title ?? null).toBe(tt.wantError);
    });
  }
});

describe("useQueueReorder の送っている間", () => {
  it("答えが返るまでは、続けて押しても1回しか送らない", async () => {
    // 答えを決める関数を、テストが後で呼べるように残す
    const resolvers: Array<(value: unknown) => void> = [];
    answerReorder(
      new Promise((resolve) => {
        resolvers.push(resolve);
      }),
    );
    const { hook, press } = renderReorder(middle);

    await press("down");
    expect(hook().pending).toBe(true);
    await press("down");
    await press("up");

    await act(async () => {
      resolvers[0]?.({ revision: 6, queuePosition: 6 });
      await new Promise<void>((resolve) => {
        setTimeout(resolve, 0);
      });
    });

    expect(reorderCalls).toEqual([{ requestId: "b", expectedRevision: 5, direction: "down" }]);
    expect(hook().pending).toBe(false);
    expect(shownToasts).toEqual(["並べ替えました"]);
  });
});

describe("useQueueReorder の選んだ依頼を処理役が先に取り出したとき", () => {
  it("読み直しでボタンが消えても「状態が変わりました」を残し、フォーカスは誤りの文へ移る", async () => {
    answerReorder(appError("STATE_CONFLICT", "running"));
    const { hook, press, reselect } = renderReorder(first);

    await press("down");
    // 読み直しで、選んでいる依頼が作成中になった
    reselect({ ...first, state: "running", revision: 4 });

    expect(hook().waiting).toBe(false);
    expect(screen.queryByRole("button", { name: "順番を1つ下げる" })).toBeNull();
    expect(hook().error?.title).toBe("状態が変わりました。");
    expect(document.activeElement).toBe(screen.getByLabelText("誤り"));
  });
});
