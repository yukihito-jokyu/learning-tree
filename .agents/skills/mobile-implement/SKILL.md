---
name: mobile-implement
description: 学習ツリーのスマホアプリ（mobile/。Wails v3 の Android。Go の中核と React の画面）で機能を実装する手順。PC への操作の取り次ぎ（プロジェクト・動画・作成キューなどの一覧や依頼）、取り次ぎ役の窓口（コードでつなぐ・知らせの登録）、端末の鍵の保管、FCM の知らせの受け取り、スマホの画面の追加を頼まれたときに使う。pc のルールを正本として違うところだけを足し、内側の層から順に作り、task check と完了前チェックリストで確かめてから報告する。
---

# mobile の実装手順

このスキルは、次の3つの文書と一緒に使う。

- [references/rules.md](references/rules.md)：mobile が pc と違うところのルールの全文。番号（「rules 5.3」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例
- [../pc-implement/references/naming.md](../pc-implement/references/naming.md)：名前の決め方と対応表（5つのスキルで共通）
- [../pc-implement/references/rules.md](../pc-implement/references/rules.md)：Go と画面の書き方の正本（「pc rules 4.1」など）。mobile の rules.md に書いていないことは、ここに従う

値（1通の項目・上限・エラーのコード・保管の中身）は、設計書 `docs/detailed/app/` の `interfaces.md`（スマホの窓口）と `data.md`（`phone_storage`）が正である。

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| PC への操作（`/api/op` の `op`） | 1 |
| 取り次ぎ役の窓口（`/api/pair`・`/api/push`） | 2 |
| 鍵の保管 | 3 |
| 知らせ（FCM）の受け取り | 4 |
| 画面 | 5 |

次の場合は、作る前にユーザーに選択式で聞く。聞けない状況なら作らずに止め、報告に書く（既定値で進めない）。

| 場面 | 理由 |
|---|---|
| `adapter/relay`・`adapter/keystore` を初めて書く（tagliatelle の上書き。rules 5.2） | lint の設定を変えるため |
| FCM を初めて入れる（rules 7.2 の「まだ確かめていないこと」） | Wails が作るファイルと、部品の版を決めるため |
| `op` の名前・項目が設計書にない | PC の境界と取り次ぎ役の両方に響くため |
| naming.md の規則で作れない名前（画面の住所、集約が決まらない `op` など） | 人によって名前が変わるため |

## 2. 書く前に読む

1. patterns.md の該当する節を最後まで読む
2. rules.md の、触る層の節をすべて読む。テストを書くので「9 テスト」も読む
3. rules.md が指す pc rules の節を読む（domain なら pc rules 2、wails なら pc rules 4、画面なら pc rules 10）
4. 設計書の、該当する窓口の節（「エラーと終了値」「最大サイズ」「検査順」まで）を読む
5. 同じ層の既存のファイルを1つ開き、import の並びとコメントの書き方を確かめる

## 3. 内側から順に作る

各ステップの終わりで `cd mobile && go build ./...` が通る状態を保つ。順番を飛ばさない。

1. **domain**（rules 2・pc rules 2）とそのテスト
2. **usecase**（rules 3）：port → Params・Result → Usecase → メソッド。テストと fake を同時に書く
3. **adapter/relay**・**adapter/keystore**（rules 5・6）
4. **wails**（rules 4・pc rules 4）：`dto.go` → サービス → `error.go` → `notifier.go`
5. **DI**：`main.go` に作る順で足し、サービスを登録する
6. `cd mobile && wails3 generate bindings -ts`
7. **画面**（rules 8・pc rules 10）：`queries/` → `screens/` → `routes/` → `__root.tsx` → `error-messages.ts`
8. `build/android/` を触ったときだけ：`cd mobile && wails3 task android:build`

## 4. 検証する

1. `task fmt` で整形する
2. `task check` と `cd mobile && go test ./...` を通す（`task check` はテストを動かさない）。lint で止まったら patterns.md の「6 lint で止まったとき」に従ってコードを直す。**設定を変えたり `//nolint`・`oxlint-disable` を足したりして黙らせない**
3. rules.md の「11 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の「エラーと終了値」 ⇔ rules 5.3 の表 ⇔ `client.go` の対応 ⇔ `error.go` ⇔ `error-messages.ts`
   - port のメソッド ⇔ fake ⇔ `adapter/relay` の実装 ⇔ `main.go`
   - 設計書の項目の名前 ⇔ 1通の型の `json` タグ（snake_case）
   - Java の `emitEvent` の名前 ⇔ Go の `app.Event.On` ⇔ 画面の `Events.On`
   - コードの名前 ⇔ naming.md の 2 章の行（新しい名前は行を足した）

## 5. 報告する

次の順で書く。

1. 何を作ったか（パターンと、足した操作・窓口・画面）
2. 変えたファイルの一覧（層の順）
3. 設計書から読んだ値（`op`・項目・上限・エラー）と、その節の名前
4. `task check` と `go test` の結果（出力の末尾）と、APK を作ったかどうか
5. ユーザーの承認を待っていること、決めきれずに残したこと
