import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const defaultDevServerPort = 9245;

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || defaultDevServerPort,
    strictPort: true,
  },
  plugins: [react(), tailwindcss()],
});
