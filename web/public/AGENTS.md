# web/public（公開ページ）

直下の [AGENTS.md](../../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

## 構造

```
web/public/
  index.html
  src/
    main.tsx
    index.css            web/ui の globals.css を読み込むだけ
    screens/<画面>/       画面ごとに1つのフォルダ
```

ビルドした `dist/` は、取り次ぎ役が静的ファイルとして配る。

## ルール

- 見るだけの画面にする。作成・編集・削除の操作を出さない
- 呼ぶのは取り次ぎ役の `/pub/` だけにする
- 部品は `@learning-tree/ui` から使う。PC と同じ部品を使い、幅が狭くなったら段組みを縦に積む
- 画面を作る・直す前に、pc-implement の rules 10.8 の表の「公開ページ（web/public）」の行で、デザインのファイルを読む

## コマンド

| 目的         | コマンド（`web/public/` で） |
| ------------ | ---------------------------- |
| 手元で動かす | `pnpm dev`                   |
| ビルド       | `pnpm build`                 |
