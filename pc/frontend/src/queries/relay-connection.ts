import { queryOptions } from "@tanstack/react-query";
import { RelayConnectionService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const relayConnectionKeys = {
  all: ["relay-connection"] as const,
};

// つなぎ直しは中核の中で進み、つながりが変わるたびに届く connection_changed で取り直す（notifications.ts）
export function relayConnectionQueryOptions() {
  return queryOptions({
    queryKey: relayConnectionKeys.all,
    // 中核はいつも値を返すが、bindings の型は null を許すので、そのときはつながっていないとする
    queryFn: async () => (await RelayConnectionService.Get()) ?? { state: "disconnected", reason: "" },
  });
}
