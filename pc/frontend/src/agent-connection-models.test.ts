import { describe, expect, it } from "vitest";
import type { AgentConnectionResponse } from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { modelLabel } from "./agent-connection";

const connections: AgentConnectionResponse[] = [
  { agent: "claude_code", state: "connected", reason: "", models: [{ value: "haiku", name: "Haiku" }] },
  { agent: "codex", state: "disconnected", reason: "exited", models: [] },
];

describe("modelLabel", () => {
  const cases: Array<{ name: string; agent: string; model: string | null; want: string }> = [
    { name: "今の一覧にあれば表示名を示す", agent: "claude_code", model: "haiku", want: "Haiku" },
    { name: "今の一覧に無ければ値をそのまま示す", agent: "codex", model: "gpt-6.2-sol", want: "gpt-6.2-sol" },
    {
      name: "ほかの AI の一覧にあっても、その AI の一覧に無ければ値を示す",
      agent: "codex",
      model: "haiku",
      want: "haiku",
    },
    { name: "NULL なら「AIの既定」と示す", agent: "claude_code", model: null, want: "AIの既定" },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      expect(modelLabel(connections, tt.agent, tt.model)).toBe(tt.want);
    });
  }
});
