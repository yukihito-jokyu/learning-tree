import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { instructionEmptyText, unsavedFixText, useVideoInstructFix } from "./use-video-instruct-fix";
import {
  answerCreate,
  appError,
  createdRequests,
  navigations,
  queryWrapper,
  resetFakes,
  shownToasts,
  toastActions,
} from "./video-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./video-fakes")).fakeRequestService,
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

// 既定の AI は Codex。Codex は一覧を読めていて、Claude Code は一覧が空
const settings: AppSettingResponse[] = [
  { key: "default_agent", value: "codex" },
  { key: "default_model_codex", value: "gpt-5" },
];
const connections: AgentConnectionResponse[] = [
  { agent: "claude_code", state: "disconnected", reason: "login_required", models: [] },
  {
    agent: "codex",
    state: "connected",
    reason: "",
    models: [
      { value: "gpt-5", name: "GPT-5" },
      { value: "gpt-5-mini", name: "GPT-5 mini" },
    ],
  },
];

type InstructFix = ReturnType<typeof useVideoInstructFix>;

// フックを呼んで欄を置くだけの部品。フォーカスの行き先を見るため、欄に ref と名前を付ける
function renderInstruct(unsaved = false) {
  const requested: string[] = [];
  const current: { value: InstructFix | undefined } = { value: undefined };
  function Harness() {
    const fix = useVideoInstructFix({
      projectId: "p1",
      video,
      settings,
      connections,
      unsaved,
      onRequested: () => {
        requested.push("requested");
      },
    });
    current.value = fix;
    return (
      <>
        <textarea ref={fix.instructionRef} aria-label="直したいこと" />
        <select ref={fix.modelRef} aria-label="モデル" />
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
  const type = (value: string) => {
    act(() => {
      get().changeInstruction(value);
    });
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, requested, get, type, submit };
}

describe("useVideoInstructFix", () => {
  it("保存していない直しがあれば頼めなくし、先に保存するよう示す。押されても送らない", async () => {
    const { get, type, submit, requested } = renderInstruct(true);
    type("2つ目の場面の図を大きくして");

    expect(get().blockedText).toBe(unsavedFixText);
    await submit();

    expect(createdRequests).toEqual([]);
    expect(requested).toEqual([]);
  });

  it("保存していない直しが無ければ、先に保存するよう示さない", () => {
    const { get } = renderInstruct();

    expect(get().blockedText).toBeNull();
  });

  it("AI は設定の既定、モデルは既定のモデルを初めに選び、選択肢はそのAIの今の一覧にする", () => {
    const { get } = renderInstruct();

    expect(get().agentLabel).toBe("Codex");
    expect(get().model).toBe("gpt-5");
    expect(get().modelChoices.map((c) => c.label)).toEqual(["指定しない（AIの既定）", "GPT-5", "GPT-5 mini"]);
  });

  it("直したいことと選んだモデルで指示での手直しを頼み、作成キューに入れたことを「キューを見る」付きで知らせて閉じる", async () => {
    answerCreate({ requestId: "r9", videoId: "v1" });
    const { get, type, submit, requested } = renderInstruct();
    type("2つ目の場面の図を大きくして");
    act(() => {
      get().changeModel("gpt-5-mini");
    });

    await submit();

    expect(createdRequests).toEqual([
      {
        kind: "instruct_fix",
        projectId: "p1",
        templateId: "",
        title: "",
        description: "",
        parentVideoId: "",
        cutTimeMs: null,
        term: "",
        videoId: "v1",
        instruction: "2つ目の場面の図を大きくして",
        agent: "codex",
        model: "gpt-5-mini",
      },
    ]);
    expect(shownToasts).toEqual([{ message: "「第1回 fmt」の手直しを作成キューに入れました", action: "キューを見る" }]);
    expect(requested).toEqual(["requested"]);

    toastActions[0]?.();
    expect(navigations).toEqual([{ to: "/queue" }]);
  });

  it("「指定しない」を選べばモデルを null で送る", async () => {
    answerCreate({ requestId: "r9", videoId: "v1" });
    const { get, type, submit } = renderInstruct();
    type("直す");
    act(() => {
      get().changeModel("");
    });

    await submit();

    expect(createdRequests).toEqual([expect.objectContaining({ model: null })]);
  });

  it("空白だけなら送らず、欄の下に誤りを出して欄へ移り、直すと消える", async () => {
    const { get, type, submit, getByLabelText, requested } = renderInstruct();
    type("  ");

    await submit();

    expect(createdRequests).toEqual([]);
    expect(get().instructionError).toBe(instructionEmptyText);
    expect(document.activeElement).toBe(getByLabelText("直したいこと"));
    expect(requested).toEqual([]);

    type("直す");
    expect(get().instructionError).toBeUndefined();
  });

  const fieldFailures = [
    { name: "モデルが使えなければ、モデルの欄の下に出して欄へ移る", code: "REQUEST_INVALID_MODEL", label: "モデル" },
    {
      name: "直したいことが長すぎれば、その欄の下に出して欄へ移る",
      code: "REQUEST_INVALID_INSTRUCTION",
      label: "直したいこと",
    },
  ];
  it.each(fieldFailures)("$name。閉じず、知らせない", async ({ code, label }) => {
    answerCreate(appError(code));
    const { get, type, submit, getByLabelText, requested } = renderInstruct();
    type("直す");

    await submit();

    expect(document.activeElement).toBe(getByLabelText(label));
    expect(get().bannerText).toBeNull();
    expect(label === "モデル" ? get().modelError : get().instructionError).toMatch(/^.+。/u);
    expect(shownToasts).toEqual([]);
    expect(requested).toEqual([]);
  });

  const bannerFailures = [
    {
      name: "進行中の依頼があれば、依頼が進んでいることを示す",
      error: Object.assign(appError("STATE_CONFLICT"), {
        cause: { code: "STATE_CONFLICT", currentState: "ready" },
      }),
      title: "この動画の依頼が進んでいます。",
      description: "依頼が終わってから、もう一度頼んでください。",
    },
    {
      name: "前の声の作り直しの写しが残っていれば、開き直す道を示す",
      error: Object.assign(appError("STATE_CONFLICT"), {
        cause: { code: "STATE_CONFLICT", currentState: "canceled" },
      }),
      title: "前の声の作り直しを戻せていません。",
      description: "PCアプリを開き直すと、作り直す前の動画に戻します。戻してから、もう一度頼んでください。",
    },
  ];
  it.each(bannerFailures)("$name。閉じない", async ({ error, title, description }) => {
    answerCreate(error);
    const { get, type, submit, requested } = renderInstruct();
    type("直す");

    await submit();

    expect(get().bannerText).toEqual({ title, description });
    expect(get().instructionError).toBeUndefined();
    expect(requested).toEqual([]);
  });
});
