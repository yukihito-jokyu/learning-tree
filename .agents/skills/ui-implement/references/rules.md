# web/ui のルール

web/ui（`@learning-tree/ui`。晴天のデザインシステムを実装した、PC アプリ・スマホアプリ・公開ページの共通の部品）のコードが守るルールの全文である。このファイルだけで判断できるように、晴天の部品の決まりと、コードのひな形を載せる。

- 晴天の決まりは、Claude Design の「晴天」（版 3.5）から写したものである。晴天が変わったら、先に晴天を直してから、このファイルと `globals.css` を写し直す
- 部品の形（配置・組み立て・モーダルか画面か）は、学習ツリーの Claude Design「学習ツリー 動画管理アプリ」に合わせる（読み方は pc-implement の rules 10.8）。デザインの値（px・文字の大きさ）が晴天 3.5 と違っても、値はこのファイルの 2 章のままにする
- 「lint で止まる」と書いたルールは、`task check` の oxlint か tsc が検出する

---

## 1 構成

### 1.1 ディレクトリ

```
web/ui/
  components.json                 shadcn の設定（style は radix-nova）
  package.json                    exports で書き出す場所を決める（1.2）
  vite.config.ts                  部品のテストの設定（Vitest が読む。3.6）
  src/
    styles/globals.css            晴天のテーマ（晴天の shadcn/globals.css の写し）
    fonts/                        PlemolJP HS の3つの太さと、ライセンスの文
    lib/utils.ts                  cn（`cn` の部品に晴天の文字の8段・影の2つ・動きの2つを教えたもの）
    lib/<名前>.test.ts             lib のテスト（3.6）
    lib/format.ts                 日付と時刻の整え方（2.5）
    lib/system-theme.ts           watchSystemTheme（`data-theme` を端末の明暗に合わせ続ける。設定を持たないスマホアプリと公開ページが使う）
    lib/top-layer.ts              showInTopLayer・watchViewportMove（Menu の一覧と Tooltip の吹き出しを最上層に出し、画面の送りと窓の大きさの変化を見張る）
    components/<部品>.tsx          shadcn から入れて直した部品と、晴天にだけある部品
    components/<部品>.test.tsx     部品のテスト（3.6）
    icons/<名前>.tsx               アイコン（4 章）
    icons/app-icon.svg            アプリのアイコンの原本（形と色を変えない）
    map/<部品>.tsx                 帯のマップの部品
    player/<部品>.tsx              再生の枠の部品
```

- フォルダは、中身を入れるときに作る。上の表にないフォルダ（`hooks`・`utils`・`common` など）を作らない
- ファイル名は kebab-case（lint で止まる）。晴天の部品の名前を kebab-case にしたもの（`ListRow` → `list-row.tsx`）
- 1つのファイルに、1つの部品と、その部品だけが使う型・見た目の組（`buttonVariants` など）を置く

### 1.2 書き出し（`package.json` の `exports`）

| 置き場所 | exports の行 | 画面からの import |
|---|---|---|
| `src/components/` | `"./components/*": "./src/components/*.tsx"`（入っている） | `@learning-tree/ui/components/<部品>` |
| `src/icons/` | `"./icons/*": "./src/icons/*.tsx"` | `@learning-tree/ui/icons/<名前>` |
| `src/icons/app-icon.svg` | `"./icons/app-icon.svg": "./src/icons/app-icon.svg"` | `@learning-tree/ui/icons/app-icon.svg`（画像の URL。左のメニューのロゴなど） |
| `src/map/` | `"./map/*": "./src/map/*.tsx"` | `@learning-tree/ui/map/<部品>` |
| `src/player/` | `"./player/*": "./src/player/*.tsx"` | `@learning-tree/ui/player/<部品>` |

- 足していない行は、その置き場所に初めてファイルを置くときに足す
- web/ui の中でほかのファイルを使うときも、`@learning-tree/ui/...` の形で import する（shadcn が書く形にそろえる）。`../` で書かない

### 1.3 依存の向き

- web/ui は、React・Radix（shadcn が入れるもの）・`class-variance-authority`・`cn`（クラスのまとめ。lib/utils から使う）・`lucide-react`・`sonner`（Toast の土台）だけを使う
- データは props で受け取る。bindings・`fetch`・TanStack Query・TanStack Router を import しない
- 画面のフォルダ（`pc/frontend` など）を import しない

---

## 2 晴天の値の書き方

### 2.1 色

色は、次の Tailwind の名前だけで書く。`#` の色・`rgb()`・Tailwind の標準の色（`blue-500` など）を書かない。

| 晴天 | Tailwind の名前（`bg-`・`text-`・`border-` を前に付ける） |
|---|---|
| ground | `background` |
| surface | `card`（面）・`popover`（Menu・Select の一覧）・`secondary`（控えめなボタンの地）・`sidebar` |
| tint | `muted`（台・Skeleton）・`accent`（ホバー・選択中） |
| ink | `foreground` |
| muted | `muted-foreground`（文字）・`input`（入力欄の枠） |
| brand / on-brand | `primary` / `primary-foreground` |
| brand-edge | `brand-edge` |
| link | `link`（文字の青）・`ring`（フォーカスの輪） |
| danger / on-danger | `destructive` / `destructive-foreground` |
| danger-soft | `destructive-soft` |
| success・success-soft・warning・warning-soft・toast-mark・scrim | 同じ名前 |
| hairline | `border` |

