import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Theme } from "../../theme";
import { answerUpdate, appError, calls, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
import { useThemeSetting } from "./use-theme-setting";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AppSettingService: (await import("./settings-fakes")).fakeAppSettingService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));
// theme.ts は読み込んだときに端末の明暗（matchMedia）を見る。jsdom には無いので、読み込む前に置く
vi.hoisted(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false }));
});

beforeEach(resetFakes);
afterEach(cleanup);

describe("useThemeSetting", () => {
  const cases: Array<{ name: string; value: Theme; update: unknown; wantToasts: string[]; wantSelected: Theme }> = [
    {
      name: "暗を選んだら保存して「暗」と知らせる",
      value: "dark",
      update: null,
      wantToasts: ["表示を「暗」にしました"],
      wantSelected: "system",
    },
    {
      name: "端末に合わせるを選んだら、その名前で知らせる",
      value: "system",
      update: null,
      wantToasts: ["表示を「端末に合わせる」にしました"],
      wantSelected: "system",
    },
    {
      name: "保存が失敗したら、記録の値に戻して Banner に出す",
      value: "light",
      update: appError("INTERNAL"),
      wantToasts: [],
      wantSelected: "system",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerUpdate(tt.update);
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useThemeSetting("system"), { wrapper });

      act(() => {
        result.current.save(tt.value);
      });
      await waitFor(() => {
        expect(calls).toEqual([{ op: "Update", request: { key: "theme", value: tt.value } }]);
        expect(shownToasts).toEqual(tt.wantToasts);
        expect(result.current.selected).toBe(tt.wantSelected);
      });
      expect(result.current.bannerText).toEqual(
        tt.update === null ? null : { title: "読み込めませんでした。", description: "アプリを起動し直してください。" },
      );
    });
  }

  it("保存の間は、選んだ値を出す", async () => {
    // 答えを返さない保存
    const held: Array<(value: null) => void> = [];
    answerUpdate(
      new Promise<null>((resolve) => {
        held.push(resolve);
      }),
    );
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useThemeSetting("system"), { wrapper });

    act(() => {
      result.current.save("dark");
    });

    await waitFor(() => {
      expect(result.current.selected).toBe("dark");
    });
  });
});
