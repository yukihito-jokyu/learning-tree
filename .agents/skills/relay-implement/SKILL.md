---
name: relay-implement
description: 取り次ぎ役（relay/。Cloudflare Workers と Durable Objects、TypeScript）を触るときに読む葉のスキル。lt-mode の手順書（feature・bug-fix・refactoring など）から読む。スマホアプリの窓口（/api/）、PC との常時の接続（/pc/。WebSocket の1通）、公開ページの窓口（/pub/）、Durable Object の表、PC への操作の取り次ぎ、FCM の知らせ、秘密の値、テストを扱う。
---

# relay の実装手順

進め方（振り分け・任せる範囲・PR）は [lt-mode](../lt-mode/SKILL.md) に従う。このスキルは relay の決まり・作る順・確かめ方だけを書く。次の2つの文書と一緒に使い、ほかの文書（pattern など）は読まなくてよい。

- [references/rules.md](references/rules.md)：守るルールの全文と、コードのひな形。番号（「rules 3.2」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例

値（経路・項目・最大サイズ・検査順・エラーのコード・表）は、設計書 `docs/detailed/app/interfaces.md`・`data.md` と、公開の `docs/detailed/publish/interfaces.md`・`data.md` が正である。すでにあるコードは書き方を合わせる参考にするが、rules.md と食い違ったら rules.md に従う。名前（集約・形・住所・エラーのコード）は、[../pc-implement/references/naming.md](../pc-implement/references/naming.md) の規則と対応表で決める（5つのスキルで共通）。新しい名前を作ったら、その表に行を足す。

## 当てはまる原則

- **境界で守る**：設計書の「検査順」のとおり、窓口の入口で大きさ・認証・形（zod）を確かめ、`hub.ts` には確かめた値だけを渡す
- **型で守る**：1通の形は `schemas/` の zod から型を作り、`wrangler types` の型と合わせる
- **何度やっても同じ結果にする**：設計書の「再送・重複」のとおり、同じ依頼が2回届いても表と答えが同じになるようにする
- **中身ではなく振る舞いをテストする**：テストは窓口に1通を送り、答えの状態とコードを確かめる
- **動くことを実物で示す**：`wrangler deploy --dry-run` でまとめられることと、テストが Workers の中で通ることを示す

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

次の場面は、聞いて待たずに右のとおり決めて作り、案・理由・根拠を PR のトレードオフに書く（PR の確認を承認として扱う）。references の「ユーザーに示して承認を得る」も同じに読む。ただし npm の部品を足すことは AGENTS.md が先の承認を求めるので、作らずに案と根拠を PR に書いて人を待つ。

| 場面 | 決め方 |
|---|---|
| 初めてテストを書く（rules 11.2 の lint の上書き） | rules 11.2 の手順をそのとおり行う |
| FCM の送り方を変える（patterns 6） | Firebase の公式の資料で送り方を確かめ、根拠の URL を示してユーザーの承認を得てから書く（#83 で確かめた URL は patterns 6 の7） |
| 配備の命令を直す（rules 13） | PC アプリの命令なので pc-implement で直す。実際の配備は lt-mode の「必ず止まって聞く」に当たる |
| 経路・項目・コードが設計書にない | 既定値が無いので筋のよい案を選び、PC・スマホ・公開ページの側も同じ名前にする |
| naming.md の規則で作れない名前 | 既定値が無いので naming.md に沿う筋のよい案を選ぶ |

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

1. `task fmt` で整形し、`task check` と `pnpm --filter @learning-tree/relay test` を通す。lint で止まったら patterns.md の「7 lint と型で止まったとき」に従ってコードを直す。**設定を変えたり `oxlint-disable` を足したりして黙らせない**（rules 9 の1か所を除く）
2. `cd relay && pnpm exec wrangler deploy --dry-run` で、まとめられることを確かめる
3. rules.md の「14 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の「検査順」 ⇔ 窓口と `hub.ts` の検査の並び
   - 設計書の「エラーと終了値」 ⇔ `statusByCode` ⇔ テストの期待値
   - 設計書の項目の名前 ⇔ `schemas/` の名前 ⇔ 相手（pc・mobile・public）の1通の名前
   - `data.md` の表 ⇔ `migrations.ts` ⇔ `hub.ts` の行の型

## 5. 報告する

[lt-mode/worker.md](../lt-mode/worker.md) の報告の形で書く。「確かめたこと」に `task check`・テスト・`wrangler deploy --dry-run` の出力の末尾を、「選んだことと理由」に設計書から読んだ値（経路・上限・検査順・コード）とその節の名前を入れる。
