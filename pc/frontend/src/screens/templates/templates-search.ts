import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { isTemplateKind, templateKinds } from "./template-fields";
import type { TemplateKind } from "./template-fields";

// テンプレートの画面の住所の検索の部分。選んでいるテンプレートと、選んでいないときの種類を持つ
export type TemplatesSearch = { templateId?: string; kind?: TemplateKind };

export function parseTemplatesSearch(search: Record<string, unknown>): TemplatesSearch {
  return {
    ...(typeof search.templateId === "string" ? { templateId: search.templateId } : {}),
    ...(isTemplateKind(search.kind) ? { kind: search.kind } : {}),
  };
}

// 住所の検索の部分から、出す種類と選ぶテンプレートを決める。テンプレートを選んでいればその種類、無ければ種類の最初の1つ。
// 種類も選んでいなければ、種類の切り替えの最初（template-fields の templateKinds の先頭）にする
export function pickTemplate(templates: readonly TemplateResponse[], search: TemplatesSearch) {
  const picked = templates.find((t) => t.id === search.templateId);
  const kind: TemplateKind =
    picked !== undefined && isTemplateKind(picked.kind) ? picked.kind : (search.kind ?? templateKinds[0].value);
  const list = templates.filter((t) => t.kind === kind);
  return { kind, list, selected: picked?.kind === kind ? picked : list[0] };
}
