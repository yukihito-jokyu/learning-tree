import { queryOptions } from "@tanstack/react-query";
import { VideoService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// キーは中核の知らせ map_changed で取り直す ["video"] の下に置く（notifications.ts）
export const videoKeys = {
  all: ["video"] as const,
  list: (projectId: string) => [...videoKeys.all, "list", projectId] as const,
};

// プロジェクトの削除していない動画を作った順に読む（設計書の「記録を読み取る」の op=map）
export function videoListQueryOptions(projectId: string) {
  return queryOptions({
    queryKey: videoKeys.list(projectId),
    queryFn: async () => {
      const res = await VideoService.List({ projectId });
      return res?.items ?? [];
    },
  });
}
