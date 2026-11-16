import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";
import { defineConfig } from "vite";

// スマホアプリの画面。出力は dist で、Go が実行ファイルに埋め込む（main.go の go:embed）。
export default defineConfig({
  server: { host: "127.0.0.1", port: Number(process.env.WAILS_VITE_PORT) || 9245, strictPort: true },
  plugins: [react(), wails("./bindings")],
});
