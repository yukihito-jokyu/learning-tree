import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentLabel, connectionDescription, toConnectionState } from "../../agent-connection";
import { errorMessage } from "../../error-messages";
import { useReconnectAgentConnectionMutation } from "../../queries/agent-connection";
import { ConnectionBadge } from "../app-shell/agent-connection-status";
import { DefaultModelField } from "./default-model-field";

type AgentConnectionRowProps = {
  connection: AgentConnectionResponse;
};

// 1つの作成の AI の接続。デザインどおり、札・説明・「接続し直す」を横に並べ、狭いときは折り返す。その下に既定のモデルを置く
export function AgentConnectionRow({ connection }: AgentConnectionRowProps) {
  const mutation = useReconnectAgentConnectionMutation();
  const name = agentLabel(connection.agent);
  const bannerText = mutation.error === null ? null : errorMessage(mutation.error);

  return (
    <div className="flex flex-col gap-3">
      <h3 className="text-body font-bold">{name}</h3>
      <div className="flex flex-wrap items-center gap-3">
        {/* 状態が変わったら読み上げる */}
        <output className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
          <ConnectionBadge state={toConnectionState(connection.state)} />
          <span className="min-w-0 flex-1 text-label text-muted-foreground">{connectionDescription(connection)}</span>
        </output>
        <Button
          variant="outline"
          // 押せなくすると Tab の位置が外れるので、送っている間も押せるままにする（中核は、前の部品を止めている間と、つなぎ直しで始めた「つないでいる」の間に来た頼みを捨てる）
          aria-label={`${name} に接続し直す`}
          onClick={() => {
            mutation.reset();
            mutation.mutate({ agent: connection.agent });
          }}
        >
          接続し直す
        </Button>
      </div>
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <DefaultModelField connection={connection} />
    </div>
  );
}
