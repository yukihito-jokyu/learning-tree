# web/ui（共通の部品）

直下の [AGENTS.md](../../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

晴天のデザインシステムを実装したパッケージ（`@learning-tree/ui`）である。PC アプリ・スマホアプリ・公開ページは、ここから部品とテーマを使う。

## 構造

```
web/ui/
  components.json        shadcn の設定（style は radix-nova）
  src/
    styles/globals.css   晴天のテーマ（晴天の shadcn/globals.css の写し）
    fonts/               PlemolJP HS の3つの太さと、ライセンスの文
    lib/utils.ts         cn
    components/          shadcn から入れて晴天に合わせて直した部品と、晴天にだけある部品
    icons/               晴天のアイコン
    map/・player/         帯のマップ・再生の枠
```

`components/` などのフォルダは、中身を入れるときに作る。

## ルール

- 見た目の部品だけを置く。データは props で受け取り、bindings も `fetch` も書かない
- 晴天の値（色・角丸・余白・文字の大きさ）を、画面のコードに直接書かない。Tailwind のトークンの名前で使う
- brand の青は、主ボタン・ロゴ・通知の点だけに使う。状態は色だけでなく、記号と文でも示す
- 明と暗は `<html>` の `data-theme`（`light` か `dark`）で切り替える
- shadcn の部品は、このフォルダで `pnpm exec shadcn add <部品>` を動かして入れる。入れた後、晴天の shadcn の手引きの「直すところ」どおりに直す。足された部品の版がぴったり固定になっているか確かめる
- shadcn の部品を更新するときは、晴天に合わせて直したところが消えていないか確かめる
- `globals.css` の値を変えるときは、先に晴天を直してから写し直す。写しから変えてよいのは、書体の住所と `@source` だけ
- アイコンは晴天のものを使い、足りなければ Lucide から線の太さを 1.8 にそろえて使う
- アプリのアイコンの原本は `src/icons/app-icon.svg`（Claude Design で決めた「芽の子」）だけにする。形と色を変えない。直すときは Claude Design の側を直してから写し直す
