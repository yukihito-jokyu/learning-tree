import { act, cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { formatsRuleText, useVideoExport } from "./use-video-export";
import {
  answerExport,
  answerSettings,
  appError,
  exportedVideos,
  holdSettings,
  navigations,
  queryWrapper,
  resetFakes,
  shownToasts,
  toastActions,
} from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fakes")).fakeVideoService,
  AppSettingService: (await import("./video-fakes")).fakeAppSettingService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));
vi.mock("@tanstack/react-router", async () => ({
  useNavigate: (await import("./video-fakes")).fakeUseNavigate,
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

type Export = ReturnType<typeof useVideoExport>;

// フックを呼んで最初の形式の欄とほかの欄を置くだけの部品。フォーカスの行き先を見るため
function renderExport() {
  const closed: string[] = [];
  const current: { value: Export | undefined } = { value: undefined };
  function Harness() {
    const exporting = useVideoExport({
      video,
      onClose: () => {
        closed.push("closed");
      },
    });
    current.value = exporting;
    return (
      <>
        <input ref={exporting.firstFormatRef} type="checkbox" aria-label="MP4" />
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
  const toggle = (format: string) => {
    act(() => {
      get().toggle(format);
    });
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, closed, get, toggle, submit };
}

function focusedLabel(): string | null {
  return document.activeElement?.getAttribute("aria-label") ?? null;
}

describe("useVideoExport", () => {
  it("開いたときは MP4 を選んでおき、最初の形式の欄に autofocus を付ける（showModal が移す）", () => {
    const { get, getByLabelText } = renderExport();
    expect(get().formats).toEqual(["mp4"]);
    expect(get().formatsError).toBeUndefined();
    expect(getByLabelText("MP4").hasAttribute("autofocus")).toBe(true);
  });

  it("選んだ形式を送り、作成キューに入れたことを「キューを見る」付きで知らせて閉じる", async () => {
    answerExport({ requestId: "r1" });
    const { submit, closed } = renderExport();

    await submit();

    expect(exportedVideos).toEqual([{ videoId: "v1", formats: ["mp4"] }]);
    expect(shownToasts).toEqual([
      { message: "「第1回 fmt」の書き出しを作成キューに入れました", action: "キューを見る" },
    ]);
    expect(closed).toEqual(["closed"]);

    toastActions[0]?.();
    expect(navigations).toEqual([{ to: "/queue" }]);
  });

  it("PowerPoint を足すと、選んだ順によらず選択肢の並びで両方を送る", async () => {
    answerExport({ requestId: "r1" });
    const { toggle, submit, get } = renderExport();

    toggle("mp4");
    toggle("pptx");
    toggle("mp4");
    expect(get().formats).toEqual(["mp4", "pptx"]);
    await submit();

    expect(exportedVideos).toEqual([{ videoId: "v1", formats: ["mp4", "pptx"] }]);
  });

  it("MP4 を外して PowerPoint だけを送れる", async () => {
    answerExport({ requestId: "r1" });
    const { toggle, submit, get } = renderExport();

    toggle("pptx");
    toggle("mp4");
    expect(get().formats).toEqual(["pptx"]);
    expect(get().formatsError).toBeUndefined();
    await submit();

    expect(exportedVideos).toEqual([{ videoId: "v1", formats: ["pptx"] }]);
  });

  it("形式を1つも選んでいなければ形式の下に誤りを出し、送らずに最初の形式へ移る。選び直すと誤りは消える", async () => {
    const { toggle, submit, get, getByRole, closed } = renderExport();
    getByRole("button", { name: "ほか" }).focus();

    toggle("mp4");
    expect(get().formatsError).toBe(formatsRuleText);
    await submit();

    expect(exportedVideos).toEqual([]);
    expect(focusedLabel()).toBe("MP4");
    expect(closed).toEqual([]);

    toggle("mp4");
    expect(get().formats).toEqual(["mp4"]);
    expect(get().formatsError).toBeUndefined();
  });

  const failures: Array<{
    name: string;
    code: string;
    wantFormatsError: string | undefined;
    wantBanner: string | undefined;
    wantFocus: string;
  }> = [
    {
      name: "形式が正しくないと断られたら、形式の下に出して最初の形式へ移る",
      code: "REQUEST_INVALID_FORMATS",
      wantFormatsError: "書き出す形式が正しくありません。形式を1つ以上選んでください。",
      wantBanner: undefined,
      wantFocus: "MP4",
    },
    {
      name: "動画が完了でなくなっていたら、Banner に出してフォーカスは動かさない",
      code: "STATE_CONFLICT",
      wantFormatsError: undefined,
      wantBanner: "今の状態ではこの操作はできません。",
      wantFocus: "ほか",
    },
    {
      name: "動画が消されていたら、Banner に出す",
      code: "VIDEO_NOT_FOUND",
      wantFormatsError: undefined,
      wantBanner: "動画が見つかりませんでした。",
      wantFocus: "ほか",
    },
  ];

  it.each(failures)("$name", async ({ code, wantFormatsError, wantBanner, wantFocus }) => {
    answerExport(appError(code));
    const { submit, get, getByRole, closed } = renderExport();
    getByRole("button", { name: "ほか" }).focus();

    await submit();

    expect(get().formatsError).toBe(wantFormatsError);
    expect(get().bannerText?.title).toBe(wantBanner);
    expect(focusedLabel() ?? document.activeElement?.textContent).toBe(wantFocus);
    expect(shownToasts).toEqual([]);
    expect(closed).toEqual([]);
  });
});

describe("useVideoExport の初めの形式", () => {
  const defaults: Array<{ name: string; settings: Array<{ key: string; value: string }>; want: string[] }> = [
    { name: "既定の書き出しを保存していなければ MP4 だけを選んでおく", settings: [], want: ["mp4"] },
    {
      name: "既定の書き出しが MP4 だけなら MP4 だけを選んでおく",
      settings: [{ key: "default_export", value: "mp4" }],
      want: ["mp4"],
    },
    {
      name: "既定の書き出しが MP4 と PowerPoint なら両方を選んでおく",
      settings: [{ key: "default_export", value: "mp4,pptx" }],
      want: ["mp4", "pptx"],
    },
  ];

  for (const tt of defaults) {
    it(tt.name, async () => {
      answerSettings(tt.settings);
      const { get } = renderExport();
      await waitFor(() => {
        expect(get().formats).toEqual(tt.want);
      });
    });
  }

  it("設定を読み込む前に開いても、読み込んだ後は既定の書き出しを選んでおく", async () => {
    answerSettings([{ key: "default_export", value: "mp4,pptx" }]);
    const release = holdSettings();
    const { get } = renderExport();
    expect(get().formats).toEqual(["mp4"]);

    release();

    await waitFor(() => {
      expect(get().formats).toEqual(["mp4", "pptx"]);
    });
  });

  it("選び直した後に設定を読み込んでも、選び直した形式のままにする", async () => {
    answerSettings([{ key: "default_export", value: "mp4,pptx" }]);
    const release = holdSettings();
    const { get, toggle } = renderExport();
    toggle("mp4");
    expect(get().formats).toEqual([]);

    // 設定の答えを返し、読み込みが済むまで待つ
    await act(async () => {
      release();
      await new Promise((resolve) => {
        setTimeout(resolve, 0);
      });
    });

    expect(get().formats).toEqual([]);
  });
});
