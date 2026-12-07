import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from "@testing-library/react";
import type { QueryClient } from "@tanstack/react-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useVideoRestore } from "./use-video-restore";
import { answerRestore, appError, queryWrapper, resetFakes, restoredGroups, shownToasts } from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fakes")).fakeVideoService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const target = { deleteGroupId: "g1", title: "io.Reader" };
// TanStack Query が観察者の無い mutation を消すまでの既定の時間（5分）を1ミリ秒過ぎた時間
const pastMutationGcMs = 300_001;
// 待たせる答えを作る前に呼ばれたら、テストの組み方の誤り
function noAnswer(): never {
  throw new Error("戻すの答えをまだ待たせていない");
}
// 戻すの答えを待たせるときに、答えを決める関数
const held: { resolve: (value: unknown) => void } = { resolve: noAnswer };

describe("useVideoRestore の元に戻す", () => {
  it("戻せたら知らせ、誤りは出さない", async () => {
    answerRestore({ restoredCount: 2 });
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVideoRestore("p1"), { wrapper });

    act(() => {
      result.current.restore(target);
    });
    await waitFor(() => {
      expect(shownToasts).toEqual([{ message: "「io.Reader」を元に戻しました" }]);
    });

    expect(restoredGroups).toEqual([{ deleteGroupId: "g1" }]);
    expect(result.current.bannerText).toBeNull();
    expect(result.current.restoringId).toBeUndefined();
  });

  it("戻している間は、そのまとまりの ID を返す", async () => {
    answerRestore(
      new Promise((resolve) => {
        held.resolve = resolve;
      }),
    );
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVideoRestore("p1"), { wrapper });

    act(() => {
      result.current.restore(target);
    });
    await waitFor(() => {
      expect(result.current.restoringId).toBe("g1");
    });

    act(() => {
      held.resolve({ restoredCount: 1 });
    });
    await waitFor(() => {
      expect(result.current.restoringId).toBeUndefined();
    });
  });

  it.each([
    {
      name: "30日を過ぎていたら、戻せないことを示す",
      code: "EXPIRED",
      want: {
        title: "30日を過ぎたため戻せません。",
        description: "削除から30日を過ぎた動画は、元に戻せずに消えます。",
      },
    },
    {
      name: "切り出し元が削除されていたら、先に切り出し元を戻すよう示す",
      code: "PARENT_DELETED",
      want: {
        title: "切り出し元の動画が削除されています。",
        description: "削除した動画を元に戻してから、もう一度お試しください。",
      },
    },
    {
      name: "まとまりがもう無ければ、もう戻したか消えたかもしれないと示す",
      code: "VIDEO_NOT_FOUND",
      want: {
        title: "元に戻す動画が見つかりませんでした。",
        description: "もう元に戻したか、30日を過ぎて消えたかもしれません。マップを確かめてください。",
      },
    },
    {
      name: "保存に失敗したら、もう一度試すよう示す",
      code: "SAVE_FAILED",
      want: { title: "保存できませんでした。", description: "もう一度お試しください。" },
    },
  ])("$name", async ({ code, want }) => {
    answerRestore(appError(code));
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVideoRestore("p1"), { wrapper });

    act(() => {
      result.current.restore(target);
    });
    await waitFor(() => {
      expect(result.current.bannerText).toEqual(want);
    });
    expect(shownToasts).toEqual([]);
  });
});

// 記録に残った元に戻すの状態を、始めた順に返す
function mutationStatuses(queryClient: QueryClient): string[] {
  return queryClient
    .getMutationCache()
    .getAll()
    .map((m) => m.state.status);
}

