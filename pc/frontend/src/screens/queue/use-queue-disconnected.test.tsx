import { renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentConnectionKeys } from "../../queries/agent-connection";
import { answerConnections, queryWrapper, queuedRequest, resetFakes } from "./queue-fakes";
import type { DisconnectedBanner } from "./use-queue-disconnected";
import { useQueueDisconnected } from "./use-queue-disconnected";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  AgentConnectionService: (await import("./queue-fakes")).fakeAgentConnectionService,
}));

beforeEach(resetFakes);

const connection = (agent: string, state: string): AgentConnectionResponse => ({
  agent,
  state,
  reason: state === "disconnected" ? "exited" : "",
  models: [],
});

const requests = [
  queuedRequest({ id: "w1", state: "waiting", agent: "claude_code" }),
  queuedRequest({ id: "w2", state: "waiting", agent: "claude_code", resetAt: 1 }),
  queuedRequest({ id: "r1", state: "running", agent: "claude_code" }),
  queuedRequest({ id: "f1", state: "failed", agent: "claude_code" }),
  queuedRequest({ id: "w3", state: "waiting", agent: "codex" }),
  queuedRequest({ id: "e1", state: "waiting", kind: "export", agent: null }),
];

// 帯のうち、表で比べる題と説明
function textsOf(banners: readonly DisconnectedBanner[]) {
  return banners.map(({ title, description }) => ({ title, description }));
}

describe("useQueueDisconnected", () => {
  const cases: Array<{
    name: string;
    connections: AgentConnectionResponse[];
    want: Array<{ title: string; description: string }>;
  }> = [
    {
      name: "つながっていない AI に、その AI で待っている本数の帯を出す（作成中・失敗・AI の無い依頼は数えない）",
      connections: [connection("claude_code", "disconnected"), connection("codex", "connected")],
      want: [
        {
          title: "Claude Codeとつながっていません",
          description: "待っている依頼が2本あります。つながると、順番どおりに作り始めます。",
        },
      ],
    },
    {
      name: "2つともつながっていなければ、AI ごとに帯を出す",
      connections: [connection("claude_code", "disconnected"), connection("codex", "disconnected")],
      want: [
        {
          title: "Claude Codeとつながっていません",
          description: "待っている依頼が2本あります。つながると、順番どおりに作り始めます。",
        },
        {
          title: "Codexとつながっていません",
          description: "待っている依頼が1本あります。つながると、順番どおりに作り始めます。",
        },
      ],
    },
    {
      name: "片方だけつながっていなければ、その AI の帯だけを出す",
      connections: [connection("claude_code", "connected"), connection("codex", "disconnected")],
      want: [
        {
          title: "Codexとつながっていません",
          description: "待っている依頼が1本あります。つながると、順番どおりに作り始めます。",
        },
      ],
    },
    {
      name: "つないでいる途中とつながっている AI には出さない",
      connections: [connection("claude_code", "connecting"), connection("codex", "connected")],
      want: [],
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerConnections(tt.connections);
      const { queryClient, wrapper } = queryWrapper();
      const { result } = renderHook(() => useQueueDisconnected(requests), { wrapper });
      // つながりを読み終えてから比べる（読む前は帯が無いので、帯が無いケースが読む前に通ってしまうため）
      await waitFor(() => {
        expect(queryClient.getQueryState(agentConnectionKeys.list())?.status).toBe("success");
      });
      await waitFor(() => {
        expect(textsOf(result.current)).toEqual(tt.want);
      });
    });
  }

  it("待っている依頼が0本なら、本数ではなく、つながるまで待つことを示す", async () => {
    answerConnections([connection("codex", "disconnected")]);
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useQueueDisconnected([]), { wrapper });
    await waitFor(() => {
      expect(result.current).toEqual([
        {
          agent: "codex",
          title: "Codexとつながっていません",
          description: "このAIで頼んだ依頼は、つながるまで待ちます。",
        },
      ]);
    });
  });
});
