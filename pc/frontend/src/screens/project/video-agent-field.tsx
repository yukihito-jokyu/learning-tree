import type { Ref } from "react";
import { Select } from "@learning-tree/ui/components/select";
import { agents } from "./video-create-fields";
import type { Agent } from "./video-create-fields";

type VideoAgentFieldProps = {
  value: Agent;
  onChange: (value: Agent) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

// 作成の AI を選ぶ欄（ui.md の「どちらも作成のAI（Claude Code・Codex）を選ぶ」）。初めの選択は設定の既定
export function VideoAgentField({ value, onChange, error, ref }: VideoAgentFieldProps) {
  return (
    <Select
      ref={ref}
      label="作成のAI"
      value={value}
      error={error}
      onChange={(event) => {
        const next = agents.find((agent) => agent.value === event.target.value);
        if (next !== undefined) {
          onChange(next.value);
        }
      }}
    >
      {agents.map((agent) => (
        <option key={agent.value} value={agent.value}>
          {agent.label}
        </option>
      ))}
    </Select>
  );
}
