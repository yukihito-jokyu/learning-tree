// 作成の AI の値と呼び名。動画を作るモーダルの選択肢と、作成キューの各依頼の表示で使う

export type Agent = "claude_code" | "codex";

// 作成の AI の選択肢（ui.md の「どちらも作成のAI（Claude Code・Codex）を選ぶ」）
export const agents: ReadonlyArray<{ value: Agent; label: string }> = [
  { value: "claude_code", label: "Claude Code" },
  { value: "codex", label: "Codex" },
];

export function isAgent(value: string | null | undefined): value is Agent {
  return agents.some((agent) => agent.value === value);
}

// 既定の作成の AI の設定の名前（app_settings の key）。保存していなければ Claude Code（data.md の app_settings.default_agent）
export const defaultAgentKey = "default_agent";

// 保存した値から既定の作成の AI を決める。保存していないか読めない値なら Claude Code にする
export function toDefaultAgent(value: string | undefined): Agent {
  return isAgent(value) ? value : "claude_code";
}
