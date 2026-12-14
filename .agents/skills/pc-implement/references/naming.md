# 名前の決め方と対応表

学習ツリーのコードに出る名前（集約・メソッド・画面の住所・1通・知らせ・エラーのコード）の正本である。pc・mobile・relay・web/ui・web/public の5つのスキルが、このファイルに従う。

## 0 使い方

1. 名前が要ったら、まず 2 章の表を見る。行があれば、その名前を使う
2. 行がなければ、1 章の規則で名前を作り、2 章の表に行を足す
3. 規則で作れない名前（1 章で「聞く」と書いたもの）は、案を示してユーザーに選択式で聞き、決まってから行を足す。聞けない状況なら作らずに止める
4. 行は実装のときに足す。足した行は消したり変えたりしない（変えるときはユーザーに聞く）

---

## 1 規則

### 1.1 設計書にある名前

設計書（`docs/detailed/`）に英語で書いてある名前は、変えずにそのまま使う。

| 種類 | 設計書の場所 | 例 |
|---|---|---|
| 表・列 | `data.md` の表の節 | `projects`・`created_at` |
| 状態 | `common.md` の状態の定義 | `waiting`・`running` |
| スマホの操作 | `interfaces.md` の「スマホの操作を取り次ぐ」の `op` | `list_projects` |
| 1通の `type`・項目 | `interfaces.md` の各窓口の「要求の項目」 | `hello`・`pc_id` |
| 中核から画面への知らせ | `interfaces.md` の「中核から画面への知らせ」の `event` | `queue_changed` |
| エラーのコード | `interfaces.md` の各窓口の「エラーと終了値」 | `INVALID_INPUT`・`PC_OFFLINE` |

### 1.2 集約

- 集約名は、その集約の表の名前の単数形にする（`projects` → `project`、`request_logs` → `request_log`、`queue_control` はそのまま）
- 表を持たない集約（mobile の `device` など）は、聞く
- 集約名から、ほかの名前を次のように作る

| 使う場所 | 形 | `request_log` の例 |
|---|---|---|
| Go のパッケージ | 小文字をつなげる | `requestlog` |
| Go の型 | PascalCase | `RequestLog` |
| usecase・サービス・repository | `<型>Usecase`・`<型>Service`・`<型>Repository` | `RequestLogUsecase` |
| Go のファイル・TypeScript のファイル | snake_case（Go）・kebab-case（TS） | `request_log.go`・`request-log.ts` |
| 画面のキー（TanStack Query） | kebab-case | `["request-log", …]` |

### 1.3 メソッドの動詞

設計書の機能の動詞を、次の表で英語にする。表にない動詞は、聞いて表に足す。

| 設計書の動詞 | 英語 | 例 |
|---|---|---|
| 作る | `Create` | `CreateProject` |
| 取る（1件） | `Get` | `GetProject` |
| 一覧を取る・読み取る | `List` | `ListProjects` |
| 名前・題を変える | `Rename` | `RenameVideo` |
| 直す・保存する（中身を書き換える） | `Update` | `UpdateTemplate` |
| 下書きを保存する（検査をせずに中身を書き換える） | `UpdateDraft` | `UpdateDraftTemplate` |
| 削除する | `Delete` | `DeleteVideo` |
| 削除の前に数える（削除の境界の confirm=false） | `PreviewDelete` | `PreviewDeleteProject` |
| 元に戻す | `Restore` | `RestoreVideo` |
| 複製する | `Duplicate` | `DuplicateTemplate` |
| 並べ替える | `Reorder` | `ReorderRequests` |
| 取り消す | `Cancel` | `CancelRequest` |
| もう一度試す | `Retry` | `RetryRequest` |
| 止める | `Pause` | `PauseQueue` |
| 再開する | `Resume` | `ResumeQueue` |
| 書き出す | `Export` | `ExportVideo` |
| 付け替える | `Reparent` | `ReparentVideo` |
| 公開する・反映する | `Publish` | `PublishProject` |
| 公開をやめる | `Unpublish` | `UnpublishProject` |
| （YouTube に）上げる | `Upload` | `UploadVideo` |
| （スマホを）つなぐ | `Pair` | `PairDevice` |
| （スマホを）外す | `Unpair` | `UnpairDevice` |
| 送る | `Send` | `SendPrompt` |
| 登録する | `Register` | `RegisterPush` |
| 答える | `Respond` | `RespondPermission` |
| 接続し直す・つなぎ直す | `Reconnect` | `ReconnectAgentConnection` |
| （作成の）AIを変える。人が決めた（2026-12-07、PR #168） | `SwitchAgent` | `SwitchAgentRequest` |
| （声の画面の値を）読む。設計書の境界の名前が `VoiceService.Page` と決めている | `Page` | `VoiceService.Page` |
| （使うエンジンと既定の声を）保存する。設計書の境界の名前が `VoiceService.Save` と決めている | `Save` | `SaveVoice` |
| （文を）試しに読む。設計書の境界の名前が `VoiceService.Try` と決めている | `Try` | `VoiceService.Try` |
| （PCの性能を）調べる | `Inspect` | `VoiceUsecase.Inspect` |
| （録音を）確かめる。設計書の境界の名前が `VoiceService.CheckRecording` と決めている | `CheckRecording` | `VoiceService.CheckRecording` |
| （作成のAIの道具の呼出しに）答える。人が決めた（2026-12-07、PR #179） | `Call` | `AppToolUsecase.Call` |
| （声を）登録する。設計書の境界の名前が `VoiceService.Add` と決めている | `Add` | `VoiceService.Add` |
| （起動時に）片付ける。人が決めた（2026-12-07、PR #182） | `Recover` | `VoiceUsecase.Recover` |
| （プロジェクトを）開く（開いたことを記録する）。人が決めた（2026-12-07、PR #197） | `Open` | `ProjectUsecase.Open` |
| （YouTube のアカウントを）つなぐ。スマホの `Pair` と分けた。人が決めた（2026-12-09、PR #240 の質問で答えた） | `Connect` | `YouTubeAccountUsecase.Connect` |
| （YouTube のアカウントを）外す。スマホの `Unpair` と分けた。人が決めた（2026-12-09、PR #240 の質問で答えた） | `Disconnect` | `YouTubeAccountUsecase.Disconnect` |
| （取り次ぎ役と画面を）配備する。人が決めた（2026-12-09、PR #241 の質問で答えた） | `Deploy` | `RelayCredentialUsecase.Deploy` |
| （OAuth クライアントの JSON を）選んで置く。設計書の「クライアントのJSONを設定の画面で選ぶ」。人が決めた（2026-12-09、PR #240 の質問で答えた） | `SaveClient` | `YouTubeAccountUsecase.SaveClient` |

- usecase とサービスのメソッドは、動詞だけにする（`ProjectUsecase.Create`）。型の名前は `<動詞><集約>Input`・`<動詞><集約>Request`（`CreateProjectInput`）。一覧の1件と項目が違う作る・直すの応答は `<動詞><集約>Response`（`CreateProjectResponse`。pc rules 4.2）
- 一覧の動詞と型は、`List` と `<集約>ListOutput`（`ProjectListOutput`）

### 1.4 エラーのコード

PC の画面とスマホに返すコードは、設計書の判断「PCアプリの画面とPCの中核の間の境界…」の（3）で決める。

| 設計書のコード | 返すコード | 例 |
|---|---|---|
| `INVALID_INPUT`（`field` が `<項目>`） | `<集約名の大文字>_INVALID_<項目の大文字のスネークケース>` | `name` → `PROJECT_INVALID_NAME` |
| `NOT_FOUND` | `<集約名の大文字>_NOT_FOUND` | `REQUEST_LOG_NOT_FOUND` |
| 上の2つ以外（`SAVE_FAILED`・`FOLDER_FAILED`・`STATE_CONFLICT`・`REVISION_CONFLICT` など） | そのまま | `STATE_CONFLICT` |

- domain のエラーの名前は `ErrInvalid<項目の PascalCase>`・`ErrNotFound`・`ErrInvalidTransition` の3つの形だけ（pc rules 2.3）。名前からコードが1つに決まる
- 取り次ぎ役の窓口（`/api/`・`/pc/`・`/pub/`）のコードは、設計書のまま使う（`INVALID_INPUT`・`PC_OFFLINE` など）

### 1.5 知らせ

- 中核から画面への知らせの名前は、設計書の6つ（`queue_changed`・`map_changed`・`connection_changed`・`publication_changed`・`notice`・`device_paired`。6つ目は人が決めた（2026-12-09、PR #254 の質問で答えた））だけを使う。足すときは、先に設計書を直すかをユーザーに聞く
- #261 で、7つ目の `device_unpaired`（スマホが自分を外し、PC の devices で外した）を設計書に足した（人が決めた（2026-12-12、#261 の質問で答えた））
- Go のメソッドの名前は、知らせの名前の PascalCase（`QueueChanged`）。定数は `event` + PascalCase（`eventQueueChanged`）
- 中身（`data`）の項目の名前は、設計書どおり snake_case（`project_id`）

### 1.6 画面の住所とフォルダ（聞く）

住所は機械的に作れないので、聞いて決める。案は次の形で作る。

- 住所は英語の kebab-case。一覧は複数形（`/projects`）、1件は複数形の下に ID（`/projects/$projectId`）
- `screens/` のフォルダは、一覧は複数形（`screens/projects/`）、1件は単数形（`screens/project/`）
- routes の ID の名前は `$<集約名の camelCase>Id`（`$projectId`）

### 1.7 スマホの操作の振り分け

- `op` の名前（1.1）から、目的語の単数形を集約名にし、その集約の usecase とサービスに入れる（`list_projects` → `project`、`create_request` → `request`）
- 目的語から集約が決まらない `op`（`unpair_self` など）は、聞く

---

## 2 対応表

行は実装のときに足す（0 章）。

### 2.1 集約

| 設計書の名前 | 表 | 集約名 | アプリ |
|---|---|---|---|
| アプリの設定 | `app_settings` | `app_setting` | pc |
| プロジェクト | `projects` | `project` | pc |
| 後で消すフォルダ | `folder_deletions` | `folder_deletion` | pc |
| テンプレート | `templates` | `template` | pc |
| 動画 | `videos` | `video` | pc |
| 作成の依頼 | `requests` | `request` | pc |
| 作成のAIとのつながり（状態「PCアプリから外へのつながりの状態」のうち Claude Code と Codex の2つ） | なし（中核のメモリの状態で保存しない） | `agent_connection` | pc |
| 依頼のログ | `request_logs` | `request_log` | pc |
| 作成キューの運転と実行枠 | `queue_control` | `queue_control` | pc |
| 作成キューの処理役（設計書の「処理役は1つだけ」。rules.md 3.7 の `QueueWorker`） | なし（中核のメモリの状態で保存しない） | `queue_worker` | pc |
| 30日後の掃除（rules.md 3.7 の `cleanup.go` の `Cleanup`。コンストラクタは `NewCleanup`） | なし（videos の削除のまとまりを消す処理で、自分の表を持たない） | `cleanup` | pc |
| 声の画面の声の選び方（使うエンジンと既定の声。保存は `app_settings` の `default_voice` と `voicevox_url`） | なし（`app_settings` の2行に分けて持つ） | `voice` | pc |
| 声の登録（voice/data.md の `voice_registrations`） | `voice_registrations` | `voice_registration` | pc |
| PCアプリで再生した範囲 | `watched_ranges` | `watched_range` | pc |
| YouTube のアカウント（設計書の os_credentials の `youtube_client` と `youtube`。人が決めた（2026-12-09、PR #240 の質問で答えた）） | なし（OS の資格情報の保管に置く） | `youtube_account` | pc |
| 取り次ぎ役への接続の資格情報（設計書の os_credentials の `relay` と `relay_next`。人が決めた（2026-12-09、PR #241 の質問で答えた）） | なし（OS の資格情報の保管に置く） | `relay_credential` | pc |
| 取り次ぎ役が作ったつなぎ込みのコード（設計書の「つなぎ込みのコードを作る」の issued。コードと期限は取り次ぎ役の表 relay_pairing_codes が持ち、PC は示すために受けるだけ。人が決めた（2026-12-09、PR #251 の質問で答えた）） | なし（PC は保存しない） | `pairing_code` | pc |
| つないだスマホ（設計書の devices） | `devices` | `device` | pc |
| 取り次ぎ役へまだ送れていない知らせ（設計書の pending_notifications） | `pending_notifications` | `pending_notification` | pc |
| このスマホのつなぎ込み（設計書の phone_storage。`device_id`・`device_token`・`push_token`。mobile rules 2 の `device`） | なし（端末の暗号化した保管 `learning-tree.device`） | `device` | mobile |

### 2.2 機能

| 設計書の境界の名前 | 集約 | usecase とサービスのメソッド | 画面の変更（`use<動詞><集約>Mutation`） |
|---|---|---|---|
| 記録を読み取る（`op=settings`） | `app_setting` | `List` | — |
| 記録を読み取る（`op=agent_models`。作成のAIごとの今のモデルの一覧を、接続の状態と一緒に返す。人が決めた（2026-12-07、PR #196）） | `agent_connection` | `List` | — |
| 設定を保存する | `app_setting` | `Update` | `useUpdateAppSettingMutation` |
| プロジェクトを作る・直す（`op=create`） | `project` | `Create` | `useCreateProjectMutation` |
| 記録を読み取る（`op=projects`） | `project` | `List` | — |
| プロジェクトを作る・直す（`op=update`） | `project` | `Update` | `useUpdateProjectMutation` |
| プロジェクトを削除する（`confirm=false`） | `project` | `PreviewDelete` | —（`projectDeletePreviewQueryOptions` で読む） |
| プロジェクトを削除する（`confirm=true`） | `project` | `Delete` | `useDeleteProjectMutation` |
| 起動時の回復（回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」） | `folder_deletion` | `Retry` | —（`main.go` が起動のときに呼ぶ） |
| テンプレートを作る・保存する・複製する（`op=create`） | `template` | `Create` | `useCreateTemplateMutation` |
| 記録を読み取る（`op=templates`） | `template` | `List` | — |
| テンプレートを作る・保存する・複製する（`op=save`） | `template` | `Update` | `useUpdateTemplateMutation` |
| テンプレートを作る・保存する・複製する（`op=save_draft`） | `template` | `UpdateDraft` | `useUpdateDraftTemplateMutation` |
| テンプレートを作る・保存する・複製する（`op=duplicate`） | `template` | `Duplicate` | `useDuplicateTemplateMutation` |
| 作成キューに入れる依頼を作る（元の動画・派生・指示での手直し） | `request` | `Create` | `useCreateRequestMutation` |
| 記録を読み取る（`op=queue`） | `request` | `List` | — |
| 待ちの依頼を並べ替える・指示文を直す・AIを変える（`op=move`） | `request` | `Reorder` | `useReorderRequestMutation` |
| 待ちの依頼を並べ替える・指示文を直す・AIを変える（`op=edit_instruction`） | `request` | `Update` | `useUpdateRequestMutation` |
| 待ちの依頼を並べ替える・指示文を直す・AIを変える（`op=set_agent`） | `request` | `SwitchAgent` | `useSwitchAgentRequestMutation` |
| テンプレートを削除する | `template` | `Delete` | `useDeleteTemplateMutation` |
| 設計書に境界が無い。ui.md の「PCアプリの全体の枠と左のメニュー」と「設定」の接続の表示を読む | `agent_connection` | `List` | — |
| 設計書に境界が無い。ui.md の「設定」の「接続し直す」 | `agent_connection` | `Reconnect` | `useReconnectAgentConnectionMutation` |
| 起動の手順のつなぎ（features.md の「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」） | `agent_connection` | `Run` | —（`main.go` が起動のときに起こす） |
| YouTubeのアカウントをつなぐ（人が決めた（2026-12-09、PR #240 の質問で答えた）） | `youtube_account` | `Connect` | `useConnectYouTubeAccountMutation`（引数は取り消しの `AbortSignal`） |
| 設計書に境界が無い。ui.md の「設定」の YouTube のアカウントの表示を読む（人が決めた（2026-12-09、PR #240 の質問で答えた）） | `youtube_account` | `Get` | —（`youTubeAccountQueryOptions` で読む） |
| YouTubeのアカウントをつなぐ（入力と制約の「クライアントのJSONを設定の画面で選ぶ」。人が決めた（2026-12-09、PR #240 の質問で答えた）） | `youtube_account` | `SaveClient` | `useSaveClientYouTubeAccountMutation` |
| YouTubeのアカウントをつなぐ（切断後の扱いの「アカウントを外すとき」。人が決めた（2026-12-09、PR #240 の質問で答えた）） | `youtube_account` | `Disconnect` | `useDisconnectYouTubeAccountMutation` |
| 作成キューの処理役を回す（rules.md 3.7。起動時の回復も初めに行う） | `queue_worker` | `Run` | —（`main.go` が起動のときに起こす） |
| 作成キューの処理役を起こす（rules.md 3.7。依頼を作ったときと作成のAIがつながったとき） | `queue_worker` | `Wake` | —（依頼を作る usecase と `agent_connection` の usecase が `QueueWaker` で呼ぶ） |
| 30日後の掃除（features.md の「題を変える・削除する・元に戻す・30日後に消す」の5。`Run` は1回だけ掃除する。rules.md 3.7） | `cleanup` | `Run` | —（`main.go` が起動のときと、起動している間の24時間ごとに呼ぶ） |
| 依頼を取り消す | `request` | `Cancel` | `useCancelRequestMutation` |
| 失敗した依頼をもう一度試す | `request` | `Retry` | `useRetryRequestMutation` |
| 作成キューを止める（action=stop） | `queue_control` | `Pause` | `usePauseQueueControlMutation` |
| 作成キューを再開する（action=resume） | `queue_control` | `Resume` | `useResumeQueueControlMutation` |
| 作成キューの運転の状態を取る（画面の「キューを止める」「キューを再開する」の出し分け） | `queue_control` | `Get` | —（`queueControlQueryOptions` で読む） |
| 作成キューの運転の状態を条件付きの更新で書く（止める・再開する）と、書く間に運転の状態か実行枠が変わっていたこと（SAVE_FAILED になる）。人が決めた（2026-12-07、PR #188） | `queue_control` | `QueueControlRepository.UpdateRunState`・`queuecontrol.ErrRunStateChanged` | — |
| 作成のAIに取り消しを送る（処理役へ停止を伝える。取り消し中にした依頼の実行を止める） | `queue_worker` | `Cancel` | —（依頼を取り消す usecase が `QueueCanceler` で呼ぶ） |
| 作成のAIに取り消しを送る（処理役へ停止を伝える port と、作成のAIの ctx を止めた理由）。人が決めた（2026-12-07、PR #180） | `queue_worker` | `QueueCanceler`（usecase の port）・`ErrRequestCanceled`（`context.Cause` で取り消しと終了を分ける） | — |
| 依頼を取り消す（待ち・失敗の作りかけの動画の行を消す）。人が決めた（2026-12-07、PR #180） | `video` | `VideoRepository.DeleteMaking` | — |
| 依頼の状態を条件付きの更新で書く（取り出し・取り消し・結果の保存）。人が決めた（2026-12-07、PR #180） | `request` | `RequestRepository.UpdateState` | — |
| 依頼の usecase に渡す外とのつなぎをまとめる（`NewRequestUsecase` の引数。処理役を起こす・進みを読む・止める・フォルダ）。人が決めた（2026-12-07、PR #180） | `request` | `RequestClients`（`Waker`・`Progress`・`Canceler`・`Folders`） | — |
| 作成のAIの許可の要求に答える（interfaces.md の IF021。要求と答えの型は `PermissionRequest`・`PermissionResponse`） | `agent_connection` | `RespondPermission`（domain の関数。`adapter/acp` が許可の要求を受けて呼ぶ） | — |
| 作成キューの項目のログ（ui.md の「作成キュー」の項目の「ログ」） | `request_log` | `List` | —（`requestLogQueryOptions` で読む） |
| 声の画面の値を読む（VoiceService.Page） | `voice` | `Page` | —（`voicePageQueryOptions` で読む） |
| 使うエンジンと既定の声を保存する（VoiceService.Save） | `voice` | `Save` | `useSaveVoiceMutation` |
| 文を試しに読む（VoiceService.Try） | `voice` | `Try` | `useTryVoiceMutation` |
| 表示の記録を保存する（`op=collapse`） | `collapsed_branch` | `Collapse` | `useCollapseCollapsedBranchMutation` |
| 表示の記録を保存する（`op=expand`） | `collapsed_branch` | `Expand` | `useExpandCollapsedBranchMutation` |
| 表示の記録を保存する（`op=collapse_all`） | `collapsed_branch` | `CollapseAll` | `useCollapseAllCollapsedBranchMutation` |
| PCの性能を調べてエンジンを勧める | `voice` | `Inspect` | —（`main.go` が起動のときに起こす） |
| 録音を確かめる（VoiceService.CheckRecording） | `voice` | `CheckRecording` | `useCheckRecordingMutation` |
| 作成のAIにアプリの道具を提供する（interfaces.md の IF040。人が決めた（2026-12-07、PR #179）。usecase は `AppToolUsecase`、入力は `CallAppToolInput`、答えは `AppToolOutput`。道具の名前と引数の規則は domain/agentconnection の `NewAppToolCall`） | `agent_connection` | `Call` | —（`adapter/acp` の `ToolHandler` が中核の受け口で呼ぶ） |
| 声を登録する（VoiceService.Add） | `voice` | `Add` | `useAddVoiceMutation` |
| 起動時に、止まったときの登録中の行を片付ける（回復「声の登録の途中で、PCアプリかOSが止まった」。人が決めた（2026-12-07、PR #182）） | `voice` | `Recover` | —（`main.go` が起動のときに呼ぶ） |
| 記録を読み取る（`op=map`。#49 では再生に要る項目だけ） | `video` | `List` | —（`videoListQueryOptions` で読む） |
| 再生の枠で開く動画を取る（features.md の「動画を再生し再生した範囲を記録する」の1。完了の動画のフォルダを返す） | `video` | `Get` | —（`adapter/wails` の動画のファイルを配る部品が呼ぶ） |
| 動画の題を変える | `video` | `Rename` | `useRenameVideoMutation` |
| 動画を削除する（`confirm=false`） | `video` | `PreviewDelete` | —（`videoDeletePreviewQueryOptions` で読む） |
| 動画を削除する（`confirm=true`） | `video` | `Delete` | `useDeleteVideoMutation` |
| 削除した動画を元に戻す | `video` | `Restore` | `useRestoreVideoMutation` |
| 記録を読み取る（`op=deleted_videos`。プロジェクトの元に戻せる削除のまとまりを、削除した時刻の新しい順に返す。人が決めた（2026-12-08、PR #216）。`op=map` の `List` と分けるため `ListDeleted` にした） | `video` | `ListDeleted` | —（`deletedVideoListQueryOptions` で読む） |
| 記録を読み取る（`op=image`。動画の始まりか切り出し点の画面の画像を返す。人が決めた（2026-12-08、PR #221 の質問で答えた）。1件を取るので 1.3 の「取る（1件）」の `Get` に目的語 `Image` を付け、`op=map` の `List` と `Get`（再生の枠で開く動画）と分けた。入力は `GetVideoImageInput`・`GetVideoImageRequest`、答えは `VideoImageOutput`・`VideoImageResponse`） | `video` | `GetImage` | —（`videoImageQueryOptions`・`useVideoImages` で読む） |
| 書き出しを頼む（features.md の「MP4とPowerPointに書き出す」の1〜2。集約は動画、動詞は 1.3 の「書き出す」。依頼の記録は `RequestExportRepository` で足す。人が決めた（2026-12-08、PR #214）） | `video` | `Export` | `useExportVideoMutation` |
| 表示の記録を保存する（`op=watched`。再生した範囲。動詞は「保存する（中身を書き換える）」の `Update`。人が決めた（2026-12-07、PR #193）） | `watched_range` | `Update` | `useUpdateWatchedRangeMutation` |
| 表示の記録を保存する（`op=open`。プロジェクトを開いたこと。projects.opened_at だけを書く `ProjectRepository.UpdateOpenedAt` を呼ぶ。人が決めた（2026-12-07、PR #197）） | `project` | `Open` | —（経路の loader から `recordProjectOpened` で呼ぶ。pc rules 10.2・10.3 の例外） |
| 再生した範囲を、保存してある同じ動画の範囲のうち含まれる行を消してから、重なりと隣り合いをまとめた1行を足す。人が決めた（2026-12-07、PR #193） | `watched_range` | `WatchedRangeRepository.Replace` | — |
| 再生した範囲と、保存してある同じ動画の重なる範囲と隣り合う範囲を1つにまとめる（domain の関数）。人が決めた（2026-12-07、PR #193） | `watched_range` | `WatchedRange.Merge` | — |
| 記録を読み取る（`op=fix_content`。完了の動画の場面ごとの文字とナレーションの文と内容の版。`op=map` の `List` と分けるため `ListFixContent` にした。人が決めた（2026-12-08、PR #220 の質問で答えた）） | `video` | `ListFixContent` | —（`videoFixContentQueryOptions` で読む） |
| 手直しを保存する（画面で直す）（動詞は 1.3 の「直す・保存する（中身を書き換える）」。人が決めた（2026-12-08、PR #220 の質問で答えた）） | `video` | `Update` | `useUpdateVideoMutation` |
| 起動時に、画面での手直しの保存の途中で止まった動画の置き換えを終える（設計書の回復の「画面での手直しの保存で…」。動詞は 1.3 の「（起動時に）片付ける」。人が決めた（2026-12-08、PR #220 の質問で答えた）） | `video` | `VideoUsecase.Recover` | — |
| つなぎ込みのコードを作る（動詞は 1.3 の「作る」。取り次ぎ役への1通は設計書の `issue_code` のまま。port は `PairingCodeClient.IssueCode`、答えは `PairingCodeOutput`・`PairingCodeResponse`。人が決めた（2026-12-09、PR #251 の質問で答えた）） | `pairing_code` | `Create` | `useCreatePairingCodeMutation` |

