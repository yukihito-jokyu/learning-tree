import { queryOptions } from "@tanstack/react-query";
import { VideoService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

export const videoKeys = {
  all: ["video"] as const,
  list: (projectId: string) => [...videoKeys.all, "list", projectId] as const,
  fix: (videoId: string) => [...videoKeys.all, "fix", videoId] as const,
};

// プロジェクトの動画の一覧（「スマホの操作を取り次ぐ」の list_videos）。親の下に派生が続く順で、動画の画面もこの一覧から読む
export function videoListQueryOptions(projectId: string) {
  return queryOptions({ queryKey: videoKeys.list(projectId), queryFn: () => VideoService.List({ projectId }) });
}
