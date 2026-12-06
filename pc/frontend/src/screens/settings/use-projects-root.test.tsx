import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerPicks, answerUpdate, appError, calls, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
import { useProjectsRoot } from "./use-projects-root";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AppSettingService: (await import("./settings-fakes")).fakeAppSettingService,
}));
vi.mock("@wailsio/runtime", async () => ({
  Dialogs: (await import("./settings-fakes")).fakeDialogs,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Root = ReturnType<typeof useProjectsRoot>;

const current = "/Users/me/lt";

// フックの今の答えを外へ出し、「選ぶ」（保存の間は押せない。フォーカスの行き先）を置く
function renderRoot() {
  const latest: { current: Root | null } = { current: null };
  // フォーカスが移った時点で「選ぶ」が押せなかったか
  const focusedWhileDisabled: boolean[] = [];
  function Harness() {
    latest.current = useProjectsRoot(current);
    const { pickButtonRef, saving } = latest.current;
    return (
      <>
        <button
          type="button"
          ref={pickButtonRef}
          disabled={saving}
          onFocus={(event) => {
            focusedWhileDisabled.push(event.currentTarget.disabled);
          }}
        >
          選ぶ
        </button>
        <button type="button">ほかの所</button>
      </>
    );
  }
  const { wrapper } = queryWrapper();
  render(<Harness />, { wrapper });
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const pickAndSave = async () => {
    screen.getByRole("button", { name: "ほかの所" }).focus();
    await act(async () => {
      await hook().pickAndSave();
    });
  };
  return { hook, pickAndSave, focusedWhileDisabled };
}

const invalidFolderText = {
  title: "このフォルダは使えません。",
  description: "書き込める既存のフォルダを選び直してください。",
};

describe("useProjectsRoot の選んで保存する", () => {
  const cases: Array<{
    name: string;
    pick: unknown;
    update?: unknown;
    wantSaved: boolean;
    wantToasts: string[];
    wantFocusPick: boolean;
    wantShown: string;
    wantField: { title: string; description: string } | null;
    wantBanner: { title: string; description: string } | null;
  }> = [
    {
      name: "別のフォルダを選んだら保存して知らせ、押せるようにしてから「選ぶ」へ戻す",
      pick: "/Users/me/new",
      wantSaved: true,
      wantToasts: ["保存しました"],
      wantFocusPick: true,
      wantShown: current,
      wantField: null,
      wantBanner: null,
    },
    {
      name: "書き込めないフォルダで断られたら、入力欄に断られたパスと誤りを出し、「選ぶ」へ戻す",
      pick: "/readonly",
      update: appError("APP_SETTING_INVALID_VALUE"),
      wantSaved: true,
      wantToasts: [],
      wantFocusPick: true,
      wantShown: "/readonly",
      wantField: invalidFolderText,
      wantBanner: null,
    },
    {
      name: "ほかの誤りで断られたら Banner に出し、「選ぶ」へ戻す",
      pick: "/Users/me/new",
      update: appError("INTERNAL"),
      wantSaved: true,
      wantToasts: [],
      wantFocusPick: true,
      wantShown: current,
      wantField: null,
      wantBanner: { title: "読み込めませんでした。", description: "アプリを起動し直してください。" },
    },
    {
      name: "今と同じフォルダを選んだら、保存しない",
      pick: current,
      wantSaved: false,
      wantToasts: [],
      wantFocusPick: false,
      wantShown: current,
      wantField: null,
      wantBanner: null,
    },
    {
      name: "窓を閉じたら、保存しない",
      pick: "",
      wantSaved: false,
      wantToasts: [],
      wantFocusPick: false,
      wantShown: current,
      wantField: null,
      wantBanner: null,
    },
    {
      name: "窓が失敗したら、保存せずに Banner に出す",
      pick: new Error("boom"),
      wantSaved: false,
      wantToasts: [],
      wantFocusPick: false,
      wantShown: current,
      wantField: null,
      wantBanner: { title: "うまくいきませんでした。", description: "もう一度お試しください。" },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerPicks(tt.pick);
      answerUpdate(tt.update ?? null);
      const { hook, pickAndSave, focusedWhileDisabled } = renderRoot();

      await pickAndSave();

      expect(calls).toEqual(
        tt.wantSaved
          ? [{ op: "OpenFile" }, { op: "Update", request: { key: "projects_root", value: tt.pick } }]
          : [{ op: "OpenFile" }],
      );
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(document.activeElement).toBe(screen.getByRole("button", { name: tt.wantFocusPick ? "選ぶ" : "ほかの所" }));
      expect(focusedWhileDisabled).toEqual(tt.wantFocusPick ? [false] : []);
      expect(hook().shownFolder).toBe(tt.wantShown);
      expect(hook().fieldText).toEqual(tt.wantField);
      expect(hook().bannerText).toEqual(tt.wantBanner);
    });
  }

  it("断られた後に窓を開き直したら、閉じても前の誤りを残さない", async () => {
    answerPicks("/readonly", "");
    answerUpdate(appError("APP_SETTING_INVALID_VALUE"));
    const { hook, pickAndSave } = renderRoot();
    await pickAndSave();

    await pickAndSave();

    expect(hook().fieldText).toBeNull();
    expect(hook().shownFolder).toBe(current);
  });
});
