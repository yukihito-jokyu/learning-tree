import { cloudflareTest } from "@cloudflare/vitest-plugin";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [
    cloudflareTest({
      wrangler: { configPath: "./wrangler.jsonc" },
      miniflare: {
        bindings: {
          PC_ID: "pc-test",
          PC_KEY_SHA256: "f155b9801b8e4597645802502b738e2f6275733e1e102f2bff49bb70ae7ff40c",
        },
      },
    }),
  ],
});
