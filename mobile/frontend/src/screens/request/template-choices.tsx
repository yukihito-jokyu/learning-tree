import type { UseQueryResult } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { Radio } from "@learning-tree/ui/components/radio";
import { Select } from "@learning-tree/ui/components/select";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import type { TemplateListResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { errorMessage } from "../../error-messages";

// Radio で並べるテンプレートの数の上限（晴天の Radio は2〜5個）。多ければ Select にする（人が決めた（2026-12-10、PR #270 の質問で答えた））
const radioLimit = 5;
const errorId = "request-template-error";

type TemplateChoicesProps = {
  templates: UseQueryResult<TemplateListResponse | null>;
  value: string;
  onValueChange: (value: string) => void;
  error: string | undefined;
  // PC がテンプレートを断ったときに移る先に付ける ref
  focusRef: (element: HTMLElement | null) => void;
};

// テンプレートの選択。PC の保存済みのこの種類のテンプレートから選ぶ（デザインの radio の一覧）
export function TemplateChoices({ templates, value, onValueChange, error, focusRef }: TemplateChoicesProps) {
  if (templates.isPending) {
    return <Skeleton className="h-24 w-full" />;
  }
  if (templates.isError) {
    const text = errorMessage(templates.error);
    return <Banner kind="destructive" title={text.title} description={text.description} />;
  }
  const items = templates.data?.items ?? [];
  if (items.length === 0) {
    return (
      <Banner
        kind="warning"
        title="使えるテンプレートがありません。"
        description="PCでこの種類のテンプレートを保存すると、頼めるようになります。"
      />
    );
  }
  return (
    <div
      ref={focusRef}
      tabIndex={-1}
      aria-describedby={error === undefined ? undefined : errorId}
      className="flex flex-col gap-2 outline-none"
    >
      {items.length > radioLimit ? (
        <Select
          label="テンプレート"
          value={value}
          onChange={(event) => {
            onValueChange(event.target.value);
          }}
        >
          {items.map((t) => (
            <option key={t.id} value={t.id}>
              {t.name}
            </option>
          ))}
        </Select>
      ) : (
        <Radio
          legend="テンプレート"
          name="request-template"
          options={items.map((t) => ({ value: t.id, label: t.name }))}
          value={value}
          onValueChange={onValueChange}
        />
      )}
      {error === undefined ? null : <FieldError id={errorId} message={error} />}
    </div>
  );
}
