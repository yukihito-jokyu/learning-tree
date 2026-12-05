import type * as React from "react";
import { useId } from "react";
import { SearchIcon } from "@learning-tree/ui/icons/search";
import { cn } from "@learning-tree/ui/lib/utils";

type SearchFieldProps = Omit<React.ComponentProps<"input">, "type"> & {
  // 見えないラベル。読み上げで入力欄の名前になる
  label: string;
};

// 晴天の SearchField（rules 3.1）。HTML の label と input で作り、虫眼鏡を中に置く
export function SearchField({ label, id, className, ...props }: SearchFieldProps) {
  const autoId = useId();
  const inputId = id ?? autoId;
  return (
    <div
      data-slot="search-field"
      className={cn(
        "flex h-11 items-center gap-2 rounded-lg border border-border bg-card px-3 text-foreground shadow-card transition-colors duration-120 ease-standard focus-within:ring-2 focus-within:ring-ring dark:shadow-none",
        className,
      )}
    >
      <label htmlFor={inputId} className="sr-only">
        {label}
      </label>
      <SearchIcon className="size-5 shrink-0 text-muted-foreground" />
      <input
        id={inputId}
        type="search"
        className="h-full min-w-0 flex-1 bg-transparent text-body text-foreground outline-none placeholder:text-muted-foreground"
        {...props}
      />
    </div>
  );
}
