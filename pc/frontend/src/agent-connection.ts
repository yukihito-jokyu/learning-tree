import type {
  AgentConnectionResponse,
  AgentModelResponse,
  RequestResponse,
} from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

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

// agent のつながりが持つ今のモデルの一覧。つながりが無ければ空
export function agentModels(
  connections: readonly AgentConnectionResponse[],
  agent: string,
): readonly AgentModelResponse[] {
  return connections.find((c) => c.agent === agent)?.models ?? [];
}

// 作成キューで、モデルを指定しない（NULL）依頼に示す文（ui.md の作成キュー）
const agentDefaultModelLabel = "AIの既定";

// 作成キューに示すモデル。今の一覧の表示名、無ければ値、NULL なら「AIの既定」（ui.md の作成キュー）
export function modelLabel(
  connections: readonly AgentConnectionResponse[],
  agent: string,
  model: string | null,
): string {
  if (model === null || model === "") {
    return agentDefaultModelLabel;
  }
  return agentModels(connections, agent).find((m) => m.value === model)?.name ?? model;
}

// agent で待っている依頼の本数。状態が待ちで、その AI を選んだ依頼を数える（利用の上限で待っている依頼も入る。
// 書き出しなど AI の無い依頼は入らない）。ui.md の「PCアプリの全体の枠と左のメニュー」と基本設計の 3.3
export function waitingCount(requests: readonly RequestResponse[], agent: string): number {
  return requests.filter((r) => r.state === "waiting" && r.agent === agent).length;
}

// 左のメニューの接続の表示に足す本数の文。つながっていない（disconnected）ときだけ出し、つないでいる途中とつながっているときは出さない
// （ui.md の「つながっていないときは待っている本数も出す」）。依頼の一覧を読めていないときも出さない
export function waitingLabel(
  connection: AgentConnectionResponse,
  requests: readonly RequestResponse[] | undefined,
): string | undefined {
  if (requests === undefined || toConnectionState(connection.state) !== "disconnected") {
    return undefined;
  }
  return `待っている依頼 ${String(waitingCount(requests, connection.agent))}本`;
}
