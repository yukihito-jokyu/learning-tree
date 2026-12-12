import { describe, expect, it } from "vitest";
import type {
  AgentConnectionResponse,
  RequestResponse,
} from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { waitingLabel } from "./agent-connection";

function request(id: string, state: string, agent: string | null): RequestResponse {
  return {
    id,
    kind: agent === null ? "export" : "root_create",
    state,
    title: id,
    queuePosition: 0,
    revision: 0,
    origin: "pc",
    agent,
    model: null,
    instruction: null,
    errorSummary: null,
    createdAt: 0,
    stage: null,
    startedAt: null,
    lastLine: null,
    resetAt: null,
  };
}

const requests = [
  request("w1", "waiting", "codex"),
  request("w2", "waiting", "codex"),
  request("w3", "waiting", "claude_code"),
  request("r1", "running", "codex"),
  request("f1", "failed", "codex"),
  request("d1", "done", "codex"),
  request("e1", "waiting", null),
];

const connection = (agent: string, state: string): AgentConnectionResponse => ({
  agent,
  state,
  reason: "",
  models: [],
});

describe("waitingLabel", () => {
  const cases: Array<{
    name: string;
    connection: AgentConnectionResponse;
    requests: RequestResponse[] | undefined;
    want: string | undefined;
  }> = [
    {
      name: "つながっていない AI には、その AI の待ちの依頼だけを数えて出す",
      connection: connection("codex", "disconnected"),
      requests,
      want: "待っている依頼 2本",
    },
    {
      name: "待っている依頼が無ければ 0本と出す",
      connection: connection("codex", "disconnected"),
      requests: [request("r1", "running", "codex")],
      want: "待っている依頼 0本",
    },
    { name: "つないでいる途中には出さない", connection: connection("codex", "connecting"), requests, want: undefined },
    {
      name: "つながっている AI には出さない",
      connection: connection("claude_code", "connected"),
      requests,
      want: undefined,
    },
    {
      name: "依頼の一覧を読めていなければ出さない",
      connection: connection("codex", "disconnected"),
      requests: undefined,
      want: undefined,
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      expect(waitingLabel(tt.connection, tt.requests)).toBe(tt.want);
    });
  }
});
