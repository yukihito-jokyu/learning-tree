import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { ReconnectAgentConnectionRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { AgentConnectionService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const agentConnectionKeys = {
  all: ["agent-connection"] as const,
  list: () => [...agentConnectionKeys.all, "list"] as const,
};

export function agentConnectionListQueryOptions() {
  return queryOptions({
    queryKey: agentConnectionKeys.list(),
    queryFn: async () => {
      const res = await AgentConnectionService.List();
      return res?.items ?? [];
    },
  });
}

// つなぎ直しは中核の中で進み、つながりが変わるたびに届く connection_changed で取り直す（notifications.ts）。
// ここでは、頼んだ直後の形をすぐ出すために取り直す
export function useReconnectAgentConnectionMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ReconnectAgentConnectionRequest) => AgentConnectionService.Reconnect(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: agentConnectionKeys.all });
    },
  });
}
