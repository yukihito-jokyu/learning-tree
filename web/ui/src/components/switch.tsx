import { useId } from "react";
import { cn } from "@learning-tree/ui/lib/utils";

type SwitchProps = {
  // スイッチの名前（行の左の文）
  label: string;
  // 名前の下の短い説明。説明として読ませる
  description?: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
  className?: string;
};

// 晴天の Switch（rules 3.1）。行の左に名前と説明、右にスイッチを置く（デザインの st-switch）。
// shadcn の switch は radix-ui などの外の部品が増えるので、HTML の checkbox に role="switch" を付けて作る。
// 名前は行の左の名前だけにし、説明は aria-describedby で読ませる。オフ bg-input、オン bg-primary、つまみは白、duration-200。完全な丸はこの部品だけ
export function Switch({ label, description, checked, onCheckedChange, disabled = false, className }: SwitchProps) {
  const id = useId();
  const labelId = `${id}-label`;
  const descriptionId = `${id}-description`;
  return (
    <label
      data-slot="switch"
      className={cn(
        "flex min-h-16 cursor-pointer items-center gap-3 py-2 text-body text-foreground has-disabled:cursor-not-allowed has-disabled:opacity-50",
        className,
      )}
    >
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span id={labelId} className="font-bold">
          {label}
        </span>
        {description === undefined ? null : (
          <span id={descriptionId} className="text-caption text-muted-foreground">
            {description}
          </span>
        )}
      </span>
      <input
        type="checkbox"
        role="switch"
        checked={checked}
        aria-checked={checked}
        disabled={disabled}
        aria-labelledby={labelId}
        aria-describedby={description === undefined ? undefined : descriptionId}
        onChange={(event) => {
          onCheckedChange(event.target.checked);
        }}
        className="relative h-7 w-12 shrink-0 cursor-pointer appearance-none rounded-full bg-input transition-colors duration-200 ease-standard outline-none before:absolute before:top-0.5 before:left-0.5 before:size-6 before:rounded-full before:bg-white before:shadow-card before:transition-transform before:duration-200 before:ease-standard checked:bg-primary checked:before:translate-x-5 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-not-allowed"
      />
    </label>
  );
}