// 「削除した動画」の形だけを持つ小さな部品。見出しと誤りの文に、フックの ref を渡す（deleted-videos.tsx と同じ）
function RestoreProbe({ projectId = "p1" }: { projectId?: string }) {
  const { restoreFromList, bannerText, focusError, headingRef } = useVideoRestore(projectId);
  return (
    <section>
      <h2 ref={headingRef} tabIndex={-1}>
        削除した動画
      </h2>
      {bannerText === null ? null : (
        <div ref={focusError} tabIndex={-1} role="alert">
          {bannerText.title}
        </div>
      )}
      <button
        type="button"
        onClick={() => {
          restoreFromList(target);
        }}
      >
        元に戻す
      </button>
    </section>
  );
}

describe("useVideoRestore のフォーカス", () => {
  it("一覧から戻せたら、押した行が消えるので「削除した動画」の見出しへ移す", async () => {
    answerRestore({ restoredCount: 1 });
    const { wrapper } = queryWrapper();
    render(<RestoreProbe />, { wrapper });

    const button = screen.getByRole("button", { name: "元に戻す" });
    button.focus();
    fireEvent.click(button);

    await waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("heading", { name: "削除した動画" }));
    });
  });

  it("戻せなかったら、誤りの文へ移す", async () => {
    answerRestore(appError("EXPIRED"));
    const { wrapper } = queryWrapper();
    render(<RestoreProbe />, { wrapper });

    fireEvent.click(screen.getByRole("button", { name: "元に戻す" }));

    await waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("alert"));
    });
  });
});

// 削除の知らせはプロジェクトの画面を離れても残るので、フックを持つ部品が外れた後に「元に戻す」を押せる
describe("useVideoRestore の、画面を離れた後の元に戻す", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("戻せたら、部品が外れていても知らせる", async () => {
    answerRestore({ restoredCount: 1 });
    const { wrapper } = queryWrapper();
    const { result, unmount } = renderHook(() => useVideoRestore("p1"), { wrapper });
    const { restore } = result.current;
    unmount();

    restore(target);
    await waitFor(() => {
      expect(shownToasts).toEqual([{ message: "「io.Reader」を元に戻しました" }]);
    });
    expect(restoredGroups).toEqual([{ deleteGroupId: "g1" }]);
  });

  // プロジェクトの ID はテストごとに替える（離れている間の誤りはテストをまたいで残るため）
  it.each([
    { name: "すぐ戻ったとき", projectId: "away-now", waitMs: 0 },
    { name: "5分を過ぎて戻ったとき", projectId: "away-later", waitMs: pastMutationGcMs },
  ])("断られた誤りは、$name に1回だけ出し、ほかのプロジェクトと次の訪れには出さない", async ({ projectId, waitMs }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    answerRestore(appError("EXPIRED"));
    const { queryClient, wrapper } = queryWrapper();
    const first = renderHook(() => useVideoRestore(projectId), { wrapper });
    const { restore } = first.result.current;
    first.unmount();

    restore(target);
    await waitFor(() => {
      expect(mutationStatuses(queryClient)).toEqual(["error"]);
    });
    expect(shownToasts).toEqual([]);
    vi.advanceTimersByTime(waitMs);

    const other = render(<RestoreProbe projectId="elsewhere" />, { wrapper });
    expect(screen.queryByRole("alert")).toBeNull();
    other.unmount();

    const back = render(<RestoreProbe projectId={projectId} />, { wrapper });
    expect(screen.getByRole("alert").textContent).toBe("30日を過ぎたため戻せません。");
    expect(document.activeElement).toBe(screen.getByRole("alert"));
    back.unmount();

    render(<RestoreProbe projectId={projectId} />, { wrapper });
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("画面で断られて見た誤りは、離れて戻ると出さない", async () => {
    answerRestore(appError("EXPIRED"));
    const { wrapper } = queryWrapper();
    const seen = render(<RestoreProbe projectId="seen" />, { wrapper });
    fireEvent.click(screen.getByRole("button", { name: "元に戻す" }));
    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toBe("30日を過ぎたため戻せません。");
    });
    seen.unmount();

    render(<RestoreProbe projectId="seen" />, { wrapper });
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
