# mobile のルール

mobile（スマホアプリ。Wails v3 の Android。Go の中核と React の画面）のコードが守るルールである。

Go と画面の書き方の大部分は pc と同じなので、**pc のルール [../../pc-implement/references/rules.md](../../pc-implement/references/rules.md) を正本とし、このファイルには pc と違うところだけを書く**。「pc rules 2.1」は pc のルールの節を指す。同じ決まりを2か所に書かないのは、片方だけが直ってずれるのを防ぐためである。

- 例は、集約 `device`（このスマホのつなぎ込み）と、PC への操作 `list_projects`（プロジェクトの一覧）で示す
- 名前は pc の [naming.md](../../pc-implement/references/naming.md) で決める。操作を集約に振り分ける規則は naming.md 1.7
- 値（1通の項目・上限・エラーのコード）は、設計書 `docs/detailed/app/interfaces.md`（スマホの窓口）と `data.md`（`phone_storage`）が正である

---

## 1 構成と依存の向き

### 1.1 ディレクトリ

```
mobile/
  main.go                          起動と DI だけ
  internal/
    domain/<集約>/                  pc rules 2 と同じ形
    usecase/                       port.go・<集約>.go・<集約>_test.go・fake_test.go
    adapter/wails/                 <集約>.go（サービス）・dto.go・error.go・notifier.go
    adapter/relay/                 client.go・<集約>.go（取り次ぎ役への HTTPS）
    adapter/keystore/              keystore.go（端末の暗号化した保管）
  frontend/                        画面（6 章）
  build/android/                   Android の設定と Java（7 章）
```

- `infra/` は作らない。取り次ぎ役の住所は、APK を作るときに `main.go` の `var relayBase` に埋め込む（5.1。設計書）。環境変数は読まない
- pc rules 1.1 の `adapter/sqlite`・`infra/database`・`adapter/acp`・`command`・`youtube`・`keyring` は作らない。記録を持たないので `TxManager` も作らない
- 上の表にないフォルダを作らない（pc rules 1.1 と同じ）

### 1.2 依存の向きとコマンド

依存の向きは pc rules 1.2 と同じ。コマンドは次のとおり。

| 目的 | コマンド（リポジトリの直下で） |
|---|---|
| 検証一式（完了前に必須。lint だけで APK は作らない） | `task check` |
| Go のテスト | `cd mobile && go test ./...` |
| bindings を作り直す | `cd mobile && wails3 generate bindings -ts` |
| APK を作る（Android の SDK が要る。`nix develop` の中で） | 直下で `task build:android PUBLIC_HOST=<公開の住所>` |
| APK を署名する専用の鍵を作る（初回と、鍵をなくしたときだけ。鍵とキーチェーンのパスワードが無いと `task build:android` は止まり、開発用の鍵では作らない。人が決めた（2026-12-09、PR #245 の質問で答えた）） | 直下で `task keygen:android` |
| エミュレーターで動かす（エミュレーターでは消してから入れるので、エミュレーターの鍵は消える。Nix の環境にはエミュレーターが入っていない（flake.nix の includeEmulator = false）。人が決めた（2026-12-09、PR #239 の質問で答えた）） | `cd mobile && wails3 task android:run` |

---

## 2 domain

pc rules 2 と同じ。ただし pc rules 2.3 の「エラーの名前の3つの形」と 2.5 の revision は、PC の境界のための決まりなので使わない。スマホの集約は次の2種類だけにする。

| 種類 | 置き場所 | 中身 |
|---|---|---|
| このスマホの集約 | `domain/device/` | つなぎ込み（`device_id`・`device_token`・`push_token`）と、その検証 |
| PC への操作の結果 | 置かない | PC の記録は PC の domain が持つ。スマホは受け取った値を usecase の型で運ぶだけ |

`domain/device/errors.go` には、取り次ぎ役が返すエラーのうち、このスマホの状態に関わるものを置く。名前は、取り次ぎ役のコードを PascalCase にして `Err` を付けたもの（`UNAUTHORIZED` → `ErrUnauthorized`、`CODE_INVALID` → `ErrCodeInvalid`）。`ErrNotPaired` だけは、保管に鍵が無いときのもの

