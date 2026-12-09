import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { Select } from "@learning-tree/ui/components/select";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import type { AgentChoice } from "./request-check";
import type { RequestKind } from "./request-fields";

const kindOptions: ReadonlyArray<{ value: RequestKind; label: string }> = [
  { value: "root", label: "元の動画" },
  { value: "derive", label: "派生" },
];

type KindChoiceProps = { value: RequestKind; onValueChange: (value: RequestKind) => void };

// 元の動画と派生の切り替え（ui.md の「スマホアプリ 頼む」の項目）
export function KindChoice({ value, onValueChange }: KindChoiceProps) {
  return (
    <SegmentedControl
      legend="頼むもの"
      name="request-kind"
      options={kindOptions}
      value={value}
      onValueChange={onValueChange}
    />
  );
}

type ProjectSelectProps = {
  projects: readonly ProjectResponse[];
  value: string;
  onValueChange: (value: string) => void;
};

// 頼むプロジェクトの選択。PC の一覧と同じ、最近開いた順
export function ProjectSelect({ projects, value, onValueChange }: ProjectSelectProps) {
  return (
    <Select
      label="プロジェクト"
      value={value}
      onChange={(event) => {
        onValueChange(event.target.value);
      }}
    >
      {projects.map((p) => (
        <option key={p.id} value={p.id}>
          {p.name}
        </option>
      ))}
    </Select>
  );
}

// 作成の AI の選択肢。初めは PC の既定（ui.md）。名前は PC の画面と同じ。モデルは選ばない（人が決めた（2026-12-07、issue #95））
const agentOptions: ReadonlyArray<{ value: AgentChoice; label: string }> = [
  { value: "", label: "PCの既定" },
  { value: "claude_code", label: "Claude Code" },
  { value: "codex", label: "Codex" },
];

type AgentSelectProps = {
  value: AgentChoice;
  onValueChange: (value: AgentChoice) => void;
  error: string | undefined;
  focusRef: (element: HTMLElement | null) => void;
};

export function AgentSelect({ value, onValueChange, error, focusRef }: AgentSelectProps) {
  return (
    <Select
      ref={focusRef}
      label="作成のAI"
      value={value}
      onChange={(event) => {
        onValueChange(agentOptions.find((option) => option.value === event.target.value)?.value ?? "");
      }}
      error={error}
    >
      {agentOptions.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </Select>
  );
}
