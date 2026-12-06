import { useId } from "react";
import type { Ref } from "react";
import { Badge } from "@learning-tree/ui/components/badge";
import { Select } from "@learning-tree/ui/components/select";
import { TriangleAlertIcon } from "@learning-tree/ui/icons/triangle-alert";
import { useProjectVoiceChoices } from "./use-project-voice-choices";

type ProjectVoiceFieldProps = {
  // 選んでいる声の参照。空は既定の声
  value: string;
  onChange: (value: string) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

// 作るプロジェクトの声を1つ選ぶ欄（デザインの ProjectList.dc.html の「声」）。既定の声の名前が切れないよう、2列の格子の1行を使う。
// 選択肢と、ほかの声を読み込んでいる間・読み込めないときの欄の下の文、非営利だけで使える話者かは use-project-voice-choices.ts
export function ProjectVoiceField({ value, onChange, error, ref }: ProjectVoiceFieldProps) {
  const { choices, loadingText, loadError, nonCommercial } = useProjectVoiceChoices(value);
  const loadingId = useId();
  // 送った結果の誤りを、読み込めなかった文より先に出す
  const shownError = error ?? loadError;

  return (
    <div className="col-span-2 flex flex-col gap-2">
      <Select
        ref={ref}
        label="声"
        value={value}
        error={shownError}
        // 読み込んでいる間の文を欄に結ぶ。誤りが出ているときは Select が誤りの文を結ぶ
        {...(loadingText !== undefined && shownError === undefined ? { "aria-describedby": loadingId } : {})}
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
      {nonCommercial ? (
        <Badge kind="warning" className="self-start">
          <TriangleAlertIcon />
          この話者は、営利の目的では使えません
        </Badge>
      ) : null}
      {loadingText === undefined ? null : (
        <p id={loadingId} className="text-caption text-muted-foreground">
          {loadingText}
        </p>
      )}
    </div>
  );
}
