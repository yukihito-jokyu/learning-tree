import { describe, expect, it } from "vitest";
import { isProjectSort } from "./project-sort";

describe("isProjectSort", () => {
  const cases: Array<{ name: string; value: string; want: boolean }> = [
    { name: "最近開いた順は並び順の1つ", value: "opened", want: true },
    { name: "名前順は並び順の1つ", value: "name", want: true },
    { name: "作った順は並び順の1つ", value: "created", want: true },
    { name: "ほかの値は並び順ではない", value: "updated", want: false },
    { name: "空は並び順ではない", value: "", want: false },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      expect(isProjectSort(tt.value)).toBe(tt.want);
    });
  }
});
