import { cn } from "@learning-tree/ui/lib/utils";

type SegmentedControlOption<T extends string> = {
  value: T;
  label: string;
};

type SegmentedControlProps<T extends string> = {
  // 選択肢のまとまりの名前。見えない legend に出し、radiogroup の名前にする
  legend: string;
  // input の name。画面の中で選択肢のまとまりごとに違う名前にする
  name: string;
  // 2〜4個
  options: ReadonlyArray<SegmentedControlOption<T>>;
  value: T;
  onValueChange: (value: T) => void;
  className?: string;
};

// 晴天の SegmentedControl（rules 3.1）。HTML の radio を使うので、矢印のキーで選び直せる
// 選択中は地を bg-card にして小さな影と太字で示し、primary で示さない
// 選択肢1つの高さは押せるものの最小（touch-min の 44px。rules 2.2）にする
export function SegmentedControl<T extends string>({
  legend,
  name,
  options,
  value,
  onValueChange,
  className,
}: SegmentedControlProps<T>) {
  return (
    <fieldset
      role="radiogroup"
      data-slot="segmented-control"
      className={cn("inline-flex min-w-0 gap-1 rounded-md bg-muted p-1", className)}
    >
      <legend className="sr-only">{legend}</legend>
      {options.map((option) => (
        <label
          key={option.value}
          className="flex min-h-11 flex-1 cursor-pointer items-center justify-center rounded-sm px-3 text-label whitespace-nowrap text-muted-foreground transition-colors duration-120 ease-standard has-checked:bg-card has-checked:font-bold has-checked:text-foreground has-checked:shadow-card has-focus-visible:ring-2 has-focus-visible:ring-ring dark:has-checked:shadow-none"
        >
          <input
            type="radio"
            name={name}
            value={option.value}
            checked={option.value === value}
            onChange={() => {
              onValueChange(option.value);
            }}
            className="sr-only"
          />
          {option.label}
        </label>
      ))}
    </fieldset>
  );
}
