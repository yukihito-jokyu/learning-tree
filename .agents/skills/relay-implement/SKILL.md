---
name: relay-implement
description: 学習ツリーの取り次ぎ役（relay/。Cloudflare Workers と Durable Objects、TypeScript）で機能を実装する手順。スマホアプリの窓口（/api/）、PC との常時の接続（/pc/。WebSocket の1通）、公開ページの窓口（/pub/）、Durable Object の表、PC への操作の取り次ぎ、FCM の知らせ、秘密の値、テストを頼まれたときに使う。依頼をパターンに振り分け、設計書の検査順のとおりに書き、task check とテストと完了前チェックリストで確かめてから報告する。
---

# relay の実装手順

このスキルは、次の2つの文書と一緒に使う。どちらもこのスキルの中にあり、ほかの文書（pattern など）は読まなくてよい。

- [references/rules.md](references/rules.md)：守るルールの全文と、コードのひな形。番号（「rules 3.2」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例

値（経路・項目・最大サイズ・検査順・エラーのコード・表）は、設計書 `docs/detailed/app/interfaces.md`・`data.md` と、公開の `docs/detailed/publish/interfaces.md`・`data.md` が正である。すでにあるコードは書き方を合わせる参考にするが、rules.md と食い違ったら rules.md に従う。

名前（集約・形・住所・エラーのコード）は、[../pc-implement/references/naming.md](../pc-implement/references/naming.md) の規則と対応表で決める（5つのスキルで共通）。新しい名前を作ったら、その表に行を足す。

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| HTTPS の窓口（`/api/`・`/pc/` の HTTPS） | 1 |
| 表 | 2 |
| スマホから PC への操作の取り次ぎ | 3 |
| PC との WebSocket の1通 | 4 |
| 公開ページの窓口（`/pub/`） | 5 |
| 知らせ（FCM） | 6 |

次の場合は、作る前にユーザーに選択式で聞く。聞けない状況なら作らずに止め、報告に書く（既定値で進めない）。

| 場面 | 理由 |
|---|---|
| 初めてテストを書く（rules 11.2 の lint の上書き） | lint の設定を変えるため |
| FCM を初めて書く（patterns 6） | 公式の資料で送り方を確かめ、根拠を示すため |
| 配備の命令を作る（rules 13） | 運用の設計書の範囲で、置き場所と言語が決まっていないため |
| 経路・項目・コードが設計書にない | PC・スマホ・公開ページの側にも響くため |
| naming.md の規則で作れない名前 | 人によって名前が変わるため |

## 2. 書く前に読む

1. patterns.md の該当する節を最後まで読む
2. rules.md の、触るファイルの節をすべて読む。テストを書くので「11 テスト」も読む
3. 設計書の、該当する窓口の節を「検査順」「エラーと終了値」「最大サイズ」「再送・重複」まで読む。表を触るなら `data.md` の表の節も読む
4. 同じファイルの既存のコードを開き、関数の並びと書き方を確かめる

## 3. 順に作る

1. **表**（rules 4.4）：`migrations.ts` の最後に1文を足す
2. **形**（rules 6）：`schemas/<窓口>.ts`
3. **エラー**（rules 8）：`http.ts` の `statusByCode`
4. **Durable Object**（rules 4）：`hub.ts` のメソッド
5. **窓口**（rules 3）：`<窓口>.ts`。新しい経路の先頭のときだけ `index.ts` と `wrangler.jsonc`
6. `wrangler.jsonc` を直したら `pnpm --filter @learning-tree/relay types`
7. **テスト**（rules 11）：`test/<窓口>.test.ts`

## 4. 検証する

1. `task fmt` で整形する
2. `task check` と `pnpm --filter @learning-tree/relay test` を通す。lint で止まったら patterns.md の「7 lint と型で止まったとき」に従ってコードを直す。**設定を変えたり `oxlint-disable` を足したりして黙らせない**（rules 9 の1か所を除く）
3. `cd relay && pnpm exec wrangler deploy --dry-run` で、まとめられることを確かめる
4. rules.md の「14 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の「検査順」 ⇔ 窓口と `hub.ts` の検査の並び
   - 設計書の「エラーと終了値」 ⇔ `statusByCode` ⇔ テストの期待値
   - 設計書の項目の名前 ⇔ `schemas/` の名前 ⇔ 相手（pc・mobile・public）の1通の名前
   - `data.md` の表 ⇔ `migrations.ts` ⇔ `hub.ts` の行の型

## 5. 報告する

次の順で書く。

1. 何を作ったか（パターンと、足した窓口・1通・表）
2. 変えたファイルの一覧（3 の順）
3. 設計書から読んだ値（経路・上限・検査順・コード）と、その節の名前
4. `task check`・テスト・`wrangler deploy --dry-run` の結果（出力の末尾）
5. ユーザーの承認を待っていること、決めきれずに残したこと
