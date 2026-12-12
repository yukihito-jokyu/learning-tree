import { useQuery } from "@tanstack/react-query";
import type {
  AgentConnectionResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentLabel, toConnectionState, waitingCount } from "../../agent-connection";
import type { ErrorText } from "../../error-messages";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";

// 作成キューの画面で、つながっていない作成の AI と待っている本数を示す判断（基本設計の 3.3「作成キューの画面と左のメニューに、
// つながっていない作成のAIと、待っている本数を示す」）。部品はこの答えを見出しの下の注意の帯にするだけ

export type DisconnectedBanner = ErrorText & { agent: string };

// つながっていない（disconnected）AI ごとの帯。つないでいる途中とつながっている AI には出さない（左のメニューと同じ読み）
export function disconnectedBanners(
  connections: readonly AgentConnectionResponse[],
  requests: readonly RequestResponse[],
): DisconnectedBanner[] {
  return connections
    .filter((c) => toConnectionState(c.state) === "disconnected")
    .map((c) => {
      const count = waitingCount(requests, c.agent);
      return {
        agent: c.agent,
        title: `${agentLabel(c.agent)}とつながっていません`,
        description:
          count === 0
            ? "このAIで頼んだ依頼は、つながるまで待ちます。"
            : `待っている依頼が${String(count)}本あります。つながると、順番どおりに作り始めます。`,
      };
    });
}

// つながりを読み、読めた依頼の一覧と合わせて帯を返す。つながりを読めないあいだと読めなかったときは何も出さない
export function useQueueDisconnected(requests: readonly RequestResponse[]): DisconnectedBanner[] {
  const { data: connections } = useQuery(agentConnectionListQueryOptions());
  return disconnectedBanners(connections ?? [], requests);
}