### 2.3 画面

| 設計書の画面 | アプリ（pc・mobile・public） | 住所 | `screens/` のフォルダ | 入口（左のメニュー・TabBar・なし） |
|---|---|---|---|---|
| 作業フォルダを選ぶ画面（ui.md にない。features.md の「フォルダを選ぶ画面」） | pc | なし（`__root.tsx` が projects_root のないあいだ出す） | `screens/folder-setup/` | なし |
| 起動に失敗した画面（ui.md にない） | pc | `/startup-error` | `screens/startup-error/` | なし |
| PCアプリの全体の枠と左のメニュー | pc | なし（`__root.tsx` が作業フォルダの決まった後に出す。`/` は `/projects` へ移す） | `screens/app-shell/` | なし |
| プロジェクト（中身は #19） | pc | `/projects` | `screens/projects/` | 左のメニュー |
| テンプレート（中身は #22） | pc | `/templates`（選んでいるテンプレートと、選んでいないときの種類は検索の部分の `?templateId=…`・`?kind=…` に持つ。一覧から選ぶと、同じ画面の中で選び直して直す） | `screens/templates/` | 左のメニュー |
| 作成キュー（中身は #30） | pc | `/queue` | `screens/queue/` | 左のメニュー |
| Web公開（中身は #86） | pc | `/publish` | `screens/publish/` | 左のメニュー |
| 設定（中身は #16） | pc | `/settings` | `screens/settings/` | 左のメニュー |
| プロジェクトを作る（ui.md の「プロジェクト一覧・プロジェクトを作る」の作る画面） | pc | なし（`/projects` の上のモーダル。`ProjectCreateDialog`） | `screens/projects/` | なし（`/projects` の「プロジェクトを作る」） |
| プロジェクトのマップ（中身はツリーの issue。今は仮） | pc | `/projects/$projectId` | `screens/project/` | なし（一覧の行と、作った後に開く） |
| プロジェクトを直す（ui.md の「プロジェクト一覧・プロジェクトを作る」の op=update） | pc | なし（`/projects` の上のモーダル。`ProjectEditDialog`） | `screens/projects/` | なし（`/projects` のカードの「…」の「プロジェクトを直す」） |
| テンプレートを作る（ui.md の「テンプレート・テンプレートを作る」の作る画面） | pc | なし（`/templates` の上のモーダル。`TemplateCreateDialog`） | `screens/templates/` | なし（`/templates` の「テンプレートを作る」） |
| 動画を作る（ui.md の「動画を作る・ここから切り出す」の動画を作る） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoCreateDialog`） | `screens/project/` | なし（`/projects/$projectId` の「動画を作る」） |
| ここから切り出す（ui.md の「動画を作る・ここから切り出す」のここから切り出す） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoCutDialog`） | `screens/project/` | なし（`/projects/$projectId` の再生の枠の横の「ここから切り出す」） |
| 動画の名前を変える（ui.md の「動画のメニュー」の名前を変える） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoRenameDialog`） | `screens/project/` | なし（帯の上の行の「…」の「名前を変える」） |
| 動画を削除する（ui.md の「動画のメニュー」の削除の確認） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoDeleteDialog`） | `screens/project/` | なし（帯の上の行の「…」の「削除する」） |
| 動画を書き出す（ui.md の「動画のメニュー」の書き出す。メニューの文「MP4を書き出す」・住所・`VideoExportDialog` は人が決めた（2026-12-08、PR #214）） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoExportDialog`） | `screens/project/` | なし（帯の上の行の「…」の「MP4を書き出す」。完了の動画だけに出す） |
| 動画を書き出す（PowerPoint を足した後。#62 で一覧の文をデザインの BandMapD.dc.html に合わせた。人が決めた（2026-12-08、PR #214 の質問で、#217 で変わると示して答えた）） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoExportDialog`） | `screens/project/` | なし（帯の上の行の「…」の「MP4・PowerPointを書き出す」。完了の動画だけに出す） |
| 手直し（PCアプリ）（ui.md の「手直し（PCアプリ）」。デザインに手直しの画面と項目が無いので、ほかの「…」の操作と同じモーダルにし、メニューの文は「手直しする」にした。人が決めた（2026-12-08、PR #220 の質問で答えた）） | pc | なし（`/projects/$projectId` の上のモーダル。`VideoFixDialog`） | `screens/project/` | なし（帯の上の行の「…」の「手直しする」。完了の動画だけに出す） |
| 設定 › 声（voice/ui.md の「設定 › 声（PCアプリ）」） | pc | `/settings/voice` | `screens/settings/`（設定の画面と区画の部品を共有する） | なし（`/settings` の「既定の値」の「声を作る・選ぶ」） |
| スマホアプリ 設定（ui.md の「スマホアプリ キューと設定」のうち「PC」の区画。#75 では最上位の画面がこれだけなので TabBar を置かず、`/` は `/settings` へ移す。人が決めた（2026-12-09、PR #254 の質問で答えた）） | mobile | `/settings` | `screens/settings/` | なし |
| 公開ページの全体の枠（上のロゴと名前、下の「見るだけ」の文。デザインの WebHome.dc.html） | public | なし（`__root.tsx` がどの住所でも出す） | `screens/page-shell/`（`PageShell`） | なし。人が決めた（2026-12-10、PR #263 の質問で答えた） |
| 公開ページ（トップ）（ui.md の「公開ページ（トップ・合言葉・動画とマップ）」の公開中のプロジェクト） | public | `/`（人が決めた（2026-12-10、PR #263 の質問で答えた））。カードは `/p/<slug>` へ移る（PC の `Slug.PagePath` と同じ住所。人が決めた（2026-12-09、PR #253 の質問で答えた）） | `screens/projects/`（`ProjectsScreen`・`ProjectCard`。人が決めた（2026-12-10、PR #263 の質問で答えた）） | なし |
| 公開ページ（動画とマップ・合言葉）（ui.md の「公開ページ（トップ・合言葉・動画とマップ）」の合言葉の入力・再生の枠・マップ・派生の一覧） | public | `/p/$slug`（住所は PC の `Slug.PagePath` と同じ。人が決めた（2026-12-09、PR #253 の質問で答えた））。ファイルは public-implement の patterns 2 の `routes/p/$slug/index.tsx`、ルートの ID は `/p/$slug/`。問い合わせ `v`（再生する動画の ID）・`t`（始める時刻のミリ秒）は人が決めた（2026-12-10、PR #267 の質問で答えた） | `screens/viewer/`（`ViewerScreen`・`MapViewer`・`EmptyMap`・`useViewerMap`・`ViewerMapView`・`usePassphraseForm`・`PassphraseFormOptions`・`usePlaySelection`・`PassphraseForm`・`ViewerHeader`・`ViewerPlayer`・`VideoLists`・`ViewerBandMap`・`BackToTop`・`LoadError`・`RowLink`・`parseViewerSearch`・`ViewerSearch`・`layoutVideos`・`LayoutVideo`・`playTime`。人が決めた（2026-12-10、PR #267 の質問で答えた）） | なし（トップのカード、または外から共有された住所） |

### 2.4 取り次ぎ役との1通

| 窓口か `type` | 送る側 → 受ける側 | relay の形の名前 | pc・mobile の Go の型 | public の形の名前 |
|---|---|---|---|---|
| `GET /pc/connect` | pc → relay | `handlePc`（`pc.ts`）・`authorizePc`（`auth.ts`）・`PcRelay.fetch` | `relay.Client.Connect` | なし |
| `hello` | pc → relay | `helloSchema`・`Hello`（`schemas/pc.ts`） | `hello`（adapter/relay） | なし |
| `hello_ok`・`rejected` | relay → pc | なし（`hub.ts` が組む） | `message`（adapter/relay。`type`・`code` だけ読む） | なし |
| `ping`・`pong` | pc → relay → pc | `pcMessageSchema`（自動の応答に当たらない `ping`）・`pingText`・`pongText` | `pingText` | なし |
| `issue_code` | pc → relay | `issueCodeSchema`・`IssueCode`（`schemas/pc.ts`）・`issueCodeIdSchema`（形の違う1通から id だけを読む。人が決めた（2026-12-09、PR #251 の質問で答えた）） | `issueCode`（adapter/relay。人が決めた（2026-12-09、PR #251 の質問で答えた）） | なし |
| `issue_code_result` | relay → pc | なし（`hub.ts` の `issueCode`・`rejectIssueCode` が組む。人が決めた（2026-12-09、PR #251 の質問で答えた）） | `message`（adapter/relay。`id`・`code`・`expires_at` を読む） | なし |
| `POST /api/pair` | mobile → relay | `handleApi`・`handlePair`・`maxPairBytes`（`api.ts`）・`pairRequestSchema`・`PairRequest`・`pairingCodePattern`・`maxDeviceNameLength`（`schemas/api.ts`）・`PcRelay.pair`・`PairInput`・`HubResult` | `relay.Client.Pair`・`pairRequest`・`pairResponse`・`pairEndpoint`（mobile の adapter/relay） | なし |
| `paired` | relay → pc | なし（`hub.ts` の `pair` が確定の後に `sendPaired` で送る） | `message`（adapter/relay。`device_id`・`name` を読む。`typePaired`） | なし |
| `hello_ok` の `devices` | relay → pc | なし（`hub.ts` が `listDevice` から組む） | `knownDevice`・`syncInputs`（adapter/relay。人が決めた（2026-12-09、PR #254 の質問で答えた）） | なし |
| `revoke_device`・`device_revoked` | pc → relay → pc | `revokeDeviceSchema`・`RevokeDevice`（`schemas/pc.ts`）・`revokeDevice`（`store/pairing.ts`。外して device_revoked の1通を返す）・`updateDevice`（`store/devices.ts`） | `revokeDevice`・`typeRevokeDevice`・`typeDeviceRevoked`・`Client.RevokeDevice`（adapter/relay） | 1通の名前は設計書のまま。ほかは人が決めた（2026-12-09、PR #258 の質問で答えた） |
| `POST /api/op` | mobile → relay | `handleOp`・`maxOpBytes`・`pairedDeviceId`（`api.ts`）・`opNames`・`opRequestSchema`・`OpRequest`（`schemas/api.ts`）・`rejectedResponse`（`http.ts`）・`PcRelay.sendOp`・`PcRelay.isPcConnected`・`PcRelay.pairedDeviceId`・`opTimeoutMs` | `relay.Client.ListProjects`・`ListVideos`・`op`・`opRequest`・`opResponse`・`opEndpoint`・`maxOpBytes`（mobile の adapter/relay） | なし |
| `PUT /api/push` | mobile → relay | `handlePush`・`maxPushBytes`（`api.ts`）・`pushRequestSchema`・`PushRequest`・`fcmTokenPattern`（`schemas/api.ts`）・`PcRelay.registerPush`・`savePush`（`store/pairing.ts`。届け先の JSON を組んで保存し、行が無ければ UNAUTHORIZED）・`updateDevicePush`（`store/devices.ts`）・`parseJson`（`http.ts`。hub.ts の max-lines のために hub.ts から移した）・`test/api-push.test.ts` | `relay.Client.RegisterPush`・`registerPushRequest`・`pushEndpoint`・`maxPushBytes`（mobile の adapter/relay） | なし。`registerPush` は relay-implement の rules 4.1、`updateDevicePush` は rules 4.2 の形（`updateDevice` は外す処理が使っているので、列の中身の名前を足した）。窓口と項目は設計書のまま。ほかは作業役の案（人の確認待ち、#82） |
| `op`・`op_result` | relay → pc → relay | `opResultSchema`（`schemas/pc.ts`）・`OpWaits`・`OpInput`・`OpAnswer`（`op-waits.ts`） | `relay.Client.serveOp`・`Ops`・`opMessage`・`opHandlers`・`answerOp`・`rejectedAnswer`（adapter/relay の `op.go`） | なし |
| `notify`・`notify_result`・表 `relay_sent_notifications` | pc → relay → pc | `notifySchema`・`Notify`・`maxNotifyTitleLength`（`schemas/pc.ts`）・`Notifier`・`Transact`・`titleByKind`（`notify.ts`）・`FcmClient`・`FcmNotification`・`FcmResult`・`readServiceAccount`・`serviceAccountSchema`・`tokenRefreshMarginMs`（`fcm.ts`）・`planNotifyInTransaction`・`recordNotifyAnswer`・`forgetPushSubscription`・`NotifyAnswer`・`NotifyPlan`・`NotifyTarget`・`SkipReason`・`sentRetentionMs`（`store/notify.ts`）・`findSentNotification`・`insertSentNotification`・`deleteSentNotification`・`SentNotificationRow`（`store/sent-notifications.ts`）・`findDeviceOfPc`・`updateDevicePushSubscription`（`store/devices.ts`）・`messageText`（`http.ts`。hub.ts の max-lines のために hub.ts から移した） | PC の側は #83 の PC の作業で決める | 1通・項目・表は設計書のまま。`store/` の関数と行の型は relay-implement の rules 4.2 の形（`findDevice` は鍵のハッシュで引くので、device_id で引くものに `OfPc` を足した）。ほかは作業役の案（人の確認待ち、#83） |
| `GET /pub/projects` | public → relay | `handlePub`・`handleListProjects`・`maxListBytes`（`pub.ts`）・`PcRelay.listPublicProjects`・`listPublicMap`・`PublicMapSummaryRow`（`store/public-maps.ts`。`hub.ts` は `store/publish.ts` が書き出したものを使う） | なし | `projectListSchema`・`ProjectList`・`ProjectSummary`（`schemas/project.ts`）・`projectListQueryOptions`・`projectKeys`（`queries/project.ts`）・`requestPub`・`PubError`（`pub-client.ts`）。窓口と項目は設計書のまま。public の `projectListSchema`・`ProjectList`・`projectListQueryOptions`・`projectKeys`・`requestPub`・`PubError` は public-implement の rules 3〜5 のまま。relay の `handlePub` は relay-implement の rules 2 の見本、`listPublicMap` は rules 4.2 の形のまま。`handleListProjects`・`maxListBytes`・`PcRelay.listPublicProjects`・`PublicMapSummaryRow` と public の `ProjectSummary` は人が決めた（2026-12-10、PR #263 の質問で答えた） |
| `POST /pub/maps/{slug}`・`GET /pub/images/{slug}/{image_hash}`・表 `relay_passphrase_attempts` | public → relay | `handleGetMap`・`handleGetImage`・`callHub`・`parseMap`・`verifyPassphrase`・`mapResponse`・`maxMapBytes`・`maxMapRequestBytes`・`mapPattern`・`imagePattern`・`isJsonRequest`（`pub.ts`）・`mapRequestSchema`・`MapRequest`（`schemas/pub.ts`）・`clientKey`・`hexBytes`・`passphraseMatches`（`auth.ts`）・`imageResponse`・`PASSPHRASE_REQUIRED`（401）・`WRONG_PASSPHRASE`（403）・`RATE_LIMITED`（429）（`http.ts`）・`PcRelay.findViewerMap`・`recordPassphraseAttempt`・`findImage`・`findViewerMap`・`recordPassphraseAttemptInTransaction`・`countWrong`・`findViewerImage`・`mapHasImage`・`isLocked`・`parsePassphrase`・`maxFailedCount`・`lockMs`・`ViewerMap`・`StoredPassphrase`・`PassphraseVerdict`・`PassphraseAttemptInput`（`store/publish.ts`）・`findPassphraseAttempt`・`insertPassphraseAttempt`・`deletePassphraseAttempt`・`PassphraseAttemptRow`（`store/passphrase-attempts.ts`）・`findPublicImage`（`store/public-images.ts`） | なし | `mapResponseSchema`・`MapResponse`・`MapVideo`（`schemas/map.ts`）・`mapQueryOptions`・`mapKeys`（`["map"]`。`queries/map.ts`）・`passphraseMessage`（`error-messages.ts`）、web/ui の `layoutBandRows`・`derivedVideos`・`BandLayoutVideo`・`BandLayoutRow`・`BandLayoutCut`（`lib/band-map-layout.ts`）・`YouTubePlayer` の `startMs`。窓口・表・項目・コードは設計書のまま。`store/` の関数と行の型は relay-implement の rules 4.2 の形、`mapQueryOptions` は public-implement の patterns 3 の形。状態の番号とほかの名前は人が決めた（2026-12-10、PR #267 の質問で答えた） |

### 2.5 知らせ

| 名前 | 中身（`data`） | 画面が取り直すキー |
|---|---|---|
| `queue_changed` | `request_id` | `["request"]`・`["request-log"]` |
| `map_changed` | `project_id` | `["video"]` |
| `connection_changed` | `agent`・`state` | `["agent-connection"]` |
| `connection_changed`（取り次ぎ役。知らせ方は人が決めた（2026-12-09、PR #244 の質問で答えた）） | `state`（`agent` は入れない） | `["relay-connection"]` |
| `publication_changed` | `project_id` | `["publication"]` |
| `notice` | `message` | なし（文を右の領域の上に出す。`notices.ts`） |
| `device_paired`（PC の devices に行を新しく加えた。設計書の6つ目。人が決めた（2026-12-09、PR #254 の質問で答えた）） | `device_id`・`name` | なし（開いている「スマホをつなぐ」の窓を「<name>とつながりました」に変える。`paired-devices.ts`） |
| `device_paired`（#76 から。人が決めた（2026-12-09、PR #258 の質問で答えた）） | `device_id`・`name` | `["device"]`（設定のつないだスマホの一覧。窓の切り替えは上の行のまま） |
| `device_unpaired`（スマホが自分を外した。設計書の7つ目。人が決めた（2026-12-12、#261 の質問で答えた）） | `device_id` | `["device"]`（設定のつないだスマホの一覧） |

### 2.6 エラーのコード

