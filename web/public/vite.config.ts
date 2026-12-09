import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  // 手元では取り次ぎ役を `cd relay && pnpm dev` で動かし、/pub/ をそこへ送る
  server: { proxy: { "/pub": "http://localhost:8787" } },
  plugins: [tanstackRouter({ target: "react", autoCodeSplitting: true }), react(), tailwindcss()],
});
