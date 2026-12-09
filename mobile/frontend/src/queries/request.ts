import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { CreateRequestRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { RequestService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { projectKeys } from "./project";
import { videoKeys } from "./video";

// PC の作成キューに依頼を入れる（「スマホの操作を取り次ぐ」の create_request）。入ると作成中の動画が増えるので、
// プロジェクトと動画の一覧を読み直す
export function useCreateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateRequestRequest) => RequestService.Create(request),
    onSuccess: async (_, request) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: projectKeys.all }),
        queryClient.invalidateQueries({ queryKey: videoKeys.list(request.projectId) }),
      ]);
    },
  });
}
