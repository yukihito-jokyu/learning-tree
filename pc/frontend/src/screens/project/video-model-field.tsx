import type { Ref } from "react";
import { Select } from "@learning-tree/ui/components/select";
import type { ModelChoice } from "../../agent-models";

type VideoModelFieldProps = {
  choices: readonly ModelChoice[];
  // 選んでいる値。空は「指定しない（AIの既定）」
  value: string;
  onChange: (value: string) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

// 作成の AI のモデルを選ぶ欄（ui.md の「どちらも作成のAIのモデルを選ぶ」）。選択肢と初めの選択は use-video-create-form
export function VideoModelField({ choices, value, onChange, error, ref }: VideoModelFieldProps) {
  return (
    <Select
      ref={ref}
      label="モデル"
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