```go
package device

import "errors"

// スマホの集約のエラー。
var (
	ErrNotPaired    = errors.New("device: not paired")
	ErrUnauthorized = errors.New("device: unauthorized")
	ErrCodeInvalid  = errors.New("device: code invalid")
	ErrDeviceLimit  = errors.New("device: device limit")
)
```

`ErrUnauthorized` を受けたら、usecase は保管から鍵を消す（設計書の `phone_storage` の「削除の単位」）。

---

## 3 usecase

pc rules 3 と同じ。違うところは次のとおり。

- `TxManager` を使わない。書き込みは保管の1回だけなので、まとめる相手がない
- port は次の3つに決める。ほかの port を作らない

| port | 満たす adapter | メソッド |
|---|---|---|
| `DeviceStore` | `adapter/keystore` | `Load(ctx) (*device.Device, error)`・`Save(ctx, d)`・`Delete(ctx)` |
| `RelayClient` | `adapter/relay` | 取り次ぎ役の窓口ごとに1つ（`Pair`・`RegisterPush`） |
| `PCClient` | `adapter/relay` | PC への操作（`/api/op` の `op`）ごとに1つ（`ListProjects` など） |

- `PCClient` のメソッドの名前は、`op` の値を PascalCase にしたもの（`list_projects` → `ListProjects`）。引数と戻り値の型は `port.go` に `<操作>Params`・`<操作>Result` として置く。フィールドは文字列・数値・`time.Time` だけで、`json` タグを付けない
- 鍵は usecase が `DeviceStore.Load` で取り、`PCClient` のメソッドの第2引数（`*device.Device`）で渡す。画面には渡さない
- `PCClient` のメソッドが `device.ErrUnauthorized` を返したら、`DeviceStore.Delete` を呼んでからそのエラーを返す
  - `UnpairSelf`（op=unpair_self）は例外で、答えに依らず `DeviceStore.Delete` を呼ぶ。外せなくても端末の鍵を消すため（設計書「スマホとPCをつなぐ・外す」の4）。PC で外せたか（UNAUTHORIZED は外してあるものとする）は `UnpairDeviceOutput.PCUnpaired` で返す（作業役の案（人の確認待ち、#261））
- 作成の操作（`create_request`・`save_fix`）の `client_request_id` は、画面が UUID（v4）を作り、サービスと usecase は受け取ったまま送る。答えが分からなかった（RESULT_UNKNOWN）ときの送り直しで同じ値を送り、PC に同じ依頼を返させるため（usecase で毎回作ると、送り直しが別の依頼になる）。画面は、答え（成功か断り）が来るまで、中身を変えても同じ値で送り直し、答えが来たら作り直す。送りかけの値は、画面を離れても消えないよう画面の外に持つ（人が決めた（2026-12-10、PR #270 の質問で答えた））。画面の外に持つのはアプリを開いているあいだだけで、閉じた後の送り直しは別の依頼になりうる（人が決めた（2026-12-10、PR #270 の質問で答えた））
  - `save_fix` は例外で、PC は `client_request_id` を記録せず、内容の版（`expected_content_revision`）で二重の保存を防ぐ。送り直しは、前の保存で版が進んでいれば REVISION_CONFLICT で断られ、画面は中身を読み直す。値は上と同じ形で送る（人が決めた（2026-12-11、PR #278 の質問で答えた））

```go
// PCClient は取り次ぎ役を通して PC の中核に操作を送る。
type PCClient interface {
	ListProjects(ctx context.Context, d *device.Device, p ListProjectsParams) (*ListProjectsResult, error)
}

// ListProjectsParams は list_projects の入力。
type ListProjectsParams struct{}

// ListProjectsResult は list_projects の答え。
type ListProjectsResult struct {
	Items []ProjectSummary
}

// ProjectSummary は一覧の1件。
type ProjectSummary struct {
	ID   string
	Name string
}
```

