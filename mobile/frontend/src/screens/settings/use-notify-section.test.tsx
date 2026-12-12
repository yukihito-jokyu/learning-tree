import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerNotify, answerUpdateNotify, appError, notifyRequests, queryWrapper, resetFakes } from "./settings-fakes";
import { useNotifySection } from "./use-notify-section";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  DeviceService: (await import("./settings-fakes")).fakeDeviceService,
}));

// Android の Java が置く入口の差し替え。開いた回数を残す
const opened = { count: 0 };
function installBridge() {
  Reflect.set(globalThis, "learningTreePush", {
    openNotificationSettings: () => {
      opened.count += 1;
    },
  });
}

beforeEach(() => {
  resetFakes();
  opened.count = 0;
});
afterEach(() => {
  cleanup();
  Reflect.deleteProperty(globalThis, "learningTreePush");
});

async function renderSection() {
  const { wrapper } = queryWrapper();
  const rendered = renderHook(() => useNotifySection(), { wrapper });
  await waitFor(() => {
    expect(rendered.result.current.query.isSuccess).toBe(true);
  });
  return rendered;
}

describe("useNotifySection の状態の見せ方", () => {
  it.each([
    {
      name: "受け取るは緑で、理由を添えない",
      state: "on",
      reason: "",
      kind: "success",
      label: "受け取る",
      text: undefined,
    },
    {
      name: "準備中（送れていない）は黄で、送り直すことを添える",
      state: "preparing",
      reason: "not_sent",
      kind: "warning",
      label: "準備中",
      text: "取り次ぎ役に送れていません。次に開いたときに送り直します。",
    },
    {
      name: "準備中（宛先を待っている）は黄",
      state: "preparing",
      reason: "waiting_destination",
      kind: "warning",
      label: "準備中",
      text: "知らせの宛先を用意しています。",
    },
    {
      name: "オフは灰（Badge の通常）",
      state: "off",
      reason: "disabled",
      kind: "default",
      label: "受けない",
      text: "「できたら知らせる」をオフにしています。",
    },
    {
      name: "許可が無ければ受けないと理由",
      state: "off",
      reason: "not_permitted",
      kind: "default",
      label: "受けない",
      text: "Androidの設定で、このアプリの知らせが許可されていません。",
    },
    {
      name: "宛先を取れなければ受けないと理由",
      state: "off",
      reason: "no_destination",
      kind: "default",
      label: "受けない",
      text: "この端末では知らせを受けられません。Google Playの開発者サービスが要ります。",
    },
    {
      name: "つないでいなければ受けないと理由",
      state: "off",
      reason: "not_paired",
      kind: "default",
      label: "受けない",
      text: "PCとつなぐと、知らせを受け取れます。",
    },
  ])("$name", async ({ state, reason, kind, label, text }) => {
    answerNotify({ enabled: reason !== "disabled", state, reason });
    const { result } = await renderSection();
    expect(result.current.badge).toEqual({ kind, label });
    expect(result.current.reasonText).toBe(text);
  });
});

describe("useNotifySection の Android の設定を開くボタン", () => {
  it.each([
    { name: "許可が無く、入口があれば出す", reason: "not_permitted", bridge: true, want: true },
    {
      name: "許可が無くても、入口が無ければ（Android の外）出さない",
      reason: "not_permitted",
      bridge: false,
      want: false,
    },
    { name: "許可があれば出さない", reason: "not_paired", bridge: true, want: false },
  ])("$name", async ({ reason, bridge, want }) => {
    if (bridge) {
      installBridge();
    }
    answerNotify({ enabled: true, state: "off", reason });
    const { result } = await renderSection();
    expect(result.current.canOpenSettings).toBe(want);
  });

  it("押すと Android の知らせの設定を開く", async () => {
    installBridge();
    answerNotify({ enabled: true, state: "off", reason: "not_permitted" });
    const { result } = await renderSection();
    act(() => {
      result.current.openSettings();
    });
    expect(opened.count).toBe(1);
  });
});

describe("useNotifySection の切り替え", () => {
  it("切り替えると中核に送り、答えの状態を出す", async () => {
    answerUpdateNotify({ enabled: false, state: "off", reason: "disabled" });
    const { result } = await renderSection();
    expect(result.current.enabled).toBe(true);
    act(() => {
      result.current.toggle(false);
    });
    await waitFor(() => {
      expect(result.current.pending).toBe(false);
    });
    expect(notifyRequests).toEqual([{ enabled: false }]);
    expect(result.current.enabled).toBe(false);
    expect(result.current.badge?.label).toBe("受けない");
    expect(result.current.failure).toBeUndefined();
  });

  it("送れなかったときも、中核の答え（準備中）を出し、誤りにしない", async () => {
    answerNotify({ enabled: false, state: "off", reason: "disabled" });
    answerUpdateNotify({ enabled: true, state: "preparing", reason: "not_sent" });
    const { result } = await renderSection();
    act(() => {
      result.current.toggle(true);
    });
    await waitFor(() => {
      expect(result.current.badge?.label).toBe("準備中");
    });
    expect(result.current.enabled).toBe(true);
    expect(result.current.failure).toBeUndefined();
  });

  it("保管を書けなければ区画の上に誤りを出し、スイッチを元の値に戻す", async () => {
    answerUpdateNotify(appError("INTERNAL"));
    const { result } = await renderSection();
    act(() => {
      result.current.toggle(false);
    });
    await waitFor(() => {
      expect(result.current.failure).toBeDefined();
    });
    expect(result.current.enabled).toBe(true);
  });
});