- `primary`（brand）は、主ボタン・ロゴ・通知の点だけに使う。広い面に塗らない
- 状態は、色だけでなく、アイコンと文でも示す

### 2.2 大きさ・余白・角丸・影・重なり・動き

px の値は、次の順で書き方を決める。

1. 下の表にあるものは、表の書き方にする
2. 表にない px は、4 で割った数を Tailwind の数にする（`52px` → `h-13`、`360px` → `max-w-90`、`18px` → `px-4.5`）。0.25 刻みにならないときだけ `[...]` で書く（`6px` の角丸 → `rounded-[6px]`）

| 晴天 | 値 | 書き方 |
|---|---|---|
| space-xs・sm・md・lg・xl・2xl・3xl | 4・8・12・16・20・24・32px | `1`・`2`・`3`・`4`・`5`・`6`・`8`（`p-4`・`gap-3` など） |
| radius-sm・md・lg・xl | 8・12・16・20px | `rounded-sm`・`rounded-md`・`rounded-lg`・`rounded-xl` |
| 24px の角丸（Dialog・BottomSheet） | 24px | `rounded-2xl` |
| shadow-card・shadow-press | — | `shadow-card`・`shadow-press` |
| touch-min | 44px | `min-h-11 min-w-11` |
| row-min | 56px | `min-h-14` |
| icon-md・icon-sm | 22・20px | `size-5.5`・`size-5` |
| focus-ring | 2px・link・2px 離す | `focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2` |
| z-base・sticky・dropdown・scrim・dialog・toast | 0・10・20・30・40・50 | `z-0`・`z-10`・`z-20`・`z-30`・`z-40`・`z-50`（ほかの値を使わない） |
| dur-press・dur-base・dur-enter | 120・200・320ms | `duration-120`・`duration-200`・`duration-320` |
| dur-stagger | 50ms | `delay-50` の倍数 |
| ease-standard・ease-exit | — | `ease-standard`・`ease-exit` |
| bp-tablet・bp-desktop | 600・1024px | `tablet:`・`desktop:`（`sm:`・`md:` などは使わない） |
| content-max | 1200px | `max-w-300` |

### 2.3 文字

晴天の文字は次の8段だけを使う。`globals.css` のトークンなので、クラスの名前1つで大きさ・行の高さ・太さが決まる。`text-[28px]` のような値・`leading-*` を書かない。

| クラス | 大きさ・行の高さ・太さ | 使う場所 |
|---|---|---|
| `text-title` | 28px・1.3・700 | 画面の題（1画面に1つ） |
| `text-heading` | 22px・1.3・700 | カードの題 |
| `text-subheading` | 17px・1.4・700 | 区画の見出し、Header の画面名 |
| `text-button` | 19px・1・700 | 主ボタンの文字（これより小さくしない） |
| `text-body` | 16px・1.5・500 | 本文・入力欄・一覧の項目名（項目名は `font-bold` を足す） |
| `text-label` | 14px・1.4・500 | リンク・切り替え・説明 |
| `text-caption` | 13px・1.4・500 | 一覧の補足・Tooltip、入力欄のラベル（ラベルは `font-bold` を足す） |
| `text-micro` | 11px・1.3・500 | TabBar の文字だけ |

- 太さを変えてよいのは、表に「`font-bold` を足す」とあるところだけ
- 12px（Badge・Table の見出し）だけは晴天のスタイルにないので、`text-xs font-bold` と書く

### 2.4 明と暗

- 明と暗は `<html>` の `data-theme`（`light`・`dark`）で切り替わる。部品の中で `dark:` を書くのは、暗で影を消すとき（`dark:shadow-none`）だけ
- 動きは `globals.css` が「視差効果を減らす」の設定で止める。部品の中で別に止めない

### 2.5 日付と時刻（`lib/format.ts`）

画面に出す日付と時刻は、pc・mobile・public のどれも `@learning-tree/ui/lib/format` の3つの関数だけで整える（晴天の文章の書き方：日付は「11月14日(土)」、年が要るときは「2026年11月14日(土)」、時刻は24時間制の「18:30」）。引数は UTC のミリ秒の整数（設計書の決まり）で、端末の時間帯で出す。

```ts
// src/lib/format.ts
const dateFormat = new Intl.DateTimeFormat("ja-JP", { month: "long", day: "numeric", weekday: "short" });
const dateWithYearFormat = new Intl.DateTimeFormat("ja-JP", { year: "numeric", month: "long", day: "numeric", weekday: "short" });
const timeFormat = new Intl.DateTimeFormat("ja-JP", { hour: "numeric", minute: "2-digit", hourCycle: "h23" });

export function formatDate(ms: number): string {
  return dateFormat.format(ms);
}

export function formatDateWithYear(ms: number): string {
  return dateWithYearFormat.format(ms);
}

export function formatTime(ms: number): string {
  return timeFormat.format(ms);
}
```

