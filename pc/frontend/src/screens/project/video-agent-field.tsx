import type { Ref } from "react";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import type { Agent } from "../../agents";

type VideoAgentFieldProps = {
  // 選択肢と、つながっていない AI に添える文（video-create-fields.ts の agentChoices）
  options: ReadonlyArray<{ value: Agent; label: string; description?: string }>;
  value: Agent;
  onChange: (value: Agent) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  // 選んでいる AI の radio に付く。誤りの後にこの欄へ戻すのに使う
  ref?: Ref<HTMLInputElement>;
};

// 作成の AI を選ぶ欄（ui.md の「どちらも作成のAI（Claude Code・Codex）を選ぶ」）。初めの選択は設定の既定。
// 選択肢が2つなので SegmentedControl にする（rules 3.1）。つながっていない AI には、作成キューの「AIを変える」と同じく名前の下に状態を添える。隣のテンプレートの欄にそろえて上に名前を見せ、
// 読み上げの名前は legend に任せる（見せる名前は二重に読ませない）
export function VideoAgentField({ options, value, onChange, error, ref }: VideoAgentFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <span aria-hidden="true" className="text-caption font-bold text-foreground">
        作成のAI
      </span>
      <SegmentedControl
        ref={ref}
        legend="作成のAI"
        name="video-agent"
        options={options}
        value={value}
        error={error}
        onValueChange={onChange}
        className="w-full"
      />
    </div>
  );
}
