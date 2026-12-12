import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { clearDeviceRejected, useDeviceRejected } from "./device-rejected";
import { createQueryClient } from "./query-client";
import { deviceKeys } from "./queries/device";

// Android の Wails（v3.1.0）が渡す誤りの形
function androidError(code: string): Error {
  return new Error(`Binding call failed: Bound method returned an error: {"code":"${code}"}`);
}

beforeEach(clearDeviceRejected);

describe("createQueryClient", () => {
  it.each([
    { name: "読み込みで鍵を断られたら、つないでいるかを読み直す", code: "UNAUTHORIZED", want: true },
    { name: "読み込みで鍵が無かったら、つないでいるかを読み直す", code: "DEVICE_NOT_PAIRED", want: true },
    { name: "PC がつながっていないだけなら、読み直さない", code: "PC_OFFLINE", want: false },
  ])("$name", async ({ code, want }) => {
    const queryClient = createQueryClient();
    const getDevice = vi.fn().mockResolvedValue({ paired: true });
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });

    await queryClient
      .query({ queryKey: ["request", "list"], queryFn: () => Promise.reject(androidError(code)) })
      .catch(() => null);
    await vi.waitFor(() => {
      expect(queryClient.getQueryState(deviceKeys.detail())?.isInvalidated).toBe(want);
    });
  });

  it("操作で鍵を断られても、つないでいるかを読み直す", async () => {
    const queryClient = createQueryClient();
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: () => Promise.resolve({ paired: true }) });

    await queryClient
      .getMutationCache()
      .build(queryClient, { mutationFn: () => Promise.reject(androidError("UNAUTHORIZED")) })
      .execute({})
      .catch(() => null);
    await vi.waitFor(() => {
      expect(queryClient.getQueryState(deviceKeys.detail())?.isInvalidated).toBe(true);
    });
  });

  it.each([
    { name: "鍵を断られたら、設定の帯のために覚える", code: "UNAUTHORIZED", want: true },
    { name: "鍵が無いだけ（断られていない）なら、覚えない", code: "DEVICE_NOT_PAIRED", want: false },
  ])("$name", async ({ code, want }) => {
    const queryClient = createQueryClient();
    const { result } = renderHook(() => useDeviceRejected());
    await queryClient
      .query({ queryKey: ["project", "list"], queryFn: () => Promise.reject(androidError(code)) })
      .catch(() => null);
    await vi.waitFor(() => {
      expect(result.current).toBe(want);
    });
  });
});
