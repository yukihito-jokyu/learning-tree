---
name: pc-implement
description: PC アプリ（pc/。Wails v3 の Go の中核と React の画面）を触るときに読む葉のスキル。lt-mode の手順書（feature・bug-fix・refactoring など）から読む。集約（表）の追加、作成・取得・更新・削除・一覧、他の集約のデータを使う処理、作成の AI・motion-deck・YouTube・取り次ぎ役・資格情報とのつなぎ、中核から画面への知らせ、作成キュー、PC の画面の追加を扱う。
---

# pc の実装手順

進め方（振り分け・任せる範囲・PR）は [lt-mode](../lt-mode/SKILL.md) に従う。このスキルは pc の決まり・作る順・確かめ方だけを書く。次の文書と一緒に使う。画面を触るときは、rules 10.8 の Claude Design「学習ツリー 動画管理アプリ」も読む。ほかの文書（晴天の pattern など）は読まなくてよい。

- [references/rules.md](references/rules.md)：守るルールの全文と、コードのひな形。番号（「rules 4」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例
- [references/naming.md](references/naming.md)：名前の決め方と対応表。pc・mobile・relay・web/ui・web/public の5つのスキルが共通で使う
- [references/server-mode.md](references/server-mode.md)：PC アプリを server モードで起動し、headless の Chrome から CDP で操作して撮る手順。台本は [scripts/](scripts/)

値（表の列・文字数の上限・状態と遷移・画面の項目）は、設計書 `docs/detailed/app/`（公開とYouTube は `docs/detailed/publish/`、声は `docs/detailed/voice/`）が正である。画面の見た目（配置・部品・モーダルか画面か・文の書き方）はデザインが正で、晴天の値（ボタンの高さ・文字の大きさなど）は web/ui の晴天 3.5 のままにする（rules 10.8）。すでにあるコードは書き方を合わせる参考にするが、rules.md と食い違ったら rules.md に従う。

## 当てはまる原則

- **業務を構造で表す**：状態と遷移（作成キュー・公開の状態など）を domain のメソッドと定数の表で表し、usecase に分岐を散らさない
- **境界で守る**：検証は domain の `New`・操作のメソッドと、`adapter/wails` の dto で行う。usecase の内側は domain の型を信じる
- **型で守る**：domain のフィールドを非公開にし、`New`・`Reconstruct` を通らない値を作れなくする
- **中身ではなく振る舞いをテストする**：usecase は手書きの fake で、呼び手から見える結果とエラーを表で確かめる
- **動くことを実物で示す**：画面を触ったら `wails3 dev` で開き、操作して確かめる。人が窓を操作せずに確かめるときは、server モードで起動して headless の Chrome から操作する（[server-mode.md](references/server-mode.md)）

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| 新しい表・集約 | 1 |
| 既存の集約の変更 | 2 |
| 削除・元に戻す | 3 |
| 一覧 | 4 |
| 他の集約の存在の確認・データの参照 | 5 |
| 作成の AI・命令・YouTube・取り次ぎ役・資格情報 | 6 |
| 中核から画面への知らせ | 7 |
| 作成キュー・処理役 | 8 |
| 画面 | 9 |

次のことが依頼と設計書から決まらないときは、右の既定値で決めて PR のトレードオフに書く。既定値が無く設計書からも決まらない名前・住所は、naming.md に沿う筋のよい案を選んで PR のトレードオフに挙げる。references に「ユーザーに聞く」「示して承認を得る」とある場面（rules 6 の tagliatelle の上書きなど）も、聞いて待たずに案を選んで作り、案・理由・根拠を PR のトレードオフに書く（PR の確認を承認として扱う）。ただし外の部品を足すこと（gomodguard の許可）は AGENTS.md が先の承認を求めるので、作らずに案と根拠を PR に書いて人を待つ。

| 決めること | 何に響くか | 既定値 |
|---|---|---|
| 文字数の上限、数値の下限と上限 | domain の検証、移行の `CHECK`、画面の入力 | 設計書の同じ種類の項目（題 100・説明 1000・指示文 4000） |
| 参照先が消されたときの扱い | 移行の `ON DELETE` | `RESTRICT` |
| 一意にする項目 | 一意の制約と、違反したときに返す `ErrInvalid<項目>` | なし |
| 画面の住所（naming.md 1.6）、naming.md の規則で作れない名前（表のない集約、表にない動詞など） | `routes/`・左のメニュー・コードの名前 | なし（筋のよい案を選ぶ） |

## 2. 書く前に読む

1. patterns.md の該当する節を最後まで読む
2. rules.md の、触る層の節をすべて読む。テストを書くので「9 テスト」も必ず読む
3. 設計書の、該当する表・機能・画面の節を読む。画面なら rules 10.8 の表で、その画面のデザインのファイルも読む
4. naming.md を読み、使う名前を 2 章の表で引く。なければ 1 章の規則で作る
5. 同じ層の既存のファイルを1つ開き、import の並びとコメントの書き方を確かめる

## 3. 内側から順に作る

各ステップの終わりで `cd pc && go build ./...` が通る状態を保つ。順番を飛ばさない。

1. **移行**（rules 5.3）：次の番号の `NNNN_<内容>.sql`
2. **domain**（rules 2）とそのテスト（rules 9）
3. **usecase**（rules 3）：port → Input・Output・Usecase → メソッド。テストと fake を同時に書く
4. **sqlite**・**外とのつなぎ**（rules 5・6）
5. **wails**（rules 4）：設計書の境界から `dto.go` → サービス → `notifier.go`。domain のエラーは `usecase/errors.go` に（rules 3.6）
6. **DI**（rules 7）：`main.go` に作る順で足し、サービスを登録する
7. `cd pc && wails3 generate bindings -clean=true -ts -i`
8. **画面**（rules 10）：`queries/` → `screens/`（判断はフック `use-<名前>.ts` とそのテスト。rules 10.9・9.3）→ `routes/` → `__root.tsx` → `error-messages.ts`

## 4. 検証する

1. `task fmt` で整形し、`task check` と `cd pc && go test ./...` を通す（`task check` はテストを動かさない）。lint で止まったら patterns.md の「10 lint で止まったとき」に従ってコードを直す。**設定を変えたり `//nolint`・`oxlint-disable` を足したりして黙らせない**（rules 11 の例外を除く）
2. rules.md の「12 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の境界の項目 ⇔ Request・Response の項目（camelCase）⇔ `op` ごとのメソッド
   - domain の `ErrInvalid<項目>`・`ErrNotFound` ⇔ `usecase/errors.go` の `errorCodes` ⇔ `error-messages.ts`
   - domain の上限・下限の定数 ⇔ 移行の `CHECK` ⇔ 設計書の値
   - port のメソッド ⇔ fake ⇔ adapter の実装 ⇔ `main.go`
   - `notifier.go` の知らせの名前 ⇔ 設計書の7つ ⇔ `notifications.ts` の表 `refetchKeys`
   - コードの名前 ⇔ naming.md の 2 章の行（新しい名前は行を足した）
   - `routes/` のファイル ⇔ `screens/<画面>/` ⇔ 左のメニュー

## 5. 報告する

[lt-mode/worker.md](../lt-mode/worker.md) の報告の形で書く。「確かめたこと」に `task check` と `go test` の出力の末尾を、「選んだことと理由」に 1 で決めた値とその根拠（設計書・依頼・既定値）と naming.md に足した行を入れる。