| コード | 元（設計書の窓口か domain のエラー） | 画面の文の題 |
|---|---|---|
| `AGENT_CONNECTION_INVALID_AGENT` | `agentconnection.ErrInvalidAgent` | この作成の AI にはつなげません。 |
| `APP_SETTING_INVALID_KEY` | `appsetting.ErrInvalidKey` | この設定はまだ保存できません。 |
| `APP_SETTING_INVALID_VALUE` | `appsetting.ErrInvalidValue` | このフォルダは使えません。（key が `default_model_claude_code`・`default_model_codex` のときは「このモデルは選べません。」。人が決めた（2026-12-07、PR #196）） |
| `PROJECT_INVALID_NAME` | `project.ErrInvalidName` | 名前が正しくありません。 |
| `PROJECT_INVALID_DESCRIPTION` | `project.ErrInvalidDescription` | 説明が長すぎます。 |
| `PROJECT_INVALID_VOICE` | `project.ErrInvalidVoice`（声の参照の形が違うか、録音から作った声や VOICEVOX の話者が無い） | この声は選べません。 |
| `FOLDER_FAILED` | 設計書の「プロジェクトを作る・直す」（`usecase.FolderError`） | プロジェクトのフォルダを作れませんでした。 |
| `PROJECT_INVALID_PROJECT_ID` | `project.ErrInvalidProjectID` | プロジェクトが見つかりませんでした。 |
| `PROJECT_NOT_FOUND` | `project.ErrNotFound` | プロジェクトが見つかりませんでした。 |
| `REVISION_CONFLICT` | 設計書の「プロジェクトを作る・直す」（`usecase.ErrRevisionConflict`） | 別の画面で変わりました。 |
| `TEMPLATE_INVALID_TEMPLATE_ID` | `template.ErrInvalidTemplateID` | テンプレートが見つかりませんでした。 |
| `TEMPLATE_INVALID_KIND` | `template.ErrInvalidKind` | 種類が正しくありません。 |
| `TEMPLATE_INVALID_NAME` | `template.ErrInvalidName` | 名前が正しくありません。 |
| `TEMPLATE_INVALID_DESCRIPTION` | `template.ErrInvalidDescription` | 説明が長すぎます。 |
| `TEMPLATE_INVALID_LENGTH_LABEL` | `template.ErrInvalidLengthLabel` | 長さが長すぎます。 |
| `TEMPLATE_INVALID_BODY` | `template.ErrInvalidBody` | 指示文が長すぎます。 |
| `TEMPLATE_NOT_FOUND` | `template.ErrNotFound` | テンプレートが見つかりませんでした。 |
| `MISSING_PLACEHOLDER` | 設計書の「テンプレートを作る・保存する・複製する」（`template.ErrMissingPlaceholder`） | 必ず入れる項目が足りません。 |
| `UNKNOWN_PLACEHOLDER` | 設計書の「テンプレートを作る・保存する・複製する」（`template.ErrUnknownPlaceholder`） | 差し込めない項目があります。 |
| `STATE_CONFLICT` | 設計書の「テンプレートを作る・保存する・複製する」（`usecase.StateConflictError`） | 今の状態ではこの操作はできません。 |
| `VIDEO_INVALID_TITLE` | `video.ErrInvalidTitle` | 題が正しくありません。 |
| `VIDEO_INVALID_TERM` | `video.ErrInvalidTerm`（派生を頼むときの用語） | 用語が正しくありません。 |
| `VIDEO_INVALID_CUT_TIME_MS` | `video.ErrInvalidCutTimeMs`（派生を頼むときの切り出し点が無いか、0 未満か、切り出し元の長さ以上） | 時刻が動画の長さの外です。 |
| `VIDEO_INVALID_PARENT_VIDEO_ID` | `video.ErrInvalidParentVideoID`（派生を頼むときの切り出し元の ID の形が違う） | 切り出し元の動画が見つかりませんでした。 |
| `PARENT_DELETED` | 設計書の「失敗した依頼をもう一度試す」（`usecase.ErrParentDeleted`。派生の作成の、作る動画か切り出し元が無いか削除済み） | 切り出し元の動画が削除されています。 |
| `PARENT_DELETED`（もう一度試す。派生の作成でない、対象の動画が要る依頼） | 設計書の「失敗した依頼をもう一度試す」（`usecase.ErrParentDeleted`。元の動画の作成・書き出しなどの、対象の動画が無いか削除済み。削除済みの動画の依頼を断ることは人が決めた（2026-12-08、#215）。このコードを使うこと・当てる種類・文は人が決めた（2026-12-08、PR #219 の質問で答えた）） | 動画が削除されています。（画面の `videoDeletedText`。切り出し元の無い依頼なので、共通の文の「切り出し元」を名指さない。説明は「30日以内なら、削除した動画を元に戻してからもう一度お試しください。戻せないときは、この依頼を取り消してください。」。画面は30日後の掃除で消えたかを見分けられないので、両方の出口を書く） |
| `VIDEO_INVALID_VIDEO_ID` | `video.ErrInvalidVideoID` | —（再生の枠の住所の誤り。動画のファイルを配る部品が 404 にし、画面に出さない） |
| `VIDEO_NOT_FOUND` | `video.ErrNotFound` | —（同じ。404 にする） |
| `VIDEO_NOT_FOUND`（動画の題を変える） | 設計書の「動画の題を変える」（IF008）の動画の有無（`video.ErrNotFound`。削除済みの動画も同じ） | 動画が見つかりませんでした。（題は `PROJECT_NOT_FOUND`・`TEMPLATE_NOT_FOUND`・`REQUEST_NOT_FOUND` と同じ形。説明の文「削除されたかもしれません。閉じて、マップを確かめてください。」は人が決めた（2026-12-07、PR #201）） |
| `VIDEO_INVALID_DELETE_GROUP_ID` | `video.ErrInvalidDeleteGroupID`（削除した動画を元に戻すときのまとまりの ID の形が違う） | 元に戻す動画が見つかりませんでした。 |
| `VIDEO_NOT_FOUND`（削除した動画を元に戻す） | 設計書の「削除した動画を元に戻す」（IF010）のまとまりの有無（`video.ErrNotFound`。戻した後にもう一度送ったときも同じ） | 元に戻す動画が見つかりませんでした。（画面の `missingGroupMessage`。人が決めた（2026-12-08、PR #216）） |
| `EXPIRED` | 設計書の「削除した動画を元に戻す」（`video.ErrExpired`。今が削除した時刻の30日後と等しいかその後。rules 2.3 の「共通のコードとは別の名前のコード」の形） | 30日を過ぎたため戻せません。（ui.md の UI005） |
| `PARENT_DELETED`（削除した動画を元に戻す） | 設計書の「削除した動画を元に戻す」（`usecase.ErrParentDeleted`。まとまりの最上位の動画の切り出し元が削除済みか無い） | 切り出し元の動画が削除されています。 |
| `WATCHED_RANGE_INVALID_START_MS` | `watchedrange.ErrInvalidStartMs` | —（再生した範囲の保存は画面に誤りを出さず、再生を続けて次に送り直す。features.md の F010 の「異常・競合・中断」） |
| `WATCHED_RANGE_INVALID_END_MS` | `watchedrange.ErrInvalidEndMs` | —（同じ） |
| `REQUEST_INVALID_KIND` | `request.ErrInvalidKind` | この種類の依頼はまだ作れません。 |
| `REQUEST_INVALID_FORMATS` | `request.ErrInvalidFormats`（設計書の「書き出しを頼む」の INVALID_INPUT（field=formats）から 1.4 の規則で導いた。人が決めた（2026-12-08、PR #214）） | 書き出す形式が正しくありません。 |
| `REQUEST_INVALID_TEMPLATE_ID` | `request.ErrInvalidTemplateID` | このテンプレートは使えません。 |
| `REQUEST_INVALID_DESCRIPTION` | `request.ErrInvalidDescription` | 解説する内容が長すぎます。 |
| `REQUEST_INVALID_AGENT` | `request.ErrInvalidAgent` | 作成のAIが正しくありません。 |
| `REQUEST_INVALID_MODEL` | `request.ErrInvalidModel`（設計書の IF001 の INVALID_INPUT（field=model）から 1.4 の規則で導いた） | 選んだモデルが使えません。（スマホは「PCの設定の既定のモデルが使えません。PCの設定で選び直してください」。ui.md の UI012・UI015） |
| `REQUEST_INVALID_REQUEST_ID` | `request.ErrInvalidRequestID` | 依頼が見つかりませんでした。 |
| `REQUEST_INVALID_DIRECTION` | `request.ErrInvalidDirection` | 順番を動かす向きが正しくありません。 |
| `REQUEST_INVALID_INSTRUCTION` | `request.ErrInvalidInstruction` | 指示文が正しくありません。 |
| `REQUEST_NOT_FOUND` | `request.ErrNotFound` | 依頼が見つかりませんでした。 |
| `TEMPLATE_IS_DEFAULT` | 設計書の「テンプレートを削除する」（`template.ErrTemplateIsDefault`。既定にしているプロジェクトの名前を `*template.DefaultError` から `projectNames` に付ける） | 既定のテンプレートは削除できません。 |
| `VOICE_INVALID_RECORDING` | `voice.ErrInvalidRecording`（録音が空か20MiBを超える、FFmpeg が変換できない（`usecase.ErrRecordingUnreadable` を包む）、長さが5秒未満か30秒を超える。長さの誤りは測った長さを `*voice.SecondsError` から `seconds` に付ける） | この録音は使えません。（長さの誤りは「録音が 3.2 秒でした。」） |
| `VOICE_INVALID_EXT` | `voice.ErrInvalidExt` | この形式のファイルは使えません。 |
| `FFMPEG_NOT_READY` | 人が決めた（2026-12-07）。設計書の「録音を確かめる（VoiceService.CheckRecording）」の「FFmpegが変換できない」のうち、学習者のシェルで FFmpeg が見つからないか、シェルが答えないとき（`usecase.ErrFFmpegMissing`。シェルが答えない `usecase.ErrShellNoAnswer` は、CheckRecording がこれに包み替える） | 録音を確かめる FFmpeg を使えません。 |
| `VOICE_INVALID_SELECTION_ENGINE` | `voice.ErrInvalidSelectionEngine` | このエンジンは選べません。 |
| `VOICE_INVALID_SELECTION_VOICE` | `voice.ErrInvalidSelectionVoice`（名前の形が違うか、local-tts が答えて登録した声に無い） | 登録した声ではありません。 |
| `VOICE_INVALID_SELECTION_SPEAKER` | `voice.ErrInvalidSelectionSpeaker` | この話者は VOICEVOX にありません。 |
| `VOICE_INVALID_SELECTION_VOICEVOX_URL` | `voice.ErrInvalidSelectionVoicevoxURL` | VOICEVOX の場所が正しくありません。 |
| `VOICE_INVALID_TEXT` | `voice.ErrInvalidText` | 試しに読む文が正しくありません。 |
| `VOICE_REGISTRATION_INVALID_NAME` | `voiceregistration.ErrInvalidName`（名前の形が違うか、local-tts の声か消せない行に同じ名前がある） | この名前は使えません。 |
| `VOICE_REGISTRATION_INVALID_TRANSCRIPT` | `voiceregistration.ErrInvalidTranscript` | 話した内容が正しくありません。 |
| `VOICE_REGISTRATION_INVALID_CONSENT` | `voiceregistration.ErrInvalidConsent` | 許可の確認がありません。 |
| `VOICE_ADD_FAILED` | 人が決めた（2026-12-07、PR #182）。設計書の「声を登録する（VoiceService.Add）」の応答 failed（`usecase.VoiceAddError`。voice add が失敗したか、10分で打ち切ったか、確認の文が無い）。local-tts の出力の末尾は登録の行の error とログにだけ残し、画面には返さない | 声を作れませんでした。 |
| `TTS_NOT_READY` | 設計書の声の道具の「local-ttsを使えないとTTS_NOT_READY」（`usecase.ErrLocalTTSMissing`・`usecase.ErrUVMissing`・`usecase.ErrShellNoAnswer`） | local-tts がこの PC にまだ用意されていません。 |
| `VOICEVOX_NOT_RUNNING` | `usecase.ErrVoicevoxNotRunning`（人が決めた（2026-12-07、PR #173）。設計書の IF010 は VOICEVOX ENGINE が答えないときも `TTS_NOT_READY` としているが、local-tts を使えないときと画面で分けるためにこの名前にした。IF010 と IF006 の「エラーと終了値」に足すことは #171 に残した。VOICEVOX ENGINE が答えないか、合成の途中で止まった） | VOICEVOX が起動していません。 |
| `UNAUTHORIZED` | 設計書の「作成のAIにアプリの道具を提供する」（`usecase.ErrAppToolUnauthorized`。人が決めた（2026-12-07、PR #179）） | —（作成のAIに isError で返す。画面に出さない） |
| `NOT_RUNNING` | 同じ（`usecase.ErrAppToolNotRunning`。人が決めた（2026-12-07、PR #179）） | —（作成のAIに返す） |
| `INVALID_ARGUMENT` | 同じ（`agentconnection.ErrInvalidTool`・`ErrInvalidSection`・`ErrInvalidDeck`・`ErrInvalidTitle`・`ErrInvalidScenes`・`ErrInvalidPage`。人が決めた（2026-12-07、PR #179）） | —（作成のAIに返す） |
| `OUTSIDE_FOLDER` | 同じ（`usecase.ErrOutsideFolder`。人が決めた（2026-12-07、PR #179）） | —（作成のAIに返す） |
| `STEP_FAILED` | 同じ（`*usecase.StepError` と、表に無い誤り。人が決めた（2026-12-07、PR #179）） | —（作成のAIに返す） |
| `TTS_NOT_READY`（声の道具） | 設計書の声の道具の「local-ttsのdoctorが失敗するとTTS_NOT_READY」（`usecase.ErrAppToolTTSNotReady`。人が決めた（2026-12-07、PR #184）） | —（作成のAIに返す） |
| `INVALID_ARGUMENT`（voice_plan） | 設計書の voice_plan の「ssmlが無いか空なら・64KiBを超えるとINVALID_ARGUMENT」（`agentconnection.ErrInvalidSSML`。名前は引数 `arguments.ssml` から 1.4 の規則で導いた） | —（作成のAIに返す） |
| `INVALID_ARGUMENT`（voice_speak） | 設計書の voice_speak の「textが無いか空か300文字を超えると・outが.wavで終わらないとINVALID_ARGUMENT」（`agentconnection.ErrInvalidText`・`ErrInvalidOut`。名前は引数 `arguments.text`・`arguments.out` から 1.4 の規則で導いた） | —（作成のAIに返す） |
| `BUSY` | 設計書の「作成のAIにアプリの道具を提供する」の「その動画の声を作成中にほかのdeck_の道具を呼ぶとBUSY」と、voice_speak の「その動画の声をdeck_voiceで作成中ならBUSY」（`usecase.ErrAppToolBusy`。人が決めた（2026-12-07、PR #198）） | —（作成のAIに返す） |
| `VIDEO_INVALID_EDITS` | `video.ErrInvalidEdits`（設計書の「手直しを保存する（画面で直す）」の INVALID_INPUT（field=edits）から 1.4 の規則で導いた。人が決めた（2026-12-08、PR #220 の質問で答えた）） | 直した文を保存できませんでした。 |
| `VIDEO_INVALID_EXPECTED_CONTENT_REVISION` | `video.ErrInvalidExpectedContentRevision`（設計書の「手直しを保存する（画面で直す）」の INVALID_INPUT（field=expected_content_revision）から 1.4 の規則で導いた。人が決めた（2026-12-08、PR #220 の質問で答えた）） | 動画の内容を読めていません。 |
| `CLIENT_MISSING` | 設計書の「YouTubeのアカウントをつなぐ」のまま（`youtubeaccount.ErrClientMissing`。JSON が無い・読めない・デスクトップアプリの種類でない・ID か秘密の値が無い） | この OAuth クライアントは使えません。 |
| `YOUTUBE_CANCELED` | 設計書の同じ境界の canceled（`usecase.ErrYouTubeCanceled`。画面の「やめる」か、10分待っても答えが無い。「やめる」のときは画面に出さない。人が決めた（2026-12-09、PR #240 の質問で答えた）） | 許可を待つ時間が過ぎました。 |
| `YOUTUBE_DENIED` | 設計書の同じ境界の「拒否」（`usecase.ErrYouTubeDenied`。Google の error=access_denied。人が決めた（2026-12-09、PR #240 の質問で答えた）） | YouTube の操作を許可されませんでした。 |
| `YOUTUBE_SCOPE_MISSING` | 設計書の同じ境界の検査順の「許可の範囲」（`youtubeaccount.ErrScopeMissing`。人が決めた（2026-12-09、PR #240 の質問で答えた）） | YouTube の操作の許可が足りません。 |
| `YOUTUBE_NO_CHANNEL` | 設計書の同じ境界の failed のうち、許可したアカウントに YouTube のチャンネルが無いとき（`usecase.ErrYouTubeNoChannel`。人が決めた（2026-12-09、PR #240 の質問で答えた）） | このアカウントには YouTube のチャンネルがありません。 |
| `RELAY_OFFLINE` | 設計書の「つなぎ込みのコードを作る」の offline（`usecase.ErrRelayOffline`。PC が取り次ぎ役とつながっていないので送らない。エラーの名前は人が決めた（2026-12-09、PR #251 の質問で答えた）） | 取り次ぎ役とつながっていないので、コードを作れません。 |
| `DEVICE_LIMIT` | 同じ境界の device_limit（`usecase.ErrDeviceLimit`。取り次ぎ役が返すのは #75 から。エラーの名前は人が決めた（2026-12-09、PR #251 の質問で答えた）） | つなげるスマホは5台までです。 |
| `CODE_INVALID` | 設計書の「コードでスマホをつなぐ」の code_invalid（mobile の `device.ErrCodeInvalid`） | コードが違うか期限が切れています。 |
| `DEVICE_INVALID_CODE` | mobile の `device.ErrInvalidCode`（6けたの数字でないので取り次ぎ役へ送らない。人が決めた（2026-12-09、PR #254 の質問で答えた）） | 6けたの数字を入れてください。 |
| `RELAY_UNAVAILABLE` | mobile の `usecase.ErrRelayUnavailable`（mobile rules 5.3。答えが JSON でない・つながらない） | 取り次ぎ役が答えません。しばらくしてからもう一度試してください。 |
| `RESULT_UNKNOWN`（つなぎ込みのコード） | 「スマホの操作を取り次ぐ」の答えが届かないときと同じコード（`usecase.ErrRelayNoAnswer`。送ってから15秒までに答えが無いか、送れないか、待つ間に接続が切れた。`ErrRelayNoAnswer` を `RESULT_UNKNOWN` にすることは人が決めた（2026-12-09、PR #251 の質問で答えた）） | 取り次ぎ役からコードが届きませんでした。 |
| `DEVICE_INVALID_NAME`・`DEVICE_NOT_FOUND`・`DEVICE_INVALID_DEVICE_ID` | `device.ErrInvalidName`・`device.ErrNotFound`（外したスマホの名前を変えるときも）・`device.ErrInvalidDeviceID`（設計書の「スマホを外す・名前を変える（PCから）」の INVALID_INPUT・NOT_FOUND から 1.4 の規則で導いた） | 名前が正しくありません。／スマホが見つかりませんでした。（ID の誤りも同じ文。人が決めた（2026-12-09、PR #258 の質問で答えた）） |
| `INVALID_INPUT`（つなぎ込みのコード） | 取り次ぎ役の `issue_code_result` の `INVALID_INPUT`（`usecase.ErrRelayInvalidInput`。形の違う `issue_code` に返すことは人が決めた（2026-12-09、PR #251 の質問で答えた）。1.4 の「取り次ぎ役の窓口のコードは設計書のまま」に倣ってそのまま画面に返すことと、エラーの名前と文は人が決めた（2026-12-09、PR #251 の質問で答えた）） | このアプリの版では、取り次ぎ役がコードを作れません。 |
| `YOUTUBE_FAILED` | 設計書の同じ境界の failed（`*usecase.YouTubeError`。`reason` に理由を付け、鍵と答えの本文は入れない。人が決めた（2026-12-09、PR #240 の質問で答えた）） | YouTube につなげませんでした。 |
| `YOUTUBE_ACCOUNT_INVALID_REFRESH_TOKEN`・`YOUTUBE_ACCOUNT_INVALID_CHANNEL_ID`・`YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE`・`YOUTUBE_ACCOUNT_NOT_FOUND` | `youtubeaccount.ErrInvalidRefreshToken`・`ErrInvalidChannelID`・`ErrInvalidChannelTitle`・`ErrNotFound`（1.4 の規則で導いた。PR #240 の見直しで足した） | YouTube から受け取った許可を使えませんでした。・YouTube から受け取ったチャンネルを使えませんでした。・YouTube のアカウントがつながっていません。 |

### 2.7 アプリの道具のつなぎ

| 名前 | 何か | 根拠 |
|---|---|---|
| `MotionDeckClient` | usecase の port。同梱の motion-deck の説明を読み、デッキに命令を実行する（`adapter/command`） | 人が決めた（2026-12-07、PR #179） |
| `AppToolSessionReader` | usecase の port。作成の処理役が今のセッションに渡した鍵と出力先を読む（`QueueWorker` が満たす） | 人が決めた（2026-12-07、PR #179） |
| `mcp` | アプリをアプリの道具のサーバー（MCP の stdio）として起動する引数 | 人が決めた（2026-12-07、PR #179） |
| `LEARNING_TREE_TOOLS_URL` | 道具のサーバーが受ける環境変数。中核の受け口の住所 | 人が決めた（2026-12-07、PR #179） |
| `LEARNING_TREE_TOOLS_KEY_FILE` | 道具のサーバーが受ける環境変数。一度だけの鍵を書いた 0600 のファイルのパス | 人が決めた（2026-12-07、PR #179） |
| `LEARNING_TREE_REQUEST_ID` | 道具のサーバーが受ける環境変数。作成中の依頼の ID | 人が決めた（2026-12-07、PR #179） |
| `AppToolRecords` | `AppToolUsecase` が読み書きするアプリの記録をまとめた型（依頼・プロジェクト・設定・ログ） | 人が決めた（2026-12-07、PR #184） |
| `AppToolClients` | `AppToolUsecase` が呼ぶ外とのつなぎをまとめた型（フォルダ・motion-deck・local-tts・VOICEVOX ENGINE・PC の性能） | 人が決めた（2026-12-07、PR #184） |
| `OnceMachineClient` | `adapter/command` の、PC の性能を1回だけ読んで覚える `MachineClient`。`VoiceUsecase` と `AppToolUsecase` に同じものを渡す | 人が決めた（2026-12-07、PR #184） |
| `voice.Engines`・`voice.Engine.Clones` | domain/voice の、選べるエンジンを画面の順で返す関数と、録音から声を作れるエンジンかを返すメソッド（voice_list の engines） | 人が決めた（2026-12-07、PR #184） |
| `agentconnection.AppToolVoicePlan`・`LocalTTSClient.Plan` | voice_plan の道具の名前と、usecase の port の、SSML を local-tts の plan にかけて区切りの JSON を返すメソッド（`adapter/command`） | 設計書の名前（道具 `voice_plan`・local-tts の `plan`）から導いた |
| `agentconnection.AppToolVoiceSpeak` | voice_speak の道具の名前 | 設計書の名前（道具 `voice_speak`）から導いた |
| `agentconnection.AppToolDeckVoice` | deck_voice の道具の名前 | 設計書の名前（道具 `deck_voice`）から導いた |
| `MotionDeckClient.SSMLDeck`・`MotionDeckClient.TimelineDeck` | usecase の port の、motion-deck の ssml と timeline の命令をデッキに実行するメソッド（`adapter/command`。deck_voice） | 設計書の命令の名前（`ssml`・`timeline`）と、同じ port の `InitDeck`・`CheckDeck`・`StillDeck` の形から導いた |
| `MotionDeckClient.NarrationHash`・`MotionDeckClient.PlaceNarration` | usecase の port の、デッキの narration/scenes/<シーンのID>.json の motion.hash を読むメソッドと、シーンの WAV と印の .json（motion の欄を足したもの）を置くメソッド（`adapter/command`。deck_voice） | 人が決めた（2026-12-07、PR #198） |
| `LocalTTSClient.SpeakSSML` | usecase の port の、SSML をそのまま local-tts の speak にかけ、一時のフォルダの WAV と時刻の JSON と印の名前を渡すメソッド（`adapter/command`。deck_voice） | 人が決めた（2026-12-07、PR #198） |
| `DeckSSML`・`DeckNarration`・`NarrationMotion`・`TTSSpeechResult` | usecase の型。ssml が書いたシーン1つの SSML、デッキに置くシーン1つの声、印の .json の motion の欄、speak が一時のフォルダに作ったもの | 人が決めた（2026-12-07、PR #198） |
| `voice.NarrationHash`・`voice.MissingMarks`・`voice.NarrationTTS` | domain/voice の、motion.hash を計算する関数、SSML の印のうち speak の記録に無いものを返す関数、motion の tts の値（local） | 人が決めた（2026-12-07、PR #198） |
| `LocalTTSClient.SpeakFile` | usecase の port の、文を local-tts の speak で読ませ、できた WAV を指定の場所に置いて長さ（秒）を返すメソッド（`adapter/command`。voice_speak） | 人が決めた（2026-12-07、PR #189） |
| `AppToolSession.Done` | `AppToolSession` の、依頼の実行が終わるか取り消されると閉じる channel。voice_speak が続ける合成を止めて結果を捨てるのに使う | 人が決めた（2026-12-07、PR #189） |
| `AppToolUsecase.Shutdown` | voice_speak が中核で続けている合成をすべて止め、子のプロセスと一時のフォルダの片付けまで待つメソッド。`main.go` の終了の手順8で、処理役を止めた後に5秒までで呼ぶ | 人が決めた（2026-12-07、PR #189） |
| `bundle.ExtractMotionDeck`・`bundle.ExtractLocalTTS`・`bundle.Extract` | `infra/bundle` の、実行ファイルに組み込んだ motion-deck と local-tts を `runtime/<名前>/<版>/` に展開して場所を返す関数。版は中身の SHA-256 の先頭12桁。`main.go` の起動の手順4で呼ぶ | 設計書の表 `app_data_folder` の `runtime` と、起動の手順4の「版ごとに展開する」から導いた |
| `bundle.RemoveOldVersions` | `infra/bundle` の、今の版を展開できた後に、`runtime/<名前>/` の直下の今の版でない版のフォルダ（12桁の16進の名前のフォルダ。リンクは除く）を消す関数 | 人が決めた（2026-12-07、PR #205） |
| `Config.RuntimeDir` | `infra/config` の、展開した motion-deck と local-tts を置く `runtime/` の場所 | 設計書の表 `app_data_folder` の `runtime` から導いた |

### 2.8 再生の枠

再生の枠は、動画の HTML を sandbox の iframe（`sandbox="allow-scripts"`）で別のオリジンにして開き、画面は中を直に読まずに postMessage でやり取りする。

