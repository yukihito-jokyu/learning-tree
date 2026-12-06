import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { CreateRequestRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { RequestService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const requestKeys = {
  all: ["request"] as const,
  list: () => [...requestKeys.all, "list"] as const,
};

// 作成キューの依頼（設計書の「記録を読み取る」の op=queue）。取り消し済みを除き、待ちの並びの順に並ぶ。
// queue_changed を受けると requestKeys.all ごと読み直す（notifications.ts）
export function requestListQueryOptions() {
  return queryOptions({
    queryKey: requestKeys.list(),
    queryFn: async () => {
      const res = await RequestService.List();
      return res?.items ?? [];
    },
  });
}

export function useCreateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateRequestRequest) => RequestService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}
