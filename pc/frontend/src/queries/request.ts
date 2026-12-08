import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CancelRequestRequest,
  CreateRequestRequest,
  ReorderRequestRequest,
  RequestResponse,
  RetryRequestRequest,
  SwitchAgentRequestRequest,
  UpdateRequestRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  RequestLogService,
  RequestService,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const requestKeys = {
  all: ["request"] as const,
  list: () => [...requestKeys.all, "list"] as const,
};

// 依頼を作る mutation のキー。送っている間を、送った部品の外（手直しのモーダルの閉じる・保存する）からも見るのに使う
export const requestMutationKeys = {
  create: ["request", "create"] as const,
};

// 依頼のログは、記録の依頼とは別の集約（request_log）のキーに置く。queue_changed で読み直す（notifications.ts）
export const requestLogKeys = {
  all: ["request-log"] as const,
  list: (requestId: string) => [...requestLogKeys.all, "list", requestId] as const,
};

// 上限が戻る時刻を過ぎてから読み直すまでの余裕。中核は戻る時刻ちょうどでは上限を外さないため、少し後に読む
const resetMarginMs = 1000;

// 一覧を次に読み直すまでの時間。待ちの依頼に、まだ来ていない上限の戻る時刻があれば、いちばん早いものの少し後に読み直す。
// 戻る時刻に処理役が依頼を取り出せない（つながっていないなど）と queue_changed が出ないので、そのときも上限の表示を外すため。
// 戻る時刻が無ければ読み直さない（false）
export function untilReset(items: readonly RequestResponse[] | undefined, now: number): number | false {
  const upcoming = (items ?? [])
    .map((item) => item.resetAt)
    .filter((resetAt): resetAt is number => resetAt !== null && resetAt > now);
  if (upcoming.length === 0) {
    return false;
  }
  return Math.min(...upcoming) - now + resetMarginMs;
}

// 作成キューの依頼（設計書の「記録を読み取る」の op=queue）。取り消し済みを除き、待ちの並びの順に並ぶ。作成中の依頼には段階・
// 始めた時刻・作成の AI の最後の1行が、上限の作成の AI の待ちの依頼には戻る時刻が入る。処理役は段階が変わるときと、
// 最後の1行が変わってから1秒ごとに queue_changed を送る。queue_changed を受けると requestKeys.all ごと読み直す（notifications.ts）
export function requestListQueryOptions() {
  return queryOptions({
    queryKey: requestKeys.list(),
    queryFn: async () => {
      const res = await RequestService.List();
      return res?.items ?? [];
    },
    refetchInterval: (query) => untilReset(query.state.data, Date.now()),
  });
}

export function useCreateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: requestMutationKeys.create,
    mutationFn: (request: CreateRequestRequest) => RequestService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}

// 依頼のログ（書いた順）。作成中は行が増えるたびに queue_changed で読み直す
export function requestLogQueryOptions(requestId: string) {
  return queryOptions({
    queryKey: requestLogKeys.list(requestId),
    queryFn: async () => {
      const res = await RequestLogService.List({ requestId });
      return res?.items ?? [];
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

// 依頼を取り消す（設計書の「依頼を取り消す」）。待ちと失敗はすぐ取り消し済み（canceled）に、作成中は取り消し中（canceling）になる。
// 並べ替えと同じく、失敗のときも読み直す。STATE_CONFLICT と REQUEST_NOT_FOUND は、画面の一覧が古いことを表すため
export function useCancelRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CancelRequestRequest) => RequestService.Cancel(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}

// 失敗した依頼を待ちに戻し、待ちの最後に並べる（設計書の「失敗した依頼をもう一度試す」）。
// 取り消しと同じく、失敗のときも読み直す。STATE_CONFLICT・REVISION_CONFLICT・REQUEST_NOT_FOUND は、画面の一覧が古いことを表すため
export function useRetryRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: RetryRequestRequest) => RequestService.Retry(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}
