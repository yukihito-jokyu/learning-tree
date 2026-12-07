import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { QueueControlResponse } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { QueueControlService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 作成キューの運転の状態（集約 queue_control）。処理役が作成中の1本を終えて stopping から stopped になるときも
// queue_changed が届くので、そのときに読み直す（notifications.ts）
export const queueControlKeys = {
  all: ["queue-control"] as const,
  detail: () => [...queueControlKeys.all, "detail"] as const,
};

// 今の運転の状態（active・stopping・stopped のどれか）
export function queueControlQueryOptions() {
  return queryOptions({
    queryKey: queueControlKeys.detail(),
    queryFn: () => QueueControlService.Get(),
  });
}

// 止める・再開するの答え（変えた後の運転の状態）をそのまま表示に入れ、失敗のときも読み直す
function useRunStateMutation(call: () => Promise<QueueControlResponse | null>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: call,
    onSuccess: (res) => {
      if (res !== null) {
        queryClient.setQueryData(queueControlKeys.detail(), res);
      }
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: queueControlKeys.all });
    },
  });
}

// キューを止める（設計書の「作成キューを止める・再開する」の action=stop）。作成中があれば stopping、無ければ stopped が返る
export function usePauseQueueControlMutation() {
  return useRunStateMutation(() => QueueControlService.Pause());
}

// キューを再開する（action=resume）。active が返る
export function useResumeQueueControlMutation() {
  return useRunStateMutation(() => QueueControlService.Resume());
}
