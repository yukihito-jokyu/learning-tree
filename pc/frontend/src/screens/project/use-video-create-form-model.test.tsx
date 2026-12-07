import { act, renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type {
  AgentConnectionResponse,
  AppSettingResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { VideoCreateValues } from "./use-video-create-form";
import type { VideoCreateField } from "./video-create-fields";
import { useVideoCreateForm } from "./use-video-create-form";
import { appError, project, template } from "./video-fakes";

type Form = ReturnType<typeof useVideoCreateForm>;

const noField: VideoCreateField | undefined = undefined;

// モデルの欄の判断だけを確かめる。欄とフォーカスは use-video-create-form.test.tsx
function renderForm(props: {
  settings?: AppSettingResponse[];
  connections: AgentConnectionResponse[];
  error?: unknown;
}) {
  const sent: VideoCreateValues[] = [];
  const view = renderHook(
    ({ settings, connections, error }: typeof props) =>
      useVideoCreateForm({
        project: project(),
        templates: [template({ id: "t1" })],
        settings: settings ?? [],
        connections,
        error: error ?? null,
        onSubmit: (values) => {
          sent.push(values);
          // 欄の誤りは無い（undefined）と答える
          return Promise.resolve(noField);
        },
        onInvalid: () => {
          // 題は入れてから送るので呼ばれない
        },
      }),
    { initialProps: props },
  );
  const hook = () => view.result.current;
  const submit = async () => {
    act(() => {
      hook().changeTitle("第6回");
    });
    await act(async () => {
      await hook().submit();
    });
  };
  return { hook, submit, sent, rerender: view.rerender };
}

function labels(form: Form): string[] {
  return form.modelChoices.map((c) => c.label);
}

// Claude Code は一覧を読めていて、Codex は一覧が空（つながっていないか読めなかった）
const connections: AgentConnectionResponse[] = [
  {
    agent: "claude_code",
    state: "connected",
    reason: "",
    models: [
      { value: "opus", name: "Opus" },
      { value: "haiku", name: "Haiku" },
    ],
  },
  { agent: "codex", state: "disconnected", reason: "login_required", models: [] },
];

describe("useVideoCreateForm のモデル", () => {
  const cases: Array<{
    name: string;
    settings: AppSettingResponse[];
    change?: (form: Form) => void;
    wantChoices: string[];
    wantModel: string;
    wantSent: string | null;
  }> = [
    {
      name: "初めの選択は選んだ AI の設定の既定で、選択肢は指定しないと今の一覧の表示名",
      settings: [{ key: "default_model_claude_code", value: "haiku" }],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantModel: "haiku",
      wantSent: "haiku",
    },
    {
      name: "既定を保存していなければ指定しないにし、null で送る",
      settings: [],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantModel: "",
      wantSent: null,
    },
    {
      name: "既定が空の文字列なら指定しないにする",
      settings: [{ key: "default_model_claude_code", value: "" }],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantModel: "",
      wantSent: null,
    },
    {
      name: "選んだモデルを送る",
      settings: [],
      change: (form) => {
        form.changeModel("opus");
      },
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantModel: "opus",
      wantSent: "opus",
    },
    {
      name: "AI を変えたらモデルをそのAIの既定に戻し、一覧が空なら指定しないと既定の値だけを出す",
      settings: [
        { key: "default_model_claude_code", value: "haiku" },
        { key: "default_model_codex", value: "gpt-6.2-sol" },
      ],
      change: (form) => {
        form.changeAgent("codex");
      },
      wantChoices: ["指定しない（AIの既定）", "gpt-6.2-sol"],
      wantModel: "gpt-6.2-sol",
      wantSent: "gpt-6.2-sol",
    },
    {
      name: "一覧が空で既定も無ければ、指定しないだけを出す",
      settings: [],
      change: (form) => {
        form.changeAgent("codex");
      },
      wantChoices: ["指定しない（AIの既定）"],
      wantModel: "",
      wantSent: null,
    },
    {
      name: "既定が今の一覧に無ければ、指定しないにする",
      settings: [{ key: "default_model_claude_code", value: "sonnet" }],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantModel: "",
      wantSent: null,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { hook, submit, sent } = renderForm({ settings: tt.settings, connections });
      act(() => {
        tt.change?.(hook());
      });

      expect(labels(hook())).toEqual(tt.wantChoices);
      expect(hook().model).toBe(tt.wantModel);

      await submit();
      expect(sent.map((v) => v.model)).toEqual([tt.wantSent]);
    });
  }

  it("一覧が変わって選んだモデルが無くなれば、指定しないにする", () => {
    const { hook, rerender } = renderForm({ connections });
    act(() => {
      hook().changeModel("opus");
    });

    rerender({
      connections: [
        { agent: "claude_code", state: "connected", reason: "", models: [{ value: "haiku", name: "Haiku" }] },
      ],
    });

    expect(hook().model).toBe("");
  });

  it("選んだモデルが使えないと断られたら、モデルの欄の下に出す", () => {
    const { hook } = renderForm({ connections, error: appError("REQUEST_INVALID_MODEL") });

    expect(hook().modelError).toBe("選んだモデルが使えません。");
    expect(hook().bannerText).toBeNull();
  });
});
