import { describe, expect, it } from "vitest";
import { appError } from "../settings/settings-fakes";
import { loadErrorKind } from "./load-error-kind";

describe("loadErrorKind（読めなかった誤りの示し方）", () => {
  const cases: Array<{ name: string; error: unknown; want: string }> = [
    { name: "PC とつながっていないは、読み直しと設定の両方", error: appError("PC_OFFLINE"), want: "offline" },
    { name: "このスマホをつないでいないは設定", error: appError("DEVICE_NOT_PAIRED"), want: "settings" },
    { name: "PC から外されたは設定", error: appError("UNAUTHORIZED"), want: "settings" },
    { name: "答えが分からないは読み直す", error: appError("RESULT_UNKNOWN"), want: "retry" },
    // 新しい版を入れるまで直らないが、帯の種類は足さず読み直しのまま（人が決めた（2026-12-10、PR #266 の質問で答えた））
    { name: "スマホアプリが古いは読み直す", error: appError("APP_UPDATE_REQUIRED"), want: "retry" },
    { name: "PC が断ったコードは読み直す", error: appError("PROJECT_NOT_FOUND"), want: "retry" },
    { name: "コードの無い誤り", error: new Error("boom"), want: "retry" },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(loadErrorKind(tt.error)).toBe(tt.want);
    });
  }
});
