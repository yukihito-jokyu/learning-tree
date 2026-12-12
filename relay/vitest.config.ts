import { cloudflareTest } from "@cloudflare/vitest-plugin";
import { defineConfig } from "vitest/config";

// テスト用の pc_id と PC の鍵と FCM の鍵。鍵は "0" を64文字並べた文字列で、PC_KEY_SHA256 はその SHA-256 の16進
// （pc の relaycredential の KeyHash のテストと同じ値）
export default defineConfig({
  plugins: [
    cloudflareTest({
      wrangler: { configPath: "./wrangler.jsonc" },
      miniflare: {
        bindings: {
          PC_ID: "11111111-2222-4333-8444-555555555555",
          PC_KEY_SHA256: "60e05bd1b195af2f94112fa7197a5c88289058840ce7c6df9693756bc6250f55",
          // 鍵の無い取り次ぎ役（配備の命令が空の文字列を入れた Worker）と同じ。鍵のあるテストは Durable Object の env を差し替える
          FCM_SERVICE_ACCOUNT: "",
        },
      },
    }),
  ],
  // 入口の読み込みをテストの時間の外に出す（test/setup.ts）
  test: { setupFiles: ["./test/setup.ts"] },
});
