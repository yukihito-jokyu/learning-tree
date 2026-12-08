import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { disconnectedAgentText } from "./video-create-fields";
import type { VideoCreateField } from "./video-create-fields";
import type { VideoCreateValues } from "./use-video-create-form";
import { useVideoCreateForm } from "./use-video-create-form";
import { appError, project, template } from "./video-fakes";

afterEach(cleanup);

type Form = ReturnType<typeof useVideoCreateForm>;
type Props = {
  project?: ProjectResponse;
  templates?: TemplateResponse[];
  settings?: AppSettingResponse[];
  connections?: AgentConnectionResponse[];
  error?: unknown;
  dialogOpen?: boolean;
};

const templates = [
  template({ id: "t1", name: "3分の解説" }),
  template({ id: "t2", name: "5分の解説" }),
  template({ id: "draft", state: "draft" }),
  template({ id: "derive", kind: "derive" }),
];

// フックの今の答えを外へ出し、dialog の中に欄（フォーカスの行き先）と、題の欄に結んだ誤りの文だけを置く
function renderForm(props: Props = {}) {
  const sent: VideoCreateValues[] = [];
  let invalidCount = 0;
  const answer: { field: VideoCreateField | undefined } = { field: undefined };
  const latest: { current: Form | null } = { current: null };
  function Harness({ error = null, dialogOpen = false, ...rest }: Props) {
    latest.current = useVideoCreateForm({
      project: rest.project ?? project(),
      templates: rest.templates ?? templates,
      settings: rest.settings ?? [],
      connections: rest.connections ?? [],
      error,
      onSubmit: (values) => {
        sent.push(values);
        return Promise.resolve(answer.field);
      },
      onInvalid: () => {
        invalidCount += 1;
      },
    });
    const { titleRef, descriptionRef, templateRef, agentRef, modelRef, titleError } = latest.current;
    return (
      <dialog open={dialogOpen}>
        <button type="button">ほかの所</button>
        <input
          aria-label="題"
          ref={titleRef}
          aria-invalid={titleError === undefined ? undefined : true}
          aria-describedby={titleError === undefined ? undefined : "title-error"}
        />
        {titleError === undefined ? null : <p id="title-error">{titleError}</p>}
        <textarea aria-label="解説する内容" ref={descriptionRef} />
        <select aria-label="テンプレート" ref={templateRef} />
        <input type="radio" aria-label="作成のAI" ref={agentRef} />
        <select aria-label="モデル" ref={modelRef} />
      </dialog>
    );
  }
  const view = render(<Harness {...props} />);
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const submit = async (title: string) => {
    act(() => {
      hook().changeTitle(title);
    });
    await act(async () => {
      await hook().submit();
    });
  };
  return {
    hook,
    submit,
    sent,
    answer,
    invalidCount: () => invalidCount,
    rerender: (next: Props) => {
      view.rerender(<Harness {...next} />);
    },
  };
}

const focusTarget = (name: string) => screen.queryByLabelText(name) ?? screen.getByRole("button", { name });

describe("useVideoCreateForm の初めの値", () => {
  const cases: Array<{
    name: string;
    project: ProjectResponse;
    settings: AppSettingResponse[];
    wantTemplate: string;
    wantAgent: string;
    wantChoices: string[];
  }> = [
    {
      name: "選べるのは元の動画用の保存済みだけで、プロジェクトの既定を選び、作成の AI は設定の既定にする",
      project: project({ defaultRootTemplateId: "t2" }),
      settings: [{ key: "default_agent", value: "codex" }],
      wantTemplate: "t2",
      wantAgent: "codex",
      wantChoices: ["t1", "t2"],
    },
    {
      name: "既定が無ければ選べる最初のテンプレートと Claude Code にする",
      project: project(),
      settings: [],
      wantTemplate: "t1",
      wantAgent: "claude_code",
      wantChoices: ["t1", "t2"],
    },
    {
      name: "既定が選べない（下書き）なら選べる最初のテンプレートにする",
      project: project({ defaultRootTemplateId: "draft" }),
      settings: [{ key: "default_agent", value: "unknown" }],
      wantTemplate: "t1",
      wantAgent: "claude_code",
      wantChoices: ["t1", "t2"],
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { hook } = renderForm({ project: tt.project, settings: tt.settings });

      expect(hook().templateId).toBe(tt.wantTemplate);
      expect(hook().selected?.id).toBe(tt.wantTemplate);
      expect(hook().agent).toBe(tt.wantAgent);
      expect(hook().choices.map((t) => t.id)).toEqual(tt.wantChoices);
    });
  }

  it("選べるテンプレートが無ければ、選んでいるものは無い", () => {
    const { hook } = renderForm({ templates: [template({ id: "draft", state: "draft" })] });

    expect(hook().selected).toBeUndefined();
  });
});

