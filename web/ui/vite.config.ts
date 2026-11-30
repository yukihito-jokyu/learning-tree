import { defineConfig } from "vitest/config";

// 部品は shadcn が書く形（@learning-tree/ui/...）で互いを import するので、テストでも src/ に読み替える
export default defineConfig({
  resolve: {
    alias: [{ find: /^@learning-tree\/ui\//u, replacement: "/src/" }],
  },
  test: {
    environment: "jsdom",
  },
});