| 名前 | 何か | 根拠 |
|---|---|---|
| `/videos/<動画のID>/<動画のフォルダの中のパス>` | 再生の枠で開く動画のファイルの住所。入口は `index.html` | 人が決めた（2026-12-07、PR #187） |
| `VideoFileHandler` | `adapter/wails` の、完了の動画のファイルを動画のフォルダから配る部品。`AssetOptions.Middleware` に付ける | 人が決めた（2026-12-07、PR #187） |
| `Video.Playable` | domain/video の、再生の枠で開ける（完了の）動画かを返すメソッド | 人が決めた（2026-12-07、PR #187） |
| `motion-bridge.js` | `adapter/wails` に埋め込み、動画の `index.html` に差し込む台本。motion-deck の再生の部品と画面を postMessage でつなぐ | 人が決めた（2026-12-07、PR #187） |
| `motion:hello`・`motion:start`・`motion:toggle`・`motion:ready`・`motion:failed`・`motion:position` | 画面と `motion-bridge.js` の間の知らせの `type`。台本が名乗る・時刻から再生を頼む・一時停止と再生を切り替える・再生の部品がそろった・そろわなかった・位置（`ms`）と再生中か（`playing`） | 人が決めた（2026-12-07、PR #187） |
| `GuardRuntime` | `adapter/wails` の、画面以外から Wails の受け口への要求を 403 で断る Middleware。`/wails/runtime` は `x-wails-client-id` 付きの POST だけを通す。`AssetOptions.Middleware` のいちばん外側に付ける | 人が決めた（2026-12-07、PR #187） |
| `useWatchedRange`（`observe`・`leave`・`watchedOf`） | `screens/project/` の、再生した範囲の判断を持つフック。枠から届いた位置を受ける・枠を離れるときに今の範囲を閉じて送る・帯に見せる範囲を返す | 人が決めた（2026-12-07、PR #193） |
| `VideoPlayerOptions`（`onPosition`・`onLeave`） | `useVideoPlayer` の引数。枠から位置が届いたときと、枠を閉じるか別の動画や時刻へ移る直前を使う側へ知らせる | 人が決めた（2026-12-07、PR #193） |
| `PlayTarget` | `useVideoPlayer.play` に渡す、再生の枠で開く動画（`id` と `durationMs`） | 人が決めた（2026-12-07、PR #193） |
| `WatchedBand` | `screens/project/` の、動画の帯と再生した部分を描く部品。帯のマップ（#51）ができるまで動画の一覧の行に出す | 人が決めた（2026-12-07、PR #193）。#51 で BandMap に置き換えて廃止（人が決めた、2026-12-07、PR #197） |
| `video.Cut` | domain/video の、派生の切り出し点（親の動画の ID・親の中の時刻・用語）。`Video.Cut` は元の動画なら false を返す | 人が決めた（2026-12-07、PR #197） |
| `VideoRepository.ListFailedIDs` | usecase の port の、プロジェクトの中で作成の依頼が失敗している動画の ID を返すメソッド | 人が決めた（2026-12-07、PR #197） |
| `failed` | 記録を読み取る（op=map）の項目。作成中の動画の作成の依頼が失敗しているか。帯に「失敗」を付ける | 人が決めた（2026-12-07、PR #197） |
| `BandMap`（`BandMapLane`・`BandMapCut`） | `web/ui/src/map/` の、帯のマップを描く部品と、1本の帯と切り出し点の値 | 人が決めた（2026-12-07、PR #197） |
| `useBandMap`（`layoutBands`・`BandRow`） | `screens/project/` の、動画を帯の並びと位置に置くフックと、並べる関数と、1本の帯の値 | 人が決めた（2026-12-07、PR #197） |
| `ProjectBandMap` | `screens/project/` の、プロジェクトの動画を帯のマップに出す部品 | 人が決めた（2026-12-07、PR #197） |
| `ProjectService.Open`・`ProjectUsecase.Open`・`OpenProjectInput`・`ProjectRepository.UpdateOpenedAt` | 表示の記録を保存する（op=open）の窓口と、projects.opened_at だけを書くメソッド | 人が決めた（2026-12-07、PR #197） |
| `VideoRepository.Rename` | usecase の port の、動画の題を変える（IF008）メソッド。題・`title_edited`・版・更新の時刻を、版付きの UPDATE で書く | 人が決めた（2026-12-07、PR #201） |
| `Video.TitleEdited`（`Record.TitleEdited`） | domain/video の、人が題を変えたかの印。派生の作成の AI が題を書くときに見る | data.md の videos の列 `title_edited` から 1.1 の規則で導いた（`needs_cut_check` → `NeedsCutCheck` と同じ） |
| `BandMapLane.menu` | `BandMapLane` の、帯の上の行の題の右に出す「…」の Menu | 人が決めた（2026-12-07、PR #201） |
| `VideoMenu` | `screens/project/` の、帯の上の行の「…」（ui.md の「動画のメニュー」）の部品 | 人が決めた（2026-12-07、PR #201） |
| `ProjectMap` | `screens/project/` の、`ProjectBandMap` と「名前を変える」のモーダルをまとめる部品 | 人が決めた（2026-12-07、PR #201） |
| `useVideoRename` | `screens/project/` の、題を変えるモーダルの判断を持つフック | 人が決めた（2026-12-07、PR #201） |
| `align`（`"start"`・`"end"`。既定は `"end"`） | web/ui の Menu の props。一覧を開くボタンのどちらの端にそろえるか（`start` は左端をそろえて右へ開く） | 人が決めた（2026-12-07、PR #201） |
| `MenuHandle`（`open(returnTo)`） | web/ui の Menu を開くボタンの外から開く手立て。閉じるとフォーカスを `returnTo` へ戻す | 人が決めた（2026-12-07、PR #201） |
| `MenuHandleContext` | web/ui の、中の Menu から `MenuHandle` を受け取る ref を配る context。帯のマップが段ごとに置き、帯と切り出し点の Shift+F10 で開く | 人が決めた（2026-12-07、PR #201） |
| `Tooltip`（`label`・`side`・`align`・`className`） | web/ui の、PC のアイコンだけのボタンを包んで説明の吹き出しを出す部品。`label` は吹き出しの文（ボタンの `aria-label` と同じ）、`side` は上か下か（`"top"`・`"bottom"`。既定は `"top"`）、`align` は包んだボタンのどの端にそろえるか（`"start"`・`"center"`・`"end"`。既定は `"center"`）、`className` は包む枠の置き場所 | 人が決めた（2026-12-07、PR #206） |
| `tooltipVariants` | web/ui の Tooltip の吹き出しの見た目の組（`side`・`align`） | 人が決めた（2026-12-07、PR #206） |
| 「<名前>のメニュー」 | プロジェクトのカードの「…」の Tooltip の文。Menu の `label` と同じ | 人が決めた（2026-12-07、PR #206） |
| 「<名前>のメニュー」（帯の「…」） | 帯のマップの「…」（`VideoMenu`）の Tooltip の文。<名前> は動画の題で、Menu の `label` と同じ | 人が決めた（2026-12-07、PR #211） |
| `tooltipVariants`（#211 で改めた） | 上の `tooltipVariants` の行の組は、#211 で `side` だけに改めた（吹き出しの位置を JS で決めるため、`align` は組から外し、Tooltip の props の `align` は残す） | 人が決めた（2026-12-07、PR #211） |
| `showInTopLayer`・`watchViewportMove`（`web/ui/src/lib/top-layer.ts`） | web/ui の、最上層に出す部品（Menu の一覧・Tooltip の吹き出し）が使う手立て。`showInTopLayer` は要素を popover（manual）にして最上層に出し、`watchViewportMove` は画面の送りと窓の大きさの変化を見張る | 人が決めた（2026-12-07、PR #211） |
| `Video.Delete`・`Video.DeletedAt`・`Video.DeleteGroupID`（`Record.DeletedAt`・`Record.DeleteGroupID`）・`video.DeleteGroupID`（`NewDeleteGroupID`） | domain/video の、削除の印を付ける操作（遷移「ready → deleted（削除する）」）と、data.md の videos の列 `deleted_at`・`delete_group_id` の値 | 1.1 の列の名前と 1.3 の「削除する」から導いた（#56） |
| `VideoDeletionRepository`（`ListDescendants`・`Delete`）・`RequestDeletionRepository`（`ListOpenByVideos`・`UpdateState`） | usecase の port の、動画を削除するときに使う動画の記録と依頼の記録。削除していない子孫を読む・削除の印を版付きの UPDATE で書く・動画ごとに取り消していない依頼を読む | 人が決めた（2026-12-07、PR #208）（`VideoRepository`・`RequestRepository` は interfacebloat の上限の10に達したので分けた） |
| `VideoRecords` | `NewVideoUsecase` の引数の、動画の usecase が読み書きする記録をまとめた型（`RequestRecords` と同じ形） | 人が決めた（2026-12-07、PR #208） |
| `useVideoDelete`・`deleteText` | `screens/project/` の、動画の削除の確かめの判断を持つフックと、確かめの文を作る関数 | 人が決めた（2026-12-07、PR #208）（`useProjectDelete` にならった） |
| `VideoCleanupRepository`（`ListExpiredGroups`・`ListGroupWithDescendants`・`DeleteGroup`） | usecase の port の、30日後の掃除で使う動画の記録。削除した時刻が上限以下の削除のまとまりを読む・まとまりと子孫（行を消すと ON DELETE CASCADE で一緒に消える）を読む・まとまりの行を消す | 人が決めた（2026-12-08、PR #212）（`VideoRepository` は interfacebloat の上限の10に達しているので分けた。#56 の `VideoDeletionRepository` にならった） |
| `video.CleanupCutoff` | domain/video の、今から30日（2592000000ミリ秒）を引いた、掃除の対象になる削除した時刻の上限を返す関数 | 人が決めた（2026-12-08、PR #212）（rules.md 3.7 の `Cleanup` にそろえた） |
| `Video.Restore`・`Video.RestoreDeadline`・`video.ParseDeleteGroupID`・`video.ErrExpired` | domain/video の、削除の印を外す操作（遷移「deleted → ready（元に戻す）」）と、元に戻せる期限（削除した時刻の30日後）と、削除のまとまりの ID の読み取りと、期限切れの誤り | 1.3 の「元に戻す」と 1.1 の列 `delete_group_id`、設計書のコード `EXPIRED` から導いた（#57） |
| `VideoDeletionRepository`（`ListDeleted`・`ListGroup`・`Restore`） | usecase の port の、動画を元に戻すときに使う動画の記録。プロジェクトの削除済みを読む・まとまりの動画を読む・削除の印を版付きの UPDATE で外す。#56 の port にメソッドを足した | 人が決めた（2026-12-08、PR #216） |
| `RestoreVideoInput`・`RestoreVideoOutput`・`ListDeletedVideoInput`・`DeletedVideoOutput`・`DeletedVideoListOutput`・`RestoreVideoRequest`・`RestoreVideoResponse`・`ListDeletedVideoRequest`・`DeletedVideoResponse`・`DeletedVideoListResponse`（`restoreDeadline`） | 元に戻す・削除した動画の一覧の usecase と画面に渡す型。`restoreDeadline` は元に戻せる期限（UTC のミリ秒） | 人が決めた（2026-12-08、PR #216）（#56 の `DeleteVideoInput`・`PreviewDeleteVideoOutput` の形にならった） |
| `DeletedVideos`・`DeletedVideoRow` | `screens/project/` の、帯のマップの下の「削除した動画」（ui.md の UI003）と、その1行の部品 | 人が決めた（2026-12-08、PR #216） |
| `useVideoRestore(projectId)`（`restore`・`restoreFromList`）・`missingGroupMessage` | `screens/project/` の、元に戻す判断を持つフック（削除の後の知らせから・一覧から）と、まとまりがもう無いときの文。`projectId` は、画面を離れている間に断られた誤りを、そのプロジェクトへ次に入ったときに出すために受ける | 人が決めた（2026-12-08、PR #216）（`useVideoDelete` にならった） |
| `RestoreTarget` | `queries/video.ts` の、元に戻す削除のまとまりの ID と、知らせに出す題（削除した動画の題）。`useRestoreVideoMutation` の変数で、`screens/project/use-video-restore.ts` からも出す | 人が決めた（2026-12-08、PR #216） |
| `useRestoreVideoMutation({ onRestored, onFailed })` | `queries/video.ts` の、削除した動画を元に戻す変更。名前は rules 10.3 の `use<動詞><集約>Mutation` から。`onRestored`・`onFailed` は戻せた・断られたときに `useMutation` の側で呼ぶ手当て（呼んだ部品が外れた後でも呼ばれる） | 名前は規則から。引数の形は人が決めた（2026-12-08、PR #216） |
| `missed-restores.ts`（`recordMissedRestore`・`forgetMissedRestore`・`markMissedRestoreShown`・`subscribeMissedRestores`・`getMissedRestore`） | `screens/project/` の、画面を離れている間に削除の知らせから戻して断られた誤りを、プロジェクトごとに最後の1つだけ持つ React の外の記録。次の訪れで Banner に1回出したら、後の訪れには出さない | 読み方は rules 10.10 の「外の仕組みへの購読は `useSyncExternalStore`」と `notices.ts` の形から。名前は人が決めた（2026-12-08、PR #216） |
| 「削除した動画」・「30日の間に削除した動画はありません。」・「派生n本も一緒に削除・<日時>まで元に戻せます」・「「<題>」を元に戻しました」 | 「削除した動画」の見出し・空のときの文・行の補足と、元に戻した後の知らせの文 | 人が決めた（2026-12-08、PR #216）（見出しは ui.md の UI003 の項目の名前） |
| `request.Format`（`FormatMP4`）・`ParseFormats`・`Format.OutputPath` | domain/request の、書き出しの形式（設計書の「書き出しを頼む」の formats の値）と、境界の formats を読む関数と、動画のフォルダの中の出力のファイル（`out/<フォルダ名>.mp4`） | 人が決めた（2026-12-08、PR #214） |
| `request.Export`・`NewExport`・`Request.CompleteExport`・`Request.Formats`・`Request.Outputs`（`Record.Formats`・`Record.Outputs`） | domain/request の、書き出しの依頼を作る値と関数、書き出し終えて完了にする操作、形式（requests.params_json の `formats`）と書き出したファイルの場所（requests.result_json の `outputs`） | 人が決めた（2026-12-08、PR #214） |
| `Request.MakesVideo`・`Request.FirstStage` | domain/request の、動画を作る依頼か（取り消しで作成中の動画を消すのはこの依頼だけ）と、作成の処理役が最初に置く段階（書き出しは `export`） | 人が決めた（2026-12-08、PR #214） |
| `Request.NeedsTargetVideo`・`kindsWithTargetVideo` | domain/request の、対象の動画が残っていないと進められない種類か（動画を作る・書き出す・上げる・直す。youtube_update は、反映と30日後の掃除が削除済みか消えた動画を非公開にするためにも作り、video_id が削除済みか NULL でも送り直すので false）。もう一度試すはこの種類の対象の動画が削除済みなら断る | 人が決めた（2026-12-08、PR #219 の質問で答えた） |
| `Video.MarkMP4Exported`・`Video.ContentRevision`・`Video.MP4Revision`（`Record.ContentRevision`・`Record.MP4Revision`）・`VideoRepository.UpdateMP4Revision` | domain/video の、MP4 を書き出した内容の版を写す操作と、data.md の videos の列 `content_revision`・`mp4_revision` の値と、それを書く port のメソッド | 列の名前は 1.1 から導いた。操作とメソッドの名前は人が決めた（2026-12-08、PR #214） |
| `RequestExportRepository`（`MaxQueuePosition`・`Create`） | usecase の port の、動画の usecase が書き出しの依頼を足すときに使う依頼の記録 | 人が決めた（2026-12-08、PR #214）（`VideoDeletionRepository` にならった） |
| `VideoClients`（`Folders`・`Waker`） | `NewVideoUsecase` の引数の、動画の usecase に渡す外とのつなぎをまとめた型（`RequestClients` と同じ形） | 人が決めた（2026-12-08、PR #214） |
| `CommandRunner.RenderMP4` | usecase の port の、motion-deck の render で動画のフォルダを MP4 に書き出すメソッド（`adapter/command`。一時のファイルに書いてから名前を変える） | 人が決めた（2026-12-08、PR #214） |
| `useVideoExport`・`exportFormats`・`formatsRuleText` | `screens/project/` の、書き出すモーダルの判断を持つフックと、形式の選択肢と、形式を選んでいないときの文 | 人が決めた（2026-12-08、PR #214）（`useVideoRename` にならった） |
| `DownloadIcon` | web/ui の、書き出すの項目のアイコン（Lucide の Download） | 人が決めた（2026-12-08、PR #214） |
| `collapsedbranch`（`CollapsedBranch`・`New`・`Reconstruct`・`RootBranches`・`ErrInvalidVideoID`・`ErrNotFound`） | domain の、マップで閉じている枝（表 `collapsed_branches` の1行）。枝の先の派生を `video_id` に持つ。`RootBranches` は「すべて閉じる」で閉じる、元の動画から出る枝 | 集約と項目の名前は 1.1・1.2 の規則から導いた。`RootBranches` は人が決めた（2026-12-08、PR #213） |
| `CollapsedBranchService`（`Collapse`・`Expand`・`CollapseAll`）・`CollapsedBranchUsecase`・`CollapsedBranchRepository`（`ListByProject`・`Add`・`Remove`） | 表示の記録を保存する（op=collapse・expand・collapse_all）の窓口と usecase と port。動詞は設計書の op の名前をそのまま使った | 人が決めた（2026-12-08、PR #213） |
| `CollapseBranchInput`・`ExpandBranchInput`・`CollapseAllBranchesInput`（`CollapseBranchRequest`・`ExpandBranchRequest`・`CollapseAllBranchesRequest`） | usecase の入力と画面の要求。`<動詞><集約>Input` の規則どおりだと `CollapseCollapsedBranchInput` になり読みにくいので、集約の名前を「Branch」に縮めた | 人が決めた（2026-12-08、PR #213） |
| `collapsed`（`VideoOutput.Collapsed`・`VideoResponse.Collapsed`・`VideoRecords.Branches`） | 記録を読み取る（op=map）の項目。この派生へ出る枝を閉じているか | 設計書の項目名 `collapsed` から 1.1 の規則で導いた |
| `COLLAPSED_BRANCH_INVALID_VIDEO_ID` | 元の動画（枝の無い動画）の枝を閉じる・開くよう頼まれたときのコード | 2.3 の規則で `collapsedbranch.ErrInvalidVideoID` から導いた |
| `BandMapFold`（`collapsed`・`hiddenCount`・`label`・`onToggle`）・`BandMapCut.fold`・`BandMapFoldButton`（`web/ui/src/map/band-map-fold.tsx`） | web/ui の帯のマップの、切り出し点から出る枝の開き閉じのボタンの値と部品 | 人が決めた（2026-12-08、PR #213） |
| `foldPlaces`・`FoldPlace`（`x`・`timeWidth`）・`cutTimeBox`・`branchPath`（`web/ui/src/lib/band-map-fold-place.ts`）・`BandMapCutButton`（`web/ui/src/map/band-map-cut.tsx`） | web/ui の帯のマップの、枝の開き閉じのボタンと切り出し点の時刻の文の置き場所と枝の線の道筋を決める関数と、切り出し点のボタンの部品。近い切り出し点でボタンが重なるときは後のボタンを右に寄せ、SVG の右端を超えるときは左へ詰め、入らない時刻の文は出さない。寄せたボタンには切り出し点から引き出し線を引き、枝の線はボタンの下から出す | 人が決めた（2026-12-08、PR #213） |
| `BandCut.branchCount` | `useBandMap` の切り出し点の、枝の先の帯の本数（閉じると隠れる本数） | 人が決めた（2026-12-08、PR #213） |
| `useCollapsedBranch`（`toggle`・`collapseAll`・`errorText`）・`ProjectMapSummary`・`project-lane-header.tsx` | `screens/project/` の、枝の開き閉じの判断を持つフック、帯のマップの上の行（本数と「すべて閉じる」）の部品、帯の上の行（`LaneHeader`）を分けたファイル | 人が決めた（2026-12-08、PR #213） |
| 「「<用語>」（<時刻>）の枝を閉じる」・「「<用語>」（<時刻>）の枝を開く（隠れている派生 <N>本）」・「すべて閉じる」・「派生 <N>本 · 表示中 <M>本」 | 画面の文。開き閉じのボタンの名前と Tooltip、上の行のボタンと本数 | 「すべて閉じる」は ui.md。ほかはデザインの BandMapD の文に本数を添えたもので、人が決めた（2026-12-08、PR #213） |
| `request.FormatPPTX` | domain/request の、書き出しの形式の PowerPoint（設計書の「書き出しを頼む」の formats の `pptx`。出力は `out/<フォルダ名>.pptx`） | 値は設計書から導いた。名前は人が決めた（2026-12-08、PR #217）（`FormatMP4` にならった） |
| `CommandRunner.RenderPPTX` | usecase の port の、motion-deck の pptx で動画のフォルダを PowerPoint に書き出すメソッド（`adapter/command`。`RenderMP4` と同じく一時のファイルに書いてから名前を変える） | 人が決めた（2026-12-08、PR #217）（`RenderMP4` にならった） |
| `start_image`・`cut_image`（`VideoOutput.StartImage`・`CutImage`、`VideoResponse.startImage`・`cutImage`） | 記録を読み取る（op=map）の項目。持っている始まりと切り出し点の画面の画像の名前（無ければ null）。設計書の元の項目 `still_paths` を置き換えた | 人が決めた（2026-12-08、PR #221 の質問で答えた）。op=image の `image_kind`（start・cut）に `_image` を付けた |
| `video.ImageKind`（`ImageStart`・`ImageCut`・`ParseImageKind`）・`Video.ImageName`・`video.ErrInvalidImageKind`・`VIDEO_INVALID_IMAGE_KIND` | domain の、画面の画像の種類と、画像に写る中身から決まるファイルの名前（`start-<内容の版>.jpg`・`cut-<切り出し元のID>-<内容の版>-<ミリ秒>.jpg`）と、種類の誤りとそのコード | 人が決めた（2026-12-08、PR #221 の質問で答えた）。コードは 1.4 の規則で `image_kind` から導いた |
| `ImageWorker`（`NewImageWorker`・`Run`）・`ImageWaker`（`WantImages`）・`ImageClient`（`TakeImages`・`HasImage`・`ReadImage`）・`ImageShot`（`AtMs`・`Out`）・`QueueWorkerClients.Images`・`VideoClients.Images`・`VideoClients.ImageWaker` | usecase の、画面の画像を後ろで撮る処理役と、それに頼む port と、画像を撮って読む port（`adapter/command` の `video_image.go`） | 人が決めた（2026-12-08、PR #221 の質問で答えた）。`QueueWorker`・`QueueWaker`（`Wake`）にならった |
| `BandMapImage`（`src`・`text`）・`BandMapLane.image`・`BandMapCut.image`・`BandMapImageBox`（`web/ui/src/map/band-map-image.tsx`）・`VideoImageKind`・`ProjectBandMap` の `imageOf` | web/ui の帯のマップに重ねる画面の画像の値と部品、画面の画像の種類の型、画像の住所を引く関数 | 人が決めた（2026-12-08、PR #221 の質問で答えた） |
| `BandMapBandButton`（`web/ui/src/map/band-map-band-button.tsx`）・`BandMapLaneImages` の `onPlayStart`・`ImageShot.Folder` | web/ui の帯を押して再生するボタン（始まりの画像より後に描くため band-map.tsx から分けた）、始まりの画像を押したときの手当て、画像を持つ動画のフォルダ（無ければ作り直さずに置くのをやめる） | 人が決めた（2026-12-08、PR #221 の質問で答えた） |
| `VideoOutput.ContentRevision`・`VideoResponse.contentRevision`・`PlayTarget.contentRevision`・`VideoPlayerOptions` の `videos`・`openedOf`・`reloadOf`・`frameOf`・`stateOf`・`FrameState.load` | op=map に足した内容の版（設計書の `content_revision` を 1.1 から導いた）と、再生の枠で開いた動画の版、`useVideoPlayer` に渡すマップの今の動画、開いている動画の今の値・版が上がったときに読み込み直す選択・iframe の key と住所・今の読み込みの枠の状態を選ぶ関数と、枠の状態がどの読み込みのものかの番号。開いている動画の版が上がったら今の位置から読み込み直すので、保存の後に呼んでいた `useVideoPlayer` の `reload` と `useVideoFix` の `onSaved`・`ProjectMap` の `onFixed` は無くした（#229） | 人が決めた（2026-12-08、PR #230 の質問で答えた） |

