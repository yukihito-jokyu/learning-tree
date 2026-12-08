import { act, cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type {
  VideoFixContentResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { emptyRuleText, useVideoFix } from "./use-video-fix";
import {
  answerFixContent,
  answerUpdate,
  appError,
  fixCalls,
  navigations,
  queryWrapper,
  resetFakes,
  shownToasts,
  toastActions,
} from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fakes")).fakeVideoService,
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
};

const content: VideoFixContentResponse = {
  contentRevision: 2,
  scenes: [
    {
      sceneId: "intro",
      texts: [
        { elementId: "0:aaaaaaaaaaaa", kind: "text", value: "はじめに" },
        { elementId: "1:bbbbbbbbbbbb", kind: "code", value: "fmt.Println()" },
      ],
      narrations: [{ elementId: "0:cccccccccccc", kind: "narration", value: "最初の文です。" }],
    },
    {
      sceneId: "end",
      texts: [{ elementId: "0:dddddddddddd", kind: "text", value: "まとめ" }],
      narrations: [],
    },
  ],
};

type Fix = ReturnType<typeof useVideoFix>;

// フックを呼んで欄を置くだけの部品。フォーカスの行き先を見るため、欄の名前を aria-label にする
async function renderFix() {
  const closed: string[] = [];
  const saved: string[] = [];
  const current: { value: Fix | undefined } = { value: undefined };
  function Harness() {
    const fix = useVideoFix({
      video,
      onClose: () => {
        closed.push("closed");
      },
      onSaved: (videoId) => {
        saved.push(videoId);
      },
    });
    current.value = fix;
    return (
      <>
        {fix.scenes.flatMap((scene) =>
          scene.fields.map((field) => (
            <input key={field.key} ref={fix.fieldRef(field.key)} aria-label={`${scene.label} ${field.label}`} />
          )),
        )}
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
  await waitFor(() => {
    expect(get().status).toBe("success");
  });
  const change = (scene: number, field: number, value: string) => {
    const key = get().scenes[scene]?.fields[field]?.key ?? "";
    act(() => {
      get().change(key, value);
    });
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, closed, saved, get, change, submit };
}

// 場面を「場面の名前と欄の名前の一覧」にする
function describeScenes(scenes: Fix["scenes"]) {
  return scenes.map((scene) => [scene.label, scene.fields.map((field) => field.label)]);
}

// 中核へ送った保存の要求
function updates(): unknown[] {
  return fixCalls.filter((call) => call.op === "Update").map((call) => call.request);
}

// 中核から手直しの中身を読んだ回数
function reads(): number {
  return fixCalls.filter((call) => call.op === "ListFixContent").length;
}

function focusedLabel(): string | null {
  return document.activeElement?.getAttribute("aria-label") ?? null;
}

describe("useVideoFix", () => {
  it("場面ごとに文字・コード・ナレーションの欄を並べ、開くと最初の場面の文字へ移る", async () => {
    answerFixContent(content);
    const { get } = await renderFix();

    expect(describeScenes(get().scenes)).toEqual([
      ["場面 1", ["文字 1", "コード 1", "ナレーション 1"]],
      ["場面 2", ["文字 1"]],
    ]);
    expect(get().scenes[0]?.fields[1]?.multiline).toBe(true);
    expect(focusedLabel()).toBe("場面 1 文字 1");
  });
});

describe("useVideoFix の保存", () => {
  const saves: Array<{
    name: string;
    scene: number;
    field: number;
    value: string;
    answer: unknown;
    wantEdit: object;
    wantRemake: boolean;
    wantToast: { message: string; action?: string };
  }> = [
    {
      name: "文字だけを直したら依頼は作られず、保存したことだけを示す",
      scene: 1,
      field: 0,
      value: "おわりに",
      answer: { contentRevision: 3, requestId: null },
      wantEdit: { sceneId: "end", target: "text", elementId: "0:dddddddddddd", value: "おわりに" },
      wantRemake: false,
      wantToast: { message: "「第1回 fmt」の手直しを保存しました" },
    },
    {
      name: "ナレーションを直したら声を作り直すと示し、作成キューに入れたことを「キューを見る」付きで示す",
      scene: 0,
      field: 2,
      value: "直した文です。",
      answer: { contentRevision: 3, requestId: "r1" },
      wantEdit: { sceneId: "intro", target: "narration", elementId: "0:cccccccccccc", value: "直した文です。" },
      wantRemake: true,
      wantToast: {
        message: "「第1回 fmt」の手直しを保存し、声の作り直しを作成キューに入れました",
        action: "キューを見る",
      },
    },
  ];

  it.each(saves)("$name", async ({ scene, field, value, answer, wantEdit, wantRemake, wantToast }) => {
    answerFixContent(content);
    answerUpdate(answer);
    const { get, change, submit, closed, saved } = await renderFix();

    change(scene, field, value);
    expect(get().scenes[scene]?.remakesVoice).toBe(wantRemake);
    await submit();

    expect(updates()).toEqual([{ videoId: "v1", expectedContentRevision: 2, edits: [wantEdit] }]);
    expect(shownToasts).toEqual([wantToast]);
    expect(saved).toEqual(["v1"]);
    expect(closed).toEqual(["closed"]);
    if (wantToast.action !== undefined) {
      toastActions[0]?.();
      expect(navigations).toEqual([{ to: "/queue" }]);
    }
  });

  it("直した文を空にしたらその欄の下に誤りを出し、送らずにその欄へ移る", async () => {
    answerFixContent(content);
    const { get, change, submit, getByRole, closed } = await renderFix();
    getByRole("button", { name: "ほか" }).focus();

    change(0, 1, "  ");
    expect(get().scenes[0]?.fields[1]?.error).toBe(emptyRuleText);
    await submit();

    expect(updates()).toEqual([]);
    expect(focusedLabel()).toBe("場面 1 コード 1");
    expect(closed).toEqual([]);
  });

  it("直したところが無ければ送らずに閉じる", async () => {
    answerFixContent(content);
    const { change, submit, closed } = await renderFix();

    change(0, 0, "はじめに");
    await submit();

    expect(updates()).toEqual([]);
    expect(closed).toEqual(["closed"]);
  });
});

describe("useVideoFix の保存していない直し", () => {
  it("直した文があれば保存していない直しがあるとし、元の文に戻せば無いとする", async () => {
    answerFixContent(content);
    const { get, change } = await renderFix();
    expect(get().unsaved).toBe(false);

    change(0, 0, "fmt の書式");
    expect(get().unsaved).toBe(true);

    change(0, 0, "はじめに");
    expect(get().unsaved).toBe(false);
  });
});

describe("useVideoFix の誤り", () => {
  const failures: Array<{
    name: string;
    code: string;
    currentState?: string;
    wantBanner: string;
    wantReads: number;
  }> = [
    {
      name: "内容の版が違えば「動画が変わりました」と示して読み直す",
      code: "REVISION_CONFLICT",
      wantBanner: "動画が変わりました。",
      wantReads: 2,
    },
    {
      name: "動画の依頼が進んでいれば「この動画の依頼が進んでいます」と示す",
      code: "STATE_CONFLICT",
      wantBanner: "この動画の依頼が進んでいます。",
      wantReads: 2,
    },
    {
      // 前の声の作り直しの写しが残って断られたときは、待っても抜けられないので、開き直す道を示す（PR #220 の2回目の見直しの2）
      name: "前の声の作り直しを戻せていなければ、開き直す道を示す",
      code: "STATE_CONFLICT",
      currentState: "failed",
      wantBanner: "前の声の作り直しを戻せていません。",
      wantReads: 2,
    },
    {
      name: "保存できなければ保存の誤りを示す",
      code: "SAVE_FAILED",
      wantBanner: "保存できませんでした。",
      wantReads: 2,
    },
  ];

  it.each(failures)("$name", async ({ code, currentState, wantBanner, wantReads }) => {
    answerFixContent(content);
    answerUpdate(currentState === undefined ? appError(code) : new Error(code, { cause: { code, currentState } }));
    const { get, change, submit, closed, saved } = await renderFix();

    change(1, 0, "おわりに");
    await submit();

    expect(get().bannerText?.title).toBe(wantBanner);
    await waitFor(() => {
      expect(reads()).toBe(wantReads);
    });
    // 読み直しても、変わっていない欄の直した文は残す
    expect(get().scenes[1]?.fields[0]?.value).toBe("おわりに");
    expect(shownToasts).toEqual([]);
    expect(saved).toEqual([]);
    expect(closed).toEqual([]);
  });

  it("中身を読めなければ読み込みの誤りを返し、もう一度読める", async () => {
    answerFixContent(appError("VIDEO_NOT_FOUND"), content);
    const { wrapper } = queryWrapper();
    const current: { value: Fix | undefined } = { value: undefined };
    function Harness() {
      current.value = useVideoFix({ video, onClose: vi.fn<() => void>(), onSaved: vi.fn<(id: string) => void>() });
      return null;
    }
    render(<Harness />, { wrapper });

    await waitFor(() => {
      expect(current.value?.loadErrorText?.title).toBe("動画が見つかりませんでした。");
    });
    act(() => {
      current.value?.retry();
    });
    await waitFor(() => {
      expect(current.value?.status).toBe("success");
    });
  });
});