- 初めて作るときに、`formatDate`・`formatDateWithYear`・`formatTime` の出力が「11月14日(土)」「2026年11月14日(土)」「18:30」の形になることを確かめる（時の1桁は「9:05」のように0を付けない）（Node か画面で1回動かす）。違えば、作る前にユーザーに示す
- ほかの形（相対の時刻「3分前」など）は、作る前にユーザーに聞く

---

## 3 部品

### 3.1 部品の一覧と、作り方

画面から使うのは、晴天の名前の部品だけにする。shadcn の名前が晴天と違う部品は、shadcn のファイルを土台にし、晴天の名前のファイルで包む。

| 晴天の部品 | ファイル | 土台（`shadcn add` で入れる） | 直すところ |
|---|---|---|---|
| Button | `button.tsx` | button | 3.2 |
| SegmentedControl | `segmented-control.tsx` | なし（shadcn の toggle-group は radix-ui などの外の部品が増え、HTML の radio で矢印のキーの操作まで足りるため） | 台は `bg-muted`、選択中は `bg-card` と小さな影と `font-bold`、それ以外は `text-muted-foreground`。`type="single"`。選択を `primary` で示さない。2〜4個（表の下の「選ぶ欄の部品の選び方」）。説明（つながりの状態など）は名前の下に `text-caption` で添え、aria-describedby で読ませる。誤りは台を `ring-1 ring-destructive` で囲み（FieldError の行）、FieldError で台の下に出し、radiogroup に aria-invalid、各選択肢に aria-describedby で結ぶ。`ref` は選んでいる選択肢に付ける（人が決めた（2026-12-09、PR #234 の質問で答えた）） |
| SearchField | `search-field.tsx` | なし（TextField と同じく HTML の label と input で足り、画面から使わない shadcn の input を増やさないため） | 地 `bg-card`、枠 `border-border`、`rounded-lg`、`shadow-card`（暗は影なし）。虫眼鏡（`search`）を中に置く。絞り込みボタン（`filt`。`aria-label` 必須、色は `foreground`）は、絞り込みのある画面を作るときに足す。見えないラベル（`sr-only`） |
| TextField | `text-field.tsx` | なし（shadcn の label は radix-ui などの外の部品が増え、HTML の label と input で足りるため） | ラベルは上（`text-caption font-bold`）。枠 `border-input` の 1px、地 `bg-background`、`rounded-md`、高さ `h-11`。フォーカスで枠が `primary` と輪。誤りは FieldError で下に出す |
| TextArea | `text-area.tsx` | なし（晴天に複数行の入力欄が無く、shadcn の textarea を入れずに HTML の label と textarea で TextField と同じ形に作れるため。テンプレートの指示文で使う） | TextField と同じ見た目で、高さは `min-h-40`、内の余白は `px-4 py-3`。誤りは FieldError で下に出す |
| FieldError | `field-error.tsx` | なし | 枠を `border-destructive`、下に `text-destructive` のアイコンと文。`aria-invalid` と `aria-describedby` で結ぶ。SegmentedControl は枠を持たない台なので、`border` を足さずに `ring-1 ring-destructive` で台を囲む（`border` を足すと台の高さが 2px 増えて、誤りの有無で欄の高さが変わるため。線の太さは Select の 1px の枠と同じ。人が決めた（2026-12-09、PR #234 の質問で答えた）） |
| Checkbox | `checkbox.tsx` | checkbox | 枠 `border-input`、選ぶと地 `bg-primary`・印 `text-primary-foreground`、`rounded-[6px]`。`<label>` で包み、行の高さ `min-h-11` |
| Radio | `radio.tsx` | なし（shadcn の radio-group は radix-ui などの外の部品が増え、HTML の radio で矢印のキーの操作まで足りるため） | Checkbox の丸い版。`<fieldset role="radiogroup">` にまとめ、`<legend>` で名前を付ける。`<input type="radio">` を `appearance-none` にして、枠 `border-input`、選ぶと地 `bg-primary` と中の点 `bg-primary-foreground`。`<label>` で包み、行の高さ `min-h-11`。2〜5個（表の下の「選ぶ欄の部品の選び方」）。説明を添える選択肢は `variant="card"`：横に並べた枠（`rounded-xl`・`border-border`・`bg-card`・`p-4`）で、選んだ枠は `border-primary` と `ring-1 ring-primary ring-inset` と地 `bg-accent`。名前は `font-bold`、説明は `text-caption text-muted-foreground` で、説明は aria-describedby で読ませる。list で説明か状態（`aside`。Badge など）を添えた選択肢は、デザインの一覧の行の形（`min-h-16`・行の間に `border-t border-border`・状態は右端）にし、状態も aria-describedby で読ませる（声の画面の「使うエンジン」） |
| Switch | `switch.tsx` | なし（shadcn の switch は radix-ui などの外の部品が増え、HTML の checkbox に `role="switch"` を付ければ読み上げとキーボードの操作まで足りるため。作業役の案（人の確認待ち、#293）） | オフ `bg-input`、オン `bg-primary`、つまみは白、`duration-200`。完全な丸はこの部品だけ。行の左に名前（`font-bold`）と説明（`text-caption text-muted-foreground`、aria-describedby）、右にスイッチ（`h-7 w-12`）を置き、行は `min-h-16`（デザインの `st-switch`）。名前は aria-labelledby で名前の文だけに結ぶ |
| Select | `select.tsx` | なし（shadcn の select は radix-ui などの外の部品が増え、HTML の label と select で TextField と同じ形とキーボードの操作まで足りるため。デザインの `st-select` も HTML の select） | 見た目は TextField と同じ、右端に `text-muted-foreground` の下向きの矢印（`chev` を `rotate-90`）。選択肢は使う側が `option` で渡す。誤りは FieldError で下に出す。6個以上（表の下の「選ぶ欄の部品の選び方」） |
| FeatureCard | `feature-card.tsx` | card | 地 `bg-card`、枠 `border-border`、`rounded-xl`、`shadow-card`。地を `primary` で塗らない。主ボタンは1つ |
| ListRow | `list-row.tsx` | なし | 3.3 |
| Table | `table.tsx` | table | 3.3 |
| Badge | `badge.tsx` | なし（shadcn の badge は asChild のために radix-ui などの外の部品が増え、HTML の span で足りるため） | 種類は通常（`bg-muted text-link`）・完了（`bg-success-soft text-success`）・注意（`bg-warning-soft text-warning`）・要対応（`bg-destructive-soft text-destructive`）。`rounded-[6px]`・`h-6`・`text-xs font-bold`。押せる見た目にしない |
| Toast | `toast.tsx` | sonner | 地 `bg-foreground`、文字 `text-background`（`text-label`）、完了の印 `text-toast-mark`。`rounded-lg`、`min-h-14`。右端に「閉じる」を出し、操作付きは代わりに操作の文（「元に戻す」など）を同じ形で出す。4秒（操作付きは6秒）。スマホは TabBar の上、PC は下の中央で幅 480px。`z-50`。sonner の幅は `style` の `--width` でしか変えられない（`className` で書いてもインラインの宣言に負ける）ので、Toaster の `--width` だけは `style` で渡す（9 の3の例外） |
| Banner | `banner.tsx` | alert | 種類ごとに `-soft` の地と同じ色の印、文字は `text-foreground`。**左端に色の線を付けない**。1行目は太字の要点、2行目は次にすること |
| Dialog | `dialog.tsx` | なし（shadcn の alert-dialog は radix-ui などの外の部品が増え、HTML の dialog を showModal で開けば、背後の覆い・ほかの場所を押せなくすること・Esc・閉じた後のフォーカスの戻りまで足りるため） | `role="alertdialog"`（題を名前、本文を説明にする）。背後 `bg-scrim`、`z-40`、地 `bg-card`、`rounded-2xl`、`max-w-110`、`p-6`。題 `text-heading`、本文 `text-body text-muted-foreground`、題と本文の間は `gap-2`、ボタンの上は `mt-3`。ボタンは右寄せで2つ（右が実行、左が「やめる」。取りやめると何が続くかを示すときだけ `cancelLabel` で替える）。実行できないと分かった後の確かめ（断られた理由を示すときなど）は、`confirmLabel` を渡さずに「やめる」だけにする。開いたら最初のボタンに、閉じたら元の場所にフォーカス |
| FormDialog | `form-dialog.tsx` | なし（Dialog と同じく HTML の dialog で作る。Dialog は元に戻せない操作の確かめに決めた形なので、欄を入れるモーダルは別の部品にした） | `role="dialog"`（題を名前、説明があれば説明にする）。地・角丸・背後・`z-40`・`p-6` は Dialog と同じ。幅は使う側が `max-w-*` で決める。題 `text-heading`、説明 `text-body text-muted-foreground`。右上の「閉じる」（`x`、`size-11`・`rounded-sm`）は任意で、Tooltip（下の右端）で包む。欄とボタン（右寄せ、右が主、左が「やめる」）は使う側が置く。開いたら中の欄が移したフォーカスを保ち、閉じたら元の場所にフォーカス |
| BottomSheet | `bottom-sheet.tsx` | なし（shadcn の drawer は vaul などの外の部品が増え、HTML の dialog を showModal で開けば、背後の覆い・ほかの場所を押せなくすること・Esc・閉じた後のフォーカスの戻りまで Dialog と同じに足りるため。人が決めた（2026-12-10、PR #276 の質問で答えた）） | 地 `bg-card`、`rounded-t-2xl`、上部に取っ手、背後 `bg-scrim`、`z-40`、画面の下に幅いっぱいで置く。`role="dialog"`（題を名前にする）で、題の上に状態（Badge）を置ける。中身の操作は使う側が Button で置き（アイコンは付けない）、危ない操作は `text-destructive` にする。並びはデザインの sheet に従う（キューでは「依頼を取り消す」の後に「閉じる」）。閉じるときに開く前の場所が無くなっていたら、`focusAfterClose` に渡した要素へフォーカスを移す（人が決めた（2026-12-10、寝る前に推奨どおりと答えた））。閉じる操作は使う側が中身に置き、覆いを押して閉じる形は作らない（dialog に押す操作を付けると、読み上げで操作できない要素の押す操作になるため。人が決めた（2026-12-10、PR #276 の質問で答えた））。スマホだけ |
| FilterSheet | `filter-sheet.tsx` | sheet・drawer | スマホは下から全面、PC は右から `w-100`。下に「クリア」と「[件数]件を表示」 |
| Menu | `menu.tsx` | なし（shadcn の dropdown-menu は radix-ui などの外の部品が増え、WAI-ARIA のメニューボタンの形を HTML の button と矢印のキーの処理で作れるため） | 開くボタンはアイコンだけの `size-11`・`rounded-sm`、ホバーと開いている間は `bg-accent`、`aria-label` 必須。一覧は地 `bg-popover`、枠 `border-border`、`rounded-lg`、`p-1`、`shadow-card`（暗は影なし）、`z-20`、`min-w-55`。項目 `min-h-11` でアイコン付き（その場の操作は MenuItem、画面を移るのは MenuLink）、ホバーとフォーカスで `bg-accent`。危ない操作は最後に MenuSeparator で分け、`text-destructive font-bold`。7個まで。開くと最初の項目へ移り、上下の矢印・Home・End で移り、Esc で閉じて開くボタンへ戻る。一覧は既定で右端を開くボタンにそろえて左へ開き、`align="start"` で左端をそろえて右へ開く。一覧は popover で最上層に出し、開くボタンの位置から置く（置く面の大きさで切れず、ほかの段に隠れない）。画面の下に入りきらなければ上に置き、画面を送るか窓の大きさが変わると閉じる。`MenuHandleContext` で受け取った `MenuHandle` の `open(returnTo)` で開くボタンの外から開け、そのときは閉じると `returnTo` へ戻る（帯のマップの Shift+F10）。PC だけ |
| Tooltip | `tooltip.tsx` | なし（shadcn の tooltip は radix-ui などの外の部品が増え、ボタンを包む枠のイベントでマウス・フォーカス・Esc の振る舞いまで足りるため） | 地 `bg-foreground`、文字 `text-background`、`text-caption`、`rounded-sm`、`max-w-60`、`px-2.5 py-1.5`、0.5秒後に出す、`z-20`。PC のアイコンだけのボタンを包み、文はボタンの `aria-label` と同じにする。吹き出しは `aria-hidden="true"` で読み上げから隠し、`role="tooltip"` と `aria-describedby` を使わない（名前はボタンの `aria-label` だけにし、同じ文を2回読ませない）。包む枠は `role="presentation"`。マウスを乗せるか、キーボードでフォーカスすると出し（どちらも0.5秒後）、Esc・押す・離れる・フォーカスが外へ出ると消す。Esc は、出ている間はフォーカスがどこにあっても受けて消す。既定の動きを止めるのは Esc が枠の中（キーボードのフォーカスで出したボタン）から来たときだけで、周りの dialog を一緒に閉じない。外から来た Esc（マウスで出したまま検索欄で押したときなど）は消すだけで、既定の動き（検索欄の文字を消す・dialog を閉じる）は止めない。出ていないときは何もしない。開いた一覧（`aria-expanded="true"`）がある間は出さない。既定は上の真ん中に出し、`side`（`top`・`bottom`）と `align`（`start`・`center`・`end`）で向きを変える。PR #206 で決めた「位置は包む枠からの `absolute` で、窓に合わせて計算しない」は、#211 で次のように改めた。吹き出しは Menu の一覧と同じく popover で最上層に出し、出したときの包む枠の位置から置く（置く面の大きさや overflow で切れないようにするため。人が決めた、2026-12-07、PR #211）。窓の左右の端からはみ出すときは端に寄せる（窓の外に出て読めなくならないようにするため。人が決めた、2026-12-07、PR #211）。`side` の側の窓の端に入りきらなければ反対の側に置く（Menu の一覧が画面の下に入りきらないときに上に置くのとそろえるため。人が決めた、2026-12-07、PR #211）。画面を送るか窓の大きさが変わると消す（置いた後に包む枠が動くと吹き出しが離れるため。Menu の一覧が閉じるのとそろえた。人が決めた、2026-12-07、PR #211）。`tooltipVariants` は `side`（包む枠との間をどちらに空けるか）だけを持ち、`align` は位置を決める JS で使う（人が決めた、2026-12-07、PR #211） |
| Avatar | `avatar.tsx` | avatar | 写真がなければ `bg-muted text-link` に名前の1文字目。大きさは `size-7`・`size-9`・`size-12` |
| NavItem | `nav-item.tsx` | なし（shadcn の sidebar は radix-ui などの外の部品が増え、幅を固定した左のメニューには機能が多すぎるため） | `<a>` の props を受け、現在地は `aria-current="page"` で示す。pc は TanStack Router の `createLink` で包む。現在地は `bg-sidebar-accent` と `font-bold`（`primary` で示さない）。アイコン `size-5`、`min-h-11`、`rounded-md`、下線を引かない。メニュー全体は `w-55`、右端に `border-border`。PC だけ |
| TabBar | `tab-bar.tsx` | なし | 3.3 |
| Header | `header.tsx` | なし | 3.3 |
| Skeleton | `skeleton.tsx` | skeleton | 地 `bg-muted`、1.6秒の周期でゆっくり明滅。0.3秒以内に終わる読み込みでは出さない |
| EmptyState | `empty-state.tsx` | なし | 3.4 |
| ErrorState | `error-state.tsx` | なし | 3.4 |
| Photo | `photo.tsx` | なし | 特集カードの上（幅いっぱい、スマホで `h-37`、上だけ角丸）と、一覧の左端（`size-13`、`rounded-md`）の2つだけ。無いときは `bg-muted` に写真のアイコン。写真の上に文字を重ねない。`alt` 必須 |

