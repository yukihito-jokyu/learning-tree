# mobile のパターンごとの手順

依頼をこのファイルの節に振り分け、その節の手順を上から順に行う。「rules 5.3」はこのスキルの [rules.md](rules.md)、「pc rules 4.1」は pc のルール [../../pc-implement/references/rules.md](../../pc-implement/references/rules.md) の節を指す。

---

## 1 PC への操作を足す（例：プロジェクトの一覧 `list_projects`）

1. 設計書の「スマホの操作を取り次ぐ」で、`op` の名前と、対応する PC の境界の要求と答えの項目を書き出す
2. **usecase**：`port.go` の `PCClient` に `ListProjects` を足し、`ListProjectsParams`・`ListProjectsResult` を書く（rules 3）
3. **usecase**：`<集約>.go` に `<集約>Usecase` とメソッドを書く。`DeviceStore.Load` → `PCClient.<操作>` の順で、`device.ErrUnauthorized` なら `DeviceStore.Delete` を呼ぶ
4. **usecase のテスト**：正常、未登録（`ErrNotPaired`）、`ErrUnauthorized` で鍵が消えること、`RejectedError` がそのまま返ること
5. **adapter/relay**：`<集約>.go` に `ListProjects` を書く。`listProjectsRequest`・`listProjectsResponse`（snake_case）を置き、`do` で送る（rules 5）
6. **wails**：`dto.go`・サービス・`error.go` を pc rules 4 と同じ形で足す
7. **DI**：`main.go` で作り、`app.RegisterService` する
8. `cd mobile && wails3 generate bindings -ts`
9. 画面から使うなら、5 節に進む

```go
// adapter/relay/project.go
type listProjectsResponse struct {
	Items []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"items"`
}

// ListProjects はプロジェクトの一覧を PC に頼む。
func (c *Client) ListProjects(ctx context.Context, d *device.Device, _ usecase.ListProjectsParams) (*usecase.ListProjectsResult, error) {
	var res listProjectsResponse
	if err := c.op(ctx, d, "list_projects", struct{}{}, &res); err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	out := &usecase.ListProjectsResult{Items: make([]usecase.ProjectSummary, 0, len(res.Items))}
	for _, item := range res.Items {
		out.Items = append(out.Items, usecase.ProjectSummary{ID: item.ID, Name: item.Name})
	}

	return out, nil
}
```

---

## 2 取り次ぎ役の窓口を足す（つなぐ・知らせの登録）

1. 設計書の窓口の節（「コードでスマホをつなぐ」など）で、経路・項目・上限・エラーを書き出す
2. エラーが rules 5.3 の表にないなら、表と `client.go` の対応と `error.go` に足す
3. **usecase**：`RelayClient` にメソッドを足す。つないだら `DeviceStore.Save` で保管する
4. **adapter/relay**：`<集約>.go` にメソッドと1通の型を書く
5. 1 節の 4〜9 と同じ

---

## 3 鍵の保管を初めて書く

1. rules 6 を読み、`adapter/keystore/keystore.go` に `DeviceStore` の実装を書く
2. 保管の JSON の型（`storedDevice`）は snake_case にする。tagliatelle の上書き（rules 5.2）がまだなら、先にユーザーの承認を得る
3. `SecureGet` の「無い」を `device.ErrNotPaired` に変える
4. `main.go` で `keystore.New()` を作って usecase に渡す

---

## 4 知らせ（FCM）を初めて受ける

1〜3 は #82、4・5 は #83 で作った（rules 7.2）。知らせの中身や押したときの行き先を変えるときは、4・5 を直して確かめる。

1. Gradle に Firebase の部品とプラグインを足す（承認を得た版で）
2. `build/android/app/src/main/java/` に、トークンと知らせを `WailsBridge.emitEvent` で送る Java を書く（トークンは `PushSetup`・`PushService`）
3. Go の `main.go` で `push_token` を受け、`DeviceUsecase.RegisterPush` を呼ぶ
4. 画面の `notifications.ts`（`main.tsx` で1回呼ぶ）で `push_received` を受け、対応するキーを `invalidateQueries` する。押したときの行き先は `MainActivity` が画面の住所（`#/queue?requestId=…`）で渡す
5. エミュレーターで、知らせが届き、画面が取り直し、押すとその依頼が開くことを確かめる。google_apis のイメージなら、`adb root` の後に `adb shell am broadcast -a com.google.android.c2dm.intent.RECEIVE -n tokyo.yukihi.learningtree/com.google.firebase.iid.FirebaseInstanceIdReceiver --es gcm.n.e 1 --es gcm.notification.title <題> --es gcm.notification.body <本文> --es kind done --es request_id <UUID> --es google.message_id <毎回違う値>` で、FCM を通さずに知らせを起こせる（#83 で確かめた）（エミュレーターでは消してから入れるので、エミュレーターの鍵は消える。Nix の環境にはエミュレーターが入っていない（flake.nix の includeEmulator = false）。人が決めた（2026-12-09、PR #239 の質問で答えた））

---

## 5 画面を足す

pc の patterns 9 と同じ手順で、部品だけをスマホのものにする（rules 8）。

1. pc rules 10.8 の表の「スマホアプリ（mobile）」の行でデザインのファイルを読み、配置・部品・モーダルか画面かを決める。項目と機能は設計書の ui.md から取る
2. 住所を naming.md 1.6 で決め（聞く）、`routes/<住所>/index.tsx` を作る
3. `screens/<画面>/<画面>-screen.tsx` に `XxxScreen` を書く。最上位の画面は題を左に置き、下の階層は Header を使う
4. `queries/<集約>.ts` に取得と変更を足す（bindings だけを呼ぶ）
5. 読み込み中・失敗・空・中身の4つの表示を書く
6. エラーの文を `error-messages.ts` に足す。PC が断ったときのコード（rules 4）は PC と同じ文にする
7. TabBar の項目を足すのは、設計書のスマホの画面の一覧で最上位の画面だけ（3〜5個）

---

## 6 lint で止まったとき

pc の patterns 10 の表に従う。mobile に固有のものは次のとおり。

| 指摘 | 直し方 |
|---|---|
| tagliatelle（`adapter/relay`・`adapter/keystore` の snake_case） | rules 5.2 の上書きを、ユーザーの承認を得て足す |
| typecheck（`application.Android` が見つからない） | `application.Mobile` を使う（rules 6） |
| depguard（usecase から `net/http`） | 通信は `adapter/relay` に置き、port で受ける |
