import { describe, expect, it } from "vitest";
import type { AgentConnectionResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentChoices, disconnectedAgentText } from "./video-create-fields";

const connection = (agent: string, state: string): AgentConnectionResponse => ({
  agent,
  state,
  reason: "",
  models: [],
});

describe("agentChoices", () => {
  it.each([
    {
      name: "つながりを読めていなければ、どちらにも何も添えない",
      connections: [],
      want: [undefined, undefined],
    },
    {
      name: "つながっている AI には何も添えず、つながっていない AI に待ちに入る文を添える",
      connections: [connection("claude_code", "connected"), connection("codex", "disconnected")],
      want: [undefined, disconnectedAgentText],
    },
    {
      name: "つないでいる途中も、まだつながっていないので文を添える",
      connections: [connection("claude_code", "connecting"), connection("codex", "connected")],
      want: [disconnectedAgentText, undefined],
    },
  ])("$name", ({ connections, want }) => {
    const choices = agentChoices(connections);
    expect(choices.map((choice) => choice.value)).toEqual(["claude_code", "codex"]);
    expect(choices.map((choice) => choice.description)).toEqual(want);
  });
});
