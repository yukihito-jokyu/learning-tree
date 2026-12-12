import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { Badge } from "@learning-tree/ui/components/badge";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import type { ConnectionState } from "../../agent-connection";
import { agentLabel, connectionStateLabel, toConnectionState, waitingLabel } from "../../agent-connection";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { requestListQueryOptions } from "../../queries/request";

const badgeKinds: Record<ConnectionState, "success" | "default" | "destructive"> = {
  connected: "success",
  connecting: "default",
  disconnected: "destructive",
};

const badgeIcons: Record<ConnectionState, ReactNode> = {
  connected: <CheckIcon />,
  connecting: <LoaderCircleIcon className="motion-safe:animate-spin" />,
  disconnected: <CircleAlertIcon />,
};

type ConnectionBadgeProps = {
  state: ConnectionState;
};

// つながりの状態の札。色だけに頼らず、印と文字でも状態を示す
export function ConnectionBadge({ state }: ConnectionBadgeProps) {
  return (
    <Badge kind={badgeKinds[state]}>
      {badgeIcons[state]}
      {connectionStateLabel(state)}
    </Badge>
  );
}

// 左のメニューの下の、作成の AI ごとの接続の表示。デザインどおり、地の色の箱の中に札と名前を縦に並べる
// つながっていない AI には、名前の下にその AI で待っている本数を足す（ui.md。依頼の一覧は queue_changed で読み直す）。
// 読めないあいだと読めなかったときは何も出さない（設定の画面で理由を見る）
export function AgentConnectionStatus() {
  const { data } = useQuery(agentConnectionListQueryOptions());
  const { data: requests } = useQuery(requestListQueryOptions());
  if (data === undefined || data.length === 0) {
    return null;
  }
  return (
    <ul aria-label="作成の AI との接続" className="mt-auto flex flex-col gap-3 rounded-lg bg-background p-3">
      {data.map((connection) => {
        const waiting = waitingLabel(connection, requests);
        return (
          <li key={connection.agent} className="flex flex-col items-start gap-1.5">
            <ConnectionBadge state={toConnectionState(connection.state)} />
            <span className="text-caption text-muted-foreground">{agentLabel(connection.agent)}（このPC）</span>
            {waiting === undefined ? null : <span className="text-caption">{waiting}</span>}
          </li>
        );
      })}
    </ul>
  );
}