選ぶ欄の部品の選び方：選択肢から1つを選ぶ欄は、次を上から順に当て、最初に当たった部品にする。

1. 選択肢をデータから作る欄（保存したテンプレート・声・モデル・話者・動画から選ぶ欄）は、数に関わらず Select にする。デザインが radio で描いていても Select にする（「ここから切り出す」のモーダルのテンプレートの欄など）（人が決めた（2026-12-08、PR #232 の質問で答えた））
2. デザインが部品を決めている欄は、数に関わらずデザインの部品にする。`st-select` で描いた欄は Select、`st-seg` で描いた欄は SegmentedControl、radio で描いた欄は Radio にする（人が決めた（2026-12-08、PR #232 の質問で答えた））。プロジェクトの一覧の並び順（3個）は Select にする（人が決めた（2026-12-08、PR #224 の質問で答えた））。これを当てるのは、設計書で選択肢から選ぶ項目だけにする。設計書で自由な文字を入れる項目（テンプレートの長さなど）は、デザインが `st-select` で描いていても選ぶ欄にしない（人が決めた（2026-12-08、PR #232 の質問で答えた））
3. デザインに無い欄は、選択肢の数で決める。2〜4個は SegmentedControl か Radio（それぞれの行の「2〜4個」「2〜5個」）、5個は Radio、6個以上は Select にする（人が決めた（2026-12-08、PR #232 の質問で答えた））。作成のAI の2つの欄（動画を作る欄と、作成キューの「AIを変える」）は、どちらも SegmentedControl にそろえる（付け替えは #233。人が決めた（2026-12-08、PR #232 の質問で答えた））