---

## 4 adapter/wails

pc rules 4 と同じ。違うところは次のとおり。

- pc rules 3.6 の `usecase/errors.go`（`DescribeError`）は作らない。スマホは記録を持たず、返すコードは取り次ぎ役と PC が決めるため。代わりに `error.go` の `errorMappings` に、2 章の `device` のエラーと、5.3 の取り次ぎ役のエラーを並べる（下の形）
- PC の境界が断った操作（HTTP 409 の `rejected`）は、`*relay.RejectedError` ではなく usecase の `*RejectedError`（5.3）で受け、`AppError{Code: e.Code}` として PC のコードをそのまま画面に返す。画面の `error-messages.ts` には、PC と同じコードに PC と同じ文を書く。STATE_CONFLICT の detail の `current_state` は `AppError.CurrentState`（JSON は `currentState`）で画面へ渡し、画面は `errorCurrentState` で読む（人が決めた（2026-12-11、PR #278 の質問で答えた））
- スマホの中核から画面への知らせは、7.2 の `push_received` と `notify_changed`（#293）だけにする。PC の知らせ（`queue_changed` など）はスマホには届かない

```go
func toAppError(ctx context.Context, err error) error {
	if rejected, ok := errors.AsType[*usecase.RejectedError](err); ok {
		return &AppError{Code: rejected.Code, CurrentState: rejected.CurrentState}
	}

	for _, m := range errorMappings {
		if errors.Is(err, m.err) {
			return &AppError{Code: m.code}
		}
	}

	slog.ErrorContext(ctx, "unexpected error", "error", err)

	return &AppError{Code: "INTERNAL"}
}
```

---

## 5 adapter/relay（取り次ぎ役への HTTPS）

### 5.1 ファイルと形

- `client.go`：`Client` の struct と、共通の処理の2つ。`do`（1通を送り、答えを読み、5.3 の表でエラーに変える）と、`op`（`/api/op` に `op`・`payload`・`client_request_id` を包んで `do` を呼ぶ）
- `<集約>.go`：`PCClient` と `RelayClient` のメソッド。窓口ごとの1通の型（`<操作>Request`・`<操作>Response`）も同じファイルに置く
- `var _ usecase.PCClient = (*Client)(nil)` と `var _ usecase.RelayClient = (*Client)(nil)` で port を満たすことを確かめる
- `http.Client` と取り次ぎ役の住所はコンストラクタで受け取る。住所は `main.go` の `var relayBase string` から渡す。この値は、APK を作るときに `-ldflags "-X main.relayBase=https://<公開の住所>"` で埋め込む（設計書の決まり。住所を変えたら APK を作り直す）
- 初めて `adapter/relay` を書くときに、`mobile/Taskfile.yml` の Android のビルドに、この `-ldflags` を渡す設定を足す。住所の渡し方（Taskfile の変数の名前）は、足す前にユーザーに示して承認を得る
- #75 で、直下の `task build:android PUBLIC_HOST=<公開の住所>`（配備の命令の `--public-host` と同じ値）を `mobile/build/android/Taskfile.yml` の Go のビルドの `-ldflags` に渡す形にした。住所が無いか形が違えば APK を作らずに止まる（人が決めた（2026-12-09、PR #254 の質問で答えた））
- `relayBase` が空のまま動いたら、つなぐ前に `ErrRelayUnavailable` を返す
- 鍵は `Authorization: Bearer <device_token>` で送る
- 全ての要求に、取り決めの版を見出し `LT-Protocol: <版>`（今は1）で付ける。`do` の1か所で付ける（設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目。人が決めた（2026-12-10、PR #266 の質問で答えた））
- 1通の大きさの上限（`/api/pair` 1KiB、`/api/push` 4KiB、`/api/op` 1MiB）は定数にし、送る前に確かめる

### 5.2 JSON の名前

