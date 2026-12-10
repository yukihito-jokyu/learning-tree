import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CancelRequestRequest,
  CreateRequestRequest,
  RetryRequestRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { RequestService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { projectKeys } from "./project";
import { videoKeys } from "./video";

export const requestKeys = {
  all: ["request"] as const,
  list: () => [...requestKeys.all, "list"] as const,
  // 作成の依頼を送っている間を、ほかの操作から見る（手直しの画面の保存を、頼んでいる間は押せなくする）
  create: () => [...requestKeys.all, "create"] as const,
};

// PC の作成キューの依頼（「スマホの操作を取り次ぐ」の list_queue）。staleTime は既定の0なので、画面を開くたびに読み直す
// （ui.md の「スマホアプリ キューと設定」の更新通知）
export function requestListQueryOptions() {
  return queryOptions({ queryKey: requestKeys.list(), queryFn: () => RequestService.List() });
}

// PC の作成キューに依頼を入れる（「スマホの操作を取り次ぐ」の create_request）。入ると作成中の動画と作成キューの依頼が増えるので、
// プロジェクトと動画の一覧と作成キューを読み直す
export function useCreateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: requestKeys.create(),
    mutationFn: (request: CreateRequestRequest) => RequestService.Create(request),
    onSuccess: async (_, request) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: projectKeys.all }),
        queryClient.invalidateQueries({ queryKey: videoKeys.list(request.projectId) }),
        queryClient.invalidateQueries({ queryKey: requestKeys.all }),
      ]);
    },
  });
}

// 取り消し・もう一度試すの後に読み直すもの。断られたときも、状態が変わっているかもしれないので読み直す。取り消すと作成中の動画が
// 消え、もう一度試すと動画の「失敗」が外れるので、プロジェクトと動画の一覧も読み直す
function useQueueSettled() {
  const queryClient = useQueryClient();
  return async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: requestKeys.all }),
      queryClient.invalidateQueries({ queryKey: projectKeys.all }),
      queryClient.invalidateQueries({ queryKey: videoKeys.all }),
    ]);
  };
}

// 依頼を取り消す（「スマホの操作を取り次ぐ」の cancel_request）
export function useCancelRequestMutation() {
  const onSettled = useQueueSettled();
  return useMutation({ mutationFn: (request: CancelRequestRequest) => RequestService.Cancel(request), onSettled });
}

// 失敗した依頼をもう一度試す（「スマホの操作を取り次ぐ」の retry_request）
export function useRetryRequestMutation() {
  const onSettled = useQueueSettled();
  return useMutation({ mutationFn: (request: RetryRequestRequest) => RequestService.Retry(request), onSettled });
}
