import { useState } from "react";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateFields } from "./template-fields";
import type { TemplateContent } from "./use-template-form";

function savedContent(template: TemplateResponse): TemplateContent {
  return {
    name: template.name,
    description: template.description,
    lengthLabel: template.lengthLabel,
    body: template.body,
  };
}

function sameContent(a: TemplateContent, b: TemplateContent): boolean {
  return templateFields.every((field) => a[field] === b[field]);
}

// テンプレートごとの保存していない変更。選び直しても消さず、保存か取り消しで捨てる
export function useTemplateEdits(templates: readonly TemplateResponse[]) {
  const [edits, setEdits] = useState<ReadonlyMap<string, TemplateContent>>(new Map());

  // 保存してある中身と違う変更の、今の欄の名前
  const editedNames: ReadonlyMap<string, string> = new Map(
    templates.flatMap((t) => {
      const edit = edits.get(t.id);
      return edit === undefined || sameContent(edit, savedContent(t)) ? [] : [[t.id, edit.name] as const];
    }),
  );

  const set = (templateId: string, content: TemplateContent | undefined) => {
    setEdits((prev) => {
      const next = new Map(prev);
      if (content === undefined) {
        next.delete(templateId);
      } else {
        next.set(templateId, content);
      }
      return next;
    });
  };

  return {
    editedNames,
    // 今の欄の値。変更が無ければ保存してある中身
    contentOf: (template: TemplateResponse) => edits.get(template.id) ?? savedContent(template),
    change: (templateId: string, content: TemplateContent) => {
      set(templateId, content);
    },
    discard: (templateId: string) => {
      set(templateId, undefined);
    },
  };
}

export type TemplateEdits = ReturnType<typeof useTemplateEdits>;
