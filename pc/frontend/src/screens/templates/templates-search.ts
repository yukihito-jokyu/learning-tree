import { isTemplateKind } from "./template-fields";
import type { TemplateKind } from "./template-fields";

// テンプレートの画面の住所の検索の部分。選んでいるテンプレートと、選んでいないときの種類を持つ
export type TemplatesSearch = { templateId?: string; kind?: TemplateKind };

export function parseTemplatesSearch(search: Record<string, unknown>): TemplatesSearch {
  return {
    ...(typeof search.templateId === "string" ? { templateId: search.templateId } : {}),
    ...(isTemplateKind(search.kind) ? { kind: search.kind } : {}),
  };
}
