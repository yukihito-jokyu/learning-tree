import { Link } from "@tanstack/react-router";
import type { Ref } from "react";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { Select } from "@learning-tree/ui/components/select";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateLabel } from "./video-create-fields";
import type { TemplateKind } from "../templates/template-fields";

type VideoTemplateFieldProps = {
  // 選べるテンプレートの種類。無いときに移るテンプレートの画面の一覧を決める
  kind: TemplateKind;
  // 選べるテンプレート（その種類の保存済み）
  templates: readonly TemplateResponse[];
  value: string;
  onChange: (value: string) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

// テンプレートを1つ選ぶ欄。保存済みのテンプレートが無いときは「先にテンプレートを作ってください」と示し（ui.md）、
// テンプレートの画面のその種類の一覧へ移れるようにする
export function VideoTemplateField({ kind, templates, value, onChange, error, ref }: VideoTemplateFieldProps) {
  if (templates.length === 0) {
    return (
      <div className="flex flex-col gap-2">
        <span className="text-caption font-bold text-foreground">テンプレート</span>
        <p className="text-label text-muted-foreground">先にテンプレートを作ってください。</p>
        <Link to="/templates" search={{ kind }} className={buttonVariants({ variant: "outline" })}>
          テンプレートを作る
        </Link>
      </div>
    );
  }

  return (
    <Select
      ref={ref}
      label="テンプレート"
      value={value}
      error={error}
      onChange={(event) => {
        onChange(event.target.value);
      }}
    >
      {templates.map((t) => (
        <option key={t.id} value={t.id}>
          {templateLabel(t)}
        </option>
      ))}
    </Select>
  );
}
