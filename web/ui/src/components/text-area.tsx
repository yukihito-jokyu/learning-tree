import type * as React from "react";
import { useId } from "react";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { cn } from "@learning-tree/ui/lib/utils";

type TextAreaProps = React.ComponentProps<"textarea"> & {
  // 入力欄の上に出す名前。label 要素で入力欄と結ぶ
  label: string;
  // 入力欄の下に出す誤りの文。空か無ければ出さない
  error?: string;
  // ラベルと同じ行の右端に出す補足（テンプレートの「差し込む位置」）。無ければ出さない
  labelAside?: React.ReactNode;
};

// 晴天の TextArea。複数行の TextField で、HTML の label と textarea で作る。見た目と誤りの出し方は TextField と同じ
export function TextArea({ label, error, labelAside, id, className, ...props }: TextAreaProps) {
  const autoId = useId();
  const inputId = id ?? autoId;
  const errorId = `${inputId}-error`;
  const invalid = error !== undefined && error.trim() !== "";
  return (
    <div data-slot="text-area" className="flex flex-col gap-2">
      <div className="flex items-baseline justify-between gap-3">
        <label htmlFor={inputId} className="text-caption font-bold text-foreground">
          {label}
        </label>
        {labelAside === undefined ? null : <span className="text-caption text-muted-foreground">{labelAside}</span>}
      </div>
      <textarea
        id={inputId}
        aria-invalid={invalid ? true : undefined}
        aria-describedby={invalid ? errorId : undefined}
        className={cn(
          "min-h-40 w-full rounded-md border border-input bg-background px-4 py-3 text-body text-foreground transition-colors duration-120 ease-standard outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50",
          invalid && "border-destructive",
          className,
        )}
        {...props}
      />
      {invalid ? <FieldError id={errorId} message={error} /> : null}
    </div>
  );
}
