import { queryOptions } from "@tanstack/react-query";
import { ProjectService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

export const projectKeys = {
  all: ["project"] as const,
  list: () => [...projectKeys.all, "list"] as const,
};

// PC のプロジェクトの一覧（「スマホの操作を取り次ぐ」の list_projects）。staleTime は既定の0なので、画面を開くたびに読み直す
// （ui.md の「スマホアプリ プロジェクトと動画」の更新通知）
export function projectListQueryOptions() {
  return queryOptions({ queryKey: projectKeys.list(), queryFn: () => ProjectService.List() });
}
