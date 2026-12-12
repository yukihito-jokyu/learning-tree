import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerUpdate, appError, calls, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
import { useAppSettingChoice } from "./use-app-setting-choice";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AppSettingService: (await import("./settings-fakes")).fakeAppSettingService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useAppSettingChoice", () => {
  const cases: Array<{
    name: string;
    settingKey: string;
    saved: string;
    value: string;
    update: unknown;
    wantToasts: string[];
    wantSelected: string;
    wantBanner: boolean;
  }> = [
    {
      name: "既定の AI に Codex を選んだら、その名前と値で保存して知らせる",
      settingKey: "default_agent",
      saved: "claude_code",
      value: "codex",
      update: null,
      wantToasts: ["保存した codex"],
      wantSelected: "claude_code",
      wantBanner: false,
    },
    {
      name: "既定の書き出しに MP4 と PowerPoint を選んだら、mp4,pptx で保存する",
      settingKey: "default_export",
      saved: "mp4",
      value: "mp4,pptx",
      update: null,
      wantToasts: ["保存した mp4,pptx"],
      wantSelected: "mp4",
      wantBanner: false,
    },
    {
      name: "キューを自動で進めるを切ったら、0 で保存する",
      settingKey: "auto_advance_queue",
      saved: "1",
      value: "0",
      update: null,
      wantToasts: ["保存した 0"],
      wantSelected: "1",
      wantBanner: false,
    },
    {
      name: "「どこから来たか」の場面を切ったら、0 で保存する",
      settingKey: "add_origin_scene",
      saved: "1",
      value: "0",
      update: null,
      wantToasts: ["保存した 0"],
      wantSelected: "1",
      wantBanner: false,
    },
    {
      name: "保存が失敗したら知らせず、記録の値に戻して Banner に出す",
      settingKey: "default_agent",
      saved: "claude_code",
      value: "codex",
      update: appError("INTERNAL"),
      wantToasts: [],
      wantSelected: "claude_code",
      wantBanner: true,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerUpdate(tt.update);
      const { wrapper } = queryWrapper();
      const { result } = renderHook(
        () =>
          useAppSettingChoice({
            settingKey: tt.settingKey,
            saved: tt.saved,
            savedText: (value) => `保存した ${value}`,
          }),
        { wrapper },
      );

      act(() => {
        result.current.save(tt.value);
      });
      await waitFor(() => {
        expect(calls).toEqual([{ op: "Update", request: { key: tt.settingKey, value: tt.value } }]);
        expect(shownToasts).toEqual(tt.wantToasts);
        expect(result.current.selected).toBe(tt.wantSelected);
        expect(result.current.bannerText !== null).toBe(tt.wantBanner);
      });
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
    const { result } = renderHook(
      () => useAppSettingChoice({ settingKey: "default_export", saved: "mp4", savedText: () => "" }),
      { wrapper },
    );

    act(() => {
      result.current.save("mp4,pptx");
    });

    await waitFor(() => {
      expect(result.current.selected).toBe("mp4,pptx");
    });
  });
});
