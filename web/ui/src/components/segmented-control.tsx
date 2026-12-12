import type { Ref } from "react";
import { useId } from "react";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { cn } from "@learning-tree/ui/lib/utils";

type SegmentedControlOption<T extends string> = {
  value: T;
  label: string;
  // 選択肢の名前の下に出す短い説明（つながりの状態など）。名前には入れず、説明として読ませる
  description?: string;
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
  // 台の下に出す誤りの文。空か無ければ出さない。出すときは radiogroup に aria-invalid、各選択肢に aria-describedby で結ぶ。
  // 誤りの文は台（fieldset）の次の兄弟に置くので、使う側は縦に並べる入れ物（flex-col など）で包む
  error?: string;
  // 選ばれている選択肢の radio に付く。誤りの後にこの欄へフォーカスを戻すのに使う
  ref?: Ref<HTMLInputElement>;
  disabled?: boolean;
  className?: string;
};

// 晴天の SegmentedControl（rules 3.1）。HTML の radio を使うので、矢印のキーで選び直せる
// 選択中は地を bg-card にして小さな影と太字で示し、primary で示さない
// 選択肢1つの高さは押せるものの最小（touch-min の 44px。rules 2.2）にする
// 誤りの文は台の後ろに並べて出す。誤りの有無で台を包み直さないので、誤りを描いた直後でも選択肢へフォーカスを移せる
// 誤りのときは台に誤りの枠を付ける。Select の border-destructive と同じ太さの線を ring で外側に描き、台の高さを変えない
export function SegmentedControl<T extends string>({
  legend,
  name,
  options,
  value,
  onValueChange,
  error,
  ref,
  disabled = false,
  className,
}: SegmentedControlProps<T>) {
  const id = useId();
  const errorId = `${id}-error`;
  const invalid = error !== undefined && error.trim() !== "";
  return (
    <>
      <fieldset
        role="radiogroup"
        data-slot="segmented-control"
        disabled={disabled}
        aria-invalid={invalid ? true : undefined}
        className={cn(
          "relative inline-flex min-w-0 gap-1 rounded-md bg-muted p-1",
          invalid && "ring-1 ring-destructive",
          className,
        )}
      >
        <legend className="sr-only">{legend}</legend>
        {options.map((option) => {
          const checked = option.value === value;
          const labelId = `${id}-${option.value}-label`;
          const descriptionId = `${id}-${option.value}-description`;
          const hasDescription = option.description !== undefined;
          const describedBy = [hasDescription ? descriptionId : "", invalid ? errorId : ""].filter(Boolean).join(" ");
          return (
            <label
              key={option.value}
              className="flex min-h-11 flex-1 cursor-pointer flex-col items-center justify-center rounded-sm px-3 text-label whitespace-nowrap text-muted-foreground transition-colors duration-120 ease-standard has-checked:bg-card has-checked:font-bold has-checked:text-foreground has-checked:shadow-card has-focus-visible:ring-2 has-focus-visible:ring-ring has-disabled:cursor-not-allowed has-disabled:opacity-50 dark:has-checked:shadow-none"
            >
              <input
                ref={checked ? ref : undefined}
                type="radio"
                name={name}
                value={option.value}
                checked={checked}
                aria-labelledby={hasDescription ? labelId : undefined}
                aria-describedby={describedBy === "" ? undefined : describedBy}
                onChange={() => {
                  onValueChange(option.value);
                }}
                className="sr-only"
              />
              {hasDescription ? (
                <>
                  <span id={labelId}>{option.label}</span>
                  <span
                    id={descriptionId}
                    className="text-center text-caption font-normal whitespace-normal text-muted-foreground"
                  >
                    {option.description}
                  </span>
                </>
              ) : (
                option.label
              )}
            </label>
          );
        })}
      </fieldset>
      {invalid ? <FieldError id={errorId} message={error} /> : null}
    </>
  );
}