### 2.9 作成のAIのモデル

| 名前 | 何か | 根拠 |
|---|---|---|
| `requests.model` | 依頼の作成のAIのモデル。configOptions のモデルの項目の選択肢の value をそのまま持ち、NULL は「指定しない」 | 人が決めた（2026-12-07、issue #95） |
| `default_model_claude_code`・`default_model_codex` | `app_settings` の key。作成のAIごとの既定のモデル | 人が決めた（2026-12-07、issue #95） |
| `""`（空の文字列） | `default_model_claude_code`・`default_model_codex` の値で「指定しない」を表す | 人が決めた（2026-12-07、PR #196） |
| `agent_models` | 「記録を読み取る」の op。作成のAIごとの今のモデルの一覧（`agent`・`models`。`models` は `value`・`name` の配列）を返す | 人が決めた（2026-12-07、PR #196） |
| `model_unavailable` | 「作成のAIのセッションで指示文を送る」の failed の reason。選んだモデルに変えられなかった | 人が決めた（2026-12-07、PR #196） |
| `Model`・`NewModel`・`Value`・`Name` | domain/agentconnection。モデルの一覧の1つ（value と name の組） | 人が決めた（2026-12-07、PR #200） |
| `LoadModels`・`Models`・`ErrInvalidModel` | domain/agentconnection。接続が一覧を持つ操作（connected のときだけ）と、値が空のときの誤り | 人が決めた（2026-12-07、PR #200） |
| `FailureModelUnavailable` | domain/agentconnection。`model_unavailable` の Go の名前 | 人が決めた（2026-12-07、PR #200） |
| `ResolveModel` | domain/request。頼むときに、一覧（空なら設定の既定）と照らして依頼のモデルを決める | 人が決めた（2026-12-07、PR #200） |
| `SwitchAgent(agent, model)` | domain/request。既存の `SwitchAgent` に、新しいAIの既定のモデルを受ける引数を足した | 人が決めた（2026-12-07、PR #200） |
| `KeyDefaultModelClaudeCode`・`KeyDefaultModelCodex`・`DefaultModelKey`・`ModelAgent` | domain/appsetting。既定のモデルの設定の名前と、AIとの行き来 | 人が決めた（2026-12-07、PR #200） |
| `AgentModelReader`・`AgentClient.Models` | usecase の port。今の一覧を読む口と、つないだときに一覧を読む口 | 人が決めた（2026-12-07、PR #200） |
| `AgentConnectionOutput.Models`・`ModelsCause`・`AgentModelOutput` | usecase。`op=agent_models` の答えと、一覧を読めなかった理由 | 人が決めた（2026-12-07、PR #200） |
| `AgentPrompt.Model`・`summaryModelUnavailable` | usecase。処理役が渡すモデルと、失敗の要約の定数 | 人が決めた（2026-12-07、PR #200） |
| `Dirs{Agents, Data}`・`modelsTimeout`・`modelOption`・`selectModel`・`newSessionRequest` | adapter/acp。使い捨てのセッションの作業の場所、15秒の上限、モデルの項目の探し方と切り替え | 人が決めた（2026-12-07、PR #200） |
| `AgentModelResponse`・`AgentConnectionResponse.Models`・`CreateRequestRequest.Model`・`RequestResponse.Model` | adapter/wails。画面に渡す型 | 人が決めた（2026-12-07、PR #200） |
| `agent-models.ts`・`use-default-model.ts`・`default-model-field.tsx`・`agent-connection-row.tsx`・`video-model-field.tsx` | 画面のファイル。選択肢の補助・設定の既定のモデルの判断と欄・接続の行・動画を作るのモデルの欄 | 人が決めた（2026-12-07、PR #200） |
| 「モデル」・「既定のモデル」 | 画面の文。動画を作るの欄と作成キューの項目は「モデル」、設定の欄は「既定のモデル」 | 人が決めた（2026-12-07、PR #200） |

### 2.10 明暗

| 名前 | 何か | 根拠 |
|---|---|---|
| `watchSystemTheme`（`web/ui/src/lib/system-theme.ts`） | web/ui の、`<html>` の `data-theme` を端末の明暗（`prefers-color-scheme`）に合わせ、端末の明暗が変わるたびに当て直す関数。設定を持たないスマホアプリと公開ページが `main.tsx` で1回だけ呼ぶ。返す関数で見るのをやめる | 人が決めた（2026-12-07、PR #209） |
| `theme.js`（`web/public/public/theme.js`） | 公開ページの、最初の描画の前に端末の明暗を当てる script。`index.html` が `<script src="/theme.js">` で読む（CSP の `script-src 'self'` に通すため、インラインにしない） | 人が決めた（2026-12-07、PR #209） |

### 2.11 派生の作成

| 名前 | 何か | 根拠 |
|---|---|---|
| `add_origin_scene`（行が無いとき） | `app_settings` の行が無ければ「どこから来たか」の場面を入れる（1 として扱う）。`appsetting.AddOriginScene` | 人が決めた（2026-12-07、PR #210） |
| `DeckCueReader`・`Cues` | usecase の port。切り出し元のデッキの timeline.js から字幕を読む口。読めなければ依頼を作らない | 人が決めた（2026-12-07、PR #210） |
| `VideoInspection.Title` | usecase。作り終えたデッキの script.json の title | 人が決めた（2026-12-07、PR #210） |
| `Video.CheckCuttable`・`AdoptDeckTitle` | domain/video。切り出せる動画かと切り出し点の検査、作成の AI が付けた題を学習者が変えていなければ使う操作 | 人が決めた（2026-12-07、PR #210） |
| `request.KindDeriveCreate`・`DeriveCreate` | domain/request。派生の作成の依頼の種類と、`NewDeriveCreate` に渡す材料 | 人が決めた（2026-12-07、PR #210） |
| `request.CheckDeriveTemplate` | domain/request。テンプレートが派生の作成に使える（派生用の保存済みの）ものかの検査。字幕を読む前とトランザクションの中の両方で使う | 人が決めた `Video.CheckCuttable`（PR #210）の「Check＋確かめる対象」の形から導いた |
| `VideoCutDialog`・`useVideoCut`・`useVideoCutForm` | pc の画面。ここから切り出すモーダルと、その判断のフック | 人が決めた（2026-12-07、PR #210） |
| `useAgentModel` | pc の画面。動画を作る・ここから切り出すモーダルの、作成の AI とモデルの欄の判断 | 人が決めた（2026-12-07、PR #210） |
| `ProjectPlayer` | pc の画面。再生の枠と、その横の「ここから切り出す」 | 人が決めた（2026-12-07、PR #210） |

### 2.12 切り出し元の付け替え

| 名前 | 何か | 根拠 |
|---|---|---|
| `VideoUsecase.Reparent`・`VideoService.Reparent`・`ReparentVideoInput`・`ReparentVideoRequest`・`ReparentVideoResponse`・`useReparentVideoMutation` | 切り出し元を付け替える（IF007）の usecase・サービス・入力・要求・応答・画面の変更 | 1.3 の「付け替える」（`Reparent`・`ReparentVideo`）と 1.2・4.2 の形から導いた（#54） |
| `newParentVideoId`・`newCutTimeMs`・`expectedRevision` | `ReparentVideoRequest` の項目（設計書の要求の項目 `new_parent_video_id`・`new_cut_time_ms`・`expected_revision` の camelCase） | 1.1 から導いた（#54） |
| `ReparentVideoInput.ParentVideoID`・`CutTimeMs` | usecase の入力の、新しい切り出し元と時刻。`New` で始まる名前は lint（forbidigo の `^usecase\.New\w+$`）が DI の呼び出しと見なすので、`New` を外した | 人が決めた（2026-12-08、PR #218） |
| `Video.Reparent` | domain/video の、派生の切り出し元と切り出し点を付け替え、`needs_cut_check` を外す操作 | 1.3 の「付け替える」から導いた（#54） |
| `VideoReparentRepository`（`Reparent`）・`VideoRecords.Reparents` | usecase の port の、付け替えを版付きの UPDATE で書く記録と、`NewVideoUsecase` に渡す束の項目（`VideoRepository` は interfacebloat の上限の10に達しているので分けた。`VideoDeletionRepository` と同じ形） | 人が決めた（2026-12-08、PR #218） |
| `CYCLE` | 設計書の「切り出し元を付け替える」の CYCLE（`usecase.ErrCycle`。新しい切り出し元が自分か子孫）。画面の文は「自分の派生には付け替えられません。」（ui.md の UI005）と「自分と自分の派生のほかの動画を選んでください。」 | コードは 1.4 の「そのまま」。説明の文は人が決めた（2026-12-08、PR #218） |
| `VideoReparentDialog`・`useVideoReparent`・`reparentChoices` | pc の画面。切り出し元を付け替えるモーダル（`/projects/$projectId` の上。帯の上の行の「…」の「別の動画に付け替える」から開く）と、その判断のフックと、付け替え先の選択肢を作る関数 | 人が決めた（2026-12-08、PR #218）（`VideoRenameDialog`・`useVideoRename` にならった） |
| 「別の動画に付け替える」・「「<題>」を付け替える」・「付け替え先の動画」・「付け替える」・「「<題>」を付け替えました」 | 画面の文。メニューの項目・モーダルの題・欄・主ボタン・知らせ | デザインの BandMapD.dc.html の「付け替え」の文（#54） |
| 「時刻（分:秒）」 | 画面の文。切り出し元を付け替えるモーダルの時刻の欄の名前（デザインは「時刻」。#53 のここから切り出すの欄に合わせた） | 人が決めた（2026-12-08、PR #218） |

### 2.13 画面での手直し

| 名前 | 何か | 根拠 |
|---|---|---|
| `video.Content`・`ParseContent`・`Content.Scenes`・`Content.Stale`・`Content.Apply`・`video.Scene`・`video.Element`・`video.Edit`・`NewEdit`・`video.Target`（`TargetText`・`TargetNarration`）・`video.ElementKind` | domain/video の、動画の HTML（`index.html`）と台本（`script.json`）から場面の文字とナレーションの文を取り出し、直した文を書き戻す値と関数（設計書の「動画の中身を手直しする」の要素の ID と書き戻しの決まり） | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `Video.MarkContentFixed`・`Video.MarkVoiceRemade`・`video.ValidateExpectedContentRevision` | domain/video の、手直しを保存して内容の版を上げる操作と、声を作り直して内容の版と長さを書く操作と、送られた内容の版の検査 | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `request.KindApplyFix`（`apply_fix`）・`request.ApplyFix`・`NewApplyFix`・`Request.BackupPath`・`request.BackupRoot`・`Request.RemakesVoice` | domain/request の、画面での手直しでナレーションを直したときの声の作り直しの依頼（設計書の kind `apply_fix`）と、始める前の動画のフォルダの写しの場所（`.lt-backup/<依頼のID>/`）と、声を作る依頼か | 種類の値は設計書のまま。ほかは人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `ListFixContentVideoInput`・`VideoFixContentOutput`・`VideoFixSceneOutput`・`VideoFixElementOutput`・`UpdateVideoInput`・`VideoEditInput`・`UpdateVideoOutput` | usecase の、手直しの中身を読む入力と出力、手直しを保存する入力（`edits` の1つが `VideoEditInput`）と出力 | 1.3 と 4.2 の形から導いた。人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `ListFixContentVideoRequest`・`VideoFixContentResponse`・`VideoFixSceneResponse`・`VideoFixElementResponse`・`UpdateVideoRequest`・`VideoEditRequest`・`UpdateVideoResponse` | adapter/wails の、画面に渡す型。項目は設計書の `video_id`・`content_revision`・`scenes`・`scene_id`・`texts`・`narrations`・`element_id`・`kind`・`value`・`expected_content_revision`・`edits`・`target`・`request_id` の camelCase | 1.1 から導いた。型の名前は人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `VideoFixRepository`（`UpdateContent`・`MarkCutCheckNeeded`）・`VideoRecords.Fixes`・`QueueWorkerRecords.Fixes` | usecase の port の、内容の版と長さを版付きの UPDATE で書く記録と、子の派生に切り出し点を確かめてほしい印を付ける記録（`VideoRepository` は interfacebloat の上限なので分けた） | 人が決めた（2026-12-08、PR #220 の質問で答えた）（`VideoReparentRepository` にならった） |
| `VideoFileClient`（`ReadFile`・`WriteFix`・`FinishFix`・`RecoverFix`・`Backup`・`RestoreBackup`・`ListBackups`）・`VideoClients.Files`・`QueueWorkerClients.Files` | usecase の port の、動画のフォルダのファイルを読み、保存の記録のファイル（`.fix-journal`）と一時ファイル（`<名前>.fix-tmp`）で置き換え、写しを作って戻す。実装は adapter/folder の `Client` | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `deckNarrator`・`narration` | usecase の、motion-deck と local-tts で原稿が変わったシーンの声を作る手順（アプリの道具の `deck_voice` と処理役の声の作り直しが共に使う） | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `QueueWorker.runApplyFix`・`settleApplyFix`・`restoreLeftBackups`・`noticeBackupFailed` | usecase の、処理役が声を作り直す手順、完了の記録、起動の回復で残った写しを戻す手順、戻せなかったときの知らせの文（写しの片付けは `restoreUnsettledBackup`・`removeSettledBackup`） | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `VideoFixDialog`・`useVideoFix`・`emptyRuleText`・`remakeVoiceText`・`useVideoPlayer` の `reload` | pc の画面。手直しのモーダルと、その判断のフックと、空にしたときの文と、ナレーションを直した場面に出す文（ui.md の「保存すると声を作り直します」）と、保存の後に再生の枠を今の位置から読み直す関数 | 人が決めた（2026-12-08、PR #220 の質問で答えた）（`VideoExportDialog`・`useVideoExport` にならった） |
| 「手直しする」・「「<題>」を手直しする」・「場面 <n>」・「文字 <n>」・「コード <n>」・「ナレーション <n>」・「保存する」・「「<題>」の手直しを保存しました」・「「<題>」の手直しを保存し、声の作り直しを作成キューに入れました」・「動画が変わりました。」・「この動画の依頼が進んでいます。」・「声の作り直し」 | 画面の文。メニューの項目・モーダルの題・場面の見出し・欄の名前・主ボタン・知らせ・保存の誤り（ui.md の文に句点を付けた）・作成キューの依頼の種類 | 「動画が変わりました」「この動画の依頼が進んでいます」「保存すると声を作り直します」は ui.md のまま。ほかは人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `FixJournal`（`ContentRevision`・`RemakesVoice`） | usecase の、画面での手直しの保存の記録のファイル（`.fix-journal`）の中身。ナレーションを直したかを持ち、起動の回復で版を上げるときに声の作り直しの依頼も作る（JSON は `contentRevision`・`remakesVoice`） | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `RequestDeletionRepository.FindByID`・`checkNoOpenRequest`・`checkNoLeftBackup`・`saveRecoveredFix` | usecase の、残った写しの依頼を読むメソッドと、進行中の依頼が無いか（確定のトランザクションの中でも確かめ直す）と、完了していない声の作り直しの写しが残っていないかの検査と、回復で版を上げて依頼を作る保存 | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `QueueWorker.restoreUnsettledBackup`・`removeSettledBackup` | usecase の、失敗・取り消しの反映を確定する前に写しで戻す手順と、完了を確定した後に写しを消す手順（`settleBackup` を2つに分けた） | 人が決めた（2026-12-08、PR #220 の質問で答えた） |
| `backupTempSuffix`・`copyTree`・`errorCurrentState`・`leftBackupTexts`・`fixBannerText` | folder の、写しを作っている間の一時の名前の後ろ（`.tmp`）とフォルダを中身ごと写す関数、画面の、AppError の今の状態を読む関数と、写しが残って断られたときの文と、保存の誤りの文を選ぶ関数 | 人が決めた（2026-12-08、PR #220 の質問で答えた） |

### 2.14 指示での手直し

| 名前 | 何か | 根拠 |
|---|---|---|
| `request.KindInstructFix`（`instruct_fix`）・`request.InstructFix`・`NewInstructFix`・`instructFixPrompt`・`Request.BacksUpVideo` | domain/request の、直したいことを書いて完了の動画を作成の AI に直してもらう依頼（設計書の kind `instruct_fix`）と、その作り方と、指示文の前に付ける決まった文と、始める前に動画のフォルダの写しを作る依頼（画面での手直しの反映と指示での手直し）か | 種類の値は設計書のまま。ほかは人が決めた（2026-12-08、PR #227 の質問で答えた）（`ApplyFix`・`NewApplyFix` にならった） |
| `Video.MarkInstructFixed` | domain/video の、作成の AI が直した後に内容の版を1増やして長さを書く操作（規則は `MarkVoiceRemade` と同じ） | 人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `CreateRequestInput.VideoID`・`Instruction`・`CreateRequestRequest.videoId`・`instruction` | usecase と adapter/wails の、指示での手直しで直す動画と直したいこと（設計書の `video_id`・`instruction` の camelCase） | 1.1 から導いた |
| `OpenRequestReader`（`ListOpenByVideos`）・`RequestRecords.Open`・`RequestClients.Files` | usecase の port の、頼むときに対象の動画の進行中の依頼を読む記録（`RequestRepository` は interfacebloat の上限なので分けた）と、残った写しを読む動画のファイル | 人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `createInstructFix`・`newInstructFix`・`findFixable`・`checkNoLeftBackup`（関数） | usecase の、指示での手直しの依頼を作る手順と、手直しを頼める動画かの検査と、完了していない依頼の写しが残っていないかの検査（画面での手直しの保存と共に使う） | 人が決めた（2026-12-08、PR #227 の質問で答えた）（`createDerive`・`findCuttable` にならった） |
| `QueueWorker.runInstructFix`・`promptAgent`・`agentWork`・`settleFixed`・`backupFailedNotice`・`noticeInstructBackupFailed` | usecase の、処理役が写しを作ってから作成の AI に直させる手順と、作成の AI に送って作り終えたかまでを見る共通の手順とその作業の場所、反映と手直しの完了の記録、戻せなかったときの知らせの文を選ぶ関数とその文 | 人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `useVideoInstructFix`・`instructionEmptyText`・`InstructFixPlace`・`FixBody`（`video-fix-scenes.tsx`）・`fixBannerText` の `FixAction`・`requestMutationKeys` | pc の画面。直したいことを書いて頼む判断のフックと、空のときの文と、頼む欄の部品と、場面の欄の部品（モーダルのファイルの依存の数の上限で分けた）と、誤りの文の「もう一度〜」の操作と、依頼を作る mutation のキー | 人が決めた（2026-12-08、PR #227 の質問で答えた）（`useVideoCut` にならった） |
| 「直したいことを書いて頼む」・「直したいこと」・「頼む」・「直したいことを入れてください。」・「「<題>」の手直しを作成キューに入れました」・「手直し」・「手直しの前の動画に戻せませんでした。PCアプリを開き直してください。」 | 画面の文。頼む欄の見出し・欄の名前・ボタン・空のときの文・知らせ・作成キューの依頼の種類・写しで戻せなかったときの知らせ | 「直したいこと」「頼む」は ui.md のまま。見出しの「直したいことを書いて頼む」は人が決めた（2026-12-08、PR #227 の質問で答えた）。ほかは人が決めた（2026-12-08、PR #227 の質問で答えた） |
| 「<AIの名前>が動画を直します。作成キューに入り、終わると動画が変わります。」・「例：2つ目の場面の図を大きくし、説明を短くしてください。」 | 画面の文。頼む欄の見出しの下の説明と、直したいことの欄の例 | 人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `AppToolWork`（`Start`・`End`・`Close`）・`AppToolSession.Work`・`QueueWorker.endToolSession`・`errRunEnded` | usecase の、1つの依頼のセッションでアプリの道具が中核で続けている作業を数えて締め切る型と、それをセッションで渡す項目と、実行の終わりに道具のセッションを閉じて作業が止まりきるまで待つ手順と、そのときに実行の ctx を止める理由（写しで戻すか作りかけのフォルダを消す前に、声の作業と同期の道具の呼出しが動画のフォルダへ書き続けないように） | `AppToolWork`・`endToolSession` の名前と、止まりきるまで待つ作りは人が決めた（2026-12-08、PR #227 の質問で答えた）。`AppToolSession.Work`・`errRunEnded` の名前は人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `useVideoFix` の `unsaved`・`useVideoInstructFix` の `unsaved`・`blockedText`・`unsavedFixText`・「直した文を保存してから頼んでください。」 | pc の画面。場面の欄で直した文を保存していないか、頼めない理由、その文（保存していない間は「頼む」を押せない） | 押せなくすることと文は人が決めた（2026-12-08、PR #227 の質問で答えた）。名前は人が決めた（2026-12-08、PR #227 の質問で答えた） |
| `AppToolVoice`（`Unready`・`markUnready`・`markDeckUnready`・`markVoiced`）・`AppToolSession.Voice`・`QueueWorker.voiceUnready`・`summaryTTSNotReady` | usecase の、1つの依頼のセッションで声を作れないまま（TTS_NOT_READY のまま）かを持つ型（声の道具が TTS_NOT_READY を返すと立ち、deck_voice で声を作れると下りる。作れた後は deck_voice の TTS_NOT_READY だけで立ち直す）と、それをセッションで渡す項目と、処理役が作り終えたときに読む関数と、そのときの失敗の要約 | 作業役の案（人の確認待ち、#311）。`AppToolWork`・`AppToolSession.Work` にならった |
| `sessionCall` | usecase の、道具の呼出しそのものをセッションの作業に数え、セッションが終わったら止まる ctx を作る関数（deck_init・deck_still などの同期の呼出しも、処理役が待てるように） | 人が決めた（2026-12-08、PR #227 の質問で答えた） |

### 2.15 テンプレートの一覧の既定と使った回数

| 名前 | 何か | 根拠 |
|---|---|---|
| `TemplateUsage`・`TemplateRepository.ListUsages` | usecase の port の、テンプレートごとの、どれかのプロジェクトの既定か（`IsDefault`）と使った回数（`UseCount`。取り消し中でも取り消し済みでもない作成の依頼の数）と、それを全部読むメソッド | 人が決めた（2026-12-08、PR #228 の質問で答えた）（1.3 の `List` から導いた） |
| `TemplateListItemOutput` | usecase の、テンプレートの一覧の1件（`TemplateOutput` に `IsDefault`・`UseCount` を足した形） | 人が決めた（2026-12-08、PR #228 の質問で答えた） |
| `TemplateResponse` の `isDefault`・`useCount` | adapter/wails の、画面に渡す一覧の1件の項目（設計書の `is_default`・`use_count` の camelCase） | 1.1 から導いた。項目の名前は人が決めた（2026-12-08、PR #228 の質問で答えた） |
| 「既定」・「<n>回使用」 | 画面の文。テンプレートの一覧の行の印と補足 | デザインの Templates.dc.html の一覧の行 |