- 取り次ぎ役との1通の JSON の名前は、設計書どおり **snake_case**（`device_id`・`client_request_id`）にする
- `.golangci.yml` の tagliatelle は JSON を camelCase に決めているので、`internal/adapter/relay` だけを snake にする上書き（`tagliatelle.case.overrides` に `pkg: internal/adapter/relay`、`rules: { json: snake }`）が要る。**初めて `adapter/relay` を書くときに、この上書きを足すことをユーザーに示して承認を得る**。承認の前に `//nolint` で黙らせない

### 5.3 取り次ぎ役の答えとエラー

答えの HTTP の状態値を、次の表のとおりに Go のエラーに変える。表は設計書の「スマホの操作を取り次ぐ」「コードでスマホをつなぐ」「知らせの受け取りを登録する」の「エラーと終了値」から作った。

| 状態値と `code` | 返すもの | 置き場所 |
|---|---|---|
| 200 | 答えを `<操作>Response` に読み、`<操作>Result` に詰め替える | — |
| 400 `INVALID_INPUT` | `ErrInvalidInput` | `usecase/port.go` |
| 401 `UNAUTHORIZED` | `device.ErrUnauthorized` | domain |
| 409 `CODE_INVALID` | `device.ErrCodeInvalid` | domain |
| 409 `DEVICE_LIMIT` | `device.ErrDeviceLimit` | domain |
| 409（上の2つ以外。PC の境界が断った） | `&usecase.RejectedError{Code, Detail}` | `usecase/port.go` |
| 503 `PC_OFFLINE` | `ErrPCOffline` | `usecase/port.go` |
| 504 `RESULT_UNKNOWN` | `ErrResultUnknown` | `usecase/port.go` |
| 426 `APP_UPDATE_REQUIRED`（取り次ぎ役がこのアプリの取り決めの版を受けない。人が決めた（2026-12-10、PR #266 の質問で答えた）） | `ErrAppUpdateRequired` | `usecase/port.go` |
| 答えが JSON でない・つながらない | `ErrRelayUnavailable` | `usecase/port.go` |

- 通信の結果のエラーは、どの集約のルールでもないので `usecase/port.go` に置く（pc rules 3.1 の「usecase で独自のエラーを作らない」の例外は、この表のものだけ）
- `AppError` のコードは、`ErrInvalidInput` → `INVALID_INPUT` のように、表の `code` と同じ文字列にする。`ErrRelayUnavailable` は `RELAY_UNAVAILABLE`

```go
// RejectedError は PC の境界が操作を断ったことを表す。Code は PC の AppError のコード。
type RejectedError struct {
	Code         string
	Detail       string
	CurrentState string
}

func (e *RejectedError) Error() string { return "pc rejected: " + e.Code }
```

---

## 6 adapter/keystore（端末の暗号化した保管）

- 保管は Wails の `application.Mobile.SecureSet`・`SecureGet`・`SecureDelete` を使う。`application.Android` は Android でしかビルドできず lint（Linux）で止まるので使わない。鍵のための Java は書かない
- 名前は `learning-tree.device` の1つだけにし、`device_id`・`device_token`・`push_token` を1つの JSON にして置く（設計書の `phone_storage`）。この JSON の名前も snake_case で、5.2 と同じ上書きを `internal/adapter/keystore` にも足す
- `SecureGet` が「無い」を返したら `device.ErrNotPaired` を返す
- PC の上（`wails3 dev`）では保管が使えず `application.ErrSecureStorageUnsupported` が返る。包んで返し、画面は「この端末では保管が使えません」の文を出す（`error-messages.ts` の `INTERNAL` の文でよい）

---

## 7 Android（`build/android/`）

### 7.1 触ってよいところ

- `build/android/` の中身は Wails が作ったもの。触ってよいのは、`app/build.gradle`（`applicationId`・`minSdk`・依存）、`app/src/main/res/mipmap-*/`（アイコン）、知らせの受け取り（7.2）だけ
- 署名の設定も触ってよい：`app/build.gradle` の `signingConfigs` と release の `signingConfig`（鍵が無いときは開発用の鍵に戻さない）と、`Taskfile.yml` の release の説明の文（人が決めた（2026-12-09、PR #245 の質問で答えた））
- アイコンは `web/ui/src/icons/app-icon.svg` から書き出す（`mobile/AGENTS.md` の「アイコン」）
- アプリの表示名も触ってよい：`app/src/main/res/values/strings.xml` の `app_name` は「学習ツリー」（#295）。Wails の雛形は `config.yml` の `productName` から作らず「Wails App」と決め打ちなので、Wails を上げて `build/android/` を作り直したら、`app_name` が「学習ツリー」のままかを確かめる

