import { cn } from "@learning-tree/ui/lib/utils";

type RadioOption = {
  value: string;
  label: string;
};

type RadioProps = {
  // 選択肢のまとまりの名前。legend に出し、radiogroup の名前にする
  legend: string;
  // input の name。画面の中で選択肢のまとまりごとに違う名前にする
  name: string;
  // 2〜5個
  options: readonly RadioOption[];
  value: string;
  onValueChange: (value: string) => void;
  disabled?: boolean;
  className?: string;
  // 区画の見出しとして使うときに、legend の文字のスタイルを変える（text-subheading など）
  legendClassName?: string;
};

// 晴天の Radio。Checkbox の丸い版。HTML の radio を使うので、矢印のキーで選び直せる
export function Radio({
  legend,
  name,
  options,
  value,
  onValueChange,
  disabled = false,
  className,
  legendClassName,
}: RadioProps) {
  return (
    <fieldset
      role="radiogroup"
      data-slot="radio"
      disabled={disabled}
      className={cn("flex min-w-0 flex-col", className)}
    >
      <legend className={cn("mb-2 text-caption font-bold text-foreground", legendClassName)}>{legend}</legend>
      {options.map((option) => (
        <label
          key={option.value}
          className="flex min-h-11 w-fit cursor-pointer items-center gap-3 text-body text-foreground has-disabled:cursor-not-allowed has-disabled:opacity-50"
        >
          <span className="relative inline-grid shrink-0 place-items-center">
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={option.value === value}
              onChange={() => {
                onValueChange(option.value);
              }}
              className="peer size-5 appearance-none rounded-full border border-input bg-background transition-colors duration-120 ease-standard outline-none checked:border-primary checked:bg-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            />
            <span
              aria-hidden="true"
              className="pointer-events-none absolute size-2 rounded-full border-4 border-primary-foreground opacity-0 peer-checked:opacity-100"
            />
          </span>
          {option.label}
        </label>
      ))}
    </fieldset>
  );
}
