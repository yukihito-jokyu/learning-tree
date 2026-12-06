import type { AgentConnectionResponse } from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 作成の AI の名前（app_settings の default_agent と同じ値）から、画面に出す名前
const agentLabels: Record<string, string> = {
  claude_code: "Claude Code",
  codex: "Codex",
};

// 作成の AI ごとの、ログインする命令（ターミナルで打つもの）
const loginCommands: Record<string, string> = {
  claude_code: "claude",
  codex: "codex login",
};

export type ConnectionState = "connected" | "connecting" | "disconnected";

// 状態の文字は設計書（ui.md の「PCアプリの全体の枠と左のメニュー」）どおり
const stateLabels: Record<ConnectionState, string> = {
  connected: "つながっている",
  connecting: "つないでいる",
  disconnected: "つながっていない",
};

export function agentLabel(agent: string): string {
  return agentLabels[agent] ?? agent;
}

export function toConnectionState(state: string): ConnectionState {
  return state === "connected" || state === "connecting" ? state : "disconnected";
}

export function connectionStateLabel(state: ConnectionState): string {
  return stateLabels[state];
}

// 自動でつなぎ直す理由（中核の agentconnection の retryable と同じ）に付ける文
const autoRetry = "しばらくすると自動でつなぎ直します。";

// つながっていない理由ごとの説明。学習者がすることを書く
const disconnectedDescriptions: Partial<Record<string, (agent: string) => string>> = {
  node_not_found: () =>
    "Node.js が見つかりません。Node.js 22 以上を入れ、ターミナルで node が使えることを確かめてから、接続し直してください。",
  install_failed: () =>
    "接続の部品を取り込めませんでした。ネットにつながっているかを確かめてから、接続し直してください。",
  start_failed: () => `接続の部品を起動できませんでした。${autoRetry}`,
  handshake_failed: () => `接続の部品と初めのやり取りができませんでした。${autoRetry}`,
  login_required: (agent) =>
    `${agentLabel(agent)} にログインしていません。ターミナルで「${loginCommands[agent] ?? ""}」を実行してログインしてから、接続し直してください。`,
  exited: () => `接続の部品が止まりました。${autoRetry}`,
};

// 設定に出す、今の状態の説明
export function connectionDescription(connection: AgentConnectionResponse): string {
  const name = agentLabel(connection.agent);
  const state = toConnectionState(connection.state);
  if (state === "connected") {
    return `このPCの ${name} と Agent Client Protocol でつながっています。動画はこのPCの資源で作ります。`;
  }
  if (state === "connecting") {
    return "接続の部品を起動して、つないでいます。初めてのときは部品を取り込むので、数分かかります。";
  }
  const describe = disconnectedDescriptions[connection.reason];
  return describe === undefined ? `このPCの ${name} とつながっていません。` : describe(connection.agent);
}
