import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { errorMessage } from "../../error-messages";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { SettingsPanel } from "./settings-panel";
import { AgentConnectionRow } from "./agent-connection-row";

type AgentConnectionsFieldProps = {
  // 接続の下に置く欄（既定の AI・作業フォルダ・キューを自動で進める）。デザインの Settings.dc.html どおり、この区画の中に置く
  children?: ReactNode;
};

// 設定の作成の AI の区画。Claude Code と Codex の接続を、それぞれ「接続し直す」と既定のモデルと一緒に出し、その下に既定の AI・作業フォルダ・キューを自動で進めるを置く
// 状態は、中核の connection_changed の知らせで読み直す
export function AgentConnectionsField({ children }: AgentConnectionsFieldProps) {
  const { data, error } = useQuery(agentConnectionListQueryOptions());

  const body = () => {
    if (error !== null) {
      const text = errorMessage(error);
      return <Banner kind="destructive" title={text.title} description={text.description} />;
    }
    if (data === undefined) {
      return <Skeleton className="h-24 w-full rounded-md" />;
    }
    return data.map((connection) => <AgentConnectionRow key={connection.agent} connection={connection} />);
  };

  return (
    <SettingsPanel headingId="agent-connections-heading" title="作成の AI">
      {body()}
      {children}
    </SettingsPanel>
  );
}