### 2.16 作成のAIの欄

| 名前 | 何か | 根拠 |
|---|---|---|
| `SegmentedControl` の `description`・`error`・`ref`・`disabled` | web/ui の SegmentedControl に足した、選択肢の名前の下の説明（つながりの状態など）、台の下の誤りの文、選んでいる選択肢の radio に付く ref、まとめて押せなくする指定（Select・Radio の同じ名前にそろえた） | 人が決めた（2026-12-09、PR #234 の質問で答えた） |
| `video-agent` | 動画を作る・ここから切り出すの作成のAIの欄の radio の name | 人が決めた（2026-12-09、PR #234 の質問で答えた） |

### 2.17 YouTube のアカウント

| 名前 | 何か | 根拠 |
|---|---|---|
| `youtubeaccount.Client`・`NewClient`・`ReconstructClient`・`youtubeaccount.Account`・`New`・`Reconstruct`・`ScopeUpload`・`ScopeManage` | domain の、OAuth クライアント（ID と秘密の値）と、つないだアカウント（更新用の鍵とチャンネルの名前）と、求める2つの範囲 | 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `youtubeaccount.ErrInvalidRefreshToken`・`ErrInvalidChannelTitle`・`ErrNotFound` | domain の、更新用の鍵とチャンネルの名前の検査と、保管に鍵が無いことのエラー（画面に出る前に中核が扱う） | rules 2.3 の形。人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `CredentialStore`（`FindYouTubeClient`・`SaveYouTubeClient`・`FindYouTubeAccount`・`SaveYouTubeAccount`・`DeleteYouTubeAccount`） | usecase の port の、OS の資格情報の保管。実装は adapter/keyring の `CredentialStore` | rules 6 の表の名前。メソッドは 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `YouTubeClient`（`ReadClientFile`・`Authorize`・`FindChannelTitle`・`Revoke`）・`YouTubeGrant` | usecase の port の、Google の OAuth と YouTube Data API。実装は adapter/youtube の `Client` | rules 6 の表の名前。メソッドは 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `SaveClientYouTubeAccountInput`・`YouTubeAccountOutput`・`DisconnectYouTubeAccountOutput`・`SaveClientYouTubeAccountRequest`・`YouTubeAccountResponse`・`DisconnectYouTubeAccountResponse` | usecase の入力と出力、adapter/wails の画面に渡す型（`clientSaved`・`connected`・`channelTitle`・`revoked`。`channelTitle` は設計書の `channel_title` の camelCase） | 1.3 と 4.2 の形から導いた。人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `youtube.Endpoints`（`Auth`・`Exchange`・`Revoke`・`API`）・`GoogleEndpoints` | adapter/youtube の、Google の窓口の住所と本物の値（テストで手元の受け口に差し替える） | 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `client_id`・`client_secret`・`refresh_token`・`channel_title` | 資格情報の保管の JSON の項目（os_credentials は設計書のまま snake_case。`channel_title` は足した項目） | `client_id`・`client_secret` は設計書のまま。ほかは 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `YouTubeAccountField`・`YouTubeClientRow`・`YouTubeAccountRow`・`useYouTubeAccount`・`revokeFailedBanner`・`pickYouTubeClientFile`・`youTubeMessages`・`youTubeAccountKeys`（`["youtube-account"]`） | pc の画面。設定の YouTube の区画と行、その判断のフック、取り消しを送れなかったときの文、JSON を選ぶ窓、エラーの文の表、問い合わせのキー | 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| 「YouTube」・「OAuth クライアント」・「JSON を選ぶ」・「選んである」・「選んでいない」・「アカウント」・「つなぐ」・「つなぎ直す」・「外す」・「つながっている」・「つながっていない」・「ブラウザーで許可してください」・「ブラウザーからの答えを待っています。」・「OAuth クライアントを保存しました」・「「<チャンネル>」につなぎました」・「YouTube のアカウントを外しますか」・「YouTube のアカウントを外しました」・「外しました。Google には取り消しを送れませんでした。」 | 画面の文。区画の見出し・行の見出し・ボタン・札・許可を待つ窓・知らせ・外す確かめ・取り消しを送れなかったとき | 「Google のアカウントの「サードパーティのアクセス」からも外してください」は設計書のまま。札は作成の AI の札にそろえた。ほかは 人が決めた（2026-12-09、PR #240 の質問で答えた） |
| `FindChannelTitle` を `FindChannel` に替え、`YouTubeChannel`（`ID`・`Title`）を返す。`youtubeaccount.CheckScopes`・`Account.ChannelID`・`ErrInvalidChannelID`、保管の JSON の `channel_id` | 範囲をチャンネルを読む前に確かめるためと、つなぎ直しで別のチャンネルかを ID で比べるための名前 | チャンネルの ID で比べて保管に `channel_id` を置くことは人が決めた（2026-12-09、PR #240 の質問で答えた）。名前は 1.3・2.3 の形から導いた。`CheckScopes` は PR #240 の見直しの直しで足した |
| `ConnectYouTubeAccountOutput`・`ConnectYouTubeAccountResponse`（`PreviousRevokeFailed`・`previousRevokeFailed`）・`previousRevokeFailedBanner`・「つなぎ直しました。前のアカウントの許可を Google から取り消せませんでした。」・「前の Google のアカウントの「サードパーティのアクセス」から外してください。」 | つないだ結果に、前のチャンネルの鍵を取り消せなかったかを足した型と、そのときの注意の帯 | 取り消すことと注意の帯で知らせることは人が決めた（2026-12-09、PR #240 の質問で答えた）。名前と文は 4.2 の形と外すときの文から導いた |
| `YouTubeWaitingDialog` | 許可を待つ窓（web/ui の FormDialog。role は dialog） | PR #240 の見直しの直しで分けた |
| `discardGrant`・`newAccount`・`saveAccount` | usecase の非公開のメソッド。許可を得た後で失敗したとき、前のアカウントがあれば新しい鍵を捨て、無ければ取り消す | 振る舞いは人が決めた（2026-12-09、PR #240 の質問で答えた）。名前は作業役が付けた |

### 2.18 配備の命令

| 名前 | 何か | 根拠 |
|---|---|---|
| `relaycredential.Credential`・`Generate`・`Reconstruct`・`Plan`・`Host`・`ParseHost`・`KeyHash`・`Secrets`・`NamePCID`・`NamePCKeySHA256` | domain の、取り次ぎ役の住所と pc_id と PC の鍵の組、新しく作る・使い続けて秘密の値を送るかを決める規則、検査した公開の住所、Worker の秘密の値（表 relay_secrets の名前） | 秘密の値の名前は設計書のまま。ほかは 人が決めた（2026-12-09、PR #241 の質問で答えた） |
| `relaycredential.ErrInvalidPublicHost`・`ErrNotFound` | domain の、公開の住所の形の誤り（設計書の `public_host`）と、保管に relay か relay_next が無いこと | rules 2.3 の形 |
| `RelayCredentialStore`（`FindRelay`・`FindRelayNext`・`SaveRelayNext`） | usecase の port の、資格情報の保管の relay と relay_next。実装は adapter/keyring の `CredentialStore`（`relay.go`） | 人が決めた（2026-12-09、PR #241 の質問で答えた） |
| `WranglerClient`（`CheckLogin`・`HasZone`・`Deploy`）・`WranglerDeployment` | usecase の port の wrangler と、1回の配備の中身。実装は adapter/wrangler の `Client` | rules 3.2 の `<相手>Client`。人が決めた（2026-12-09、PR #241 の質問で答えた） |
| `DeployRelayCredentialInput`・`RelayCredentialOutput` | usecase の入力と出力（`PublicHost`・`Rekey`・`DryRun`、`VersionID`・`PublicURL`・`PCID`・`Secrets`・`DryRun`） | 1.3 の形と設計書の項目から導いた |
| `ErrWranglerLogin`・`ErrDomainNotFound`・`ErrKeyringFailed`・`DeployError` | usecase の、配備の命令が止まった理由（設計書の `WRANGLER_LOGIN`・`DOMAIN_NOT_FOUND`・`KEYRING_FAILED`・`DEPLOY_FAILED`） | コードは設計書のまま。名前は 人が決めた（2026-12-09、PR #241 の質問で答えた） |
| `relay_url`・`pc_id`・`pc_key` | 資格情報の保管の JSON の項目 | 設計書のまま |
| `adapter/wrangler`・`npm/`・`dist/`（`worker/index.js`・`assets/`）・`wrangler.json` | 配備の命令の wrangler のつなぎ、同梱する package.json と lock、同梱する取り次ぎ役と公開ページ、deploy に書く設定 | 人が決めた（2026-12-09、PR #241 の質問で答えた） |
| `deploy`（`deployArg`）・`--public-host`・`--rekey`・`--dry-run` | 配備の命令の引数 | 設計書のまま |
| `task build:deploy`・`build:deploy:bundle` | 同梱する取り次ぎ役のまとめた中身と公開ページを作る Task | 人が決めた（2026-12-09、PR #241 の質問で答えた） |

### 2.19 取り次ぎ役との常時の接続

| 名前 | 何か | 根拠 |
|---|---|---|
| `relayconnection.RelayConnection`・`New`・`Start`・`Succeed`・`Disconnect`・`State`・`Reason`・`WaitsLongest` | domain の、取り次ぎ役とのつながり（設計書の状態「PCアプリから外へのつながりの状態」）と、つなぎ直す前に60秒空ける理由 | 状態の名前は設計書のまま。ほかは agentconnection の形から導いた。人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `ReasonNotDeployed`・`ReasonUnauthorized`・`ReasonVersionMismatch`・`ReasonReplaced`・`ReasonFailed`（`not_deployed`・`unauthorized`・`version_mismatch`・`replaced`・`failed`） | つながっていない理由 | `not_deployed`・`unauthorized`・`failed` は設計書のまま。`version_mismatch`・`replaced` は人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `relayconnection.ConnectError`・`ErrInvalidReason`・`ErrInvalidTransition` | domain の、つなげなかった理由を持つエラーと、遷移の誤り | agentconnection の形 |
| `RelayConnectionUsecase`（`Run`・`Get`）・`RelayConnectionOutput` | usecase の、接続を保つ処理と今の状態 | 1.3 の形。人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `RelayClient`（`Connect`）・`RelayConnectionCredentials`（`FindRelay`・`FindRelayNext`・`PromoteRelayNext`）・`RelayConnectionNotifier`（`RelayConnectionChanged`） | usecase の port の、取り次ぎ役への WebSocket、つなぐときに読む資格情報の保管、つながりの知らせ。実装は adapter/relay の `Client`、adapter/keyring の `CredentialStore`（`relay.go`）、adapter/wails の `Notifier` | `RelayClient` は rules 6 の表の名前。ほかは人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `RelayConnectionService`（`Get`）・`RelayConnectionResponse`（`state`・`reason`） | adapter/wails の、画面から読む取り次ぎ役とのつながり | 4.2 の形。人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `RelayConnectionField`・`relayConnectionDescription`・`relayConnectionKeys`（`["relay-connection"]`）・「スマホから頼む」・「取り次ぎ役」 | pc の画面。設定の「スマホから頼む」の区画と、理由ごとの説明、問い合わせのキー、区画と行の見出し | 区画の見出しはデザインの Settings.dc.html のまま。ほかは人が決めた（2026-12-09、PR #244 の質問で答えた） |
| `pairingcode.PairingCode`・`New`・`Code`・`ExpiresAt`・`ErrInvalidCode`・`ErrInvalidExpiresAt` | domain の、取り次ぎ役が作ったつなぎ込みのコードと期限（PC は保存しない） | 2.1 の集約名 `pairing_code` と pc rules 2.3 の形。人が決めた（2026-12-09、PR #251 の質問で答えた） |
| `PairingCodeUsecase`（`Create`）・`PairingCodeOutput`・`PairingCodeClient`（`IssueCode`） | usecase の、コードを作る処理と答えと port。実装は adapter/relay の `Client`（`answerTimeout`・`session`・`request`・`deliver`・`forget`） | 1.3 の形と設計書の `issue_code`。人が決めた（2026-12-09、PR #251 の質問で答えた） |
| `PairingCodeService`（`Create`）・`PairingCodeResponse`（`code`・`expiresAt`） | adapter/wails の、画面からコードを作る呼び出し | 4.2 の形。人が決めた（2026-12-09、PR #251 の質問で答えた） |
| `PairingCodeField`・`PairingCodeDialog`・`usePairingCode`・`PairingCodeView`・`minutesLeft`・`formatPairingCode`・`useCreatePairingCodeMutation`・`pairingCodeMessages`・「端末を追加する」・「スマホをつなぐ」・「コードを作り直す」 | pc の画面。設定の「端末を追加する」と「スマホをつなぐ」の窓、その判断、エラーの文 | 「端末を追加する」「スマホをつなぐ」「コードを作り直す」はデザインの Settings.dc.html のまま。ほかは人が決めた（2026-12-09、PR #251 の質問で答えた） |
| `migrations.ts`（`migrations`）・`migrate`・表 `meta`（`k`・`v`）・`store/pairing-codes.ts`（`findPairingCode`・`insertPairingCode`・`updatePairingCode`・`deletePairingCode`）・`randomPairingCode`・`PcRelay.issueCode`・`PcRelay.rejectIssueCode` | relay の、表の版と、つなぎ込みのコードの保存と作成と断り | 表 `meta` と `k='schema'` は data.md の relay_devices の移行手順のまま。`store` の関数は relay-implement の rules 4.2、`migrations` は rules 4.4 の形。ほかの名前は人が決めた（2026-12-09、PR #251 の質問で答えた）。`meta` の列を `k`・`v` にすることは人が決めた（2026-12-09、PR #251 の質問で答えた） |
| `auth.ts`（`authorizePc`）・`log.ts`（`logEvent`）・`pc.ts`（`handlePc`）・`schemas/pc.ts` | relay の、PC の鍵の確かめ、ログ、`/pc/` の窓口、1通の形 | relay-implement の rules 3・6・7・9 の名前 |
| `device.Device`・`Record`・`ID`・`ParseID`・`State`（`StatePaired`・`StateRevoked`）・`New`・`Reconstruct`・`UnpairForNewRelay`・`ErrInvalidDeviceID`・`ErrInvalidName`・`ErrInvalidPairedAt`・`ErrInvalidRevokedAt`・`ErrInvalidTransition`・`ErrNotFound` | pc の domain の、つないだスマホ（表 devices）と、新しい取り次ぎ役を配備したときに外す操作 | 状態の名前は設計書のまま。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた） |
| `DeviceUsecase`（`Pair`・`Sync`・`UnpairAll`）・`PairDeviceInput`・`SyncDevicesInput`・`RelayDeviceInput`・`DeviceUnpairOutput`・`DeviceRepository`（`Add`・`ListPaired`・`Update`）・`DeviceNotifier`（`DevicePaired`・`Notice`）・`RelayCredentialOutput.PCIDChanged`・`RelayCredentialUsecase.FinishUnpair`・`RelayCredentialStore` の `FindUnpairMark`・`SaveUnpairMark`・`DeleteUnpairMark`・資格情報の保管の `relay_unpair`・`printUnpairMarkKept`・adapter/relay の `deviceRecorder`・`NewClient(httpClient, devices)`・`unpairDevices`・`printUnpaired` | pc の usecase と port の、取り次ぎ役が知らせたスマホを記録する処理、配備の命令で外す処理 | 人が決めた（2026-12-09、PR #254 の質問で答えた） |
| `DeviceUsecase` の `List`・`Rename`・`Unpair`・`Resend`・`forgetUnsent`・`revokeOnRelay`・`UnpairDeviceInput`・`UnpairDeviceOutput`（`Already`・`RelaySynced`）・`RenameDeviceInput`・`DeviceOutput`・`DeviceListOutput`・`DeviceRepository` の `Find`・`ListRevoked`・`DeviceRelayClient`（`RevokeDevice`）・`device.Device` の `Unpair`・`ConfirmRelayRevoked`・`Rename`・adapter/wails の `DeviceService`（`List`・`Rename`・`Unpair`）・`DeviceResponse`・`DeviceListResponse`・`RenameDeviceRequest`・`RenameDeviceResponse`・`UnpairDeviceRequest`・`UnpairDeviceResponse`・main の `deviceRelayLater` | pc の、PC からスマホを外す・名前を変える・外したことを送り直す処理 | `Unpair`・`Rename`・`List` は 1.3 の動詞。ほかは人が決めた（2026-12-09、PR #258 の質問で答えた） |
| `DeviceList`・`DeviceRow`・`DeviceRenameDialog`・`useDeviceList`・`useDeviceRename`・`deviceMeta`・`deviceKeys`（`["device"]`）・`deviceListQueryOptions`・`useRenameDeviceMutation`・`useUnpairDeviceMutation`・`deviceMessages`・「名前を変える」・「外す」・「つながっています」・「つないでいる端末はありません。」 | pc の画面の、設定のつないだスマホの一覧と名前を変える窓 | 「外す」「つながっています」「つないでいる端末はありません。」と外す確かめの文はデザインの Settings.dc.html のまま。ほかは人が決めた（2026-12-09、PR #258 の質問で答えた） |
| `paired-devices.ts`（`addPairedDevice`・`subscribePairedDevices`・`getPairedDevice`・`PairedDevice`）・`PairingCodeView` の `paired`・`pairedCloseRef` | pc の画面の、device_paired を受けて窓を「<name>とつながりました」に変える部品 | 文はデザインの Settings.dc.html の pairDone のまま。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた） |
| `store/devices.ts`（`DeviceRow`・`listDevice`・`insertDevice`）・`store/pairing-codes.ts` の `updatePairingCodeState`・`updatePairingCodeFailedAttempts`・`store/pairing.ts`（`pairInTransaction`・`hasDeviceRoom`・`pairedDeviceId`・`deviceSummaries`・`DeviceInput`・`maxPairedDevices`・`maxFailedAttempts`）・`auth.ts` の `newDeviceToken`・`deviceTokenBytes`・表 `relay_devices`（版4） | relay の、スマホの表と、コードでつなぐ処理 | 表の名前は設計書のまま（人が決めた（2026-12-09、PR #251 の質問で答えた））。版は #253 の表が先に版2・3を使ったので4にずらした。`jsonResponse`・`fieldOf`・`readJson` は develop（#253）のもの。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた）。`isPairedToken` を `pairedDeviceId` に置き換えたのは人が決めた（2026-12-09、PR #260 の質問で答えた） |
| `deviceKeyHash`（`auth.ts`）・`findDevice`（`store/devices.ts`）・`PcRelay.pairedDeviceId`・`pairedDeviceId`・`handleOp`・`handlePush`（`api.ts`）・`test/api-key.test.ts` | relay の、`POST /api/op`・`PUT /api/push` の検査順の1つ目のスマホの鍵の確かめ（確認方法 C052）。鍵から paired の device_id を引き、`/api/op` は PC へ渡す（#78）。`/api/push` は鍵の後に形を見て知らせの届け先を保存する（#82） | `deviceKeyHash` は relay rules 7 のまま。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた）。#78 で `PcRelay.isPairedDevice`・`handleDeviceEndpoint` を今の名前に置き換えたのは人が決めた（2026-12-09、PR #260 の質問で答えた）（「行を足すだけ」の例外） |
| mobile の `device.Device`・`New`・`Reconstruct`・`ID`・`Token`・`PushToken`・`Code`・`ParseCode`・`ErrInvalidCode`・`ErrInvalidDeviceID`・`ErrInvalidDeviceToken`・`ErrNotPaired`・`ErrCodeInvalid`・`ErrDeviceLimit`・`DeviceUsecase`（`Get`・`Pair`）・`PairDeviceInput`・`DeviceOutput`・`DeviceStore`（`Load`・`Save`）・`RelayClient`（`Pair`）・`ErrInvalidInput`・`ErrRelayUnavailable` | mobile の domain と usecase の、このスマホのつなぎ込み | エラーの名前は mobile rules 2・5.3 の形。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた） |
| mobile の adapter/keystore の `Store`・`New`・`storedDevice`・`keyDevice`、adapter/wails の `DeviceService`（`Get`・`Pair`）・`PairDeviceRequest`・`DeviceResponse`、main の `relayBase`・`deviceName`・`relayTimeout`、Taskfile の `PUBLIC_HOST`・`RELAY_LDFLAGS` | mobile の鍵の保管、画面から呼ぶ操作、取り次ぎ役の住所の埋め込み | `relayBase` と `learning-tree.device` は設計書のまま。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた） |
| `SettingsScreen`・`PcSection`・`DevicePairForm`・`DevicePairedNote`・`useDevicePairing`・`isPairingCode`・`deviceKeys`（`["device"]`）・`deviceQueryOptions`・`usePairDeviceMutation`・「PCとつながりました」 | mobile の画面の設定の「PC」の区画 | 区画の文はデザインの PhoneRequest2.dc.html のまま（PC の名前は除いた）。ほかは人が決めた（2026-12-09、PR #254 の質問で答えた） |

### 2.20 YouTube に上げる・埋め込んで再生する

