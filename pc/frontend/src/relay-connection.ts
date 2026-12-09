import type { RelayConnectionResponse } from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { toConnectionState } from "./agent-connection";

// つながっていない理由ごとの説明（中核の relayconnection の Reason）。学習者がすることを書く。
// つなぎ直している間も前の理由が残るので、同じ文を出す
const reasonDescriptions: Partial<Record<string, string>> = {
  not_deployed:
    "取り次ぎ役をまだ配備していません。ターミナルで配備の命令（learning-tree deploy --public-host 公開の住所）を実行してください。",
  unauthorized: "取り次ぎ役の鍵が合いません。配備の命令を実行し直してください。",
  version_mismatch: "取り次ぎ役の版がこのアプリと合いません。配備の命令を実行し直してください。",
  replaced: "同じ鍵の別の PC が取り次ぎ役につないだので、接続を譲りました。1分後につなぎ直します。",
  failed: "取り次ぎ役に届きません。しばらくすると自動でつなぎ直します。",
};

// 設定に出す、取り次ぎ役との今のつながりの説明
export function relayConnectionDescription(connection: RelayConnectionResponse): string {
  const state = toConnectionState(connection.state);
  if (state === "connected") {
    return "取り次ぎ役とつながっています。つないだスマホから、このPCに依頼を送れます。";
  }
  const reason = reasonDescriptions[connection.reason];
  if (reason !== undefined) {
    return reason;
  }
  return state === "connecting" ? "取り次ぎ役につないでいます。" : "取り次ぎ役とつながっていません。";
}
