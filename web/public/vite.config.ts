import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// 出力は取り次ぎ役の静的ファイルの assets/ に置く（IF041）。public/_headers も写る。
export default defineConfig({
  plugins: [react()],
  build: { outDir: "../../relay/assets", emptyOutDir: true },
});