| 名前 | 何か | 根拠 |
|---|---|---|
| `youtubeupload`（`YouTubeUpload`・`ID`・`ParseID`・`Privacy`・`Embeddable`・`Metadata`（`Title`・`Description`）・`NewMetadata`・`MaxContentRevision`・`ErrInvalidContentRevision`）・`YouTubeUploadRepository`（`Create`・`ListCurrentByProject`） | YouTube に上げた動画の集約と、表 youtube_uploads の記録。今の内容の版の限定公開の行だけを埋め込む | 人が決めた（2026-12-09、PR #246 の質問で答えた）。集約の名前は表の名前から 1 章の形で導いた |
| `request.KindYouTubeUpload`（`youtube_upload`）・`NewYouTubeUpload`・`Upload`（`URL`・`File`・`YouTubeVideoID`）・`UploadFile`（`Revision`・`Size`・`ModifiedAt`・`Same`）・`KeepUploadURL`・`CompleteYouTubeUpload`・`ErrInvalidUploadFile` | YouTube に上げる依頼の種類と、送信先の場所とそこへ送っている MP4 を記録する操作と、上げ終えた操作 | 種類の値は設計書のまま。ほかは人が決めた（2026-12-09、PR #246 の質問で答えた） |
| `RequestParamsRepository`（`UpdateParams`）・`YouTubeCredentialFinder`・`YouTubeUploadClient`（`Refresh`・`StartUpload`・`SendUpload`・`UploadStatus`）・`YouTubeUploadStart`・`VideoFileClient.StatFile`・`FileStat`・`ErrFileMissing` | usecase の port。送信先の場所を本体を送る前に記録する、資格情報を読む、再開できる送信をする、届き終えたかだけを問い合わせる、MP4 の大きさと時刻を読む | 人が決めた（2026-12-09、PR #246 の質問で答えた） |
| `uploadUrl`・`uploadRevision`・`uploadSize`・`uploadModifiedAt`（params_json）・`youTubeVideoId`（result_json） | YouTube に上げる依頼の JSON の項目 | 人が決めた（2026-12-09、PR #246 の質問で答えた） |
| 「YouTubeに上げる」 | 作成キューの依頼の種類の札 | 人が決めた（2026-12-09、PR #246 の質問で答えた） |
| `request.KindYouTubeUpdate`（`youtube_update`）・`NewYouTubeUpdate`・`YouTubeUpdate`・`YouTubeChange`（`YouTubeVideoID`・`Privacy`・`Title`・`Hides`）・`Request.YouTubeChange`・`ErrInvalidYouTubeChange` | YouTube の設定を変える依頼の種類と、送る値（変えないものは空）と、非公開にする依頼か | 種類の値は設計書のまま。ほかは人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `youtubeupload.ParsePrivacy`・`YouTubeUpload.ChangePrivacy`・`youtubeupload.NewTitle`・`ErrInvalidPrivacy`・`ErrNotFound`・`YouTubeUploadRepository`（`FindByID`・`UpdatePrivacy`・`ListUnlistedByVideos`） | 公開の設定を変えた結果を写す操作（遷移「unlisted → private」「private → unlisted」）と、YouTube の題を作る関数と、その記録 | 人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `YouTubeUpdateClient`（`UpdateVideo`）・`YouTubeVideoChange`・`ErrYouTubeVideoNotFound`・`QueueWorkerClients.YouTubeUpdate`・`QueueWorkerRecords.YouTubeUpdateRequests`・`CleanupRecords`（`YouTubeUploads`・`Requests`）・`QueueWorker.runYouTubeUpdate`・`settleYouTubeUpdate`・`hideCanceledUpload`・`Cleanup.hideUploads`・adapter/youtube の `update_video.go` | usecase の port と処理役・30日後の掃除の、YouTube の設定を変える・非公開にする依頼を入れる処理。依頼を入れる記録は `RequestEnqueueRepository` を使う | 人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `RequestEnqueueRepository`（`MaxQueuePosition`・`Create`） | usecase の port の、待ちの最後に依頼を入れるときに使う依頼の記録。書き出しを頼む動画の usecase・30日後の掃除・処理役が使う（`RequestExportRepository` から付け替えた） | 中立の名前に付け替えて3か所で使い回すことと、名前は人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `ErrYouTubeNotOwner`・`summaryYouTubeNotOwner`・`hideSkipped`・adapter/youtube の `readOnlySnippet`・`readOnlyStatus`・`writable`・`reasonError` | videos.update の 403 forbidden（持ち主でない）の誤りと、その失敗の要約、非公開にする依頼を完了にしてよい誤りの判定、送り返さない読むだけの項目と、それを除く関数、apiError の区別を status と reason で行う関数 | 403 forbidden を分けて、非公開にする依頼なら完了にすることと、名前は人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `youTubeVideoId`・`privacy`・`title`（params_json） | YouTube の設定を変える依頼の JSON の項目 | `youTubeVideoId` は設計書の requests.params_json の例のまま。ほかは人が決めた（2026-12-09、PR #252 の質問で答えた） |
| 「YouTubeの設定を変える」 | 作成キューの依頼の種類の札 | 設計書の依頼の種類の名前のまま。札にすることは人が決めた（2026-12-09、PR #252 の質問で答えた） |
| `EmbedPathPrefix`（`/embed/`）・`EmbedHandler`・`NewEmbedHandler`・`youtube-bridge.js`・`embedCSP`・`embedStyle`・`VideoResponse.EmbedURL`（`embedUrl`）・`VideoOutput.YouTubeVideoID`・`VideoRecords.YouTubeUploads`・`NewVideoService` の `embedRoot`・`frameOf` の `embedded`・`sandbox`（`htmlSandbox`・`embedSandbox`） | 127.0.0.1 で配る YouTube の埋め込みだけのページと、それを開く再生の枠。知らせは HTML の動画と同じ `motion:*` を使う | `/embed/` は設計書のまま。ほかは人が決めた（2026-12-09、PR #246 の質問で答えた） |
| `VideoOutput.Reflect`・`ReflectFixed`（`fixed`）・`ReflectNew`（`new`）・`reflectReason`・`YouTubeUpload.Behind`・`VideoUsecase.youTubeStates`（`youTubeState`）・`VideoUsecase.reflectTargets`・`VideoRecords.Publications`・list_videos の `reflect`・mobile の `VideoSummary.Reflect`・`VideoResponse.Reflect`（`reflect`）・画面の `unavailableText` | 公開中か反映中のプロジェクトで、次の反映で載る完了の動画の理由（手直しした・最後の反映の後にできた）と、それを決める処理、スマホの埋め込めない動画の帯の文を選ぶ関数 | 人が決めた（2026-12-12、#306 の質問で答えた）。名前は作業役の案（人の確認待ち、#306） |
| `Video.NarrateWith`・`Video.Voice`・`video.Record.Voice` | 動画の、最後にナレーションを作った声（videos.voice）を記録する操作と読む値 | 人が決めた（2026-12-09、PR #246 の質問で答えた） |
| `MotionDeckClient.NarrationVoices`・`QueueWorker.deckVoice` | デッキのシーンごとの声の記録（motion.voice）を読む操作と、指示での手直しの後にそろった声を選ぶ処理 | 人が決めた（2026-12-09、PR #246 の質問で答えた） |

### 2.21 プロジェクトを公開する・反映する

