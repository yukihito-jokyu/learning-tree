# web/ui のパターンごとの手順

依頼をこのファイルの節に振り分け、その節の手順を上から順に行う。ルールの全文とひな形は [rules.md](rules.md) にあり、「rules 3.1」のように番号で示す。

---

## 1 shadcn が土台の部品を足す（例：Button）

1. rules 3.1 の表で、晴天の部品の名前・ファイル・土台・直すところを確かめる
2. `cd web/ui && pnpm exec shadcn add <土台>`
3. rules 6 の「入れた後に」の 1〜5 を行う
4. 晴天と shadcn の名前が違う部品（SegmentedControl など）は、土台のファイルはそのまま残し、晴天の名前のファイルで包む。画面からは晴天の名前のファイルだけを使う
5. 明と暗で見え方を確かめる（rules 9 の 7）

```tsx
// src/components/segmented-control.tsx（土台の toggle-group を包む）
import { ToggleGroup, ToggleGroupItem } from "@learning-tree/ui/components/toggle-group";

type SegmentedControlProps = {
  label: string;
  options: Array<{ value: string; label: string }>;
  value: string;
  onValueChange: (value: string) => void;
};

export function SegmentedControl({ label, options, value, onValueChange }: SegmentedControlProps) {
  return (
    <ToggleGroup
      type="single"
      aria-label={label}
      value={value}
      onValueChange={(next) => {
        if (next !== "") {
          onValueChange(next);
        }
      }}
      className="rounded-md bg-muted p-1"
    >
      {options.map((option) => (
        <ToggleGroupItem
          key={option.value}
          value={option.value}
          className="min-h-11 flex-1 rounded-sm text-label text-muted-foreground data-[state=on]:bg-card data-[state=on]:font-bold data-[state=on]:text-foreground"
        >
          {option.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
```

`data-[state=on]:` は Radix が付ける状態の印を使う書き方で、値の `[...]` ではないので、rules 2.2 の「表にない値」に当たらない。

---

## 2 晴天にだけある部品を足す（例：ListRow・TabBar・EmptyState）

1. rules 3.1 の表と、3.3・3.4 の節を読む
2. `src/components/<部品>.tsx` に、rules 3.5 の書き方で書く
3. 使う側が渡すもの（晴天の「使う側が用意するもの」）を props にする。アイコンは `ReactNode` で受ける
4. 明と暗で見え方を確かめる

---

## 3 アイコンを足す

1. 晴天の13種にあれば、rules 4 の表の中身で `src/icons/<晴天の名前>.tsx` を作る
2. なければ Lucide から選ぶ。初めてなら `cd web/ui && pnpm add --save-exact lucide-react@1.70.0`
3. `src/icons/<Lucide の名前の kebab-case>.tsx` に、次の形で包む
4. `icons/` に初めて置くなら、`package.json` の `exports` に `"./icons/*": "./src/icons/*.tsx"` を足す

```tsx
// src/icons/play.tsx
import type { LucideProps } from "lucide-react";
import { Play } from "lucide-react";

const iconSize = 22;
const iconStrokeWidth = 1.8;

export function PlayIcon(props: LucideProps) {
  return <Play size={iconSize} strokeWidth={iconStrokeWidth} aria-hidden="true" {...props} />;
}
```

数は名前の付いた定数にする（no-magic-numbers）。晴天の13種は、属性を文字列（`strokeWidth="1.8"`）で書くので定数にしない。

---

## 4 帯のマップ・再生の枠の部品を足す

1. 設計書の画面の節（`docs/detailed/app/ui.md`）で、項目・操作・状態を書き出す
2. `src/map/<部品>.tsx` か `src/player/<部品>.tsx` に書く。初めてなら `exports` に行を足す
3. 再生の枠を初めて作るときは、rules 5 の YouTube の埋め込みの確かめを、作る前にユーザーに示す

---

## 5 晴天が変わった

1. 晴天の `shadcn/globals.css` を `src/styles/globals.css` に写す。書体の住所と `@source "../";` だけを写しの後に直す
2. 晴天の部品の決まりが変わったら、rules 2〜4 の表を直し、表に合わせて部品を直す
3. 明と暗で見え方を確かめる

---

## 6 lint で止まったとき

設定を変えず、コードを直す。

| 指摘 | 直し方 |
|---|---|
| `consistent-type-imports` | 型だけの import を `import type` にする |
| `function-component-definition` | `const X = () =>` を `export function X()` にする |
| `filename-case` | ファイル名を kebab-case にする |
| `no-magic-numbers` | 名前の付いた定数にする |
| `button-has-type` | `<button type="button">` にする |
| `jsx-a11y/*` | `aria-label`・`<label>`・キーボードの操作を足す（`div` に `onClick` を付けない） |
| `max-lines`・`max-lines-per-function` | 部品を分ける |
