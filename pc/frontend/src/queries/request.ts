import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CreateRequestRequest,
  ReorderRequestRequest,
  SwitchAgentRequestRequest,
  UpdateRequestRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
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

// 待ちの依頼の順番を、隣の待ちの依頼と入れ替える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=move）。
// 成功のときに加えて失敗のときも読み直す。STATE_CONFLICT と REVISION_CONFLICT は、画面の一覧が古いことを表すため（ui.md の「作成キュー」の保存結果）
export function useReorderRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ReorderRequestRequest) => RequestService.Reorder(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}

// 待ちの依頼の指示文の写しを置き換える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。
// 並べ替えと同じく、失敗のときも読み直す。STATE_CONFLICT と REVISION_CONFLICT は、画面の一覧が古いことを表すため
export function useUpdateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateRequestRequest) => RequestService.Update(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}

// 待ちの依頼の作成の AI を変える（設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。
// 並べ替えと同じく、失敗のときも読み直す。STATE_CONFLICT と REVISION_CONFLICT は、画面の一覧が古いことを表すため
export function useSwitchAgentRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: SwitchAgentRequestRequest) => RequestService.SwitchAgent(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}
