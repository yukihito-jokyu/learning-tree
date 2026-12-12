import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerUnpair, appError, queryWrapper, resetFakes, shownToasts, unpairCalls } from "./settings-fakes";
import { useDeviceUnpair } from "./use-device-unpair";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  DeviceService: (await import("./settings-fakes")).fakeDeviceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

function renderUnpair() {
  const { wrapper, queryClient } = queryWrapper();
  return { ...renderHook(() => useDeviceUnpair(), { wrapper }), queryClient };
}

// 確かめの窓を開いて「外す」を押す
async function confirmUnpair(result: { current: ReturnType<typeof useDeviceUnpair> }) {
  act(() => {
    result.current.openConfirm();
  });
  expect(result.current.confirming).toBe(true);
  await act(async () => {
    await result.current.unpair();
  });
}

describe("useDeviceUnpair", () => {
  it("PC でも外せたら、窓を閉じて「このスマホを外しました」を出し、帯は出さず、区画の題へフォーカスを移す", async () => {
    const { result } = renderUnpair();
    const heading = document.createElement("h2");
    heading.tabIndex = -1;
    document.body.append(heading);
    act(() => {
      result.current.headingRef(heading);
    });
    await confirmUnpair(result);
    expect(document.activeElement).toBe(heading);
    heading.remove();
    expect(unpairCalls.count).toBe(1);
    expect(result.current.confirming).toBe(false);
    expect(shownToasts).toEqual(["このスマホを外しました"]);
    expect(result.current.banner).toBeUndefined();
  });

  it("PC で外せなかったら、鍵は消したので知らせを出し、PC の一覧からも外すよう帯で示す", async () => {
    answerUnpair({ pcUnpaired: false });
    const { result } = renderUnpair();
    await confirmUnpair(result);
    expect(shownToasts).toEqual(["このスマホを外しました"]);
    expect(result.current.banner).toEqual({
      kind: "warning",
      title: "PCの一覧からも外してください。",
      description:
        "PCに外したことを伝えられませんでした。PCの設定の「つないでいる端末」から、このスマホを外してください。",
    });
  });

  it("外せなかったら、窓を閉じて誤りを帯で示し、知らせは出さない", async () => {
    answerUnpair(appError("DEVICE_NOT_PAIRED"));
    const { result } = renderUnpair();
    await confirmUnpair(result);
    expect(result.current.confirming).toBe(false);
    expect(shownToasts).toEqual([]);
    expect(result.current.banner).toEqual({
      kind: "destructive",
      title: "PCとつないでいません。",
      description: "設定で、PCに出るコードを入れてつないでください。",
    });
  });

  it("外せなかったら、つないでいるかを読み直させる（鍵がもう無いときに「つながっています」を残さない）", async () => {
    answerUnpair(appError("DEVICE_NOT_PAIRED"));
    const { result, queryClient } = renderUnpair();
    queryClient.setQueryData(["device", "detail"], { paired: true });
    await confirmUnpair(result);
    expect(queryClient.getQueryState(["device", "detail"])?.isInvalidated).toBe(true);
  });

  it("やめると送らない", () => {
    const { result } = renderUnpair();
    act(() => {
      result.current.openConfirm();
    });
    act(() => {
      result.current.cancel();
    });
    expect(result.current.confirming).toBe(false);
    expect(unpairCalls.count).toBe(0);
  });

  it("窓を開き直すと前の帯を消す", async () => {
    answerUnpair(appError("INTERNAL"));
    const { result } = renderUnpair();
    await confirmUnpair(result);
    expect(result.current.banner).toBeDefined();
    act(() => {
      result.current.openConfirm();
    });
    expect(result.current.banner).toBeUndefined();
  });

  it("外したら、PC から読んだものを全て読み直させる（ほかのタブに外す前の中身を残さない）", async () => {
    const { result, queryClient } = renderUnpair();
    queryClient.setQueryData(["project", "list"], { items: [{ id: "p1" }] });
    await confirmUnpair(result);
    expect(queryClient.getQueryData(["project", "list"])).toBeUndefined();
  });
});
