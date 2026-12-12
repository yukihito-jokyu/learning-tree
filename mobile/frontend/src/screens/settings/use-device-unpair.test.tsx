import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerUnpair, appError, queryWrapper, resetFakes, shownToasts, unpairCalls } from "./settings-fakes";
import { resetRequestDraft, updateRequestDraft, useRequestDraft } from "../request/request-draft";
import { resetVideoFixDraft, updateVideoFixDraft, useVideoFixDraft } from "../video/video-fix-draft";
import { clearDeviceRejected, markDeviceRejected, useDeviceRejected } from "../../device-rejected";
import { useDeviceUnpair } from "./use-device-unpair";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  DeviceService: (await import("./settings-fakes")).fakeDeviceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(() => {
  resetFakes();
  resetRequestDraft();
  resetVideoFixDraft();
});
afterEach(cleanup);

function renderUnpair() {
  const { wrapper, queryClient } = queryWrapper();
  return {
    ...renderHook(({ paired }) => useDeviceUnpair(paired), { wrapper, initialProps: { paired: false } }),
    queryClient,
  };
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

  it("外したら、頼む画面と手直しの画面の送りかけを消し、入れた文は残す", async () => {
    updateRequestDraft((current) => ({
      ...current,
      values: { ...current.values, title: "前の依頼" },
      pending: { clientRequestId: "c1", bodies: ["{}"] },
    }));
    updateVideoFixDraft("v1", (current) => ({
      ...current,
      saving: "c2",
      requesting: { clientRequestId: "c3", instructions: ["直す"] },
      instruction: "直す",
    }));
    const { result } = renderUnpair();
    const drafts = renderHook(() => ({ request: useRequestDraft(), fix: useVideoFixDraft("v1") }));
    await confirmUnpair(result);
    expect(drafts.result.current.request.pending).toBeNull();
    expect(drafts.result.current.request.values.title).toBe("前の依頼");
    expect(drafts.result.current.fix).toMatchObject({ saving: null, requesting: null, instruction: "直す" });
  });

  it.each([
    { name: "PC の一覧からも外すよう示す帯は、つなぎ直したら返さない", answer: { pcUnpaired: false }, shown: false },
    { name: "外せなかった誤りの帯は、つないであっても返す", answer: appError("INTERNAL"), shown: true },
  ])("$name", async ({ answer, shown }) => {
    answerUnpair(answer);
    const { result, rerender } = renderUnpair();
    await confirmUnpair(result);
    expect(result.current.banner).toBeDefined();
    rerender({ paired: true });
    expect(result.current.banner !== undefined).toBe(shown);
  });

  it("自分で外せたら、断られた理由の帯の印を消す（外している間に読み直して印が付いても出さない）", async () => {
    markDeviceRejected();
    const { result } = renderUnpair();
    const rejected = renderHook(() => useDeviceRejected());
    await confirmUnpair(result);
    expect(rejected.result.current).toBe(false);
    clearDeviceRejected();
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
