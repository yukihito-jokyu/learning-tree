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

  it("つないである から つないでいない に読み直したら、断られたことを覚える（スイッチや起動のときの登録で断られた）", async () => {
    const queryClient = createQueryClient();
    const { result } = renderHook(() => useDeviceRejected());
    const getDevice = vi.fn().mockResolvedValueOnce({ paired: true }).mockResolvedValueOnce({ paired: false });
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });
    await queryClient.refetchQueries({ queryKey: deviceKeys.detail() });
    await vi.waitFor(() => {
      expect(result.current).toBe(true);
    });
  });

  it("このスマホを外して問い合わせを空にした後は、つないでいないと読んでも覚えない", async () => {
    const queryClient = createQueryClient();
    const { result } = renderHook(() => useDeviceRejected());
    const getDevice = vi.fn().mockResolvedValueOnce({ paired: true }).mockResolvedValueOnce({ paired: false });
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });
    await queryClient.resetQueries();
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });
    expect(queryClient.getQueryData(deviceKeys.detail())).toEqual({ paired: false });
    expect(result.current).toBe(false);
  });

  it("起動のときに読んだ「つないである」が保管から消えた後に「つないでいない」と読んでも、断られたことを覚える", async () => {
    const queryClient = createQueryClient();
    const { result } = renderHook(() => useDeviceRejected());
    const getDevice = vi.fn().mockResolvedValueOnce({ paired: true }).mockResolvedValueOnce({ paired: false });
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });
    queryClient.removeQueries({ queryKey: deviceKeys.detail() });
    await queryClient.query({ queryKey: deviceKeys.detail(), queryFn: getDevice });
    await vi.waitFor(() => {
      expect(result.current).toBe(true);
    });
  });
});
