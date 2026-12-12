import { describe, expect, it } from "vitest";
import { errorCode, errorCurrentState, errorMessage } from "./error-messages";

// Android の Wails（v3.1.0）が渡す形。error.cause が無く、中核の誤りの文（AppError の JSON）が文の末尾に付く
function androidError(appError: string): Error {
  return new Error(`Binding call failed: Bound method returned an error: ${appError}`);
}

describe("errorCode と errorCurrentState", () => {
  it.each([
    {
      name: "PC の形（error.cause）",
      error: new Error("x", { cause: { code: "UNAUTHORIZED" } }),
      code: "UNAUTHORIZED",
      state: undefined,
    },
    { name: "Android の形", error: androidError('{"code":"UNAUTHORIZED"}'), code: "UNAUTHORIZED", state: undefined },
    {
      name: "Android の形で今の状態もある",
      error: androidError('{"code":"STATE_CONFLICT","currentState":"failed"}'),
      code: "STATE_CONFLICT",
      state: "failed",
    },
    { name: "Android の形で JSON でない", error: androidError("not json"), code: undefined, state: undefined },
    { name: "中核の誤りでない", error: new Error("network"), code: undefined, state: undefined },
    { name: "Error でない", error: "x", code: undefined, state: undefined },
  ])("$name", ({ error, code, state }) => {
    expect(errorCode(error)).toBe(code);
    expect(errorCurrentState(error)).toBe(state);
  });

  it("Android で鍵を断られたら、外されたことと、つなぎ直す方法を示す", () => {
    expect(errorMessage(androidError('{"code":"UNAUTHORIZED"}'))).toEqual({
      title: "このスマホはPCから外されています。",
      description: "設定で、PCに出るコードを入れてつなぎ直してください。",
    });
  });
});
