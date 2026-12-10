import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerNext, appError, queryWrapper, resetQueueFakes, sentOps, shownToasts } from "./queue-fakes";
import type { QueueRow } from "./queue-rows";
import { useQueueSheet } from "./use-queue-sheet";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

beforeEach(resetQueueFakes);
afterEach(cleanup);

const failedRow: QueueRow = {
  id: "f1",
  state: "failed",
  title: "ACPのセッション",
  detail: "派生",
  status: { label: "失敗", kind: "destructive" },
  errorSummary: "声を作れなかった",
  cancelable: true,
  retryable: true,
};

const runningRow: QueueRow = {
  ...failedRow,
  id: "r1",
  state: "running",
  title: "第4回",
  errorSummary: "",
  retryable: false,
};

function renderSheet(row: QueueRow) {
  const onClose = vi.fn<() => void>();
  const view = renderHook(() => useQueueSheet({ row, onClose }), { wrapper: queryWrapper() });
  return { ...view, onClose };
}

describe("useQueueSheet の取り消し", () => {
  it("取り消すは確かめてから送る。作成中は作りかけの場面が消えることを先に伝える", () => {
    const { result } = renderSheet(runningRow);
    expect(result.current.confirming).toBe(false);
    act(() => {
      result.current.askCancel();
    });
    expect(result.current.confirming).toBe(true);
    expect(result.current.confirmText).toBe("作りかけの場面は消えます。元に戻せません。");
    expect(sentOps).toEqual([]);
  });

  it("やめると確かめを閉じ、送らない", () => {
    const { result } = renderSheet(failedRow);
    act(() => {
      result.current.askCancel();
    });
    expect(result.current.confirmText).toBe("キューから外します。元に戻せません。");
    act(() => {
      result.current.keep();
    });
    expect(result.current.confirming).toBe(false);
    expect(sentOps).toEqual([]);
  });

  it.each([
    {
      name: "すぐ取り消し済みになったら、取り消したと知らせて閉じる",
      state: "canceled",
      want: "「第4回」の依頼を取り消しました",
    },
    {
      name: "取り消し中になったら、止まってから取り消し済みになると知らせて閉じる",
      state: "canceling",
      want: "「第4回」の取り消しを始めました。作成が止まると取り消し済みになります",
    },
  ])("$name", async ({ state, want }) => {
    answerNext({ state });
    const { result, onClose } = renderSheet(runningRow);
    act(() => {
      result.current.askCancel();
    });
    await act(async () => {
      await result.current.cancel();
    });
    expect(sentOps).toEqual(["cancel r1"]);
    expect(shownToasts).toEqual([want]);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it.each([
    {
      name: "状態が変わっていて断られたら、状態が変わったことを示し、閉じない",
      code: "STATE_CONFLICT",
      want: "状態が変わりました。",
    },
    { name: "PC がつながっていなければ、その文を示す", code: "PC_OFFLINE", want: "PCとつながっていません。" },
  ])("$name", async ({ code, want }) => {
    answerNext(appError(code));
    const { result, onClose } = renderSheet(runningRow);
    act(() => {
      result.current.askCancel();
    });
    await act(async () => {
      await result.current.cancel();
    });
    expect(result.current.failure?.title).toBe(want);
    expect(result.current.confirming).toBe(false);
    expect(shownToasts).toEqual([]);
    expect(onClose).not.toHaveBeenCalled();
  });
});

describe("useQueueSheet のもう一度試す", () => {
  it("確かめずに送り、キューに入れたと知らせて閉じる", async () => {
    const { result, onClose } = renderSheet(failedRow);
    await act(async () => {
      await result.current.retry();
    });
    expect(sentOps).toEqual(["retry f1"]);
    expect(shownToasts).toEqual(["「ACPのセッション」をもう一度キューに入れました"]);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("作成の AI がつながっていなければ、その文を示し、閉じない", async () => {
    answerNext(appError("AGENT_OFFLINE"));
    const { result, onClose } = renderSheet(failedRow);
    await act(async () => {
      await result.current.retry();
    });
    expect(result.current.failure?.title).toBe("この依頼のAIがPCでつながっていません。");
    expect(onClose).not.toHaveBeenCalled();
  });

  it("取り消すを押すと、前の誤りの文を消す", async () => {
    answerNext(appError("AGENT_OFFLINE"));
    const { result } = renderSheet(failedRow);
    await act(async () => {
      await result.current.retry();
    });
    act(() => {
      result.current.askCancel();
    });
    expect(result.current.failure).toBeNull();
  });
});

// 行を後から替えられる形でフックを回す。initial を省くと、まだ一度も見えていない行にする
function renderWithRow(initial?: QueueRow) {
  return renderHook(({ row }: { row: QueueRow | undefined }) => useQueueSheet({ row, onClose: vi.fn<() => void>() }), {
    wrapper: queryWrapper(),
    initialProps: { row: initial },
  });
}

describe("useQueueSheet の、一覧から消えた行", () => {
  it("一度も見えていない行は返さない", () => {
    const { result } = renderWithRow();
    expect(result.current.row).toBeUndefined();
  });

  it("見えていた行が一覧から消えたら、最後に見えた行を返し、消えたことを示す", () => {
    const { result, rerender } = renderWithRow(failedRow);
    expect(result.current.gone).toBe(false);
    rerender({ row: undefined });
    expect(result.current.row?.title).toBe("ACPのセッション");
    expect(result.current.gone).toBe(true);
  });

  it("押した後に断られて行が消えても、押した時の行と断られた文を返し、消えたことを示す", async () => {
    answerNext(appError("REQUEST_NOT_FOUND"));
    const { result, rerender } = renderWithRow(failedRow);
    await act(async () => {
      await result.current.retry();
    });
    rerender({ row: undefined });
    expect(result.current.row?.id).toBe("f1");
    expect(result.current.gone).toBe(true);
    expect(result.current.failure?.title).toBe("依頼が見つかりませんでした。");
  });
});