| 名前 | 何か | 根拠 |
|---|---|---|
| `publication`（`Publication`・`New`・`Reconstruct`・`Record`・`Start`・`ValidateStart`・`Rerun`・`Reflect`・`ReplaceMap`・`InProgress`・`HasPublicMap`・`BlocksProjectDelete`・`NextMapRevision`・`Targets`・`PublishedVideo`）・`State`・`Scope`・`Viewer`・`RunID`・`Slug`（`PagePath`）・`Passphrase`（`NewPassphrase`・`ReconstructPassphrase`・`Matches`） | プロジェクトの公開の集約（表 publications・publication_roots・published_videos）。状態・範囲・見られる人の値は設計書のまま | 集約の名前は表の名前から 1 章の形で導いた。メソッドの名前は人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `Publication.SameSettings` | 準備中・反映中に送られた入力が、今の範囲・選んだ元の動画・見られる人を変えず、合言葉の作り直しも頼まないか | 人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublicationRepository`・`PublishRequestRepository`（`CreateInRun`・`ListStatesByRun`・`AdoptOpenYouTubeRequests`）・`PublicMapClient`（`PutImage`・`PutMap`・`DeleteMap`）・`PublicMap`・`PublicMapVideo`・`PublicMapCredentials`・`PublicationWaker`（`Advance`）・`PublicationNotifier`（`PublicationChanged`）・`ErrPublicMapStale`・`ErrRelayFailed`・`ErrYouTubeNotConnected` | usecase の port とエラー。実装は adapter/sqlite の `PublicationRepository`・`RequestRepository`、adapter/relay の `PublicMapClient`、adapter/keyring の `CredentialStore`、adapter/wails の `Notifier` | 人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublicationNotifier.Notice` | 公開の処理役が進めなかった理由を学習者に知らせ、もとの誤りを記録に残す port。adapter/wails の `Notifier.Notice` がログ（slog）と知らせを出す | 本体の `Notifier.Notice` と同じ形にした。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublicationUsecase`（`List`・`Publish`）・`PublishPublicationInput`（`RenewPassphrase` は設計書の new_passphrase）・`PublishPublicationOutput`・`PublicationOutput`・`PublicationWorker`（`Run`・`AdvanceAll`・`Advance`）・`CleanupPublishing`・`ProjectRelay` | usecase の、公開する・反映する、run の依頼が全て完了した後に公開の情報を置く処理役、30日後の掃除の置き直し、プロジェクトの削除の公開の情報の削除 | 1.3 の形。`RenewPassphrase` は lint（forbidigo の New）を避けた名前。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `ProjectClients` | `NewProjectUsecase` が使う外とのつなぎを1つにまとめた引数 | revive の argument-limit 5 に収めるため。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublicMapTurn`（`Exclusive`）・`PublicMapClients.Turn`・`ProjectRelay.Turn`・`PublicMapStaleError`（`Revision`）・`failedNotice` | 公開の処理役・30日後の掃除・プロジェクトの削除が取り次ぎ役の公開の情報を1本ずつ置く・消す順番、STALE の答えにある取り次ぎ役の今の revision、処理役が知らせる文 | 人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublicationService`（`List`・`Publish`）・`PublicationResponse`・`PublishPublicationRequest`（`renewPassphrase`・`rootVideoIDs`）・`PublishPublicationResponse` | adapter/wails の、画面から呼ぶ公開の操作 | 4.2 の形。名前は人が決めた（2026-12-09、PR #253 の質問で答えた）。`rootVideoIDs` は、`rootVideoIds` にすると `task lint` が「json(camel): got 'rootVideoIds' want 'rootVideoIDs' (tagliatelle)」で落ちるため（2026-12-09 に確かめた） |
| `PublicationTable`・`PublishPanel`・`PublishContent`・`usePublishPanel`・`publicationKeys`（`["publication"]`）・`PUBLICATION_*`・`RELAY_FAILED`・`YOUTUBE_NOT_CONNECTED` の文 | pc の画面の Web公開の管理と、エラーの文 | 状態の文は ui.md のまま。ほかは人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `publicationBadge`（「公開中 · 反映待ちあり」）・`openPage`（「公開ページで見る」）・`readyCount`（「すべての動画(N本)」）・`featureMessages`（`feature-error-messages.ts`） | 公開中でまだ載っていない動画があるときの札、公開ページを外のブラウザーで開く操作、完了した動画の本数、機能ごとのエラーの文をまとめる表 | 札と「公開ページで見る」と本数は Claude Design の Publish.dc.html に合わせた。`featureMessages` は error-messages.ts を oxlint の max-lines 300 に収めるため。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublishRequestRepository.ListOpenByVideos`・`PublicationWorkerRecords.Hides`・`PublicationNotifier.QueueChanged`・`youtubePlan`（`request`・`change`）・`hideUnreflected`・`queueWakerLater`（main.go） | 公開する・反映するで、上げ済みの動画に限定公開に戻す・題を変える依頼を決める記録と判断、反映で外れた動画と前のアップロードを非公開にする依頼、作成の処理役より先に作る公開の処理役が後で結ぶ作成の処理役 | `ListOpenByVideos`・`QueueChanged` は既存の port と同じ名前にした。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PUT`・`DELETE /pc/maps/{slug}`・`PUT /pc/images/{slug}/{image_hash}`・表 `relay_public_maps`・`relay_public_images` | relay の、公開の情報と画像を置く・消す窓口と記録 | 設計書の「公開の情報を置く・消す」（interfaces.md）と data.md のまま |
| `?revision=`（十進の0以上の整数。0 も受ける）・`STALE`（409、答えに今の `revision`）・`FAILED`（400、1MiB を超える公開の情報は field=map） | relay の削除の revision の渡し方と、答えの状態の番号 | 人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `PublishRequestRepository.UpdateState`・`cancelHides`・`YouTubeUpload.ChangeTitle`（`Title`）・`YouTubeUploadRepository.UpdateTitle`・`recordYouTubeChange`・`RunRequestCreator`（`CreateInRunOf`）・`QueueWorkerRecords.Reuploads`・`enqueueReupload`・`PublicationUsecase.ensure`・`showsPageLink` | 前の run の続きの YouTube の依頼を新しい run に移す、範囲に戻した動画の待ちか失敗の非公開にする依頼を取り消す、YouTube に送った題を記録する、YouTube で消えた動画を上げ直す依頼を同じ run に入れる、一覧を読むときに公開の設定の行を作る、欄に公開リンクを出すか | 見直しの答え（2026-12-09）を作るために足した名前。人が決めた（2026-12-09、PR #253 の質問で答えた） |
| `Publication.Unpublish`・`FinishUnpublish`・`Stopping`・`PublicationUsecase.Unpublish`・`UnpublishPublicationInput`・`UnpublishPublicationOutput`・`PublicationService.Unpublish`・`UnpublishPublicationRequest`・`UnpublishPublicationResponse`・`useUnpublishPublicationMutation`・`useUnpublish`・`UnpublishDialog`・`PublishFooter` | 公開をやめる（遷移「→ stopping」と「stopping → unpublished」）、公開をやめている途中か、画面から呼ぶ公開をやめるとその型、画面の公開をやめるの判断と確かめのモーダル、選んだプロジェクトの欄の下の区画 | 動詞は 1.3 の「公開をやめる」（`Unpublish`）。ほかは人が決めた（2026-12-09、PR #257 の質問で答えた） |
| `PublishRequestRepository`（`ListOpenYouTubeByProject`・`ListByRun`・`AdoptRequests`）・`YouTubeUploadRepository.ListUnlistedByProject`・`stopRequests`・`enqueueStopHides`・`stopHideRecords`・`PublicationWorker.advanceStopping`・`finishStopping`・`deletePublicMap`（usecase の関数）・`deleteFailedNotice`・sqlite の `selectRequests`・`selectUploads` | 公開をやめるときに片付ける YouTube の依頼と run の依頼を読む・移す記録、プロジェクトの限定公開のアップロード、前の run の依頼の片付け、非公開にする依頼を足す処理、処理役の公開をやめている間の進め方、公開の処理役とプロジェクトの削除が共に使う取り次ぎ役の公開の情報の削除、消せなかったときの知らせ、同じ列を読む SQL の共通の部分 | 人が決めた（2026-12-09、PR #257 の質問で答えた） |
| `ErrPublicMapUnauthorized`・`unauthorizedNotice`・`PublicationWorker.enqueueMissingHides`・`stillStopping`・`adoptOutsideHides`・`outsideHide` | 取り次ぎ役が PC の鍵が合わないと断ったこととその知らせ、公開をやめている間に足りない非公開にする依頼を DELETE より先に足す処理、読み直してまだ同じ run で公開をやめているか、run の外の待ちか作成中の非公開にする依頼を run に移す処理とその判定 | PR #257 の見直しの直しで足した名前。人が決めた（2026-12-09、PR #257 の質問で答えた） |
| `PublicationOutput.StopStalled`（`PublicationResponse.stopStalled`）・`PublicationUsecase.stopStalled`・`PublicationWorker.stopHideRecords` | 公開をやめている run に取り消しか失敗の依頼があり、「公開をやめる」でやり直さないとやめ終えないか、それを数える処理、処理役が非公開にする依頼を足すときの記録 | PR #257 の2回目の見直しの直しで足した名前。人が決めた（2026-12-09、PR #257 の質問で答えた） |
| `Project.StartDeleting`・`Deleting`・`DeletingAt`（`Record.DeletingAt`）・`project.ErrInvalidTransition`・`ProjectRepository.UpdateDeletingAt`・`PublishRequestRepository.ListFailedByProject`・`ProjectUsecase.startDeleting`・`deleteProjectRows`・`DeleteProjectOutput`（`Deleting`）・`DeleteProjectResponse`（`deleting`）・`PublicationWorker.rerunDeleting`・`PublicationWorkerRecords.FolderDeletions`・`Folders`・`ProjectClients.Queue`・`Publisher`・`Notifier`・`ProjectRecords.PublishRequests`・`Uploads` | 公開中のプロジェクトを削除したときの削除中の印（data.md の projects の列 `deleting_at`）とその書き込み、削除中にするときに取り消す失敗の依頼、行とフォルダを消す処理の共通の関数、削除したか削除中にしたかの答え、削除中のプロジェクトの取り消しの依頼を新しい run で作り直す処理、処理役が行とフォルダを消すのに使う記録とつなぎ、削除中にしたときに起こす処理役と知らせ | 列の名前は 1.1、ほかは 1.3 の「削除する」と既存の `UpdateOpenedAt`・`stopRequests` の形から作った。人が決めた（2026-12-10、PR #264 の質問で答えた）。注：`ErrRelayFailed`（RELAY_FAILED）は、削除では #259 で使わなくなった |
| `RequestStateRepository`（`ListStatesByProject`）・`PublicationWorkerRecords.RequestStates`・`PublicationWorker.deleteIdleProject` | 公開の処理役が削除中のプロジェクトの行を消す前に、進行中の依頼が無いかを見る記録とその処理 | PR #264 の見直しの直しで足した名前。既存の `RequestRepository.ListStatesByProject` と、1.3 の「削除する」の形から作った。人が決めた（2026-12-10、PR #264 の質問で答えた） |

### 2.22 スマホでプロジェクトと動画を見る

人が1回目の質問に答えた時点の行は、全て人が決めた（2026-12-09、PR #260 の1回目の質問で答えた）。2.19 の名前の置き換えは、「行を足すだけ」の例外として人が答えた。答えの後の直しで足した名前（「pc の `Client` の接続ごとの」の行と「mobile の `maxOpPages`」の行）は、人が決めた（2026-12-10、PR #260 の質問で答えた）。その行の扱い（何をするか）の出どころは、行ごとの根拠の列に書く。

| 名前 | 何か | 根拠 |
|---|---|---|
| `OpWaits`（`send`・`answer`・`endSocket`）・`op-waits.ts`・`migrations.ts` の `migrate`（hub.ts から移した）・`store/publish.ts`（`staleMapRevision`・`putMapInTransaction`・`deleteMapInTransaction`・`putImage`・`PutMapInput`・`PutImageInput`。hub.ts の公開の情報の処理を移した） | relay の、op を PC へ送って答えを待つ処理と、hub.ts を oxlint の max-lines 300・max-dependencies 10 に収めるために外へ出した処理 | `store/publish.ts` は `store/pairing.ts` の形（表をまたぐ処理） |
| `PC_OFFLINE`（503）・`RESULT_UNKNOWN`（504）・`op_result` の `outcome`（`success`・`rejected`・`unauthorized`） | relay の答えのコードと、PC の答えの種類 | コードと応答の名前は設計書のまま。`outcome` の名前は設計書の応答名から |
| pc の `DeviceUsecase.Authorize`・`AuthorizeDeviceInput`、adapter/relay の `deviceAuthorizer`・`projectLister`・`videoLister`・`listPage`・`pageOf`・`readPayload`・`readString`・`readCursor`・`projectItem`・`videoItem`・`listProjects`・`listVideos`・`treeOrder`・`newVideoItem`・`opPageSize`・`NewClient(httpClient, devices, ops)` | pc の、op の device_id がつないだスマホかの確かめと、list_projects・list_videos の答え | 1.3 の形と 1.7 の振り分け |
| mobile の `device.ErrUnauthorized`・`usecase.ErrPCOffline`・`ErrResultUnknown`・`RejectedError`・`DeviceStore.Delete`・`PCClient`（`ListProjects`・`ListVideos`）・`ListProjectsParams`・`ListProjectsResult`・`ProjectSummary`・`ListVideosParams`・`ListVideosResult`・`VideoSummary`・`ProjectUsecase`（`List`）・`ProjectOutput`・`ProjectListOutput`・`VideoUsecase`（`List`）・`ListVideoInput`・`VideoOutput`・`VideoListOutput`・`forgetIfUnauthorized`・`readAllPages`、adapter/keystore の `Store.Delete` | mobile の domain と usecase の、PC の記録を読む処理。鍵を断られたらつなぎ込みを消す | mobile rules 2・5.3 と 1.3 の形 |
| mobile の adapter/wails の `ProjectService`（`List`）・`ProjectResponse`・`ProjectListResponse`・`VideoService`（`List`）・`ListVideoRequest`・`VideoResponse`・`VideoListResponse`、main の `opTimeout`（20秒） | mobile の、画面から呼ぶ操作。PC への操作は取り次ぎ役の待ち（15秒）より長く待つ | 4.2 の形 |
| pc の `Client` の接続ごとの `workCtx`・`session.work`、`DeviceRepository.Find`・`UpdateLastSeen`、`Device.ReceiveOperation`、`device.ErrRevoked`・`ErrInvalidLastSeenAt`、`noticeLastSeenFailed`、errorCodes の `device.ErrNotFound`→`DEVICE_NOT_FOUND`、adapter/relay の `detailOf`・`newProjectItem`、`projectItem` の `video_count`・`making`、`videoItem` の `failed` | pc の、接続が終わったら op を止めて待つ処理、op を受けたときの last_seen_at、外したスマホと記録が無いスマホの見分け、断りの detail、プロジェクトの行の本数と作成中 | 名前は人が決めた（2026-12-10、PR #260 の質問で答えた）（`Find`・`DEVICE_NOT_FOUND` は #76 と同じ形）。last_seen_at を書く時と、unauthorized を外したスマホだけに返すことは人が決めた（2026-12-09、PR #260 の1回目の質問で答えた）。記録が無いときの DEVICE_NOT_FOUND、`noticeLastSeenFailed` の文、本数と作成中の数え方、表に無い誤りの INTERNAL は人が決めた（2026-12-09、PR #260 の2回目の質問で答えた） |
| mobile の `maxOpPages`（100）・`errTooManyPages`・`errCursorStuck`、`ProjectSummary`・`ProjectOutput`・`ProjectResponse` の `VideoCount`・`Making`、`VideoSummary`・`VideoOutput`・`VideoResponse` の `Failed`、画面の `firstPath`・`loadErrorKind`（`settings`・`offline`・`retry`）・`videoBadge`・`projectMeta`、MainActivity の `showFullscreen`・`hideFullscreen`・`exitFullscreen`・`fullscreenBack` | mobile の、読む頁の上限と同じ ID の除き、最初の画面、読めなかったときの帯、失敗の札、プロジェクトの行の「動画 N本」、YouTube の全画面 | 名前は人が決めた（2026-12-10、PR #260 の質問で答えた）（形は 1.3）。扱いは人が決めた（2026-12-09、PR #260 の1回目の質問で答えた）（失敗の文は人が決めた（2026-12-09、PR #260 の2回目の質問で答えた）、PC_OFFLINE の説明の文は人が決めた（2026-12-10、PR #260 の質問で答えた）） |
| `DEVICE_NOT_PAIRED`・`UNAUTHORIZED`・`PC_OFFLINE`・`RESULT_UNKNOWN`・`DEVICE_NOT_FOUND` | mobile の画面に返すコード（`device.ErrNotPaired`・`device.ErrUnauthorized`・`usecase.ErrPCOffline`・`usecase.ErrResultUnknown`）。PC が断ったコードはそのまま返す | `DEVICE_NOT_PAIRED` は 1.4 の `<集約>_<理由>` の形。`DEVICE_NOT_FOUND` は PC の境界のコード（#76 と同じ）。ほかは設計書のまま |
| web/ui の `TabBar`・`TabBarItem`（`tab-bar.tsx`）・`Header`（`header.tsx`）・`YouTubePlayer`（`player/youtube-player.tsx`）・`CornerDownRightIcon`・`ListRow` の `aside` と省ける `icon` | 晴天の TabBar と Header、YouTube の再生の枠、派生の行の印 | 部品の名前は晴天の rules 3.3 のまま |
| mobile の画面の `ProjectsScreen`・`ProjectScreen`・`VideoScreen`・`LoadError`・`RowLink`・`TabLink`・`videoMeta`・`projectKeys`（`["project"]`）・`projectListQueryOptions`・`videoKeys`（`["video"]`）・`videoListQueryOptions`、住所の `/projects`・`/projects/$projectId`・`/projects/$projectId/videos/$videoId` | mobile の画面のプロジェクトの一覧、プロジェクトの動画の一覧、動画の画面 | 「PCとつながっていません」はデザインの PhoneRequest2.dc.html のまま |


### 2.23 スマホの要求の取り決めの版

全ての行は人が決めた（2026-12-10、PR #266 の質問で答えた）。

| 名前 | 何か | 根拠 |
|---|---|---|
| 見出し `LT-Protocol`・`APP_UPDATE_REQUIRED`（426） | スマホの要求に付ける取り決めの版の見出しと、受けない版の答えのコード | 設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目のまま |
| relay の `phoneProtocolVersion`・`acceptsPhoneProtocol`・`versionPattern`（`api.ts`） | スマホの取り決めの版（今は1）と、見出しの値が受けられる版（今の版と1つ前。見出しの無い要求は版0）かを見る純粋な関数 | PC の hello の版（`hub.ts`）と分けるので `phone` を付けた。1.3 の表の動詞に当たらないので、真偽を返す関数は `accepts` で始めた |
| mobile の `protocolHeader`・`protocolVersion`・`codeAppUpdateRequired`（`adapter/relay/client.go`）・`usecase.ErrAppUpdateRequired`、画面に返すコード `APP_UPDATE_REQUIRED` | スマホが付ける見出しと版、426 の答えを読む誤り | コードは設計書のまま。誤りとコードの定数の名前は、`ErrPCOffline`・`codePCOffline` と同じくコードを PascalCase にした形 |

### 2.24 スマホから動画の作成を頼む

この節の名前は、印を付けた行のほかは人が決めた（2026-12-10、PR #270 の質問で答えた）。形は 1.3・1.7 と、既にある同じ種類の名前から作った。

| 名前 | 何か | 根拠 |
|---|---|---|
| `request.Source`・`NewPhoneSource`（`Origin`・`DeviceID`・`ClientRequestID`）・`request.OriginPhone`・`request.ErrInvalidClientRequestID`・`RootCreate`・`DeriveCreate`・`InstructFix` の `Source`・`Request.Source` | pc の domain の、依頼を頼んだスマホと client_request_id の組（data.md の requests の `device_id`・`client_request_id`） | 設計書の列の名前と origin の値 `phone` |
| migration `0020_add_phone_columns_to_requests.sql`・`idx_requests_device_client`・sqlite の `FindBySource` | pc の、requests にスマホの列と一意の組を足す移行と、その組で探す読み出し | 移行の名前は「何を足すか」の形。`FindBySource` は `FindByID` の形 |
| `RequestSourceReader`（`FindBySource`）・`AgentStateReader`（`Connected`）・`RequestRecords.Sources`・`RequestClients.Agents`・`CreateRequestInput` の `DeviceID`・`ClientRequestID`・`CreateRequestOutput.Duplicate`・`ErrAgentOffline`（`AGENT_OFFLINE`）・`REQUEST_INVALID_CLIENT_REQUEST_ID`・`RequestUsecase.preparePhone`・`findDuplicate`・`insertCreated`・`findOpenProject` | pc の usecase の、スマホからの依頼の再送をまとめる処理、作成の AI の接続の確かめ、削除中のプロジェクトを無いものとする処理 | `AGENT_OFFLINE` は設計書のコード。`REQUEST_INVALID_CLIENT_REQUEST_ID` は 1.4 の形 |
| adapter/relay の `templateLister`・`requestCreator`・`listTemplates`・`createRequest`・`templateItem`・`createdItem`・`createRequestKeys`・`readCreateFields`・`readTemplateKind`・`opMessage.ClientRequestID`・`projectItem` の `default_root_template_id`・`default_derive_template_id` | pc の、list_templates と create_request の op の答え | 1.7 の振り分け（`list_templates` → `template`、`create_request` → `request`） |
| mobile の `PCClient`（`ListTemplates`・`CreateRequest`）・`ListTemplatesParams`・`ListTemplatesResult`・`TemplateSummary`・`CreateRequestParams`・`CreateRequestResult`・`TemplateUsecase`（`List`）・`ListTemplateInput`・`TemplateOutput`・`TemplateListOutput`・`RequestUsecase`（`Create`）・`CreateRequestInput`・`CreateRequestOutput`・`listAll`・`listItem`・`listPage`、`ProjectSummary` の `DefaultRootTemplateID`・`DefaultDeriveTemplateID` | mobile の usecase の、テンプレートの一覧と作成の依頼、一覧を続きまで読む共通の処理 | mobile rules 3 の `<操作>Params`・`<操作>Result` の形 |
| mobile の adapter/wails の `TemplateService`（`List`）・`ListTemplateRequest`・`TemplateResponse`・`TemplateListResponse`・`RequestService`（`Create`）・`CreateRequestRequest`・`CreateRequestResponse` | mobile の、画面から呼ぶテンプレートの一覧と作成の依頼 | 4.2 の形 |
| mobile の画面の `RequestScreen`・`RequestPanel`・`RequestForm`・`RequestBanner`・`KindChoice`・`ProjectSelect`・`AgentSelect`・`RootFields`・`DeriveFields`・`DeriveSource`・`TemplateChoices`・`RequestSent`・`RequestVideosScreen`・`VideoPickRows`・`DeriveLink`・`useRequestForm`・`useCreateRequestMutation`・`templateKeys`（`["template"]`）・`templateListQueryOptions`、住所の `/request`（`kind`・`projectId`・`videoId`）・`/request/videos`（`projectId`） | mobile の頼む画面、派生を頼む動画を選ぶ画面、動画の画面の「派生を頼む」 | 住所は 1.6 の形 |
| mobile の画面の `RequestDraft`・`PendingRequest`・`SentRequest`（`duplicate`）・`useRequestDraft`・`updateRequestDraft`・`closeRequestSent`・`resetRequestDraft`（`request-draft.ts`） | 頼む画面の書きかけ（入れた値・送りかけの client_request_id・送った後の表示）を、画面の外に持つ置き場と、それを読む・変える・送った後の表示を閉じる・空に戻す関数 | 形は既にある `use<名前>`・`<集約><名前>` から作った（人が決めた（2026-12-10、PR #270 の質問で答えた）） |
| mobile の画面の `pcAnswered`・`answeredCodes`（`request-errors.ts`）、`PendingRequest` の `bodies` | PC が同じ組の前の依頼を探した後に返す断り（送りかけを作り直す誤り）かを見る関数とそのコードの一覧、その client_request_id で送った中身 | 形は既にある名前から作った（人が決めた（2026-12-10、PR #270 の質問で答えた）） |

### 2.25 スマホで作成キューを見て操作する

この節の名前は、印を付けた行のほかは人が決めた（2026-12-10、PR #276 の質問で答えた）。形は 1.3・1.7 と、2.22・2.24 の同じ種類の名前から作った。

| 名前 | 何か | 根拠 |
|---|---|---|
| pc の `RetryRequestInput.DeviceID`・`RequestUsecase.checkRetryable` | pc の usecase の、スマホからのもう一度試すで作成の AI の接続を確かめる処理 | `CreateRequestInput.DeviceID` と同じ形 |
| adapter/relay の `queueOperator`・`listQueue`・`cancelRequest`・`retryRequest`・`queueItem`・`canceledItem`・`retriedItem`・`readRequestID`・`fieldRequestID`・`startedAtLayout`・`Ops.Queue` | pc の、list_queue・cancel_request・retry_request の op の答え | 1.7 の振り分け（3つとも → `request`）。項目の名前は設計書の列のまま |
| mobile の `PCClient`（`ListQueue`・`CancelRequest`・`RetryRequest`）・`ListQueueParams`・`ListQueueResult`・`RequestSummary`・`CancelRequestParams`・`CancelRequestResult`・`RetryRequestParams`・`RetryRequestResult`・`RequestUsecase`（`List`・`Cancel`・`Retry`）・`RequestOutput`・`RequestListOutput`・`CancelRequestInput`・`CancelRequestOutput`・`RetryRequestInput`・`RetryRequestOutput`・`sendWithDevice` | mobile の usecase の、作成キューの一覧・取り消し・もう一度試すと、つないだスマホで1回送る共通の処理 | mobile rules 3 の `<操作>Params`・`<操作>Result` の形 |
| mobile の adapter/relay の `listQueueRequest`・`queueItem`・`requestIDPayload`、adapter/wails の `RequestService`（`List`・`Cancel`・`Retry`）・`RequestResponse`・`RequestListResponse`・`CancelRequestRequest`・`CancelRequestResponse`・`RetryRequestRequest`・`RetryRequestResponse` | mobile の、取り次ぎ役へ送る形と、画面から呼ぶ操作 | 4.2 の形 |
| web/ui の `BottomSheet`（`bottom-sheet.tsx`） | 晴天の下から出る枠 | 部品の名前は晴天の rules 3.3 のまま |
| mobile の画面の `QueueScreen`・`QueueList`・`QueueSheet`・`QueueTab`・`QueueRow`・`queueRows`・`formatElapsed`・`hasFailedRequest`・`nextQueuePlace`・`queuePlace`・`useQueueSheet`・`queueSearch`・`requestKeys`（`["request"]`）・`requestListQueryOptions`・`useCancelRequestMutation`・`useRetryRequestMutation`・`RequestSend`・`SentRequest.requestId`・`clock.ts`（`subscribeClock`・`getClock`・`subscribeNothing`）、住所の `/queue`（`requestId`） | mobile のキューの画面、下のタブの「キュー」、頼む画面の「PCにつながっています」の枠と送った後の番目 | `formatElapsed` と `clock.ts` は pc の画面と同じ名前。住所は 1.6 の形 |
| web/ui の `BottomSheet` の `focusAfterClose`、mobile の画面の `QueueSheet` の `focusAfterClose`・`useQueueSheet` の返す `row`・`gone`・`GoneSheet` | 閉じるときに開く前の場所が無くなっていたらフォーカスを移す先と、一覧から消えても枠に出す最後に見えた行・消えたか・そのときの枠 | React の props の名前の形（人が決めた（2026-12-10、寝る前に推奨どおりと答えた）） |

### 2.26 スマホで動画の中身を手直しする

この節の名前は、人が決めた（2026-12-11、PR #278 の質問で答えた）。形は 1.3・1.7 と、2.24・2.25 の同じ種類の名前から作った。

| 名前 | 何か | 根拠 |
|---|---|---|
| pc の `UpdateVideoInput.DeviceID`・`VideoUsecase.checkDefaultAgent`・`VideoRecords.Settings`・`VideoClients.Agents` | pc の usecase の、スマホからの保存で設定の既定の作成の AI の接続を確かめる処理 | 2.25 の `RetryRequestInput.DeviceID`・`checkRetryable` と同じ形 |
| adapter/relay の `videoFixer`・`getFixContent`・`saveFix`・`readEdits`・`Ops.Fixes` | pc の、get_fix_content・save_fix の op の答え | 1.7 の振り分け（2つとも → `video`）。項目の名前は設計書の列のまま |
| mobile の `PCClient`（`GetFixContent`・`SaveFix`）・`GetFixContentParams`・`GetFixContentResult`・`FixScene`・`FixElement`・`SaveFixParams`・`FixEdit`・`SaveFixResult`・`VideoUsecase`（`ListFixContent`・`Update`）・`ListFixContentVideoInput`・`VideoFixContentOutput`・`UpdateVideoInput`・`UpdateVideoOutput`・`RejectedError.CurrentState`・`CreateRequestParams`（`VideoID`・`Instruction`） | mobile の usecase の、手直しの中身を読む・保存する・指示での手直しを頼む | mobile rules 3 の `<操作>Params`・`<操作>Result` の形。usecase の名前は pc の同じ操作と同じ |
| mobile の adapter/relay の `createInstructFixPayload`、adapter/wails の `VideoService`（`ListFixContent`・`Update`）・`ListFixContentVideoRequest`・`VideoFixContentResponse`・`VideoFixSceneResponse`・`VideoFixElementResponse`・`UpdateVideoRequest`・`VideoEditRequest`・`UpdateVideoResponse`・`AppError.currentState` | mobile の、取り次ぎ役へ送る形と、画面から呼ぶ操作 | 4.2 の形。画面の型は pc の adapter/wails の同じ型と同じ名前 |
| mobile の画面の `VideoFixScreen`・`VideoFixBody`・`VideoFixScenes`・`InstructFixSection`・`FixLink`・`useVideoFix`・`useVideoInstructFix`・`fixScenes`・`fixEdits`・`fixBanner`・`instructAnswered`・`saveAnswered`（人が決めた（2026-12-11、PR #278 の質問で答えた））・`FixAction`・`video-fix-draft.ts`（`useVideoFixDraft`・`updateVideoFixDraft`・`PendingInstruct`・`VideoFixDraft.edits`（人が決めた（2026-12-11、PR #278 の質問で答えた）））・`fieldValue`・`nextPending`・`otherWasCreated`・`errorCurrentState`・`videoKeys.fix`・`queries/video-fix.ts`（`videoFixContentQueryOptions`・`useUpdateVideoMutation`）・`requestKeys.create`、住所の `/projects/$projectId/videos/$videoId/fix` | mobile の手直しの画面と、動画の画面の「手直しする」 | `useVideoFix`・`useVideoInstructFix`・`fixBanner` は pc の画面と同じ名前。住所は 1.6 の形 |

### 2.27 スマホから PC とのつなぎを外す

この節の名前は、作業役の案（人の確認待ち、#261）。1.3 の「外す」（`Unpair`）と、設計書の op の名前 `unpair_self` から作った。

| 名前 | 何か | 根拠 |
|---|---|---|
| pc の `DeviceUsecase.UnpairSelf`・`UnpairSelfDeviceInput`・`DeviceNotifier.DeviceUnpaired`・知らせ `device_unpaired`、adapter/relay の `selfUnpairer`・`unpairSelf`・`Ops.SelfUnpair` | pc の、スマホが自分を外す op の答えと、外したことを画面へ知らせる処理 | 1.7 では op の目的語から集約が決まらない（`unpair_self` は聞く）。外すスマホは `device` なので集約を `device` にし、PC からの `Unpair` と分けるため op の名前の `self` を付けた。知らせは `device_paired` と対にした |
| relay の `revokeSelf` | 取り次ぎ役の、unpair_self に PC が success で答えたときに、そのスマホを外す処理 | PC から外す `revokeDevice` と対にした |
| mobile の `DeviceUsecase.Unpair`・`UnpairDeviceOutput.PCUnpaired`・`PCClient.UnpairSelf`、adapter/wails の `DeviceService.Unpair`・`UnpairDeviceResponse`（`pcUnpaired`） | mobile の、このスマホを外して端末の鍵を消す処理と、画面から呼ぶ操作 | usecase とサービスは 1.3 の動詞。port のメソッドは op の名前 |
| mobile の画面の `useDeviceUnpair`・`device-unpair-parts.tsx`（`DeviceUnpairDialog`・`DeviceUnpairBanner`）・`UnpairBanner`・`useUnpairDeviceMutation`・「このスマホを外す」・「このスマホを外しますか」・「このスマホを外しました」・「PCの一覧からも外してください。」 | mobile の設定の「PC」の区画の外すボタンと確かめの窓と帯 | ボタン・窓・知らせの文はデザインの PhoneRequest2.dc.html のまま。帯の題は設計書「スマホとPCをつなぐ・外す」の4の文。`useUnpairDeviceMutation` は pc の画面と同じ名前 |

### 2.28 スマホで知らせの受け取りを登録する

この節の名前は、作業役の案（人の確認待ち、#82）。1.3 の「登録する」（`Register`）と、mobile rules 7.2 の知らせの名前 `push_token` から作った。

| 名前 | 何か | 根拠 |
|---|---|---|
| mobile の `device.ParsePushToken`・`Device.RegisterPush`・`ErrInvalidPushToken`、`DeviceUsecase.RegisterPush`・`RegisterPushDeviceInput`、`RelayClient.RegisterPush`・`RegisterPushParams` | mobile の、FCM のトークンを覚えて取り次ぎ役に置く処理 | 1.3 の動詞。トークンは集約 `device` の `push_token`（設計書の phone_storage）なので、`device` の usecase に置いた |
| mobile の adapter/wails の `PushTokenListener`・`NewPushTokenListener`・`Handle`・`EventPushToken`（`push_token`） | mobile の、Java から受けたトークンを中核に渡す処理 | 知らせの名前は mobile rules 7.2 のまま。画面から呼ぶものではないのでサービスにせず、`Listener` とした |
| Android の `PushSetup`（`start`・`stop`・`deliverToken`・`EVENT_PUSH_TOKEN`・`CHANNEL_CREATION`・`CHANNEL_CREATION_OLD`）・`PushService`・文字列 `push_channel_creation`（「作成の知らせ」） | Android の、知らせのチャンネルと許可とトークンの受け渡し | チャンネルの ID `creation_high` は、設計書の `creation` に重要度が高いことを足した（#297。重要度を上げるには ID を替えるしかないため。作業役の案（人の確認待ち、#297））。`CHANNEL_CREATION_OLD`（`creation`）は消す前のチャンネル。チャンネルの名前の文は設計書に無いので作業役が決めた |
| Android の `PushSetup` の `deliverState`・`notificationsPermitted`・`EVENT_PUSH_STATE`（`push_state`。中身 `{"permitted", "token_failed"}`）・`PushSettingsBridge`（page の `learningTreePush`・`openNotificationSettings`）、mobile の `device.JudgeNotify`・`NotifyFacts`・`NotifyState`・`NotifyReason`・`Device.UnregisterPush`、`DeviceUsecase.UpdatePushState`・`GetNotify`・`UpdateNotify`・`UpdatePushStateDeviceInput`・`UpdateNotifyDeviceInput`・`DeviceNotifyOutput`、`DeviceStore.LoadNotify`・`SaveNotify`、adapter/wails の `PushStateListener`・`EventPushState`・`EventNotifyChanged`（`notify_changed`）・`DeviceService.GetNotify`・`UpdateNotify`・`NotifyResponse`・`UpdateNotifyRequest`、画面の `NotifySection`・`useNotifySection`・`notifyQueryOptions`・`useUpdateNotifyMutation`、phone_storage の `notify_enabled` | 設定の「お知らせ」の区画（#293）：この端末で知らせを受けられるかを Java から Go へ渡す処理、スイッチの値の読み書き、知らせの状態の決め方、Android の設定を開く入口 | 作業役の案（人の確認待ち、#293）。動詞は 1.3 の「取る」（`Get`）と「直す・保存する（中身を書き換える）」（`Update`）。中身のキーは `push_token` にならって snake_case。`notify` は設計書の notify_done・notify_failed から取った |

### 2.29 スマホで作成の結果の知らせを受ける

この節の名前は、作業役の案（人の確認待ち、#83）。mobile rules 7.2 の知らせの名前 `push_received` と、設計書 ops の IF004 の data のキーから作った。押したことを画面へ渡す名前は足していない（画面の住所で渡す）。

| 名前 | 何か | 根拠 |
|---|---|---|
| Android の `PushService.onMessageReceived`・`show`、`PushSetup` の `deliverReceived`・`openedFragment`・`KIND_DONE`・`GROUP_CREATION`（`creation`）・`ACTION_OPEN_QUEUE`（`tokyo.yukihi.learningtree.OPEN_QUEUE`）・`EVENT_PUSH_RECEIVED`（`push_received`）・`EXTRA_KIND`（`kind`）・`EXTRA_REQUEST_ID`（`request_id`）・`EXTRA_TITLE`（`title`）、`PushService` の `handleIntent`・`summary`（タグ `creation_summary`）、`MainActivity` の `onNewIntent`・`pageLoaded` | Android の、届いた知らせを出して束にまとめて渡す処理と、押した知らせからキューのその依頼を、押した束からキューの一覧を開く処理（`GROUP_CREATION` 以下は #317。作業役の案（人の確認待ち、#317）） | `onMessageReceived`・`onNewIntent` は Android の名前。extras のキーは IF004 の data のキーのまま。`title` は設計書の「知らせを送る」の項目の名前（依頼の題） |
| mobile の画面の `notifications.ts`（`subscribeNotifications`） | mobile の、`push_received` を受けて作成キューを取り直す処理 | pc の画面の `subscribeNotifications` と同じ名前 |

### 2.30 完了と失敗をスマホに知らせる（pc）

この節の名前は、作業役の案（人の確認待ち、#83）。表の名前と1通の type・項目は設計書のまま。処理役と port は `QueueWorker`・`ImageWorker`（`ImageWaker`）・`PublicationWorker`（`PublicationWaker`）にならった。

| 名前 | 何か | 根拠 |
|---|---|---|
| `pendingnotification.PendingNotification`・`Record`・`ID`・`NewID`・`New`・`Reconstruct`・`Kind`（`KindDone`・`KindFailed`）・`Outcome`（`OutcomeSent`・`OutcomeSkipped`・`OutcomeFailed`）・`ParseOutcome`・`Outcome.Settles`・`Expired`・`ErrInvalidDeviceID`・`ErrInvalidKind`・`ErrInvalidOutcome`・`ErrNotFound` | pc の domain の、取り次ぎ役へまだ送れていない知らせ（表 pending_notifications の1行）と、notify_result の答え | 集約名は 2.1 の規則。`Kind` と `Outcome` の値は設計書の kind・outcome のまま。表の kind（`notify` 固定）は adapter/sqlite の定数 `notificationKindNotify` にした |
| `NotificationWorker`（`NewNotificationWorker`・`Run`・`SendPending`）・`notificationResendInterval` | usecase の、残っている知らせを古い順に1件ずつ取り次ぎ役へ送る処理役（起こされたときと5分ごと） | `Wake` は `QueueWaker` と同じ形になり lint（iface）で止まるので、`SendPending` にした |
| `NotificationWaker`（`SendPending`）・`NotificationRelayClient`（`Notify`）・`PendingNotificationRepository`（`List`・`Delete`）・`RequestNotificationRepository`（`FindNotificationTarget`・`Add`）・`NotificationTarget`（`DeviceID`・`Title`）・`NotificationNotifier`（`NotificationExpired`・`NotificationFailed`） | usecase の port。実装は adapter/sqlite の `PendingNotificationRepository`、adapter/relay の `Client`、adapter/wails の `Notifier`（ログにだけ出す） | rules 3.2 の形 |
| `QueueWorkerRecords.Notifications`・`QueueWorkerClients.Notifier`・`QueueWorker` の `saveFinished`・`placeNotification`・`sendNotification`・`failedLeft.notified`・`NewRelayConnectionUsecase` の `notifications` | 作成の処理役が、状態を変えるのと同じトランザクションで知らせを置き、確定の後に送る処理役を起こす。取り次ぎ役につながったときにも起こす | `Images`・`Publisher` にならった |
| adapter/relay の `notify`・`typeNotify`・`typeNotifyResult`・`Client.Notify`・`message.Outcome`、adapter/sqlite の `notifyBody`・`encodeNotifyBody`・`notifyType`、main の `notificationRelayLater` | 1通 notify・notify_result の型と、body_json の本文、後で結ぶ取り次ぎ役との接続 | 1通の名前は設計書のまま。`notificationRelayLater` は `deviceRelayLater` にならった |
| `relaycredential.NameFCMServiceAccount`・`WranglerClient.HasSecret`・adapter/wrangler の `Client.HasSecret`・`parseSecretList`・`workerSecret`・`workerNotFound`・`errSecretList`、usecase の `secretsToSend` | 配備の命令が、Worker に FCM_SERVICE_ACCOUNT があるかを `wrangler secret list` の名前だけで確かめ、無いときだけ空の文字列を送る | `NamePCID`・`HasZone` にならった |

### 2.31 端末の一覧の「最後の依頼」（pc）

人が決めた（2026-12-14、#341 の質問で答えた）のは、一覧に何の時刻を出すかだけ。名前は作業役の案（人の確認待ち）。

| 名前 | 何か | 根拠 |
|---|---|---|
| `DeviceRequestReader`（`LastCreatedAtByDevice`）・`NewDeviceUsecase` の `requests`・`DeviceOutput.LastRequestedAt`・`DeviceResponse.LastRequestedAt`（`lastRequestedAt`）・adapter/sqlite の `scanLastCreatedAt` | usecase の port と、つないだスマホの一覧の、そのスマホが作った最後の依頼の時刻（requests の device_id ごとの created_at の最大）。実装は adapter/sqlite の `RequestRepository` | port は `OpenRequestReader`・`RequestSourceReader` にならった（`RequestRepository` は interfacebloat の上限）。`LastSeenAt` と並べて、見出し「最後の依頼」に合わせた |
