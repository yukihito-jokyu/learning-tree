import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerSettings, answerUpdate, appError, calls, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
import { useDefaultModel } from "./use-default-model";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AppSettingService: (await import("./settings-fakes")).fakeAppSettingService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const claude: AgentConnectionResponse = {
  agent: "claude_code",
  state: "connected",
  reason: "",
  models: [
    { value: "opus", name: "Opus" },
    { value: "haiku", name: "Haiku" },
  ],
};
function labels(choices: ReadonlyArray<{ label: string }>): string[] {
  return choices.map((c) => c.label);
}

const codexOffline: AgentConnectionResponse = { agent: "codex", state: "disconnected", reason: "exited", models: [] };

describe("useDefaultModel の表示", () => {
  const cases: Array<{
    name: string;
    connection: AgentConnectionResponse;
    settings: Array<{ key: string; value: string }>;
    wantChoices: string[];
    wantSelected: string;
    wantDisabled: boolean;
  }> = [
    {
      name: "指定しないと今の一覧の表示名を出し、保存した値を選ぶ",
      connection: claude,
      settings: [{ key: "default_model_claude_code", value: "haiku" }],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantSelected: "haiku",
      wantDisabled: false,
    },
    {
      name: "保存していなければ指定しないを選ぶ",
      connection: claude,
      settings: [],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku"],
      wantSelected: "",
      wantDisabled: false,
    },
    {
      name: "一覧が空なら、保存した値を示すだけで選べなくする",
      connection: codexOffline,
      settings: [{ key: "default_model_codex", value: "gpt-6.2-sol" }],
      wantChoices: ["指定しない（AIの既定）", "gpt-6.2-sol"],
      wantSelected: "gpt-6.2-sol",
      wantDisabled: true,
    },
    {
      name: "保存した値が今の一覧に無ければ、値のまま足して示す",
      connection: claude,
      settings: [{ key: "default_model_claude_code", value: "sonnet" }],
      wantChoices: ["指定しない（AIの既定）", "Opus", "Haiku", "sonnet"],
      wantSelected: "sonnet",
      wantDisabled: false,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerSettings(tt.settings);
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useDefaultModel(tt.connection), { wrapper });

      await waitFor(() => {
        expect(result.current.disabled).toBe(tt.wantDisabled);
        expect(labels(result.current.choices)).toEqual(tt.wantChoices);
        expect(result.current.selected).toBe(tt.wantSelected);
      });
    });
  }

  it("設定を読み込むまでは選べない", () => {
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useDefaultModel(claude), { wrapper });

    expect(result.current.disabled).toBe(true);
  });
});

describe("useDefaultModel の保存", () => {
  const cases: Array<{
    name: string;
    value: string;
    update: unknown;
    wantToasts: string[];
    wantFieldError: string | undefined;
    wantBanner: boolean;
  }> = [
    {
      name: "選んだらそのAIの既定のモデルの名前で保存し、表示名で知らせる",
      value: "haiku",
      update: null,
      wantToasts: ["Claude Codeの既定のモデルを「Haiku」にしました"],
      wantFieldError: undefined,
      wantBanner: false,
    },
    {
      name: "指定しないは空の文字列で保存する",
      value: "",
      update: null,
      wantToasts: ["Claude Codeの既定のモデルを「指定しない（AIの既定）」にしました"],
      wantFieldError: undefined,
      wantBanner: false,
    },
    {
      name: "一覧に無くて APP_SETTING_INVALID_VALUE で断られたら、欄の下に「このモデルは選べません。」と出す",
      value: "opus",
      update: appError("APP_SETTING_INVALID_VALUE"),
      wantToasts: [],
      wantFieldError: "このモデルは選べません。",
      wantBanner: false,
    },
    {
      name: "ほかの失敗は Banner に出す",
      value: "opus",
      update: appError("SAVE_FAILED"),
      wantToasts: [],
      wantFieldError: undefined,
      wantBanner: true,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerSettings([]);
      answerUpdate(tt.update);
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useDefaultModel(claude), { wrapper });

      act(() => {
        result.current.save(tt.value);
      });
      await waitFor(() => {
        expect(calls).toEqual([{ op: "Update", request: { key: "default_model_claude_code", value: tt.value } }]);
        expect(shownToasts).toEqual(tt.wantToasts);
        expect(result.current.fieldError).toBe(tt.wantFieldError);
        expect(result.current.bannerText !== null).toBe(tt.wantBanner);
      });
    });
  }
});
