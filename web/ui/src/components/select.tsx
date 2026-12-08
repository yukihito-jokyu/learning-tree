import type * as React from "react";
import { useId } from "react";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { ChevIcon } from "@learning-tree/ui/icons/chev";
import { cn } from "@learning-tree/ui/lib/utils";

type SelectProps = React.ComponentProps<"select"> & {
  // 選ぶ欄の上に出す名前。label 要素で選ぶ欄と結ぶ
  label: string;
  // 選ぶ欄の下に出す誤りの文。空か無ければ出さない
  error?: string;
  // 名前の label に足す class。並び順のように名前を見せない欄は sr-only を渡し、読み上げにだけ名前を残す
  labelClassName?: string;
};

// 晴天の Select。HTML の label と select で作り、選択肢は使う側が option で渡す。見た目は TextField と同じで、
// 右端に下向きの矢印を置く。誤りは FieldError で下に出し、aria-invalid と aria-describedby で結ぶ
export function Select({ label, error, labelClassName, id, className, children, ...props }: SelectProps) {
  const autoId = useId();
  const selectId = id ?? autoId;
  const errorId = `${selectId}-error`;
  const invalid = error !== undefined && error.trim() !== "";
  return (
    <div data-slot="select" className="flex flex-col gap-2">
      <label htmlFor={selectId} className={cn("text-caption font-bold text-foreground", labelClassName)}>
        {label}
      </label>
      <div className="relative">
        <select
          id={selectId}
          aria-invalid={invalid ? true : undefined}
          aria-describedby={invalid ? errorId : undefined}
          className={cn(
            "h-11 w-full cursor-pointer appearance-none truncate rounded-md border border-input bg-background pr-11 pl-4 text-body text-foreground transition-colors duration-120 ease-standard outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50",
            invalid && "border-destructive",
            className,
          )}
          {...props}
        >
          {children}
        </select>
        <ChevIcon className="pointer-events-none absolute top-1/2 right-3 size-5 -translate-y-1/2 rotate-90 text-muted-foreground" />
      </div>
      {invalid ? <FieldError id={errorId} message={error} /> : null}
    </div>
  );
}
