import type * as React from "react";
import { useId } from "react";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { cn } from "@learning-tree/ui/lib/utils";

type TextFieldProps = React.ComponentProps<"input"> & {
  // 入力欄の上に出す名前。label 要素で入力欄と結ぶ
  label: string;
  // 入力欄の下に出す誤りの文。空か無ければ出さない
  error?: string;
};

// 晴天の TextField。HTML の label と input で作る。誤りは FieldError で下に出し、aria-invalid と aria-describedby で結ぶ
export function TextField({ label, error, id, className, ...props }: TextFieldProps) {
  const autoId = useId();
  const inputId = id ?? autoId;
  const errorId = `${inputId}-error`;
  const invalid = error !== undefined && error.trim() !== "";
  return (
    <div data-slot="text-field" className="flex flex-col gap-2">
      <label htmlFor={inputId} className="text-caption font-bold text-foreground">
        {label}
      </label>
      <input
        id={inputId}
        type="text"
        aria-invalid={invalid ? true : undefined}
        aria-describedby={invalid ? errorId : undefined}
        className={cn(
          "h-11 w-full rounded-md border border-input bg-background px-4 text-body text-foreground transition-colors duration-120 ease-standard outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50",
          invalid && "border-destructive",
          className,
        )}
        {...props}
      />
      {invalid ? <FieldError id={errorId} message={error} /> : null}
    </div>
  );
}
