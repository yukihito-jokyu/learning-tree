import { queryOptions } from "@tanstack/react-query";
import { TemplateService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

export const templateKeys = {
  all: ["template"] as const,
  list: (kind: string) => [...templateKeys.all, "list", kind] as const,
};

// PC の保存済みのテンプレートの一覧（「スマホの操作を取り次ぐ」の list_templates）。頼む画面の種類（root・derive）で絞る
export function templateListQueryOptions(kind: string) {
  return queryOptions({ queryKey: templateKeys.list(kind), queryFn: () => TemplateService.List({ kind }) });
}