### 7.2 知らせの受け取り（FCM）

FCM は Wails にないので、Java で受ける。Wails v3.1.0 のコードで確かめたことと、まだ確かめていないことを分けて書く。

確かめたこと：

- Java の `WailsBridge.emitEvent(name, json)` は、Go の `app.Event.Emit(name, data)` に届く（`data` は JSON を `map[string]any` にしたもの）。Go は `app.Event.On(name, func(e *application.CustomEvent) {…})` で、画面は `Events.On(name, …)` で受けられる
- 名前は `push_token`（FCM のトークンが決まった・変わった。中身 `{"token": "…"}`）と `push_received`（知らせが届いた。中身は設計書の「知らせを送る」の項目）にする。どちらも設計書にない名前なので naming.md に行を足す（`push_token` は 2.28）

#82 で作ったこと（作業役の案（人の確認待ち、#82）。部品を足すことだけは人が決めた（2026-12-12、#82 の質問で答えた））：

- `MainActivity.onCreate` が `PushSetup.start(this, bridge)` を呼び、`PushSetup` が `WailsBridge` を持つ。`onDestroy` で `PushSetup.stop` を呼んで離す。`PushService`（`FirebaseMessagingService`）の `onNewToken` は `PushSetup.deliverToken` で渡し、アプリが開いていなければ捨てる（次の起動の `getToken` で渡る）。Wails を上げたときに確かめる行は、下の #83 の最後の箇条
- Firebase の部品は firebase-bom 35.2.0（firebase-messaging 26.0.2）と google-services のプラグイン 4.6.0（どちらも 2026-11-11 の公開。Firebase Android のリリースノートと Google Maven の POM の Last-Modified）。上げるときも、公開から7日以上たった版を根拠を示して選ぶ
- `google-services.json` は `build/android/app/` に手元だけに置き、リポジトリに入れない（`mobile/.gitignore`）。無ければ `task build:android` が作り方（`firebase apps:sdkconfig`）を示して止まる。人が決めた（2026-12-12、#82 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/82#issuecomment-7648354998 ）

#83 で作ったこと（作業役の案（人の確認待ち、#83））：

