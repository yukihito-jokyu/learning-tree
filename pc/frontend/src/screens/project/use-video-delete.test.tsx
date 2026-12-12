import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { deleteText, useVideoDelete } from "./use-video-delete";
import type { RestoreTarget } from "./use-video-restore";
import {
  toastActions,
  answerDelete,
  answerPreviewDelete,
  appError,
  deleteCalls,
  queryWrapper,
  resetFakes,
  shownToasts,
} from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fakes")).fakeVideoService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));

// 知らせの「元に戻す」で頼まれた、元に戻す削除のまとまり
const restored: RestoreTarget[] = [];
const recordRestore = (target: RestoreTarget) => {
  restored.push(target);
};

beforeEach(() => {
  resetFakes();
  restored.length = 0;
});
afterEach(cleanup);

const video: VideoResponse = {
  id: "v1",
  parentVideoId: null,
  cutTimeMs: null,
  term: null,
  title: "第1回 io",
  state: "ready",
  durationMs: 180_000,
  needsCutCheck: false,
  watched: [],
  failed: false,
  revision: 1,
  collapsed: false,
  startImage: null,
  cutImage: null,
  contentRevision: 1,
  embedUrl: null,
};

// 数えた派生の本数
const descendantCount = 2;
// 削除できたことを見ない場面の onDeleted
const ignored: string[] = [];
const ignoreDeleted = () => {
  ignored.push("deleted");
};

// 完了の動画で、動画か派生に待ち・作成中・取り消し中の依頼があって断られたときの文
const blockedText = {
  title: "この動画か派生に、待ち・作成中・取り消し中の依頼があるため削除できません。",
  description: "先に依頼を取り消してください。",
};

async function renderDelete(target: VideoResponse = video) {
  const deleted: string[] = [];
  const { wrapper } = queryWrapper();
  const view = renderHook(
    () =>
      useVideoDelete(
        target,
        () => {
          deleted.push("deleted");
        },
        recordRestore,
      ),
    { wrapper },
  );
  await waitFor(() => {
    expect(view.result.current.counting).toBe(false);
  });
  return { ...view, deleted };
}

describe("useVideoDelete の本数", () => {
  it("開くと一緒に消える派生の本数を数え、数えるまでは「削除する」を押せない", async () => {
    answerPreviewDelete({ descendantCount });
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVideoDelete(video, ignoreDeleted, recordRestore), { wrapper });

    expect(result.current.counting).toBe(true);
    expect(result.current.confirmDisabled).toBe(true);
    await waitFor(() => {
      expect(result.current.descendantCount).toBe(descendantCount);
    });
    expect(result.current.confirmDisabled).toBe(false);
    expect(deleteCalls).toEqual([{ op: "PreviewDelete", request: { videoId: "v1" } }]);
  });

  it.each([
    {
      name: "完了の動画か派生に依頼があって断られたら、その理由と、先に取り消すことを示して押せなくする",
      target: video,
      error: appError("STATE_CONFLICT", "ready"),
      blocked: true,
      want: blockedText,
    },
    {
      name: "作成に失敗した動画なら、作成キューで依頼を取り消すと消えることを示して押せなくする",
      target: { ...video, state: "making", failed: true },
      error: appError("STATE_CONFLICT", "making"),
      blocked: true,
      want: {
        title: "作成に失敗した動画は削除できません。",
        description: "作成キューでこの動画の依頼を取り消すと、動画も消えます。",
      },
    },
    {
      name: "作成中の動画なら、作成キューで依頼を取り消すと消えることを示して押せなくする",
      target: { ...video, state: "making", failed: false },
      error: appError("STATE_CONFLICT", "making"),
      blocked: true,
      want: {
        title: "作成中の動画は削除できません。",
        description: "作成キューでこの動画の依頼を取り消すと、動画も消えます。",
      },
    },
    {
      name: "動画がもう無ければ、その誤りを示して押せなくする",
      target: video,
      error: appError("VIDEO_NOT_FOUND"),
      blocked: false,
      want: {
        title: "動画が見つかりませんでした。",
        description: "削除されたかもしれません。閉じて、マップを確かめてください。",
      },
    },
  ])("$name", async ({ target, error, blocked, want }) => {
    answerPreviewDelete(error);
    const { result } = await renderDelete(target);

    expect(result.current.descendantCount).toBeUndefined();
    expect(result.current.bannerText).toEqual(want);
    expect(result.current.blocked).toBe(blocked);
    expect(result.current.confirmDisabled).toBe(true);
  });
});