- 表にない部品が要るときは、作る前にユーザーに聞く（晴天に足すかを決めるため）
- shadcn の `dialog` と `alert-dialog` は入れない（晴天の Dialog は HTML の dialog で作る）

### 3.2 Button

| 種類 | shadcn の variant | 直すところ |
|---|---|---|
| 主 | `default` | 高さ `h-12`、`text-button`、`rounded-md`、`shadow-press`、押すと `active:translate-y-0.75 active:shadow-none`（`duration-120`）。1画面に1つ |
| 控えめ | `outline` | 地 `bg-secondary`、枠 `border-border`、ホバーで `bg-accent` |
| 取り消し | `destructive` | 文字を `text-destructive-foreground` にする（暗で黒になる） |

- 丸い帯（`rounded-full`）にしない。文言は動詞で短く。矢印（`arrow`）は次の画面へ進むときだけ
- ボタンを押した後の待ちには、ボタンの中に小さな回転の印を出す

### 3.3 一覧と枠の部品

- **ListRow**：アイコン（`foreground`、台に乗せない）・項目名（`text-body font-bold`）・補足（`text-caption text-muted-foreground`）・右端の `chev`。箱と影を付けず、`border-t border-border` で区切る。`min-h-14`。ホバーと押下で `bg-accent`。PC のパネルの中では `px-4.5`。行き先は `<a href>` か `<button type="button">` で包む
- **Table**：`bg-card` の `rounded-lg` のパネルに入れる。見出しは `text-xs font-bold text-muted-foreground`。行は `h-13`、区切りは `border-border`。数字は右寄せ。名前のセルの太字は使う側が付ける（部品は1列目を太くしない。晴天の `.st-table` も1列目の太さを変えない）。ホバーの地は `tbody` の行にだけ付け、見出しの行には付けない。状態は Badge。スマホでは使わず ListRow にする
- **TabBar**：地 `bg-card`、上端に `border-t border-border`、`z-10`。項目は3〜5個（スマホの TabBar はプロジェクト・頼む・設定の3個で、「キュー」は #79 で足す。人が決めた（2026-12-09、PR #260 の質問で答えた））、文字は `text-micro`。現在地はアイコンと文字を `text-link font-bold` にし、`aria-current="page"`。それ以外は `text-muted-foreground`。スマホだけ。#79 で「頼む」と「設定」の間に「キュー」を足し、4個にした（置く所は人が決めた（2026-12-10、PR #270 の質問で答えた））
- **Header**：地 `bg-card`、下端に `border-b border-border`、`h-13`、`z-10` で上部に固定。左に戻る、中央に画面名（`text-subheading`、長いと末尾を省略）、右に操作1つまで。最上位の画面では使わない

