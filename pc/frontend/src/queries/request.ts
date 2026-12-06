import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CreateRequestRequest,
  ReorderRequestRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  QueueWorkerService,
  RequestLogService,
  RequestService,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const requestKeys = {
  all: ["request"] as const,
  list: () => [...requestKeys.all, "list"] as const,
};

// 作成の処理役の様子と依頼のログは、記録の依頼とは別の集約（queue_worker・request_log）のキーに置く。
// どちらも queue_changed で読み直す（notifications.ts）
export const queueWorkerKeys = {
  all: ["queue-worker"] as const,
};

export const requestLogKeys = {
  all: ["request-log"] as const,
  list: (requestId: string) => [...requestLogKeys.all, "list", requestId] as const,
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

// 作成中の依頼の段階・始めた時刻・作成の AI の最後の1行と、利用の上限に当たっている作成の AI（設計書の op=queue の stage・started_at）。
// 処理役は段階が変わるときと、最後の1行が変わってから1秒ごとに queue_changed を送る
export function queueWorkerQueryOptions() {
  return queryOptions({
    queryKey: queueWorkerKeys.all,
    queryFn: async () => {
      const res = await QueueWorkerService.Get();
      return res ?? { requestId: "", stage: "", startedAt: 0, lastLine: "", limits: [] };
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
