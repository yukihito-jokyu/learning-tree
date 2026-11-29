---
name: public-implement
description: 学習ツリーの公開ページ（web/public/。取り次ぎ役が配る、見るだけの React の画面）で機能を実装する手順。公開中のプロジェクトの一覧、合言葉の入力、動画とマップ、取り次ぎ役の /pub/ から読む値の追加、公開ページの画面の追加を頼まれたときに使う。pc の画面のルールを正本として違うところだけを足し、答えを zod の形で確かめ、task check と完了前チェックリストで確かめてから報告する。
---

# web/public の実装手順

このスキルは、次の3つの文書と一緒に使う。

- [references/rules.md](references/rules.md)：公開ページが pc の画面と違うところのルール。番号（「rules 5」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例
- [../pc-implement/references/rules.md](../pc-implement/references/rules.md) の 10 章：画面の書き方の正本（「pc rules 10.3」など）。public の rules.md に書いていないことは、ここに従う

値（経路・答えの項目・エラーのコード・画面の項目と文）は、設計書 `docs/detailed/publish/interfaces.md` と `ui.md` の「公開ページ（トップ・合言葉・動画とマップ）」が正である。

名前（集約・形・住所・エラーのコード）は、[../pc-implement/references/naming.md](../pc-implement/references/naming.md) の規則と対応表で決める（5つのスキルで共通）。新しい名前を作ったら、その表に行を足す。

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| 取り次ぎ役から読む値 | 1 |
| 画面 | 2 |
| 合言葉の要るマップ | 3 |

次の場合は、作る前にユーザーに選択式で聞く。聞けない状況なら作らずに止め、報告に書く（既定値で進めない）。

| 場面 | 理由 |
|---|---|
| 住所の形が設計書にない（rules 6） | 共有される住所で、後から変えにくいため |
| 作成・編集・削除に当たる操作を頼まれた（rules 2） | 設計書が「見るだけ」と決めているため |
| 部品が web/ui にない | ui-implement で先に足すため |
| naming.md の規則で作れない名前 | 人によって名前が変わるため |

## 2. 書く前に読む

1. patterns.md の該当する節を最後まで読む
2. rules.md をすべて読む（短い）
3. pc rules の 10.2〜10.5 を読む
4. 設計書の、該当する窓口と画面の節を読む

## 3. 順に作る

1. 初めてなら rules 8 の用意
2. **形**（rules 4）：`schemas/<集約>.ts`
3. **取得**（rules 3）：`queries/<集約>.ts`
4. **文**（rules 7）：`error-messages.ts`
5. **画面**：`screens/<画面>/` → `routes/`

## 4. 検証する

1. `task fmt` で整形する
2. `task check` を通す。lint で止まったら patterns.md の「4 lint で止まったとき」に従ってコードを直す。**設定を変えたり `oxlint-disable` を足したりして黙らせない**
3. `cd relay && pnpm dev` と `cd web/public && pnpm dev` を動かし、狭い幅と広い幅、明と暗で見え方を確かめる
4. rules.md の「9 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の答えの項目 ⇔ `schemas/` の形 ⇔ 取り次ぎ役の答え
   - 設計書の「エラーと終了値」と「保存結果」の文 ⇔ `error-messages.ts`

## 5. 報告する

次の順で書く。

1. 何を作ったか（パターンと、足した値・画面）
2. 変えたファイルの一覧
3. 設計書から読んだ値（経路・項目・コード・文）と、その節の名前
4. `task check` の結果（出力の末尾）と、見え方を確かめたかどうか
5. ユーザーの承認を待っていること、決めきれずに残したこと
