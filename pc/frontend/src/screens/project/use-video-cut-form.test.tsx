import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { disconnectedAgentText } from "./video-create-fields";
import type { VideoCutField } from "./video-cut-fields";
import type { VideoCutValues } from "./use-video-cut-form";
import { useVideoCutForm } from "./use-video-cut-form";
import { appError, project, template } from "./video-fakes";

afterEach(cleanup);

// 再生していた位置（1分3秒と0.9秒）と、時刻の欄に入る分（秒より細かい分を切り捨てる）
const playingMs = 63_900;
const playingSecondMs = 63_000;

type Form = ReturnType<typeof useVideoCutForm>;
type Props = {
  project?: ProjectResponse;
  templates?: TemplateResponse[];
  settings?: AppSettingResponse[];
  connections?: AgentConnectionResponse[];
  startMs?: number;
  error?: unknown;
  dialogOpen?: boolean;
};

const templates = [
  template({ id: "root", kind: "root" }),
  template({ id: "d1", kind: "derive", name: "1分の用語" }),
  template({ id: "d2", kind: "derive", name: "2分の用語" }),
  template({ id: "draft", kind: "derive", state: "draft" }),
];

// フックの今の答えを外へ出し、dialog の中に欄（フォーカスの行き先）だけを置く
function renderForm(props: Props = {}) {
  const sent: VideoCutValues[] = [];
  let invalidCount = 0;
  const answer: { field: VideoCutField | undefined } = { field: undefined };
  const latest: { current: Form | null } = { current: null };
  function Harness({ error = null, dialogOpen = false, ...rest }: Props) {
    latest.current = useVideoCutForm({
      project: rest.project ?? project(),
      parent: { title: "第3回 io", durationMs: 185_000 },
      startMs: rest.startMs ?? playingMs,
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
    const { termRef, timeRef, templateRef, agentRef, modelRef } = latest.current;
    return (
      <dialog open={dialogOpen}>
        <button type="button">ほかの所</button>
        <input aria-label="用語" ref={termRef} />
        <input aria-label="時刻" ref={timeRef} />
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
  const submit = async (term: string, time?: string) => {
    act(() => {
      hook().changeTerm(term);
      if (time !== undefined) {
        hook().changeTime(time);
      }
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

describe("useVideoCutForm の初めの値", () => {
  it("時刻は再生していた位置の分:秒にし、選べるのは派生用の保存済みだけで、プロジェクトの派生の既定を選ぶ", () => {
    const { hook } = renderForm({
      project: project({ defaultDeriveTemplateId: "d2", defaultRootTemplateId: "root" }),
      settings: [{ key: "default_agent", value: "codex" }],
    });

    expect(hook().time).toBe("1:03");
    expect(hook().cutTimeMs).toBe(playingSecondMs);
    expect(hook().choices.map((t) => t.id)).toEqual(["d1", "d2"]);
    expect(hook().templateId).toBe("d2");
    expect(hook().agent).toBe("codex");
  });

  it("派生の既定が無ければ選べる最初のテンプレートにする", () => {
    const { hook } = renderForm();

    expect(hook().templateId).toBe("d1");
  });

  it("開いた dialog の中に付いたら、用語の欄へ移る", () => {
    renderForm({ dialogOpen: true });

    expect(document.activeElement).toBe(screen.getByLabelText("用語"));
  });
});

describe("useVideoCutForm の送る", () => {
  it("用語が空白だけなら送らずに、誤りを描いてから用語の欄へ戻る", async () => {
    const { hook, submit, sent, invalidCount } = renderForm({ dialogOpen: true });
    screen.getByRole("button", { name: "ほかの所" }).focus();

    await submit("  ");

    expect(sent).toEqual([]);
    expect(invalidCount()).toBe(1);
    expect(hook().termError).toBe("用語を入れてください。");
    expect(hook().timeError).toBeUndefined();
    expect(document.activeElement).toBe(screen.getByLabelText("用語"));
  });

  it("時刻が長さの外なら送らずに、時刻の欄へ戻る。直すと誤りが消える", async () => {
    const { hook, submit, sent } = renderForm({ dialogOpen: true });

    await submit("io.Copy", "3:05");

    expect(sent).toEqual([]);
    expect(hook().timeError).toBe("0:00〜3:04 の分:秒で入れてください。");
    expect(document.activeElement).toBe(screen.getByLabelText("時刻"));

    act(() => {
      hook().changeTime("3:04");
    });
    expect(hook().timeError).toBeUndefined();
  });

  it("用語と時刻と選んだテンプレート・作成の AI を送る。モデルの「指定しない」は null", async () => {
    const { hook, submit, sent } = renderForm();
    act(() => {
      hook().changeTemplateId("d2");
      hook().changeAgent("codex");
    });

    await submit(" io.Copy ", "0:05");

    expect(sent).toEqual([{ term: " io.Copy ", cutTimeMs: 5000, templateId: "d2", agent: "codex", model: null }]);
  });

  const fields: Array<{ code: string; label: string }> = [
    { code: "VIDEO_INVALID_TERM", label: "用語" },
    { code: "VIDEO_INVALID_CUT_TIME_MS", label: "時刻" },
    { code: "REQUEST_INVALID_TEMPLATE_ID", label: "テンプレート" },
    { code: "REQUEST_INVALID_MODEL", label: "モデル" },
  ];
  it.each(fields)("中核が $code を返したら、その欄の下に出して $label の欄へ戻る", async ({ code, label }) => {
    const { submit, answer } = renderForm({ dialogOpen: true, error: appError(code) });
    const field = ({ 用語: "term", 時刻: "time", テンプレート: "template", モデル: "model" } as const)[label];
    answer.field = field;

    await submit("io.Copy");

    expect(document.activeElement).toBe(screen.getByLabelText(label));
  });

  it("欄に結ばない誤りは Banner の文にする", () => {
    const { hook } = renderForm({ error: appError("INTERNAL") });

    expect(hook().bannerText).not.toBeNull();
    expect(hook().termError).toBeUndefined();
  });
});

const connection = (agent: string, state: string): AgentConnectionResponse => ({
  agent,
  state,
  reason: "",
  models: [],
});

describe("useVideoCutForm の作成の AI の選択肢", () => {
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