describe("useVideoDelete の削除", () => {
  it.each([
    {
      name: "消せたら「元に戻す」を付けて知らせ、onDeleted を呼ぶ",
      answer: { deleteGroupId: "g1", deletedCount: 3 },
      wantDeleted: ["deleted"],
      wantToasts: [{ message: "「第1回 io」を削除しました", action: "元に戻す" }],
      wantBlocked: false,
      wantBanner: null,
    },
    {
      name: "数えた後に依頼ができて断られたら、先に取り消すよう示して押せなくする",
      answer: appError("STATE_CONFLICT", "ready"),
      wantDeleted: [],
      wantToasts: [],
      wantBlocked: true,
      wantBanner: blockedText,
    },
    {
      name: "ほかの誤りは Banner に出し、もう一度押せる",
      answer: appError("SAVE_FAILED"),
      wantDeleted: [],
      wantToasts: [],
      wantBlocked: false,
      wantBanner: { title: "保存できませんでした。", description: "もう一度お試しください。" },
    },
  ])("$name", async (tt) => {
    answerPreviewDelete({ descendantCount: 0 });
    answerDelete(tt.answer);
    const { result, deleted } = await renderDelete();

    act(() => {
      result.current.confirm();
    });
    await waitFor(() => {
      expect(result.current.pending).toBe(false);
    });

    expect(deleteCalls.at(-1)).toEqual({ op: "Delete", request: { videoId: "v1" } });
    expect(deleted).toEqual(tt.wantDeleted);
    expect(shownToasts).toEqual(tt.wantToasts);
    expect(result.current.blocked).toBe(tt.wantBlocked);
    expect(result.current.bannerText).toEqual(tt.wantBanner);
    expect(result.current.confirmDisabled).toBe(tt.wantBlocked);
  });
});

describe("useVideoDelete の知らせの「元に戻す」", () => {
  it("押すと、消した動画の削除のまとまりと題で onRestore を呼ぶ", async () => {
    answerPreviewDelete({ descendantCount: 0 });
    answerDelete({ deleteGroupId: "g1", deletedCount: 1 });
    const { result } = await renderDelete();

    act(() => {
      result.current.confirm();
    });
    await waitFor(() => {
      expect(toastActions).toHaveLength(1);
    });
    expect(restored).toEqual([]);

    act(() => {
      toastActions[0]?.();
    });

    expect(restored).toEqual([{ deleteGroupId: "g1", title: "第1回 io" }]);
  });
});

// 確かめの形だけを持つ小さな部品。本物の Dialog と同じく送っている間はボタンを押せなくし、断られたら focusFirstButton、
// ほかの誤りなら focusError を誤りの文の ref に渡す（video-delete-dialog.tsx と同じ）
function DeleteProbe() {
  const { bannerText, blocked, focusFirstButton, focusError, confirm, pending, confirmDisabled } = useVideoDelete(
    video,
    ignoreDeleted,
    recordRestore,
  );
  const banner = () => {
    if (bannerText === null) {
      return null;
    }
    return blocked ? (
      <div ref={focusFirstButton} />
    ) : (
      <div ref={focusError} tabIndex={-1} role="alert">
        {bannerText.title}
      </div>
    );
  };
  return (
    <dialog open>
      <button type="button" disabled={pending}>
        やめる
      </button>
      <button type="button" disabled={confirmDisabled || pending} onClick={confirm}>
        削除する
      </button>
      {banner()}
    </dialog>
  );
}

describe("useVideoDelete のフォーカス", () => {
  it("数えるときに断られたら、フォーカスを「やめる」へ移す", async () => {
    answerPreviewDelete(appError("STATE_CONFLICT"));
    const { wrapper } = queryWrapper();
    render(<DeleteProbe />, { wrapper });

    await waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "やめる" }));
    });
  });

  it.each([
    {
      name: "消すときに断られたら、フォーカスを「やめる」へ移す",
      code: "STATE_CONFLICT",
      want: () => screen.getByRole("button", { name: "やめる" }),
    },
    {
      name: "保存に失敗したら、フォーカスを誤りの文へ移す",
      code: "SAVE_FAILED",
      want: () => screen.getByRole("alert"),
    },
  ])("$name", async ({ code, want }) => {
    answerPreviewDelete({ descendantCount: 0 });
    answerDelete(appError(code));
    const { wrapper } = queryWrapper();
    render(<DeleteProbe />, { wrapper });
    const confirmButton = screen.getByRole("button", { name: "削除する" });
    await waitFor(() => {
      expect(confirmButton).toHaveProperty("disabled", false);
    });

    confirmButton.focus();
    fireEvent.click(confirmButton);
    await waitFor(() => {
      expect(deleteCalls.at(-1)?.op).toBe("Delete");
    });
    await waitFor(() => {
      expect(document.activeElement).toBe(want());
    });
  });
});

describe("削除の確かめの文", () => {
  it.each([
    { count: 0, want: "30日の間は元に戻せます。" },
    { count: 2, want: "派生2本も一緒に消えます。30日の間は元に戻せます。" },
  ])("派生が $count 本なら「$want」", ({ count, want }) => {
    expect(deleteText(count)).toBe(want);
  });
});
