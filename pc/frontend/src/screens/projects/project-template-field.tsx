import { useQuery } from "@tanstack/react-query";
import type { Ref } from "react";
import { Select } from "@learning-tree/ui/components/select";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateListQueryOptions } from "../../queries/template";
import type { TemplateKind } from "../templates/template-fields";

type ProjectTemplateFieldProps = {
  label: string;
  // 選べるテンプレートの種類
  kind: TemplateKind;
  // 選んでいるテンプレートの ID。空は選んでいない
  value: string;
  onChange: (value: string) => void;
  // 送った結果の、この欄の誤り
  error: string | undefined;
  ref?: Ref<HTMLSelectElement>;
};

type Choice = { value: string; label: string };

// 選択肢を作る。先頭は「選ばない」で、同じ種類の保存済みが無ければ「まだありません」と示す（2列の欄に収まる長さにする）。
// 選んでいるものが一覧に無いとき（一覧が古いとき）も、選んでいる値を消さないよう選択肢に残す
function templateChoices(templates: TemplateResponse[], kind: TemplateKind, value: string): Choice[] {
  const saved = templates
    .filter((t) => t.kind === kind && t.state === "saved")
    .map((t) => ({ value: t.id, label: t.lengthLabel === "" ? t.name : `${t.name}（${t.lengthLabel}）` }));
  const none: Choice = { value: "", label: saved.length === 0 ? "まだありません" : "選ばない" };
  const missing: Choice[] =
    value === "" || saved.some((c) => c.value === value) ? [] : [{ value, label: "選んでいるテンプレート" }];
  return [none, ...missing, ...saved];
}

// 既定のテンプレートを1つ選ぶ欄（デザインの ProjectList.dc.html の「派生の既定のテンプレート」）。
// 選択肢は同じ種類の保存済みだけにする（下書きは保存するまで作るときの選択肢に出さない。basic-design 5.5）。
// 一覧を読み込めないうちは欄を押せなくし、選んでいる値はそのまま持つ（直すときに既定を消さないため）
export function ProjectTemplateField({ label, kind, value, onChange, error, ref }: ProjectTemplateFieldProps) {
  const templates = useQuery(templateListQueryOptions());

  if (templates.isPending || templates.isError) {
    return (
      <Select
        ref={ref}
        label={label}
        value={value}
        disabled
        error={templates.isError ? "テンプレートを読み込めませんでした。開き直してください。" : error}
      >
        <option value={value}>{templates.isError ? "読み込めませんでした" : "読み込んでいます"}</option>
      </Select>
    );
  }

  return (
    <Select
      ref={ref}
      label={label}
      value={value}
      error={error}
      onChange={(event) => {
        onChange(event.target.value);
      }}
    >
      {templateChoices(templates.data, kind, value).map((choice) => (
        <option key={choice.value} value={choice.value}>
          {choice.label}
        </option>
      ))}
    </Select>
  );
}
