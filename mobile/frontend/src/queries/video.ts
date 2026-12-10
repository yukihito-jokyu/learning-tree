import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { UpdateVideoRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { VideoService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { errorCode } from "../error-messages";

export const videoKeys = {
  all: ["video"] as const,
  list: (projectId: string) => [...videoKeys.all, "list", projectId] as const,
  fix: (videoId: string) => [...videoKeys.all, "fix", videoId] as const,
};

// プロジェクトの動画の一覧（「スマホの操作を取り次ぐ」の list_videos）。親の下に派生が続く順で、動画の画面もこの一覧から読む
export function videoListQueryOptions(projectId: string) {
  return queryOptions({ queryKey: videoKeys.list(projectId), queryFn: () => VideoService.List({ projectId }) });
}

// 完了の動画の場面ごとの文字とナレーションの文と内容の版（「スマホの操作を取り次ぐ」の get_fix_content）。手直しの画面を開くたびに読み直す
export function videoFixContentQueryOptions(videoId: string) {
  return queryOptions({
    queryKey: videoKeys.fix(videoId),
    queryFn: () => VideoService.ListFixContent({ videoId }),
  });
}

// 保存に失敗しても読み直す誤り（内容の版が違う・送れたか分からない）
const rereadCodes = new Set(["REVISION_CONFLICT", "RESULT_UNKNOWN"]);

// 手直しの画面で直した文を保存する（「スマホの操作を取り次ぐ」の save_fix）。保存できたときと、内容の版が違うか送れたか
// 分からないときは、手直しの中身を読み直す（ui.md の「スマホアプリ 手直し」の「保存の答えで読み直す」）
export function useUpdateVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateVideoRequest) => VideoService.Update(request),
    onSettled: async (_, error, request) => {
      if (error === null || rereadCodes.has(errorCode(error) ?? "")) {
        await queryClient.invalidateQueries({ queryKey: videoKeys.fix(request.videoId) });
      }
    },
  });
}
