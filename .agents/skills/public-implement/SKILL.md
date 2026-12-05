---
name: public-implement
description: 公開ページ（web/public/。取り次ぎ役が配る、見るだけの React の画面）を触るときに読む葉のスキル。lt-mode の手順書（feature・bug-fix・refactoring など）から読む。公開中のプロジェクトの一覧、合言葉の入力、動画とマップ、取り次ぎ役の /pub/ から読む値の追加、公開ページの画面の追加を扱う。pc の画面のルールを正本として違うところだけを足す。
---

# web/public の実装手順

進め方（振り分け・任せる範囲・PR）は [lt-mode](../lt-mode/SKILL.md) に従う。このスキルは web/public の決まり・作る順・確かめ方だけを書く。次の3つの文書と一緒に使う。

- [references/rules.md](references/rules.md)：公開ページが pc の画面と違うところのルール。番号（「rules 5」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例
- [../pc-implement/references/rules.md](../pc-implement/references/rules.md) の 10 章：画面の書き方の正本（「pc rules 10.3」など）。public の rules.md に書いていないことは、ここに従う

値（経路・答えの項目・エラーのコード・画面の項目と文）は、設計書 `docs/detailed/publish/interfaces.md` と `ui.md` の「公開ページ（トップ・合言葉・動画とマップ）」が正である。名前（集約・形・住所・エラーのコード）は、[../pc-implement/references/naming.md](../pc-implement/references/naming.md) の規則と対応表で決める（5つのスキルで共通）。新しい名前を作ったら、その表に行を足す。

## 当てはまる原則

- **境界で守る**：取り次ぎ役の答えは `queries/` で zod の形に通してから使い、画面の中では形を信じる
- **型で守る**：答えの型は `schemas/` の zod から作り、手で型を書き足さない
- **使う人の体験を先に**：見るだけの人が迷わないよう、合言葉の誤り・公開の終わり・狭い幅での見え方を先に決める
- **動くことを実物で示す**：取り次ぎ役と公開ページを動かし、狭い幅と広い幅、明と暗で見る

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| 取り次ぎ役から読む値 | 1 |
| 画面 | 2 |
| 合言葉の要るマップ | 3 |

次の場面は、聞いて待たずに右のとおり決めて進め、案・理由・根拠を PR のトレードオフに書く（PR の確認を承認として扱う）。references の「作る前にユーザーに聞く」も同じに読む。

| 場面 | 決め方 |
|---|---|
| 住所の形が設計書にない（rules 6） | 既定値が無いので naming.md 1.6 の形で筋のよい案を選ぶ。共有される住所で後から変えにくいことも書く |
| 作成・編集・削除に当たる操作を頼まれた（rules 2） | 設計書が「見るだけ」と決めているので作らない。lt-mode の「断ってよい」として理由を書く |
| 部品が web/ui にない | [ui-implement](../ui-implement/SKILL.md) で先に足してから使う |
| naming.md の規則で作れない名前 | 既定値が無いので naming.md に沿う筋のよい案を選ぶ |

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

1. `task fmt` で整形し、`task check` を通す。lint で止まったら patterns.md の「4 lint で止まったとき」に従ってコードを直す。**設定を変えたり `oxlint-disable` を足したりして黙らせない**
2. `cd relay && pnpm dev` と `cd web/public && pnpm dev` を動かし、狭い幅と広い幅、明と暗で見え方を確かめる
3. rules.md の「9 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の答えの項目 ⇔ `schemas/` の形 ⇔ 取り次ぎ役の答え
   - 設計書の「エラーと終了値」と「保存結果」の文 ⇔ `error-messages.ts`

## 5. 報告する

[lt-mode/worker.md](../lt-mode/worker.md) の報告の形で書く。「確かめたこと」に `task check` の出力の末尾と見え方を確かめたかどうかを、「選んだことと理由」に設計書から読んだ値（経路・項目・コード・文）とその節の名前を入れる。
