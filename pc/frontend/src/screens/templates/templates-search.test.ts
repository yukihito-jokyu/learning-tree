import { describe, expect, it } from "vitest";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { template } from "./template-fakes";
import { pickTemplate } from "./templates-search";
import type { TemplatesSearch } from "./templates-search";

const rootA = template({ id: "a", kind: "root" });
const deriveB = template({ id: "b", kind: "derive" });
const deriveC = template({ id: "c", kind: "derive" });
const templates = [rootA, deriveB, deriveC];

describe("pickTemplate", () => {
  const cases: Array<{
    name: string;
    templates: readonly TemplateResponse[];
    search: TemplatesSearch;
    wantKind: string;
    wantSelected: string | undefined;
  }> = [
    {
      name: "何も選んでいなければ、種類の切り替えの最初の派生用の最初の1つを出す",
      templates,
      search: {},
      wantKind: "derive",
      wantSelected: "b",
    },
    {
      name: "種類を選んでいれば、その種類の最初の1つを出す",
      templates,
      search: { kind: "root" },
      wantKind: "root",
      wantSelected: "a",
    },
    {
      name: "テンプレートを選んでいれば、種類よりそのテンプレートを出す",
      templates,
      search: { templateId: "a", kind: "derive" },
      wantKind: "root",
      wantSelected: "a",
    },
    {
      name: "種類を選んでいて、選んだテンプレートが無くなっていれば、その種類の最初の1つを出す",
      templates,
      search: { templateId: "gone", kind: "root" },
      wantKind: "root",
      wantSelected: "a",
    },
    {
      name: "種類を持たない住所で、選んだテンプレートが無くなっていれば、種類の切り替えの最初の派生用を出す",
      templates,
      search: { templateId: "gone" },
      wantKind: "derive",
      wantSelected: "b",
    },
    {
      name: "派生用が1つも無ければ、派生用を出して何も選ばない",
      templates: [rootA],
      search: {},
      wantKind: "derive",
      wantSelected: undefined,
    },
  ];

  it.each(cases)("$name", ({ templates: list, search, wantKind, wantSelected }) => {
    const picked = pickTemplate(list, search);
    expect(picked.kind).toBe(wantKind);
    expect(picked.selected?.id).toBe(wantSelected);
  });
});
