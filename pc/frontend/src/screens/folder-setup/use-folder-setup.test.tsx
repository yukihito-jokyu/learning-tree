import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  answerPicks,
  answerUpdate,
  appError,
  calls,
  queryWrapper,
  resetFakes,
  shownToasts,
} from "./folder-setup-fakes";
import { useFolderSetup } from "./use-folder-setup";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AppSettingService: (await import("./folder-setup-fakes")).fakeAppSettingService,
}));
vi.mock("@wailsio/runtime", async () => ({
  Dialogs: (await import("./folder-setup-fakes")).fakeDialogs,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./folder-setup-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Setup = ReturnType<typeof useFolderSetup>;

const invalidFolderText = {
  title: "このフォルダは使えません。",
  description: "書き込める既存のフォルダを選び直してください。",
};
// INTERNAL の文
const internalText = { title: "読み込めませんでした。", description: "アプリを起動し直してください。" };
// コードの無い誤り（窓の失敗）の文
const fallbackText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

// フックの今の答えを外へ出し、「選ぶ」（保存の間は押せない。フォーカスの行き先）と「保存して始める」を置く
function renderSetup() {
  const latest: { current: Setup | null } = { current: null };
  // フォーカスが移った時点で「選ぶ」が押せたか
  const focusedWhileDisabled: boolean[] = [];
  function Harness() {
    latest.current = useFolderSetup();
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
          aria-label="作業フォルダを選ぶ"
        >
          選ぶ
        </button>
        <button type="button">保存して始める</button>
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
  const pick = async () => {
    await act(async () => {
      await hook().pick();
    });
  };
  const save = async () => {
    screen.getByRole("button", { name: "保存して始める" }).focus();
    await act(async () => {
      await hook().save();
    });
  };
  return { hook, pick, save, focusedWhileDisabled };
}

// 窓を n 回、1回ずつ順に開く
async function pickTimes(pick: () => Promise<void>, n: number): Promise<void> {
  if (n === 0) {
    return;
  }
  await pick();
  await pickTimes(pick, n - 1);
}

describe("useFolderSetup の窓", () => {
  const cases: Array<{
    name: string;
    picks: unknown[];
    wantFolder: string;
    wantBanner: { title: string; description: string } | null;
  }> = [
    { name: "選んだフォルダを覚える", picks: ["/Users/me/lt"], wantFolder: "/Users/me/lt", wantBanner: null },
    {
      name: "閉じたら（macOS）前の選択を残す",
      picks: ["/Users/me/lt", ""],
      wantFolder: "/Users/me/lt",
      wantBanner: null,
    },
    {
      name: "閉じたら（Windows の取り消し）前の選択を残す",
      picks: ["/Users/me/lt", new Error("Dialog.OpenFile failed, error getting selection: cancelled by user")],
      wantFolder: "/Users/me/lt",
      wantBanner: null,
    },
    {
      name: "窓が失敗したら、前の選択を残して Banner に出す",
      picks: ["/Users/me/lt", new Error("boom")],
      wantFolder: "/Users/me/lt",
      wantBanner: fallbackText,
    },
    {
      name: "窓の失敗の後に選び直せたら、Banner を消す",
      picks: [new Error("boom"), "/b"],
      wantFolder: "/b",
      wantBanner: null,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerPicks(...tt.picks);
      const { hook, pick } = renderSetup();

      await pickTimes(pick, tt.picks.length);

      expect(hook().folder).toBe(tt.wantFolder);
      expect(hook().bannerText).toEqual(tt.wantBanner);
      expect(calls).toEqual(tt.picks.map(() => ({ op: "OpenFile" })));
    });
  }
});

describe("useFolderSetup の保存", () => {
  it("選んだフォルダを projects_root に保存して知らせる。画面は門が差し替えるので、フォーカスは動かさない", async () => {
    answerPicks("/Users/me/lt");
    const { pick, save } = renderSetup();
    await pick();

    await save();

    expect(calls.at(-1)).toEqual({ op: "Update", request: { key: "projects_root", value: "/Users/me/lt" } });
    expect(shownToasts).toEqual(["保存しました"]);
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "保存して始める" }));
  });

  const failures: Array<{
    name: string;
    code: string;
    wantField: { title: string; description: string } | null;
    wantBanner: { title: string; description: string } | null;
  }> = [
    {
      name: "書き込めないフォルダなら、入力欄の下に出し、押せるようにしてから「選ぶ」へ戻す",
      code: "APP_SETTING_INVALID_VALUE",
      wantField: invalidFolderText,
      wantBanner: null,
    },
    {
      name: "ほかの誤りは Banner に出し、押せるようにしてから「選ぶ」へ戻す",
      code: "INTERNAL",
      wantField: null,
      wantBanner: internalText,
    },
  ];

  for (const tt of failures) {
    it(tt.name, async () => {
      answerPicks("/readonly");
      answerUpdate(appError(tt.code));
      const { hook, pick, save, focusedWhileDisabled } = renderSetup();
      await pick();

      await save();

      expect(hook().fieldText).toEqual(tt.wantField);
      expect(hook().invalidFolder).toBe(tt.wantField !== null);
      expect(hook().bannerText).toEqual(tt.wantBanner);
      expect(shownToasts).toEqual([]);
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "作業フォルダを選ぶ" }));
      expect(focusedWhileDisabled).toEqual([false]);
    });
  }

  it("断られた後に別のフォルダを選んだら、入力欄の下の誤りを消す", async () => {
    answerPicks("/readonly", "/Users/me/lt");
    answerUpdate(appError("APP_SETTING_INVALID_VALUE"));
    const { hook, pick, save } = renderSetup();
    await pick();
    await save();

    await pick();

    expect(hook().fieldText).toBeNull();
    expect(hook().folder).toBe("/Users/me/lt");
  });
});
