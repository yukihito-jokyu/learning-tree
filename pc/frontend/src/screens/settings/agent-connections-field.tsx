import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { errorMessage } from "../../error-messages";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { SettingsPanel } from "./settings-panel";
import { AgentConnectionRow } from "./agent-connection-row";

// 設定の作成の AI の区画。Claude Code と Codex の接続を、それぞれ「接続し直す」と既定のモデルと一緒に出す
// 状態は、中核の connection_changed の知らせで読み直す
export function AgentConnectionsField() {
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
    </SettingsPanel>
  );
}
