import { describe, expect, it, vi } from "vitest";
import { createQueryClient } from "./query-client";
import { deviceKeys } from "./queries/device";

// Android の Wails（v3.1.0）が渡す誤りの形
function androidError(code: string): Error {
  return new Error(`Binding call failed: Bound method returned an error: {"code":"${code}"}`);
}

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
});
