import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { DeviceResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerRename, deviceCalls, deviceToasts, resetDeviceFakes } from "./device-fakes";
import { appError, queryWrapper } from "./settings-fakes";
import { useDeviceRename } from "./use-device-rename";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  DeviceService: (await import("./device-fakes")).fakeDeviceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./device-fakes")).fakeDeviceToast,
}));

beforeEach(resetDeviceFakes);
afterEach(cleanup);

const phone: DeviceResponse = { id: "d1", name: "iPhone", pairedAt: 1, lastRequestedAt: null };

type Rename = ReturnType<typeof useDeviceRename>;

// フックを呼んで名前の欄とほかのボタンを置くだけの部品。フォーカスの行き先を見るため
function renderRename() {
  const closed: string[] = [];
  const current: { value: Rename | undefined } = { value: undefined };
  function Harness() {
    const rename = useDeviceRename({
      device: phone,
      onClose: () => {
        closed.push("closed");
      },
    });
    current.value = rename;
    const { nameRef } = rename;
    return (
      <>
        <input ref={nameRef} aria-label="名前" />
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
  const type = (name: string) => {
    act(() => {
      get().changeName(name);
    });
  };
  const submit = async () => {
    await act(async () => {
      await get().submit();
    });
  };
  return { ...view, closed, get, type, submit };
}

function focusedLabel(): string | null {
  return document.activeElement?.getAttribute("aria-label") ?? document.activeElement?.textContent ?? null;
}

describe("useDeviceRename", () => {
  it("開いたときは今の名前を欄に入れ、名前の欄に autofocus を付ける（showModal が移す）", () => {
    const { get, getByLabelText } = renderRename();
    expect(get().name).toBe("iPhone");
    expect(getByLabelText("名前").hasAttribute("autofocus")).toBe(true);
  });

  it("名前を送り、変えたことを知らせて閉じる", async () => {
    answerRename({ name: "仕事のスマホ" });
    const { type, submit, closed } = renderRename();

    type(" 仕事のスマホ ");
    await submit();

    expect(deviceCalls).toStrictEqual([{ op: "Rename", request: { deviceId: "d1", name: " 仕事のスマホ " } }]);
    expect(deviceToasts).toStrictEqual(["名前を「仕事のスマホ」に変えました"]);
    expect(closed).toStrictEqual(["closed"]);
  });

  it("空白だけなら送らず、名前の欄の下に誤りを出して名前の欄へ移る", async () => {
    const { type, submit, get, getByRole, closed } = renderRename();
    getByRole("button", { name: "ほか" }).focus();

    type("   ");
    await submit();

    expect(deviceCalls).toStrictEqual([]);
    expect(get().nameError).toBe("名前を入れてください。");
    expect(focusedLabel()).toBe("名前");
    expect(closed).toStrictEqual([]);
  });

  const failures: Array<{
    name: string;
    code: string;
    wantNameError: string | undefined;
    wantBanner: string | undefined;
    wantFocus: string;
  }> = [
    {
      name: "名前のコードなら、名前の欄の下に出して名前の欄へ移る",
      code: "DEVICE_INVALID_NAME",
      wantNameError: "名前が正しくありません。前後の空白を除いて、1文字以上40文字以下で入れてください。",
      wantBanner: undefined,
      wantFocus: "名前",
    },
    {
      name: "スマホが無ければ Banner に出す",
      code: "DEVICE_NOT_FOUND",
      wantNameError: undefined,
      wantBanner: "スマホが見つかりませんでした。",
      wantFocus: "ほか",
    },
    {
      name: "保存できなければ Banner に出す",
      code: "SAVE_FAILED",
      wantNameError: undefined,
      wantBanner: "保存できませんでした。",
      wantFocus: "ほか",
    },
  ];

  for (const tt of failures) {
    it(tt.name, async () => {
      answerRename(appError(tt.code));
      const { submit, get, getByRole, closed } = renderRename();
      getByRole("button", { name: "ほか" }).focus();

      await submit();

      expect(get().nameError).toBe(tt.wantNameError);
      expect(get().bannerText?.title).toBe(tt.wantBanner);
      expect(focusedLabel()).toBe(tt.wantFocus);
      expect(deviceToasts).toStrictEqual([]);
      expect(closed).toStrictEqual([]);
    });
  }
});