- 届いた知らせ（設計書 ops の IF004：`notification.title`・`body`、`data.kind`・`data.request_id`）は、#317 からはアプリが裏・閉じているときもアプリが出す（下の #317）。`AndroidManifest.xml` の `com.google.firebase.messaging.default_notification_channel_id` を `creation_high`（#297 で `creation` から替えた）にして、取り次ぎ役が `channel_id` を送らなくても、FCM の部品が出す知らせ（#317 の前の版）をチャンネル `creation_high` に出す
- `PushService.onMessageReceived` が呼ばれる（#317 からは裏・閉じているときも）。同じ題・本文の知らせをチャンネル `creation_high` に出し（依頼ごとに1つ。ID は `request_id` から作る）、`PushSetup.deliverReceived` で `push_received`（`{"kind", "title", "request_id"}`。`title` は依頼の題＝知らせの本文）を渡す。1回の `emitEvent` で Go と画面の両方に届く。Go は受けない（することが無い）
- 知らせを押すと、`data` のキー（`request_id`・`kind`）が `MainActivity` の intent の extras で来る。`PushSetup.openedFragment` が UUID の形だけを受け（`MainActivity` は exported なので、ほかのアプリも extras を付けて開ける）、1回読んだら消す。保存した状態からの作り直しと、最近のアプリからの起動では読まない
- 開くのは画面の住所で、`PushSetup.openedFragment` が `kind` で決める。失敗は `/queue?requestId=<id>`（hash の履歴なので `#/queue?requestId=<id>`）、完了は `/queue`。冷えた起動は `loadApplication` が最初からその住所を読む。開いている間は `onNewIntent` が `location.hash` を変え、`push_received` も渡す（画面が無い間に届いた知らせは画面に渡っていないので、キューを取り直させる）。処理が止められた後に押したときは、作り直した画面を読み込んでいる間に `onNewIntent` が来るので、その住所で読み直す（`pageLoaded`）
- 押した後の行き先：失敗の知らせはキューでその依頼の枠を開き、完了の知らせはキューの画面を開く（完了した依頼はキューに出さないので、枠は開かない）。人が決めた（2026-12-12、#83 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/83#issuecomment-7649355369 ）
- 押したことを画面へ渡す名前は足していない。住所で渡すので、画面の受け手が出来る前の知らせが失われない
- 冷えた起動で依頼の枠から始まったときは、画面が起動の1回だけ、枠の下にキューの一覧（`/queue`）を積む（`screens/queue/queue-history.ts`）。Android の戻るで枠が閉じて一覧に戻り、もう1回でアプリが閉じる。WebView は、ページが人の操作なしに積んだ項目を `canGoBack` で数えないので、`onBackPressed` は `canGoBack` が偽でも前の項目があれば `history.back()` を画面で動かす（#298。作業役の案（人の確認待ち、#298））
- `MainActivity` は Wails が作るファイルなので、Wails を上げたら、`onCreate` の `loadApplication(PushSetup.openedFragment(…))`・`PushSetup.start`、`onPageFinished` の `pageLoaded = true`、`onNewIntent`、`onBackPressed` の `history.back()` の枝、`onResume` の `PushSetup.deliverState`、`addJavascriptInterface` の `PushSettingsBridge`、`onDestroy` の `PushSetup.stop` が残っているかを確かめる

#293 で作ったこと（スイッチの値の置き場所・オフの送り方・状態の決め方・設定を開くボタンは人が決めた（2026-12-12、#293 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/293#issuecomment-7649841986 ）。ほかは作業役の案（人の確認待ち、#293））：

- `PushSetup.deliverState` が `push_state`（`{"permitted": 真偽値, "token_failed": 真偽値}`）を渡す。`permitted` は `NotificationManagerCompat.areNotificationsEnabled`（Android 13 以上の実行時の許可と、アプリの知らせを全部切ったときの両方）が真で、チャンネル `creation_high` の重要度が `IMPORTANCE_NONE` でないこと。`token_failed` は、この起動で `getToken` が失敗したか（Google Play の開発者サービスが無いなど）
- 渡すのは `MainActivity.onResume`（許可の問いを閉じたときも、Android の設定から戻ったときも通る）と、`getToken` が終わったとき。Go は adapter/wails の `PushStateListener` で受け、`DeviceUsecase.UpdatePushState` がメモリに最後の値を持つ（端末には置かない）
- スイッチ「できたら知らせる」の値は phone_storage の `notify_enabled`（保管の JSON の同じ名前。無ければオン）。keystore の `Delete` は、オフのときだけ `notify_enabled` を残す。保管の `push_token` は「今のスイッチの値で置けたトークン」で、`DeviceUsecase.UpdateNotify` は切り替えたら空にしてから送る。送れなければ空のままなので、次の起動で `RegisterPush` が送り直す
- 知らせの状態は domain の `device.JudgeNotify` が決め、`DeviceService.GetNotify`・`UpdateNotify` が `{enabled, state, reason}` で画面に返す
- 中核は `push_state` と `push_token` を受け終えたら、画面へ `notify_changed`（中身なし）を送り、画面は `notifications.ts` で区画を取り直す。Java の `push_state` は画面にも届くが、中核が受け終える前に取り直すと古い値を読むので、画面は `push_state` を受けない
- 画面から Android の知らせの設定を開くのは、`MainActivity` が page に置く `window.learningTreePush.openNotificationSettings()`（`PushSettingsBridge`）。Go から Java は呼べないので、画面から直に呼ぶ。Android の外では無いので、画面はボタンを出さない

