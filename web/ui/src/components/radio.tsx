import type * as React from "react";
import { useId } from "react";
import { cn } from "@learning-tree/ui/lib/utils";

type RadioOption = {
  value: string;
  label: string;
  // 選択肢の名前の下の短い説明
  description?: string;
  // list のときに行の右端に添える、選択肢の状態（Badge など）。選択肢の名前には入れず、説明として読ませる
  aside?: React.ReactNode;
  // この選択肢だけを選べなくする（このPCでは使えないエンジンなど）。矢印のキーでも飛ばす
  disabled?: boolean;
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
  // list は縦に並べた行（説明や状態を添えると、細い線で区切った一覧の行になる）。card は横に並べた枠で、
  // 選んだ枠を primary の枠と tint の地で示す（説明を添える選択肢に使う）
  variant?: "list" | "card";
};

// 選択肢の形。plain は名前だけの行、row は説明か状態を添えた一覧の行（デザインの st-listrow）、card は横に並べた枠
type ItemLayout = "plain" | "row" | "card";

function itemLayout(option: RadioOption, card: boolean): ItemLayout {
  if (card) {
    return "card";
  }
  return option.description === undefined && option.aside === undefined ? "plain" : "row";
}

const labelLayouts: Record<ItemLayout, string> = {
  plain: "min-h-11 w-fit items-center",
  row: "min-w-0 flex-1 items-start py-2.5",
  card: "items-start rounded-xl border border-border bg-card p-4 transition-colors duration-120 ease-standard has-checked:border-primary has-checked:bg-accent has-checked:ring-1 has-checked:ring-primary has-checked:ring-inset",
};

type RadioItemProps = {
  groupId: string;
  name: string;
  option: RadioOption;
  checked: boolean;
  onValueChange: (value: string) => void;
  layout: ItemLayout;
};

// 選択肢の1つ。説明があるときは、名前を選択肢の名前だけにし、説明と状態は説明として読ませる
function RadioItem({ groupId, name, option, checked, onValueChange, layout }: RadioItemProps) {
  const labelId = `${groupId}-${option.value}-label`;
  const descriptionId = `${groupId}-${option.value}-description`;
  const asideId = `${groupId}-${option.value}-aside`;
  const hasDescription = option.description !== undefined;
  const hasAside = layout === "row" && option.aside !== undefined;
  const describedBy = [hasDescription ? descriptionId : "", hasAside ? asideId : ""].filter(Boolean).join(" ");
  const label = (
    <label
      className={cn(
        "flex cursor-pointer gap-3 text-body text-foreground has-disabled:cursor-not-allowed has-disabled:opacity-50",
        labelLayouts[layout],
      )}
    >
      <span className={cn("relative inline-grid shrink-0 place-items-center", layout === "row" && "mt-0.5")}>
        <input
          type="radio"
          name={name}
          value={option.value}
          checked={checked}
          disabled={option.disabled}
          aria-labelledby={hasDescription ? labelId : undefined}
          aria-describedby={describedBy === "" ? undefined : describedBy}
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
      {hasDescription ? (
        <span className="flex min-w-0 flex-col gap-0.5">
          <span id={labelId} className="font-bold">
            {option.label}
          </span>
          <span id={descriptionId} className="text-caption text-muted-foreground">
            {option.description}
          </span>
        </span>
      ) : (
        option.label
      )}
    </label>
  );
  if (layout !== "row") {
    return label;
  }
  return (
    <div className="flex min-h-16 items-center gap-3 border-t border-border px-1 first-of-type:border-t-0">
      {label}
      {hasAside ? (
        <span id={asideId} className="shrink-0">
          {option.aside}
        </span>
      ) : null}
    </div>
  );
}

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
  variant = "list",
}: RadioProps) {
  const id = useId();
  const card = variant === "card";
  return (
    <fieldset
      role="radiogroup"
      data-slot="radio"
      disabled={disabled}
      className={cn(card ? "grid min-w-0 grid-cols-2 gap-3" : "flex min-w-0 flex-col", className)}
    >
      <legend className={cn("mb-2 text-caption font-bold text-foreground", legendClassName)}>{legend}</legend>
      {options.map((option) => (
        <RadioItem
          key={option.value}
          groupId={id}
          name={name}
          option={option}
          checked={option.value === value}
          onValueChange={onValueChange}
          layout={itemLayout(option, card)}
        />
      ))}
    </fieldset>
  );
}
