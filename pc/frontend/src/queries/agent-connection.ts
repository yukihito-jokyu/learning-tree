import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { ReconnectAgentConnectionRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { AgentConnectionService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const agentConnectionKeys = {
  all: ["agent-connection"] as const,
  list: () => [...agentConnectionKeys.all, "list"] as const,
};

// つながりは中核の中で変わるので、決まった間隔で読み直す（中核から画面への知らせは #28 で作る）
const refetchIntervalMs = 2000;

export function agentConnectionListQueryOptions() {
  return queryOptions({
    queryKey: agentConnectionKeys.list(),
    refetchInterval: refetchIntervalMs,
    queryFn: async () => {
      const res = await AgentConnectionService.List();
      return res?.items ?? [];
    },
  });
}

// つなぎ直しは中核の中で進み、読み直しの間隔で画面に出る。ここでは、つなぎ始めた形をすぐ出すために取り直す
export function useReconnectAgentConnectionMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ReconnectAgentConnectionRequest) => AgentConnectionService.Reconnect(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: agentConnectionKeys.all });
    },
  });
}
