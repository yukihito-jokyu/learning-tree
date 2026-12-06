import { act, renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { template } from "./template-fakes";
import { useTemplateEdits } from "./use-template-edits";

const saved = template({ id: "t1", name: "解説", body: "{動画の題}", state: "saved" });
const other = template({ id: "t2", name: "派生", kind: "derive", state: "saved" });
const savedContent = { name: "解説", description: "", lengthLabel: "", body: "{動画の題}" };

function renderEdits(templates: TemplateResponse[] = [saved, other]) {
  return renderHook((list: TemplateResponse[]) => useTemplateEdits(list), { initialProps: templates });
}

describe("useTemplateEdits", () => {
  it("変更が無ければ、欄の値は保存してある中身で、変更のある行は無い", () => {
    const { result } = renderEdits();

    expect(result.current.contentOf(saved)).toEqual(savedContent);
    expect(result.current.editedNames).toEqual(new Map());
  });

  const cases: Array<{ name: string; changes: Array<{ id: string; name: string }>; want: Map<string, string> }> = [
    {
      name: "保存してある中身と違えば、今の欄の名前で変更のある行に入る",
      changes: [{ id: "t1", name: "解説2" }],
      want: new Map([["t1", "解説2"]]),
    },
    {
      name: "書き戻して保存してある中身と同じになれば、変更のある行から外れる",
      changes: [
        { id: "t1", name: "解説2" },
        { id: "t1", name: "解説" },
      ],
      want: new Map(),
    },
    {
      name: "名前を空にした変更も入る",
      changes: [{ id: "t1", name: "" }],
      want: new Map([["t1", ""]]),
    },
    {
      name: "テンプレートごとに別に持つ",
      changes: [
        { id: "t1", name: "解説2" },
        { id: "t2", name: "派生2" },
      ],
      want: new Map([
        ["t1", "解説2"],
        ["t2", "派生2"],
      ]),
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { result } = renderEdits();

      for (const change of tt.changes) {
        act(() => {
          result.current.change(change.id, { ...savedContent, name: change.name });
        });
      }

      expect(result.current.editedNames).toEqual(tt.want);
    });
  }

  it("取り消すと、そのテンプレートの変更だけを捨てて保存してある中身に戻る", () => {
    const { result } = renderEdits();
    act(() => {
      result.current.change("t1", { ...savedContent, body: "書きかけ" });
      result.current.change("t2", { ...savedContent, name: "派生2" });
    });

    act(() => {
      result.current.discard("t1");
    });

    expect(result.current.contentOf(saved)).toEqual(savedContent);
    expect(result.current.editedNames).toEqual(new Map([["t2", "派生2"]]));
  });

  it("一覧の保存してある中身が変更と同じになれば、変更のある行から外れる", () => {
    const { result, rerender } = renderEdits();
    act(() => {
      result.current.change("t1", { ...savedContent, body: "新しい指示文" });
    });

    rerender([{ ...saved, body: "新しい指示文" }, other]);

    expect(result.current.editedNames).toEqual(new Map());
  });

  it("一覧に無いテンプレートの変更は、変更のある行に入れない", () => {
    const { result } = renderEdits([saved]);
    act(() => {
      result.current.change("gone", { ...savedContent, name: "消えた" });
    });

    expect(result.current.editedNames).toEqual(new Map());
  });
});
