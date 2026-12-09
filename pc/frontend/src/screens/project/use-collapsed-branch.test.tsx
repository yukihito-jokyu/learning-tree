import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { videoKeys } from "../../queries/video";
import { useCollapsedBranch } from "./use-collapsed-branch";
import { answerBranch, appError, branchCalls, holdBranch, queryWrapper, resetFakes } from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  CollapsedBranchService: (await import("./video-fakes")).fakeCollapsedBranchService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

// 元の動画 r から切り出した派生
function derived(collapsed: boolean): VideoResponse {
  return {
    id: "c",
    parentVideoId: "r",
    cutTimeMs: 420_000,
    term: "EOF",
    title: "EOFはエラーなのか",
    state: "ready",
    durationMs: 120_000,
    needsCutCheck: false,
    watched: [],
    failed: false,
    revision: 0,
    collapsed,
    startImage: null,
    cutImage: null,
    contentRevision: 1,
    embedUrl: null,
  };
}

function renderBranch() {
  const { queryClient, wrapper } = queryWrapper();
  const invalidate = vi.spyOn(queryClient, "invalidateQueries");
  const view = renderHook(() => useCollapsedBranch("p1"), { wrapper });
  return { ...view, invalidate };
}

describe("useCollapsedBranch", () => {
  it.each([
    { name: "開いている枝は閉じる", collapsed: false, want: "Collapse" },
    { name: "閉じている枝は開く", collapsed: true, want: "Expand" },
  ])("$name。答えの後に動画の一覧を読み直す", async ({ collapsed, want }) => {
    const { result, invalidate } = renderBranch();
    await act(async () => {
      await result.current.toggle(derived(collapsed));
    });
    expect(branchCalls).toEqual([{ op: want, request: { projectId: "p1", videoId: "c" } }]);
    expect(invalidate).toHaveBeenCalledWith({ queryKey: videoKeys.lists() });
    expect(result.current.errorText).toBeNull();
  });

  it("すべて閉じるはプロジェクトの ID だけを送る", async () => {
    const { result } = renderBranch();
    await act(async () => {
      await result.current.collapseAll();
    });
    expect(branchCalls).toEqual([{ op: "CollapseAll", request: { projectId: "p1" } }]);
  });

  it("断られたら誤りの文を返して一覧を読み直し、次に押したときに消す", async () => {
    const { result, invalidate } = renderBranch();
    answerBranch(appError("VIDEO_NOT_FOUND"));
    await act(async () => {
      await result.current.toggle(derived(false));
    });
    expect(result.current.errorText?.title).toBe("動画が見つかりませんでした。");
    expect(invalidate).toHaveBeenCalledWith({ queryKey: videoKeys.lists() });

    answerBranch(null);
    await act(async () => {
      await result.current.collapseAll();
    });
    expect(result.current.errorText).toBeNull();
  });

  it("送っている間に押されたものは送らない", async () => {
    const { result } = renderBranch();
    const release = holdBranch();
    let first: Promise<void> | undefined;
    act(() => {
      first = result.current.toggle(derived(false));
    });
    await act(async () => {
      await result.current.toggle(derived(false));
    });
    expect(branchCalls).toHaveLength(1);
    await act(async () => {
      release();
      await first;
    });
    expect(branchCalls).toHaveLength(1);
  });
});
