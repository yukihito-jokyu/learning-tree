import { Radio } from "@learning-tree/ui/components/radio";
import { templateKinds } from "../../template-fields";
import type { TemplateKind } from "../../template-fields";

type TemplateKindFieldProps = {
  value: TemplateKind;
  // 下書きを作った後は種類を変えられない（中核は op=create でだけ種類を受ける）。直す画面は初めから変えられない
  locked: boolean;
  onChange?: (kind: TemplateKind) => void;
};

// テンプレートの種類（元の動画用・派生用）を選ぶ欄
export function TemplateKindField({ value, locked, onChange }: TemplateKindFieldProps) {
  return (
    <Radio
      legend={locked ? "種類（下書きを保存した後は変えられません）" : "種類"}
      name="template-kind"
      options={templateKinds}
      value={value}
      disabled={locked}
      onValueChange={(next) => {
        const kind = templateKinds.find((k) => k.value === next);
        if (kind !== undefined) {
          onChange?.(kind.value);
        }
      }}
    />
  );
}