### 3.4 EmptyState と ErrorState

- 形：中央に、アイコン、題、説明、ボタン
- EmptyState のアイコンは台に乗せず、`text-muted-foreground` にする。晴天 3.5 は EmptyState も台に乗せる例外にしているが、学習ツリーのデザイン（`ProjectList.dc.html` の空の表示）に合わせてこの例外から外した。晴天を写し直すときもこの行は残す。題は今の状態（「まだありません」）、説明は増やし方。ボタンは任意
- ErrorState はアイコンを `rounded-xl` の台に乗せる（この部品だけの例外。デザインに見本が無いので晴天 3.5 のまま）。台は `bg-destructive-soft`、アイコンは `text-destructive`。題は何が起きたか、説明はどうすればよいか。「もう一度読み込む」のボタンを必ず付ける
- 一部だけ失敗したときは ErrorState ではなく Banner を使う

```tsx
// src/components/error-state.tsx
import type { ReactNode } from "react";
import { Button } from "@learning-tree/ui/components/button";

type ErrorStateProps = {
  icon: ReactNode;
  title: string;
  description: string;
  onRetry: () => void;
};

export function ErrorState({ icon, title, description, onRetry }: ErrorStateProps) {
  return (
    <div className="flex flex-col items-center gap-4 p-8 text-center" role="alert">
      <div className="rounded-xl bg-destructive-soft p-4 text-destructive">{icon}</div>
      <p className="text-subheading">{title}</p>
      <p className="text-label text-muted-foreground">{description}</p>
      <Button type="button" onClick={onRetry}>
        もう一度読み込む
      </Button>
    </div>
  );
}
```

