import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { reparentChoices, useVideoReparent } from "./use-video-reparent";
import { appError, queryWrapper, resetFakes, shownToasts } from "./video-fakes";

// 中核へ送った付け替え（VideoService.Reparent の要求）と、その答え。Error なら失敗として返す
const reparent = vi.hoisted(() => ({ calls: [] as unknown[], answer: null as unknown }));

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  VideoService: {
    List: () => Promise.resolve(null),
    Reparent: (request: unknown) => {
      reparent.calls.push(request);
      return reparent.answer instanceof Error ? Promise.reject(reparent.answer) : Promise.resolve(reparent.answer);
    },
  },
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));

beforeEach(() => {
  resetFakes();
  reparent.calls.length = 0;
  reparent.answer = { revision: 4 };
});
afterEach(cleanup);

function videoOf(fields: Partial<VideoResponse> & Pick<VideoResponse, "id" | "title">): VideoResponse {
  return {
    parentVideoId: null,
    cutTimeMs: null,
    term: null,
    state: "ready",
    durationMs: 180_000,
    needsCutCheck: false,
    watched: [],
    failed: false,
    revision: 0,
    collapsed: false,
    startImage: null,
    cutImage: null,
    contentRevision: 1,
    embedUrl: null,
    ...fields,
  };
}

// A（元の動画）から B が、B から C が、A から X が派生している。M は作成中の A の派生、R2 は別の元の動画（長さ 1 分）
const a = videoOf({ id: "a", title: "A" });
const r2 = videoOf({ id: "r2", title: "R2", durationMs: 60_000 });
const b = videoOf({ id: "b", title: "B", parentVideoId: "a", cutTimeMs: 134_000, term: "io.Reader", revision: 3 });
const c = videoOf({ id: "c", title: "C", parentVideoId: "b", cutTimeMs: 1000, term: "Read" });
const x = videoOf({ id: "x", title: "X", parentVideoId: "a", cutTimeMs: 5000, term: "Copy" });
const m = videoOf({
  id: "m",
  title: "M",
  parentVideoId: "a",
  cutTimeMs: 0,
  term: "Pipe",
  state: "making",
  durationMs: 0,
});
// 子が親より先に並ぶ一覧でも、子孫を除けることを確かめるため C を先に置く
const videos = [c, a, r2, b, x, m];

type Reparent = ReturnType<typeof useVideoReparent>;

// フックを呼んで付け替え先と時刻の欄を置くだけの部品。フォーカスの行き先を見るため
function renderReparent(target: VideoResponse = b) {
  const closed: string[] = [];
  const current: { value: Reparent | undefined } = { value: undefined };
  function Harness() {
    const state = useVideoReparent({
      video: target,
      videos,
      onClose: () => {
        closed.push("closed");
      },
    });
    current.value = state;
    return (
      <>
        <select ref={state.parentRef} aria-label="付け替え先の動画" />
        <input ref={state.timeRef} aria-label="時刻" />
        <button type="button">ほか</button>
      </>
    );
  }
  const { wrapper } = queryWrapper();
  const view = render(<Harness />, { wrapper });
  const get = () => {
    if (current.value === undefined) {
      throw new Error("フックが呼ばれていない");
    }
    return current.value;
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, closed, get, submit };
}

function focusedLabel(): string | null {
  return document.activeElement?.getAttribute("aria-label") ?? null;
}

describe("reparentChoices", () => {
  it("自分と自分の子孫と、完了でない動画を除き、今の切り出し元を先頭にほかを一覧の順に並べる", () => {
    expect(reparentChoices(videos, b).map((v) => v.id)).toStrictEqual(["a", "r2", "x"]);
    expect(reparentChoices(videos, c).map((v) => v.id)).toStrictEqual(["b", "a", "r2", "x"]);
  });
});

describe("useVideoReparent", () => {
  it("開いたときは今の切り出し元と時刻を欄に入れ、付け替え先の欄に autofocus を付ける（showModal が移す）", () => {
    const { get, getByLabelText } = renderReparent();
    expect(get().parentId).toBe("a");
    expect(get().time).toBe("2:14");
    expect(get().currentText).toBe("A の 2:14 から");
    expect(getByLabelText("付け替え先の動画").hasAttribute("autofocus")).toBe(true);
  });

  it("付け替え先と時刻を送り、知らせて閉じる", async () => {
    const { get, submit, closed } = renderReparent();
    act(() => {
      get().changeParentId("r2");
      get().changeTime("0:30");
    });
    await submit();
    expect(reparent.calls).toStrictEqual([
      { videoId: "b", newParentVideoId: "r2", newCutTimeMs: 30_000, expectedRevision: 3 },
    ]);
    expect(shownToasts).toStrictEqual([{ message: "「B」を付け替えました" }]);
    expect(closed).toStrictEqual(["closed"]);
  });

  it.each([
    { name: "形が違う", time: "abc" },
    { name: "選んだ付け替え先の長さ以上", time: "1:00" },
  ])("時刻が$nameなら送らず、時刻の欄の下に範囲を出して時刻の欄へ移す", async ({ time }) => {
    const { get, submit, closed } = renderReparent();
    act(() => {
      get().changeParentId("r2");
      get().changeTime(time);
    });
    await submit();
    expect(reparent.calls).toStrictEqual([]);
    expect(get().timeError).toBe("0:00〜0:59 の分:秒で入れてください。");
    expect(focusedLabel()).toBe("時刻");
    expect(closed).toStrictEqual([]);
  });

  it.each([
    { code: "CYCLE", field: "parentError", focus: "付け替え先の動画", text: "自分の派生には付け替えられません。" },
    { code: "VIDEO_INVALID_CUT_TIME_MS", field: "timeError", focus: "時刻", text: "時刻が動画の長さの外です。" },
  ] as const)("$code で断られたら、その欄の下に文を出して欄へ移す", async ({ code, field, focus, text }) => {
    reparent.answer = appError(code);
    const { get, submit, closed } = renderReparent();
    await submit();
    expect(get()[field]?.startsWith(text)).toBe(true);
    expect(get().bannerText).toBeNull();
    expect(focusedLabel()).toBe(focus);
    expect(closed).toStrictEqual([]);
  });

  it.each(["STATE_CONFLICT", "REVISION_CONFLICT", "VIDEO_NOT_FOUND", "SAVE_FAILED"])(
    "%s で断られたら Banner に出して閉じない",
    async (code) => {
      reparent.answer = appError(code);
      const { get, submit, closed } = renderReparent();
      await submit();
      expect(get().bannerText).not.toBeNull();
      expect(get().parentError).toBeUndefined();
      expect(get().timeError).toBeUndefined();
      expect(closed).toStrictEqual([]);
    },
  );
});
