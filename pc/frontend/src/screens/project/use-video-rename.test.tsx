import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useVideoRename } from "./use-video-rename";
import { answerRename, appError, queryWrapper, renamedVideos, resetFakes, shownToasts } from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fakes")).fakeVideoService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const video: VideoResponse = {
  id: "v1",
  parentVideoId: null,
  cutTimeMs: null,
  term: null,
  title: "第1回 fmt",
  state: "ready",
  durationMs: 180_000,
  needsCutCheck: false,
  watched: [],
  failed: false,
  revision: 3,
  collapsed: false,
  startImage: null,
  cutImage: null,
  contentRevision: 1,
  embedUrl: null,
};

type Rename = ReturnType<typeof useVideoRename>;

// フックを呼んで題の欄とほかの欄を置くだけの部品。フォーカスの行き先を見るため
function renderRename(target: VideoResponse = video) {
  const closed: string[] = [];
  const current: { value: Rename | undefined } = { value: undefined };
  function Harness({ value }: { value: VideoResponse }) {
    const rename = useVideoRename({
      video: value,
      onClose: () => {
        closed.push("closed");
      },
    });
    current.value = rename;
    const { titleRef } = rename;
    return (
      <>
        <input ref={titleRef} aria-label="動画の題" />
        <button type="button">ほか</button>
      </>
    );
  }
  const { wrapper } = queryWrapper();
  const view = render(<Harness value={target} />, { wrapper });
  const get = () => {
    if (current.value === undefined) {
      throw new Error("フックが呼ばれていない");
    }
    return current.value;
  };
  const type = (title: string) => {
    act(() => {
      get().changeTitle(title);
    });
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, closed, get, type, submit, Harness };
}

function focusedLabel(): string | null {
  return document.activeElement?.getAttribute("aria-label") ?? null;
}

describe("useVideoRename", () => {
  it("開いたときは今の題を欄に入れ、題の欄に autofocus を付ける（showModal が移す）", () => {
    const { get, getByLabelText } = renderRename();
    expect(get().title).toBe("第1回 fmt");
    expect(getByLabelText("動画の題").hasAttribute("autofocus")).toBe(true);
  });

  it("題と開いたときの版を送り、変えたことを知らせて閉じる", async () => {
    answerRename({ revision: 4 });
    const { type, submit, closed } = renderRename();

    type("  fmt のしくみ ");
    await submit();

    expect(renamedVideos).toEqual([{ videoId: "v1", title: "  fmt のしくみ ", expectedRevision: 3 }]);
    expect(shownToasts).toEqual([{ message: "名前を「fmt のしくみ」に変えました" }]);
    expect(closed).toEqual(["closed"]);
  });

  it("題が空白だけなら送らず、題の欄の下に誤りを出して題の欄へ移る", async () => {
    const { type, submit, get, getByRole, closed } = renderRename();
    getByRole("button", { name: "ほか" }).focus();

    type("   ");
    await submit();

    expect(renamedVideos).toEqual([]);
    expect(get().titleError).toBe("題を入れてください。");
    expect(focusedLabel()).toBe("動画の題");
    expect(closed).toEqual([]);

    // 題を入れ直すと誤りは消える
    type("新しい題");
    expect(get().titleError).toBeUndefined();
  });

  const failures: Array<{
    name: string;
    code: string;
    wantTitleError: string | undefined;
    wantBanner: string | undefined;
    wantFocus: string;
  }> = [
    {
      name: "題のコードなら、題の欄の下に出して題の欄へ移る",
      code: "VIDEO_INVALID_TITLE",
      wantTitleError: "題が正しくありません。前後の空白を除いて、1文字以上100文字以下で入れてください。",
      wantBanner: undefined,
      wantFocus: "動画の題",
    },
    {
      name: "版が違えば Banner に出し、フォーカスは動かさない",
      code: "REVISION_CONFLICT",
      wantTitleError: undefined,
      wantBanner: "別の画面で変わりました。",
      wantFocus: "ほか",
    },
    {
      name: "動画が無ければ Banner に出す",
      code: "VIDEO_NOT_FOUND",
      wantTitleError: undefined,
      wantBanner: "動画が見つかりませんでした。",
      wantFocus: "ほか",
    },
    {
      name: "保存できなければ Banner に出す",
      code: "SAVE_FAILED",
      wantTitleError: undefined,
      wantBanner: "保存できませんでした。",
      wantFocus: "ほか",
    },
  ];

  for (const tt of failures) {
    it(tt.name, async () => {
      answerRename(appError(tt.code));
      const { submit, get, getByRole, closed } = renderRename();
      getByRole("button", { name: "ほか" }).focus();

      await submit();

      expect(get().titleError).toBe(tt.wantTitleError);
      expect(get().bannerText?.title).toBe(tt.wantBanner);
      expect(focusedLabel() ?? document.activeElement?.textContent).toBe(tt.wantFocus);
      expect(shownToasts).toEqual([]);
      expect(closed).toEqual([]);
    });
  }

  it("版が違って断られた後は、読み直した新しい版で送り直し、入れた題は残す", async () => {
    answerRename(appError("REVISION_CONFLICT"));
    const { type, submit, get, rerender, Harness } = renderRename();
    type("fmt のしくみ");
    await submit();

    rerender(<Harness value={{ ...video, revision: 5 }} />);
    expect(get().title).toBe("fmt のしくみ");

    answerRename({ revision: 6 });
    await submit();
    expect(renamedVideos).toEqual([
      { videoId: "v1", title: "fmt のしくみ", expectedRevision: 3 },
      { videoId: "v1", title: "fmt のしくみ", expectedRevision: 5 },
    ]);
    expect(get().bannerText).toBeNull();
  });
});