### 3.5 部品の書き方

- 部品は `export function <名前>(props)` の宣言で書く（lint で止まる）。props の型は `type <名前>Props = {…}` で、同じファイルに置く
- 標準の要素を包む部品は、shadcn と同じく `React.ComponentProps<"button">` を受けて残りを渡す
- 見た目の分け方（種類・大きさ）は `class-variance-authority` の `cva` で書き、`<名前>Variants` として同じファイルから書き出す
- `className` を受ける部品は、`cn(<部品の見た目>, className)` の順でまとめる
- 文は部品の中に書かない（「もう一度読み込む」「やめる」「クリア」のように晴天が決めた文を除く）。使う側が props で渡す
- すべての操作をキーボードだけでできるようにする。`div` に `onClick` を付けない
- `useEffect`・`useLayoutEffect` はできるだけ使わない。方針は pc-implement の rules 10.10 と同じ（値は描画中に計算・操作はイベントの手当て・作り直しは `key`・購読は `useSyncExternalStore`・DOM の命令は ref のコールバックや属性で代える）。代えられないときだけ使い、その行に理由のコメントを書く。dialog・form-dialog の `showModal` と `close`、skeleton の0.3秒の待ちは、片付けを返す ref のコールバックで書いている。menu の開いたときのフォーカスは、片付けの要らない ref のコールバック（外れるときは `null` で呼ばれる形）で書いている

### 3.6 部品のテスト

- 部品を足したら、`src/components/<部品>.test.tsx` にテストを書く（`src/lib/` は `<名前>.test.ts`）。Vitest と Testing Library で、部品を jsdom の中に出して確かめる（`vite.config.ts` が jsdom で動かし、`@learning-tree/ui/` を `src/` に読み替える）
- テーブル駆動で書き、クラス・role・属性・呼ばれた回数を見る。時間で変わるもの（待ってから見せる・消える）は `vi.useFakeTimers` で時計を進める
- `describe`・`it`・`expect`・`vi` は `vitest` から import する（globals は使わない）。各ファイルで `afterEach(cleanup)` を呼ぶ
- テストは `task check` の中の `task test`（`pnpm --filter @learning-tree/ui test`）で流れる

---

## 4 アイコン

- 晴天の13種（`search`・`bell`・`filt`・`star`・`box`・`cal`・`mark`・`home`・`lst`・`user`・`chev`・`arrow`・`mail`）を先に使う。ファイルは `icons/<晴天の名前>.tsx`、部品は `<名前の先頭を大文字>Icon`（`filt` → `FiltIcon`）
- 足りなければ Lucide（`lucide-react`）から選び、`icons/<Lucide の名前の kebab-case>.tsx` に、線の太さを 1.8 にして包む（`Play` → `play.tsx` の `PlayIcon`）。画面から `lucide-react` を直接 import しない
- 24×24 の枠、線の太さ 1.8（選択中は 2）、線の端と角は丸、色は `currentColor`
- アイコンを色付きの台に乗せない（ErrorState を除く）。絵文字を使わない。アイコンだけのボタンには `aria-label` を付ける
- 晴天の13種の形は、次の `<svg>` の中身をそのまま使う

```tsx
// src/icons/search.tsx
import type { SVGProps } from "react";

export function SearchIcon(props: SVGProps<SVGSVGElement>) {
  return (
    <svg
      viewBox="0 0 24 24"
      width="22"
      height="22"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      <circle cx="11" cy="11" r="7" />
      <path d="M20 20l-3.6-3.6" />
    </svg>
  );
}
```

