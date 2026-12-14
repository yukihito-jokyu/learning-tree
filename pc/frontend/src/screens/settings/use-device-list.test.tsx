import { act, cleanup, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { DeviceResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerUnpair, deviceCalls, deviceToasts, resetDeviceFakes } from "./device-fakes";
import { appError, queryWrapper } from "./settings-fakes";
import { deviceMeta, useDeviceList } from "./use-device-list";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  DeviceService: (await import("./device-fakes")).fakeDeviceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./device-fakes")).fakeDeviceToast,
}));

beforeEach(resetDeviceFakes);
afterEach(cleanup);

// 2026年11月14日 10:12。表示は手元の時刻で整えるので、時差を付けない文字で手元の時刻として作る（CI は UTC で動く）
const at = new Date("2026-11-14T10:12:00").getTime();
const phone: DeviceResponse = { id: "d1", name: "iPhone", pairedAt: at, lastRequestedAt: null };

type DeviceList = ReturnType<typeof useDeviceList>;

// フックを呼んで、外した後にフォーカスが移る一覧の欄とほかのボタンを置くだけの部品
function renderList() {
  const current: { value: DeviceList | undefined } = { value: undefined };
  function Harness() {
    const list = useDeviceList();
    current.value = list;
    const { listRef } = list;
    return (
      <>
        <ul ref={listRef} tabIndex={-1} aria-label="一覧" />
        <button type="button">ほか</button>
      </>
    );
  }
  const { wrapper } = queryWrapper();
  render(<Harness />, { wrapper });
  const get = () => {
    if (current.value === undefined) {
      throw new Error("フックが呼ばれていない");
    }
    return current.value;
  };
  return { get };
}

describe("useDeviceList の外す", () => {
  const cases: Array<{
    name: string;
    answer: unknown;
    wantToasts: string[];
    wantBanner: string | null;
  }> = [
    {
      name: "取り次ぎ役でも外したら、外したことを知らせる",
      answer: { already: false, relaySynced: true },
      wantToasts: ["iPhoneを外しました"],
      wantBanner: null,
    },
    {
      name: "取り次ぎ役へ届かなければ、次につないだときに伝えることも知らせる",
      answer: { already: false, relaySynced: false },
      wantToasts: ["iPhoneを外しました。取り次ぎ役には、次につながったときに伝えます"],
      wantBanner: null,
    },
    {
      name: "既に外してあれば、そう知らせる",
      answer: { already: true, relaySynced: true },
      wantToasts: ["iPhoneは既に外してあります"],
      wantBanner: null,
    },
    {
      name: "外せなければ、一覧の上に誤りを出して知らせない",
      answer: appError("SAVE_FAILED"),
      wantToasts: [],
      wantBanner: "保存できませんでした。",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerUnpair(tt.answer);
      const { get } = renderList();

      act(() => {
        get().openUnpair(phone);
      });
      expect(get().unpairing?.id).toBe("d1");

      await act(async () => {
        await get().unpair();
      });

      expect(deviceCalls).toStrictEqual([{ op: "Unpair", request: { deviceId: "d1" } }]);
      expect(deviceToasts).toStrictEqual(tt.wantToasts);
      expect(get().banner?.title ?? null).toBe(tt.wantBanner);
      // 確かめの窓を閉じ、外したスマホの行は無くなるので、一覧へフォーカスを移す
      expect(get().unpairing).toBeNull();
      expect(document.activeElement?.getAttribute("aria-label")).toBe("一覧");
    });
  }

  it("やめると送らずに閉じる", () => {
    const { get } = renderList();
    act(() => {
      get().openUnpair(phone);
    });
    act(() => {
      get().closeUnpair();
    });
    expect(get().unpairing).toBeNull();
    expect(deviceCalls).toStrictEqual([]);
  });
});

describe("deviceMeta", () => {
  const cases: Array<{ name: string; device: DeviceResponse; want: string }> = [
    { name: "まだ依頼を作っていなければ、つないだ日", device: phone, want: "11月14日(土)につなぎました" },
    {
      name: "依頼を作っていれば、最後の依頼の日時",
      device: { ...phone, lastRequestedAt: at },
      want: "最後の依頼 11月14日(土) 10:12",
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      expect(deviceMeta(tt.device)).toBe(tt.want);
    });
  }
});
