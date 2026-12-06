import type { Ref } from "react";
import { Select } from "@learning-tree/ui/components/select";
import { useProjectVoiceChoices } from "./use-project-voice-choices";

type ProjectVoiceFieldProps = {
  // 選んでいる声の参照。空は既定の声
  value: string;
  onChange: (value: string) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

// 作るプロジェクトの声を1つ選ぶ欄（デザインの ProjectList.dc.html の「声」）。選択肢は use-project-voice-choices.ts
export function ProjectVoiceField({ value, onChange, error, ref }: ProjectVoiceFieldProps) {
  const choices = useProjectVoiceChoices(value);

  return (
    <Select
      ref={ref}
      label="声"
      value={value}
      error={error}
      onChange={(event) => {
        onChange(event.target.value);
      }}
    >
      {choices.map((choice) => (
        <option key={choice.value} value={choice.value}>
          {choice.label}
        </option>
      ))}
    </Select>
  );
}