| 名前 | 意味 | 中身 |
|---|---|---|
| search | さがす | `<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.6-3.6"/>` |
| bell | お知らせ | `<path d="M6 9a6 6 0 0112 0c0 5 2 6 2 6H4s2-1 2-6"/><path d="M10 19a2 2 0 004 0"/>` |
| filt | しぼりこむ | `<path d="M4 7h10"/><path d="M18 7h2"/><circle cx="16" cy="7" r="2"/><path d="M4 17h2"/><path d="M10 17h10"/><circle cx="8" cy="17" r="2"/>` |
| star | 特集 | `<path d="M12 3.5l2.6 5.3 5.9.9-4.2 4.1 1 5.8-5.3-2.8-5.3 2.8 1-5.8-4.2-4.1 5.9-.9z"/>` |
| box | 定期便 | `<path d="M3.5 8L12 3.5 20.5 8v8L12 20.5 3.5 16z"/><path d="M3.5 8L12 12.5 20.5 8"/><path d="M12 12.5v8"/>` |
| cal | 予約 | `<rect x="4" y="5" width="16" height="15" rx="3"/><path d="M4 10h16"/><path d="M8 3v4"/><path d="M16 3v4"/>` |
| mark | 保存 | `<path d="M7 4h10a1 1 0 011 1v15l-6-4-6 4V5a1 1 0 011-1z"/>` |
| home | ホーム | `<path d="M4 11l8-7 8 7"/><path d="M6 10v9h12v-9"/>` |
| lst | 一覧 | `<path d="M9 7h11"/><path d="M9 12h11"/><path d="M9 17h11"/><path d="M4.5 7h.01"/><path d="M4.5 12h.01"/><path d="M4.5 17h.01"/>` |
| user | 設定・利用者 | `<circle cx="12" cy="9" r="4"/><path d="M4.5 20a7.5 7.5 0 0115 0"/>` |
| chev | 行の右端（次へ） | `<path d="M9 6l6 6-6 6"/>` |
| arrow | ボタンの中（進む） | `<path d="M5 12h14"/><path d="M13 6l6 6-6 6"/>` |
| mail | お問い合わせ | `<rect x="3.5" y="5.5" width="17" height="13" rx="3"/><path d="M4.5 8.5l7.5 5 7.5-5"/>` |

---

## 5 帯のマップと再生の枠

- `map/` と `player/` の部品は、設計書 `docs/detailed/app/ui.md`（公開ページは `docs/detailed/publish/ui.md`）の画面の項目と操作が正である
- データ（動画・位置・範囲）は props で受け取り、位置と長さはミリ秒の整数（設計書の決まり）で受ける
- 再生の枠は YouTube の埋め込み（`<iframe>`）にする。埋め込みの住所と許可（`allow`）は、初めて作るときに YouTube の公式の資料で確かめ、根拠を示してユーザーの承認を得る
- 1ファイル 300 行・1関数 120 行の上限（lint で止まる）を超えそうなら、同じフォルダに部品を分ける

---

## 6 shadcn の部品を入れる・更新する

- 入れるときは `web/ui` で `pnpm exec shadcn add <土台>` を動かす（3.1 の表の「土台」の名前）。`npx` と `shadcn@latest` は使わない（版を固定するため）
- 入れた後に、必ず次を行う
  1. `package.json` に足された部品の版を、`^` などの幅のない版に直す（公開から7日以上たった版。`pnpm-workspace.yaml` の決まりで新しすぎる版は入らない）
  2. `cn` の import が `@learning-tree/ui/lib/utils` になっているか確かめ、違えば直す（shadcn は `import { cn } from "cn"` と書く。lib/utils の cn は晴天の文字の8段・影の2つ・動きの2つを教えてあるので、部品はこちらを使う）
  3. sonner を入れたときは、`next-themes` の `useTheme` を外し、`next-themes` を `package.json` から消す（明暗は `data-theme` の CSS で切り替わるため）
  4. 3.1 の表の「直すところ」をすべて直す
  5. 土台が import しているのに `package.json` に足されなかった部品（radix-ui・class-variance-authority など）は、承認を得た版で `pnpm add --save-exact` で足す
  6. `task check` で lint を通す（7 章）
- 更新するときは、上の 1〜4 で直したところが消えていないか確かめてから入れる

---

## 7 lint

- `.oxlintrc.json` を変えて lint を黙らせない。`web/ui/src/components/**` で `react/only-export-components` が外れているのは、`buttonVariants` を部品と一緒に書き出すため
- shadcn が書いたコードも lint に合わせて直す（`import * as React` で型だけを使うなら `import type * as React`、など）

---

## 8 globals.css

- `globals.css` は晴天の `shadcn/globals.css` の写し。写しから変えてよいのは、書体の住所（`../fonts/`）と `@source "../";` だけ
- 晴天にない値（色・大きさ・文字のスタイル）が要るときは、ここに足さず、作るのを止めてユーザーに聞く（晴天を直してから写し直すため）

---

## 9 完了前チェックリスト

1. `task check` が通る
2. 部品を足したら、3.1 の表のファイル名で置き、「直すところ」をすべて直した
3. 色・大きさ・角丸・影・重なり・動きを、2 章の書き方だけで書いた（`#` の色、表にない `[...]` の値、`style` がない。例外は Toaster の `--width` だけ（3.1 の Toast の行））
4. 新しい置き場所（`icons/`・`map/`・`player/`）に初めて置いたら、`package.json` の `exports` に行を足した
5. shadcn で入れた部品の版が、幅のない版になっている
6. データの取得（bindings・`fetch`）を書いていない
7. 明と暗の両方で見え方を確かめた（PC の `wails3 dev` か `web/public` の `pnpm dev` で、`data-theme` を切り替える）。確かめられなかったら、未確認と報告する
8. 部品を足したら、3.6 のテストを足した
