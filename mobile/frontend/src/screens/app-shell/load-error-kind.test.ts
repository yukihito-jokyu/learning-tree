import { describe, expect, it } from "vitest";
import { appError } from "../settings/settings-fakes";
import { opensSettings } from "./load-error-kind";

describe("opensSettings（設定からつなぐと直る誤りか）", () => {
  const cases: Array<{ name: string; error: unknown; want: boolean }> = [
    { name: "PC とつながっていない", error: appError("PC_OFFLINE"), want: true },
    { name: "このスマホをつないでいない", error: appError("DEVICE_NOT_PAIRED"), want: true },
    { name: "PC から外された", error: appError("UNAUTHORIZED"), want: true },
    { name: "答えが分からないは読み直す", error: appError("RESULT_UNKNOWN"), want: false },
    { name: "PC が断ったコードは読み直す", error: appError("PROJECT_NOT_FOUND"), want: false },
    { name: "コードの無い誤り", error: new Error("boom"), want: false },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(opensSettings(tt.error)).toBe(tt.want);
    });
  }
});