describe("useVideoCreateForm の開いたときのフォーカス", () => {
  it("読み込み済みで閉じた dialog の中に付いたら、題の欄に autofocus を付けて showModal に移させる", () => {
    renderForm();

    const title = screen.getByLabelText<HTMLInputElement>("題");
    expect(title.autofocus).toBe(true);
    expect(document.activeElement).not.toBe(title);
  });

  it("読み込みを待って開いた dialog の中に付いたら、題の欄へ移る。描き直しても奪わない", () => {
    const { rerender } = renderForm({ dialogOpen: true });
    expect(document.activeElement).toBe(screen.getByLabelText("題"));

    screen.getByLabelText<HTMLTextAreaElement>("解説する内容").focus();
    rerender({ dialogOpen: true, error: appError("INTERNAL") });

    expect(document.activeElement).toBe(screen.getByLabelText("解説する内容"));
  });
});

describe("useVideoCreateForm の送る", () => {
  it("題が空白だけなら送らずに、誤りを結んでから題の欄へ戻る。直すと誤りが消える", async () => {
    const { hook, submit, sent, invalidCount } = renderForm({ dialogOpen: true });
    screen.getByRole("button", { name: "ほかの所" }).focus();

    await submit("  ");

    expect(sent).toEqual([]);
    expect(invalidCount()).toBe(1);
    expect(hook().titleError).toBe("題を入れてください。");
    const title = screen.getByLabelText("題");
    expect(document.activeElement).toBe(title);
    expect(title.getAttribute("aria-invalid")).toBe("true");

    act(() => {
      hook().changeTitle("第6回");
    });
    expect(hook().titleError).toBeUndefined();
  });

  it("入れた値と選んだテンプレート・作成の AI を送る", async () => {
    const { hook, submit, sent } = renderForm();
    act(() => {
      hook().changeDescription("Buffer");
      hook().changeTemplateId("t2");
      hook().changeAgent("codex");
    });

    await submit(" 第6回 ");

    expect(sent).toEqual([{ title: " 第6回 ", description: "Buffer", templateId: "t2", agent: "codex", model: null }]);
  });

  const cases: Array<{ name: string; field: VideoCreateField | undefined; wantFocus: string }> = [
    { name: "題の誤りなら題の欄へ戻す", field: "title", wantFocus: "題" },
    { name: "解説する内容の誤りならその欄へ戻す", field: "description", wantFocus: "解説する内容" },
    { name: "テンプレートの誤りならその欄へ戻す", field: "template", wantFocus: "テンプレート" },
    { name: "作成の AI の誤りならその欄へ戻す", field: "agent", wantFocus: "作成のAI" },
    { name: "モデルの誤りならその欄へ戻す", field: "model", wantFocus: "モデル" },
    { name: "欄の誤りでなければ、フォーカスを動かさない", field: undefined, wantFocus: "ほかの所" },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { submit, answer } = renderForm({ dialogOpen: true });
      screen.getByRole("button", { name: "ほかの所" }).focus();
      answer.field = tt.field;

      await submit("第6回");

      expect(document.activeElement).toBe(focusTarget(tt.wantFocus));
    });
  }

  it("中核の誤りは、欄のコードなら欄の下に、ほかは Banner に出す", () => {
    const { hook, rerender } = renderForm({ error: appError("REQUEST_INVALID_DESCRIPTION") });
    expect(hook().descriptionError).toBe("解説する内容が長すぎます。4000文字以下にしてください。");
    expect(hook().bannerText).toBeNull();

    rerender({ error: appError("INTERNAL") });
    expect(hook().descriptionError).toBeUndefined();
    expect(hook().bannerText).toEqual({
      title: "読み込めませんでした。",
      description: "アプリを起動し直してください。",
    });
  });
});

const connection = (agent: string, state: string): AgentConnectionResponse => ({
  agent,
  state,
  reason: "",
  models: [],
});

describe("useVideoCreateForm の作成の AI の選択肢", () => {
  it.each([
    {
      name: "Codex がつながっていなければ文を添え、つながったら文を消す",
      before: [connection("claude_code", "connected"), connection("codex", "disconnected")],
      after: [connection("claude_code", "connected"), connection("codex", "connected")],
      wantBefore: [undefined, disconnectedAgentText],
      wantAfter: [undefined, undefined],
    },
    {
      name: "Claude Code がつないでいる途中なら文を添え、つながっていなくなった Codex にも文を添え直す",
      before: [connection("claude_code", "connecting"), connection("codex", "connected")],
      after: [connection("claude_code", "connected"), connection("codex", "disconnected")],
      wantBefore: [disconnectedAgentText, undefined],
      wantAfter: [undefined, disconnectedAgentText],
    },
  ])("$name", ({ before, after, wantBefore, wantAfter }) => {
    const { hook, rerender } = renderForm({ connections: before });
    expect(hook().agentChoices.map((choice) => choice.description)).toEqual(wantBefore);
    rerender({ connections: after });
    expect(hook().agentChoices.map((choice) => choice.description)).toEqual(wantAfter);
  });
});
