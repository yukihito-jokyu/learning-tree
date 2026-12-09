import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { toConnectionState } from "../../agent-connection";
import { errorMessage } from "../../error-messages";
import { relayConnectionQueryOptions } from "../../queries/relay-connection";
import { relayConnectionDescription } from "../../relay-connection";
import { ConnectionBadge } from "../app-shell/agent-connection-status";
import { PairingCodeField } from "./pairing-code-field";
import { SettingsPanel } from "./settings-panel";

// 設定の「スマホから頼む」の区画（デザインの Settings.dc.html の並びで、作成の AI の次）。取り次ぎ役との接続を、
// 作成の AI の接続と同じ形（札と説明を横に並べる）で出し、その下に「端末を追加する」を置く。スマホの一覧は、
// つなぐ・外す issue（#75・#76）で足す。つなぎ直しは中核が自動で行うので、「接続し直す」は置かない。
// 状態は中核の connection_changed の知らせで読み直す。取り次ぎ役とつながっていなければ、コードを作れないことを示して押せなくする
export function RelayConnectionField() {
  const { data, error } = useQuery(relayConnectionQueryOptions());

  const body = () => {
    if (error !== null) {
      const text = errorMessage(error);
      return <Banner kind="destructive" title={text.title} description={text.description} />;
    }
    if (data === undefined) {
      return <Skeleton className="h-10 w-full rounded-md" />;
    }
    return (
      <div className="flex flex-col gap-3">
        <h3 className="text-body font-bold">取り次ぎ役</h3>
        {/* 状態が変わったら読み上げる */}
        <output className="flex min-w-0 flex-wrap items-center gap-3">
          <ConnectionBadge state={toConnectionState(data.state)} />
          <span className="min-w-0 flex-1 text-label text-muted-foreground">{relayConnectionDescription(data)}</span>
        </output>
        <PairingCodeField connected={toConnectionState(data.state) === "connected"} />
      </div>
    );
  };

  return (
    <SettingsPanel headingId="relay-connection-heading" title="スマホから頼む">
      {body()}
    </SettingsPanel>
  );
}
