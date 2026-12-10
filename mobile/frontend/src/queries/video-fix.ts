import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { UpdateVideoRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { VideoService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { errorCode } from "../error-messages";
import { requestKeys } from "./request";
import { videoKeys } from "./video";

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
    onSettled: async (saved, error, request) => {
      if (error === null || rereadCodes.has(errorCode(error) ?? "")) {
        await queryClient.invalidateQueries({ queryKey: videoKeys.fix(request.videoId) });
      }
      // ナレーションを直して声の作り直しを作成キューに入れたら、キューと動画の一覧も読み直す
      if (typeof saved?.requestId === "string") {
        await Promise.all([
          queryClient.invalidateQueries({ queryKey: requestKeys.all }),
          queryClient.invalidateQueries({ queryKey: videoKeys.all }),
        ]);
      }
    },
  });
}
