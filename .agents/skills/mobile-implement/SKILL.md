---
name: mobile-implement
description: スマホアプリ（mobile/。Wails v3 の Android。Go の中核と React の画面）を触るときに読む葉のスキル。lt-mode の手順書（feature・bug-fix・refactoring など）から読む。PC への操作の取り次ぎ（プロジェクト・動画・作成キューなどの一覧や依頼）、取り次ぎ役の窓口（コードでつなぐ・知らせの登録）、端末の鍵の保管、FCM の知らせの受け取り、スマホの画面の追加を扱う。pc のルールを正本として違うところだけを足す。
---

# mobile の実装手順

進め方（振り分け・任せる範囲・PR）は [lt-mode](../lt-mode/SKILL.md) に従う。このスキルは mobile の決まり・作る順・確かめ方だけを書く。次の文書と一緒に使う。

- [references/rules.md](references/rules.md)：mobile が pc と違うところのルールの全文。番号（「rules 5.3」など）で参照する
- [references/patterns.md](references/patterns.md)：パターンごとの手順と、その場面のコード例
- [../pc-implement/references/naming.md](../pc-implement/references/naming.md)：名前の決め方と対応表（5つのスキルで共通）
- [../pc-implement/references/rules.md](../pc-implement/references/rules.md)：Go と画面の書き方の正本（「pc rules 4.1」など）。mobile の rules.md に書いていないことは、ここに従う

値（1通の項目・上限・エラーのコード・保管の中身）は、設計書 `docs/detailed/app/` の `interfaces.md`（スマホの窓口）と `data.md`（`phone_storage`）が正である。

## 当てはまる原則

- **境界で守る**：取り次ぎ役の答えとエラーは `adapter/relay` で読み解いて port の型にし、usecase と画面に生の JSON を渡さない
- **型で守る**：1通の型と保管の中身を型で決め、snake_case の名前は `adapter/relay`・`adapter/keystore` の中だけに閉じる
- **中身ではなく振る舞いをテストする**：usecase は手書きの fake で、画面から見える結果とエラーのコードを表で確かめる
- **動くことを実物で示す**：画面や `build/android/` を触ったら APK を作り、端末かエミュレーターで操作して確かめる

## 1. 依頼をパターンに振り分ける

依頼を読んで、patterns.md のどの節に当たるかを決める。複数に当たるなら、上から順に全部やる。

| 依頼に含まれること | patterns.md |
|---|---|
| PC への操作（`/api/op` の `op`） | 1 |
| 取り次ぎ役の窓口（`/api/pair`・`/api/push`） | 2 |
| 鍵の保管 | 3 |
| 知らせ（FCM）の受け取り | 4 |
| 画面 | 5 |

次の場面は、聞いて待たずに右のとおり決めて作り、案・理由・根拠を PR のトレードオフに書く（PR の確認を承認として扱う）。references の「ユーザーに示して承認を得る」も同じに読む。ただし外の部品を足すこと（gomodguard の許可・Firebase の部品）は AGENTS.md が先の承認を求めるので、作らずに案と根拠を PR に書いて人を待つ。

| 場面 | 決め方 |
|---|---|
| `adapter/relay`・`adapter/keystore` を初めて書く（rules 5.2） | rules 5.2 の tagliatelle の上書きをそのとおり足す |
| FCM を初めて入れる（rules 7.2 の「まだ確かめていないこと」） | Wails v3 と Firebase の公式の資料で確かめ、根拠の URL を書く |
| `op` の名前・項目が設計書にない | 既定値が無いので筋のよい案を選び、PC・取り次ぎ役の側も同じ名前にする |
| naming.md の規則で作れない名前（画面の住所、集約が決まらない `op` など） | 既定値が無いので naming.md に沿う筋のよい案を選ぶ |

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

1. `task fmt` で整形し、`task check` と `cd mobile && go test ./...` を通す（`task check` はテストを動かさない）。lint で止まったら patterns.md の「6 lint で止まったとき」に従ってコードを直す。**設定を変えたり `//nolint`・`oxlint-disable` を足したりして黙らせない**
2. rules.md の「11 完了前チェックリスト」を1つずつ確かめる。特に、次の組はそれぞれ両側を開いて突き合わせる
   - 設計書の「エラーと終了値」 ⇔ rules 5.3 の表 ⇔ `client.go` の対応 ⇔ `error.go` ⇔ `error-messages.ts`
   - port のメソッド ⇔ fake ⇔ `adapter/relay` の実装 ⇔ `main.go`
   - 設計書の項目の名前 ⇔ 1通の型の `json` タグ（snake_case）
   - Java の `emitEvent` の名前 ⇔ Go の `app.Event.On` ⇔ 画面の `Events.On`
   - コードの名前 ⇔ naming.md の 2 章の行（新しい名前は行を足した）

## 5. 報告する

[lt-mode/worker.md](../lt-mode/worker.md) の報告の形で書く。「確かめたこと」に `task check` と `go test` の出力の末尾と APK を作ったかどうかを、「選んだことと理由」に設計書から読んだ値（`op`・項目・上限・エラー）とその節の名前を入れる。