#297 で作ったこと（開いている間も止めている間も同じチャンネルで画面の上に出すこと、取り次ぎ役に `notification_priority` を足さないことは人が決めた（2026-12-12、https://github.com/yukihito-jokyu/learning-tree/issues/297#issuecomment-7651162054 ）。チャンネルの移し方は作業役の案（人の確認待ち、#297））：

- 知らせのチャンネルは `creation_high`（`IMPORTANCE_HIGH`。画面の上に出る）。Android はアプリからチャンネルの重要度を上げさせず、消した ID を作り直すと前の設定のまま戻るので、前の `creation`（`IMPORTANCE_DEFAULT`）は ID を替えて消した。チャンネルの重要度を変えるときも、同じように新しい ID にする
- `PushSetup.createChannel` は、`creation` があれば消し、`creation_high` を `IMPORTANCE_HIGH` で作る。`creation` を切っていたら、続けて同じ ID を `IMPORTANCE_NONE` で作って下げる。初めから `IMPORTANCE_NONE` で作ると、Android はそれを元の重要度として覚え、設定で入れ直したときに `IMPORTANCE_LOW` になる
- `PushService.onCreate` でもチャンネルを作る。上書きで入れた後、アプリを開く前に届いた知らせも `creation_high` に出る（無いと Android の「その他」のチャンネルに出る）
- Android 7.x（チャンネルが無い）向けに、`PushService.show` は `setPriority(PRIORITY_HIGH)` と `setDefaults(DEFAULT_ALL)` を付ける。裏・止めている間の知らせは Android が出すので、7.x では画面の上に出ない（#317 からはアプリが出すので、7.x でも出る見込み。受け入れることは人が決めた（2026-12-13、#317 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/317#issuecomment-7664725444 ）。7.x の端末では確かめていない）


#317 で作ったこと（束を押したらキューの一覧を開くことは issue のやりたいこと。束を押したら中の知らせを全部消すことは人が決めた（2026-12-13、#317 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/317#issuecomment-7664725444 ）。ほかは作業役の案（人の確認待ち、#317））：

- 知らせが2件以上たまると、Android はグループの無い知らせを自分で束（`ranker_group`）にまとめ、その束を押すとアプリを行き先なしで起動する（extras の無い `MAIN`・`LAUNCHER`）。アプリが出す知らせはすべて `PushSetup.GROUP_CREATION`（`creation`）のグループに入れ、`PushService.summary` の要約（タグ `creation_summary`、ID 0）を一緒に出し直す。Android は、グループが1件のときは要約を見せず、最後の1件が消えると要約も消す
- FCM の部品は、アプリが裏・閉じているときの知らせ（notification message）を自分で出し、グループを付けられない（FCM の `AndroidNotification` にもグループの項目は無い）。`PushService.handleIntent` が、知らせの印（`gcm.n.e`。古い接頭辞は `gcm.notification.`）を外して data の1通として `onMessageReceived` に渡し、アプリが出す。題と本文（`gcm.n.title`・`gcm.n.body`、無ければ古い接頭辞）は data のキー `notification_title`・`notification_body` に移す（`gcm.` で始まるキーは `RemoteMessage.getData` に入らない）。重なりの検査と Google Play 開発者サービスへの受け取りの返事は部品の `handleIntent` が行う。印のキーは firebase-messaging 26.0.2 の `NotificationParams.isNotification` で確かめたもので、公開の API ではない。Firebase を上げたら、裏・止めている間に2件ためて束を押し、キューが開くことを確かめる
- Android 10 以降は、部品が既定で Google Play 開発者サービスに知らせを代わりに出させる（manifest に何も書かないと有効。`ProxyNotificationInitializer`）。代わりに出た知らせは `handleIntent` を通らず Android の束に戻るので、`PushSetup.start` が起動のたびに `setNotificationDelegationEnabled(false)` を呼ぶ（設定は端末に残るので、前に有効だった端末も起動で切れる）
- 要約の intent は action `PushSetup.ACTION_OPEN_QUEUE`（`tokyo.yukihi.learningtree.OPEN_QUEUE`）を持ち、`openedFragment` は `#/queue` を返す（完了と失敗が混ざっていても一覧）。PendingIntent は extras で区別されないので、action で1件ごとの intent と分ける。1件ごとと同じく、1回読んだら消し、保存した状態からの作り直しと最近のアプリからの起動では読まない。開いている間に押したときも `push_received` を渡す
- 要約は `setAutoCancel(true)` で、押すと束の知らせは全部消える。`setGroupAlertBehavior(GROUP_ALERT_CHILDREN)` で、要約を出し直しても音と画面の上の表示は新しい1件だけが出す。要約の題は `push_summary_title`（「作成の結果」）

Go の側は、`main.go` で `app.Event.On("push_token", …)` を受けて adapter/wails の `PushTokenListener.Handle` に渡し、`DeviceUsecase.RegisterPush` を呼ぶ（adapter/wails は Wails の `application` を import しない。Linux のテストが gtk4 を求めて組めないため）。トークンが保管の `push_token` と同じなら送らない。名前は naming.md の 2.28。

---

## 8 画面（`frontend/`）

pc rules 10 と同じ。違うところは次のとおり。

- 部品はスマホのものを使う：画面の切り替えは TabBar（3〜5個）、下の階層の上部は Header、操作の一覧は BottomSheet。NavItem・Menu・Tooltip・Table は使わない
- 押せるものは高さと幅を 44px 以上にする（晴天の touch-min。部品が満たすので、画面では部品をそのまま使う）
- 中核の知らせ（`push_received`）は `notifications.ts` の `subscribeNotifications` で受け、作成キューのキー（`requestKeys.all`）を `invalidateQueries` する。`main.tsx` で `queryClient` を作った直後に1回だけ呼び、`useEffect` を使わない（pc rules 10.3 と同じ。#83 で `routes/__root.tsx` から改めた。作業役の案（人の確認待ち、#83））
- 明暗は端末の設定（`prefers-color-scheme`）だけに従い、設定の項目も保存も持たない（人が決めた（2026-12-07、PR #209））。`main.tsx` で `@learning-tree/ui/lib/system-theme` の `watchSystemTheme()` を1回呼び、開いている間に端末の明暗が変わっても追う。最初の描画の前は、`index.html` の `<head>` の script で同じ値を当てる（Wails のスマホの画面には CSP が無いので、インラインでよい）
- 初めて使うときの用意は pc rules 10.6 と同じ（`pc/frontend` を `mobile/frontend` に読み替える。部品の版も同じ）

---

## 9 テスト

pc rules 9 と同じ。fake は `fakeDeviceStore`・`fakeRelayClient`・`fakePCClient` を `fake_test.go` に置き、`err` のフィールドで全メソッドがそのエラーを返せるようにする。`client_request_id` は入力で渡す（rules 3）。

ケースに、`device.ErrUnauthorized` のときに `DeviceStore.Delete` が呼ばれたこと、を必ず入れる。

---

## 10 lint の設定と部品

pc rules 11 と同じ。mobile で入れてよい外の Go の部品は Wails だけ。足すときは gomodguard の許可に足し、ユーザーの承認を得る。

---

## 11 完了前チェックリスト

1. `task check` と `cd mobile && go test ./...` が通る
2. port にメソッドを足したら、`fake_test.go` の fake と、`adapter/relay` か `adapter/keystore` の実装と、`main.go` の配線にも足した
3. 取り次ぎ役のエラーを足したら、5.3 の表、`error.go` の `errorMappings`、画面の `error-messages.ts` の3か所に足した
4. PC への操作を足したら、`op` の名前・項目・上限を設計書の「スマホの操作を取り次ぐ」と突き合わせた
5. 1通の JSON は snake_case、画面への JSON は camelCase になっている
6. `build/android/` を触ったら、直下の `task build:android` で APK ができることを確かめた（できない環境なら、未確認と報告する）
