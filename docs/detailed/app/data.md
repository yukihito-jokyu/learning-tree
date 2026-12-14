<!-- generated-by: write-detailed-design-document; body-sha256: 6b370cdc5c9abfa4f95f80607b841775750c8f19bcb48e85bb361b79c38665dc -->
# 物理データ

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **MP4**: 動画のファイルの形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **WAL**: SQLiteの書き込みの方式。先に書き込みの記録を残し、読み書きを同時にできるようにする。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

状態を何に保存し、どの制約と更新単位で整合性を保つかを定義する。

## 表

<a id="T001"></a>
### projects

| 項目 | 内容 |
| --- | --- |
| 目的 | プロジェクトと、種類ごとの既定のテンプレートを持つ。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | folder_path |
| キーの理由 | idで1件を識別する。folder_pathは2つのプロジェクトで同じフォルダを使わないために重複を許さない。 |
| 制約 | 名前の重複は許す。 |
| 索引 | idx_projects_opened(opened_at)<br>idx_projects_default_root_template(default_root_template_id)<br>idx_projects_default_derive_template(default_derive_template_id) |
| 索引の採用理由 | 一覧の最近開いた順の並べ替えに使う。名前の部分一致は件数が少ないため全件を読む。既定のテンプレートの2つは、テンプレートを消すときに、どれかのプロジェクトの既定になっていないかを確かめるのに使う。 |
| 更新の単位 | 1行ずつ更新する。 |
| 削除の単位と順序 | 削除は子の行（videos・requests・publications など）とともに1つのトランザクションで消し、フォルダはfolder_deletionsで後から消す。公開中なら、限定公開の動画を非公開にし終えてから同じ形で消す（人が決めた（2026-12-09、#259 の質問で答えた））。先にdeleting_atを付けることと、公開の処理役が消すことは人が決めた（2026-12-10、PR #264 の質問で答えた）。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| name | TEXT | false | なし | 1文字以上。100文字以下（文字数の上限）。 | 参照先なし。 | 非該当 | — |
| description | TEXT | false | '' | 1000文字以下（文字数の上限）。 | 参照先なし。 | 非該当 | — |
| folder_path | TEXT | false | なし | projects_root/<id>の絶対パス。 | 参照先なし。 | 非該当 | U1 1 |
| default_root_template_id | TEXT | true | NULL | root種類の保存済みのテンプレート。 | templates.id ON DELETE RESTRICT | 非該当 | — |
| default_derive_template_id | TEXT | true | NULL | derive種類の保存済みのテンプレート。 | templates.id ON DELETE RESTRICT | 非該当 | — |
| voice | TEXT | false | なし | 声の参照。「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」のどれか（docs/detailed-design-voice）。作るときの初めの値はapp_settings.default_voice（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。 | 参照先なし。 | 非該当 | — |
| revision | INTEGER | false | 0 | 0以上。更新ごとに1増やし、条件付き更新で比べる。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| opened_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。PCの画面がプロジェクトを開いてマップを読むときだけ更新し、知らせで読み直すときとスマホから開いたときは更新しない（人が決めた（2026-12-07、PR #197））。更新は「表示の記録を保存する」のop=openで行う（窓口の名前は人が決めた（2026-12-07、PR #197））。 | 参照先なし。 | 非該当 | — |
| deleting_at | INTEGER | true | NULL | UTCミリ秒の整数。公開中のプロジェクトを削除したときに付ける削除中の印で、限定公開のYouTubeの動画を非公開にし終えたら行ごと消える。付いている行はプロジェクトの一覧（op=projects）に出さない（人が決めた（2026-12-09、#259 の質問で答えた））。列で持つこと、公開の一覧と起動時の回復の対象にも出さないこと、開けないことは人が決めた（2026-12-10、PR #264 の質問で答えた）。 | 参照先なし。 | 非該当 | — |

#### projects

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  projects {
    TEXT id "id: TEXT"
    TEXT name "name: TEXT"
    TEXT description "description: TEXT"
    TEXT folder_path "folder_path: TEXT"
    TEXT default_root_template_id "default_root_template_id: TEXT"
    TEXT default_derive_template_id "default_derive_template_id: TEXT"
    TEXT voice "voice: TEXT"
    INTEGER revision "revision: INTEGER"
    INTEGER created_at "created_at: INTEGER"
    INTEGER updated_at "updated_at: INTEGER"
    INTEGER opened_at "opened_at: INTEGER"
    INTEGER deleting_at "deleting_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T002"></a>
### videos

| 項目 | 内容 |
| --- | --- |
| 目的 | 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | なし |
| キーの理由 | idで1件を識別する。同じプロジェクトで題の重複は許す。 |
| 制約 | CHECK((parent_video_id IS NULL) = (cut_time_ms IS NULL) AND (parent_video_id IS NULL) = (term IS NULL))。<br>CHECK((state='deleted') = (deleted_at IS NOT NULL))。<br>親子は同じプロジェクトに限る（中核が保存の前に確かめる）。 |
| 索引 | idx_videos_parent(parent_video_id)<br>idx_videos_project_state(project_id, state)<br>idx_videos_delete_group(delete_group_id) |
| 索引の採用理由 | 子孫をたどる、マップを組み立てる、まとまりで戻す・消すの3つの読み方に合わせる。 |
| 更新の単位 | 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 |
| 削除の単位と順序 | 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。消すフォルダには、行を消すとON DELETE CASCADEで一緒に消える子孫のものも含める（人が決めた（2026-12-08、PR #212））。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| project_id | TEXT | false | なし | 所属するプロジェクト。 | projects.id ON DELETE CASCADE | 非該当 | — |
| parent_video_id | TEXT | true | NULL | 元の動画ではNULL。派生では切り出し元。 | videos.id ON DELETE CASCADE | 非該当 | — |
| cut_time_ms | INTEGER | true | NULL | 派生では0以上で切り出し元のduration_ms未満。 | 参照先なし。 | 非該当 | — |
| term | TEXT | true | NULL | 派生では前後の空白を除いて1文字以上100文字以下（人が決めた（2026-12-07、PR #210））。 | 参照先なし。 | 非該当 | — |
| title | TEXT | false | なし | 1文字以上、100文字以下。派生では作る間は用語を入れ、完成したときに作成のAIが付けた題にする（「用語と時刻から派生の作成を頼む」）。 | 参照先なし。 | 非該当 | — |
| folder_name | TEXT | false | なし | videos/<id>。プロジェクトのフォルダからの相対パス。フォルダのout/stills/に帯に重ねる画面の画像（幅480ピクセルのJPEG）を置く。名前は始まりがstart-<content_revision>.jpg、切り出し点がcut-<parent_video_id>-<切り出し元のcontent_revision>-<cut_time_ms>.jpgで、画像に写る中身が変わると名前が変わる。表には列を足さず、ファイルがあるかで画像の有無を決める（人が決めた（2026-12-08、PR #221 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'making' | CHECK(state IN ('making','ready','deleted'))。 | 参照先なし。 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す | — |
| duration_ms | INTEGER | true | NULL | readyでは1以上。makingではNULL。 | 参照先なし。 | 非該当 | — |
| content_revision | INTEGER | false | 0 | 完了時に1、手直しごとに1増える。完了時に1にする前に完了した行は、移行0014のUPDATE videos SET content_revision = 1 WHERE state <> 'making' AND content_revision = 0で1にする。making以外の行（削除済みを含む）で0のままの行だけを変える（人が決めた（2026-12-08、PR #214））。 | 参照先なし。 | 非該当 | — |
| mp4_revision | INTEGER | true | NULL | 最後にMP4を書き出したときの内容の版。 | 参照先なし。 | 非該当 | — |
| needs_cut_check | INTEGER | false | 0 | 0か1。切り出し元の長さが変わったら1。 | 参照先なし。 | 非該当 | — |
| deleted_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。state=deletedのときだけ値を持つ。 | 参照先なし。 | 非該当 | — |
| delete_group_id | TEXT | true | NULL | state=deletedのときだけ値を持つ。 | 参照先なし。 | 非該当 | — |
| revision | INTEGER | false | 0 | 0以上。更新ごとに1増やし、条件付き更新で比べる。ただし、MP4を書き出してmp4_revisionを書くときは、revisionもupdated_atも上げない（人が決めた（2026-12-08、PR #214））。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| voice | TEXT | true | NULL | 最後にナレーションを作ったときの声の参照（projects.voiceと同じ形）。YouTubeの説明に入れるVOICEVOXの表記に使う（公開の設計）。作成中はNULL。元の動画と派生の作成を完了にするときと、画面での手直しで声を作り直した反映を完了にするときに、同じ書き込みで書く（人が決めた（2026-12-09、PR #246 の質問で答えた））。作成の完了では完了にする時のプロジェクトの声を書く（人が決めた（2026-12-09、PR #246 の質問で答えた））。指示そのものは声を変えない（人が決めた（2026-12-09、PR #246 の質問で答えた））。ただし、作成のAIが指示での手直しの中でdeck_voiceを使うと声が作り直されるので、指示での手直しを完了にするときは、デッキのtimeline.jsのシーンごとの声の記録（narration/scenes/<シーンのID>.jsonのmotion.voice）を読み、全てのシーンが同じ声ならその声を書く（実際に作り直された声に記録を合わせる）。シーンの声がそろわないか、記録の無いシーンがあるか、読めなければ書かずに前の記録のまま残し、依頼のログに残す（人が決めた（2026-12-09、PR #246 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| title_edited | INTEGER | false | 0 | 0か1。学習者が題を変えたら1（「動画の題を変える」）。1なら作成のAIの題で上書きしない。 | 参照先なし。 | 非該当 | — |

#### videos

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  videos {
    TEXT id "id: TEXT"
    TEXT project_id "project_id: TEXT"
    TEXT parent_video_id "parent_video_id: TEXT"
    INTEGER cut_time_ms "cut_time_ms: INTEGER"
    TEXT term "term: TEXT"
    TEXT title "title: TEXT"
    TEXT folder_name "folder_name: TEXT"
    TEXT state "state: TEXT"
    INTEGER duration_ms "duration_ms: INTEGER"
    INTEGER content_revision "content_revision: INTEGER"
    INTEGER mp4_revision "mp4_revision: INTEGER"
    INTEGER needs_cut_check "needs_cut_check: INTEGER"
    INTEGER deleted_at "deleted_at: INTEGER"
    TEXT delete_group_id "delete_group_id: TEXT"
    INTEGER revision "revision: INTEGER"
    INTEGER created_at "created_at: INTEGER"
    INTEGER updated_at "updated_at: INTEGER"
    TEXT voice "voice: TEXT"
    INTEGER title_edited "title_edited: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="G001"></a>

#### PCのアプリの記録の表の関係

表の参照の向きを示す。列と制約の全文は各表の項目にある。youtube_uploadsとpublished_videosは動画の行が消えても残る。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  projects ||--o{ videos : has
  videos ||--o{ videos : derives
  projects ||--o{ requests : has
  videos ||--o{ requests : targets
  templates ||--o{ requests : copied_from
  devices ||--o{ requests : sent
  requests ||--o{ request_logs : logs
  queue_control |o--o| requests : running
  projects ||--o| publications : has
  publications ||--o{ publication_roots : selects
  publications ||--o{ published_videos : reflected
  videos ||--o{ youtube_uploads : uploaded
  videos ||--o{ watched_ranges : watched
  projects ||--o{ collapsed_branches : folds
```

</details>


表の参照の向きを示す。列と制約の全文は各表の項目にある。youtube_uploadsとpublished_videosは動画の行が消えても残る。

> 表videos — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。

> 表requests — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。

<a id="T003"></a>
### templates

| 項目 | 内容 |
| --- | --- |
| 目的 | 全プロジェクトで共有するテンプレートを持つ。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | なし |
| キーの理由 | idで1件を識別する。名前の重複は許す。 |
| 制約 | なし |
| 索引 | idx_templates_kind_state(kind, state) |
| 索引の採用理由 | 作るときの選択肢（種類が合う保存済み）を出すために使う。 |
| 更新の単位 | 1行ずつ更新する。 |
| 削除の単位と順序 | 削除は1行を消し、requests.template_idをNULLにする。既定のものは中核が削除を断る。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| kind | TEXT | false | なし | CHECK(kind IN ('root','derive'))。 | 参照先なし。 | 非該当 | — |
| name | TEXT | false | '' | 保存済みでは1文字以上。 | 参照先なし。 | 非該当 | — |
| description | TEXT | false | '' | 1000文字以下（文字数の上限）。 | 参照先なし。 | 非該当 | — |
| length_label | TEXT | false | '' | {長さ}に入る文字。100文字以下（文字数の上限）。 | 参照先なし。 | 非該当 | — |
| body | TEXT | false | '' | 保存済みでは必ず入れる項目がそろう。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'draft' | CHECK(state IN ('draft','saved'))。 | 参照先なし。 | [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る | — |
| revision | INTEGER | false | 0 | 0以上。更新ごとに1増やし、条件付き更新で比べる。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### templates

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  templates {
    TEXT id "id: TEXT"
    TEXT kind "kind: TEXT"
    TEXT name "name: TEXT"
    TEXT description "description: TEXT"
    TEXT length_label "length_label: TEXT"
    TEXT body "body: TEXT"
    TEXT state "state: TEXT"
    INTEGER revision "revision: INTEGER"
    INTEGER created_at "created_at: INTEGER"
    INTEGER updated_at "updated_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T004"></a>
### requests

| 項目 | 内容 |
| --- | --- |
| 目的 | 作成の依頼を持つ。指示文は作った時点の写しである。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | device_id<br>client_request_id |
| キーの理由 | idで1件を識別する。スマホからの再送を同じ依頼にまとめるため、device_idとclient_request_idの組の重複を許さない（どちらかがNULLの行はSQLiteでは重複と比べない）。 |
| 制約 | CHECK(origin='pc' OR device_id IS NOT NULL)。CHECK(model IS NULL OR (agent IS NOT NULL AND model <> ''))。 device_idのON DELETE SET NULLとこのCHECKは、スマホの依頼が残るあいだdevicesの行を消すと両立せず、消す方が失敗する。devicesの行は外しても消さない（revoked_atを書く）ので今は起きない。行を消す処理を足すときは、先にスマホの依頼の扱いを決める（人が決めた（2026-12-10、PR #270 の質問で答えた））。 |
| 索引 | idx_requests_state_position(state, queue_position)<br>idx_requests_run(publish_run_id)<br>idx_requests_video_state(video_id, state) |
| 索引の採用理由 | 処理役の取り出し、公開の処理の完了の判定、動画ごとの進行中の依頼の確認に使う。 |
| 更新の単位 | 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 |
| 削除の単位と順序 | 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 modelの列は、新しい番号の移行でALTER TABLE requests ADD COLUMN model TEXT NULL CHECK(model IS NULL OR (agent IS NOT NULL AND model <> ''))として足す。前からある行はNULL（指定しない）になる（人が決めた（2026-12-07、PR #196））。CHECKのmodel <> ''は、空の文字列を依頼に入れないために足した（人が決めた（2026-12-07、PR #196））。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| project_id | TEXT | false | なし | 依頼の対象のプロジェクト。 | projects.id ON DELETE CASCADE | 非該当 | — |
| video_id | TEXT | true | NULL | 作る・書き出す・上げる・直す動画。YouTubeの設定を変える依頼では対象の動画（消えた後はNULL）。 | videos.id ON DELETE SET NULL | 非該当 | — |
| kind | TEXT | false | なし | CHECK(kind IN ('root_create','derive_create','export','youtube_upload','youtube_update','instruct_fix','apply_fix'))。 | 参照先なし。 | 非該当 | — |
| origin | TEXT | false | 'pc' | CHECK(origin IN ('pc','phone'))。 | 参照先なし。 | 非該当 | — |
| device_id | TEXT | true | NULL | origin=phoneでは必須。 | devices.id ON DELETE SET NULL | 非該当 | U1 1 |
| client_request_id | TEXT | true | NULL | origin=phoneの作成の依頼では必須。 | 参照先なし。 | 非該当 | U1 2 |
| template_id | TEXT | true | NULL | root_createとderive_createで使ったテンプレート。 | templates.id ON DELETE SET NULL | 非該当 | — |
| agent | TEXT | true | NULL | CHECK(agent IS NULL OR agent IN ('claude_code','codex'))。root_create・derive_create・instruct_fixでは必須、ほかはNULL（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 | 参照先なし。 | 非該当 | — |
| model | TEXT | true | NULL | 作成のAIのモデル。作成のAIのconfigOptionsのモデルの項目の選択肢のvalueをそのまま持つ。NULLは「指定しない」（作成のAIの既定のモデル）。agentがある依頼だけに許す（CHECK(model IS NULL OR (agent IS NOT NULL AND model <> ''))）。画面の表示名は今の一覧から引き、無ければ値をそのまま出す（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」。人が決めた（2026-12-07、PR #196））。 | 参照先なし。 | 非該当 | — |
| instruction | TEXT | true | NULL | 作成のAIに送る指示文の写し。作成のAIが要る依頼では必須。 | 参照先なし。 | 非該当 | — |
| params_json | TEXT | false | '{}' | 種類ごとの引数（formats、youTubeVideoId、送信先の場所など）のJSON。キーはcamelCaseにする（人が決めた（2026-12-09、PR #246 の質問で答えた））。YouTubeに上げる依頼は、送信先の場所をuploadUrlに、そこへ送っているMP4の内容の版・大きさ・最後に書いた時刻（UTCミリ秒）をuploadRevision・uploadSize・uploadModifiedAtに持つ（MP4の見分けを持つことは人が決めた（2026-12-09、PR #246 の質問で答えた））。YouTubeの設定を変える依頼は、YouTubeの動画のIDをyouTubeVideoIdに、変えた後の公開の設定（unlistedかprivate）をprivacyに、変えた後のYouTubeの題（<と>を全角にしたもの）をtitleに持ち、変えないものは書かない（人が決めた（2026-12-09、PR #252 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| result_json | TEXT | false | '{}' | 出力の場所などの結果のJSON。キーはcamelCaseにする（人が決めた（2026-12-09、PR #246 の質問で答えた））。YouTubeに上げる依頼は、YouTubeが返した動画のIDをyouTubeVideoIdに持つ。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'waiting' | CHECK(state IN ('waiting','running','canceling','done','failed','canceled'))。 | 参照先なし。 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない | — |
| queue_position | INTEGER | false | なし | 待ちの並び。小さいほど先。もう一度試すと最大+1。 | 参照先なし。 | 非該当 | — |
| publish_run_id | TEXT | true | NULL | 公開の処理で作った依頼の印。 | 参照先なし。 | 非該当 | — |
| error_summary | TEXT | true | NULL | failedのとき一覧に出す1行。 | 参照先なし。 | 非該当 | — |
| revision | INTEGER | false | 0 | 0以上。更新ごとに1増やし、条件付き更新で比べる。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| started_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| finished_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### requests

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  requests {
    TEXT id "id: TEXT"
    TEXT project_id "project_id: TEXT"
    TEXT video_id "video_id: TEXT"
    TEXT kind "kind: TEXT"
    TEXT origin "origin: TEXT"
    TEXT device_id "device_id: TEXT"
    TEXT client_request_id "client_request_id: TEXT"
    TEXT template_id "template_id: TEXT"
    TEXT agent "agent: TEXT"
    TEXT model "model: TEXT"
    TEXT instruction "instruction: TEXT"
    TEXT params_json "params_json: TEXT"
    TEXT result_json "result_json: TEXT"
    TEXT state "state: TEXT"
    INTEGER queue_position "queue_position: INTEGER"
    TEXT publish_run_id "publish_run_id: TEXT"
    TEXT error_summary "error_summary: TEXT"
    INTEGER revision "revision: INTEGER"
    INTEGER created_at "created_at: INTEGER"
    INTEGER started_at "started_at: INTEGER"
    INTEGER finished_at "finished_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T005"></a>
### request_logs

| 項目 | 内容 |
| --- | --- |
| 目的 | 依頼ごとのログを持つ。 |
| 主キーの列構成 | request_id<br>seq |
| 一意キーの列構成 | なし |
| キーの理由 | 依頼の中の順番で1行を識別する。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーの先頭がrequest_idのため、依頼ごとの読み出しに追加の索引は要らない。 |
| 更新の単位 | 追記だけを行う。 |
| 削除の単位と順序 | 依頼とともに消える。保管の期間は未決「品質の目標と確認方法をどう決めるか」で決める。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| request_id | TEXT | false | なし | 依頼。 | requests.id ON DELETE CASCADE | 非該当 | PK 1 |
| seq | INTEGER | false | なし | 依頼ごとに1から増える。 | 参照先なし。 | 非該当 | PK 2 |
| at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| level | TEXT | false | 'info' | CHECK(level IN ('info','warn','error'))。 | 参照先なし。 | 非該当 | — |
| message | TEXT | false | なし | 1行。進み具合、命令の出力、許可の判定、失敗の理由。 | 参照先なし。 | 非該当 | — |

#### request_logs

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  request_logs {
    TEXT request_id "request_id: TEXT"
    INTEGER seq "seq: INTEGER"
    INTEGER at "at: INTEGER"
    TEXT level "level: TEXT"
    TEXT message "message: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T006"></a>
### queue_control

| 項目 | 内容 |
| --- | --- |
| 目的 | 作成キューの運転の状態と実行枠を1行で持つ。 |
| 主キーの列構成 | slot_id |
| 一意キーの列構成 | なし |
| キーの理由 | mainの1行だけを持つ。 |
| 制約 | 初回の移行でslot_id='main'の行を作る。 |
| 索引 | なし |
| 索引の採用理由 | 1行だけのため索引は要らない。 |
| 更新の単位 | 実行枠の確保と解放は、依頼の状態の更新と同じトランザクションで行う。 |
| 削除の単位と順序 | 削除しない。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| slot_id | TEXT | false | 'main' | CHECK(slot_id='main')。 | 参照先なし。 | 非該当 | PK 1 |
| run_state | TEXT | false | 'active' | CHECK(run_state IN ('active','stopping','stopped'))。 | 参照先なし。 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない | — |
| running_request_id | TEXT | true | NULL | 実行枠を持つ依頼。空のときだけ取り出せる。 | requests.id ON DELETE SET NULL | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### queue_control

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  queue_control {
    TEXT slot_id "slot_id: TEXT"
    TEXT run_state "run_state: TEXT"
    TEXT running_request_id "running_request_id: TEXT"
    INTEGER updated_at "updated_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T011"></a>
### devices

| 項目 | 内容 |
| --- | --- |
| 目的 | つないだスマホを持つ。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | なし |
| キーの理由 | 取り次ぎ役が付けたidで1件を識別する。スマホの鍵は取り次ぎ役だけが持ち、PCには置かない。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読む。 |
| 更新の単位 | 1行ずつ更新する。 |
| 削除の単位と順序 | 外した行は残し、一覧には出さない。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 取り次ぎ役が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| name | TEXT | false | なし | 1〜40文字。「コードでスマホをつなぐ」のとおり、スマホアプリが端末の種類から作って送るdevice_nameを、取り次ぎ役が前後の空白を除いて保存し、pairedでPCへ渡す（人が決めた（2026-12-09、PR #254 の質問で答えた））。PCで変えられる。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'paired' | CHECK(state IN ('paired','revoked'))。 | 参照先なし。 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない | — |
| relay_synced | INTEGER | false | 1 | 0か1。外したことを取り次ぎ役へ送れていなければ0。 | 参照先なし。 | 非該当 | — |
| paired_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| revoked_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| last_seen_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。最後にこのスマホの操作を受けた時刻。PCが「スマホの操作を取り次ぐ」のopを受け、スマホの鍵（PC）の確かめを通したときに書く（人が決めた（2026-12-09、PR #260 の1回目の質問で答えた））。書けなくても操作は止めず、画面に文で知らせる（人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。読むだけの操作でも書くので、端末の一覧の「最後の依頼」には使わない。一覧はrequestsのcreated_atから取る（人が決めた（2026-12-14、#341 の質問で答えた））。 | 参照先なし。 | 非該当 | — |

#### devices

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  devices {
    TEXT id "id: TEXT"
    TEXT name "name: TEXT"
    TEXT state "state: TEXT"
    INTEGER relay_synced "relay_synced: INTEGER"
    INTEGER paired_at "paired_at: INTEGER"
    INTEGER revoked_at "revoked_at: INTEGER"
    INTEGER last_seen_at "last_seen_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T012"></a>
### watched_ranges

| 項目 | 内容 |
| --- | --- |
| 目的 | PCアプリで再生した範囲を持つ。 |
| 主キーの列構成 | video_id<br>start_ms |
| 一意キーの列構成 | なし |
| キーの理由 | 動画ごとに範囲の始まりで識別する。重なる範囲は保存の前にまとめる。 |
| 制約 | CHECK(end_ms > start_ms)。 |
| 索引 | なし |
| 索引の採用理由 | 主キーで動画ごとに読む。 |
| 更新の単位 | 「表示の記録を保存する（再生した範囲・折りたたみ）」のたびに、重なる行を消してまとめた1行を加える処理を1つのトランザクションで行う。 |
| 削除の単位と順序 | 動画とともに消える。手直しで長さが変わったら、その動画の行を全て消す。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| video_id | TEXT | false | なし | 動画。 | videos.id ON DELETE CASCADE | 非該当 | PK 1 |
| start_ms | INTEGER | false | なし | 0以上。 | 参照先なし。 | 非該当 | PK 2 |
| end_ms | INTEGER | false | なし | start_msより大きくduration_ms以下。 | 参照先なし。 | 非該当 | — |

#### watched_ranges

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  watched_ranges {
    TEXT video_id "video_id: TEXT"
    INTEGER start_ms "start_ms: INTEGER"
    INTEGER end_ms "end_ms: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T013"></a>
### collapsed_branches

| 項目 | 内容 |
| --- | --- |
| 目的 | 折りたたんでいる枝を持つ。 |
| 主キーの列構成 | project_id<br>video_id |
| 一意キーの列構成 | なし |
| キーの理由 | 同じ枝を2回記録しない。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読む。 |
| 更新の単位 | 1行の追加か削除で行う。 |
| 削除の単位と順序 | 動画とともに消える。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| project_id | TEXT | false | なし | プロジェクト。 | projects.id ON DELETE CASCADE | 非該当 | PK 1 |
| video_id | TEXT | false | なし | 閉じている枝の先の派生。枝は切り出し元から派生へ1本ずつ出るので、1行が1本の枝を表す（人が決めた（2026-12-08、PR #213））。 | videos.id ON DELETE CASCADE | 非該当 | PK 2 |

#### collapsed_branches

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  collapsed_branches {
    TEXT project_id "project_id: TEXT"
    TEXT video_id "video_id: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T014"></a>
### app_settings

| 項目 | 内容 |
| --- | --- |
| 目的 | アプリ全体の設定を持つ。秘密の値はOSの資格情報の保管に置き、ここに置かない。 項目ごとの値は中核が「設定を保存する」で検査してから保存する。 |
| 主キーの列構成 | key |
| 一意キーの列構成 | なし |
| キーの理由 | 設定の名前で1件を識別する。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 件数が少ないため索引は要らない。 |
| 更新の単位 | 1行ずつ更新する。 |
| 削除の単位と順序 | 削除しない。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 default_model_claude_codeとdefault_model_codexを足すときは、keyの一覧がCHECKにあり、SQLiteのALTER TABLEではCHECKを変えられないため、新しい番号の移行で表を作り直す。同じ移行の中で、新しいkeyをCHECKに足した表を別の名前で作り、今の行をすべて写し、古い表を消して新しい表の名前をapp_settingsに変える（入れた移行のファイルは直さず、新しい番号のファイルを足す。pc/AGENTS.mdの移行の決まり）。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| key | TEXT | false | なし | theme・projects_root・relay_url・pc_id・default_agent・default_model_claude_code・default_model_codex・default_voice・default_export・add_origin_scene・auto_advance_queue・voicevox_urlのどれか。 | 参照先なし。 | 非該当 | PK 1 |
| value | TEXT | false | なし | themeはsystem・light・dark。projects_rootは絶対パス。default_agentはclaude_codeかcodexで、初めて起動したときはclaude_codeとする（学習者が決めた）。default_model_claude_codeとdefault_model_codexは、そのAIの作成のAIのモデルの既定で、requests.modelと同じ値を持つ。行が無いときは「指定しない」とする（人が決めた（2026-12-07、issue #95））。値が空の文字列のときも「指定しない」とする（人が決めた（2026-12-07、PR #196））。default_voiceは声の参照（projects.voiceと同じ形）。voicevox_urlはhttp://127.0.0.1かlocalhostのVOICEVOX ENGINEの場所。default_exportはmp4かmp4,pptx。add_origin_sceneとauto_advance_queueは0か1。add_origin_sceneは行が無ければ1として扱う（人が決めた（2026-12-07、PR #210））。 | 参照先なし。 | 非該当 | — |

#### app_settings

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  app_settings {
    TEXT key "key: TEXT"
    TEXT value "value: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T015"></a>
### folder_deletions

| 項目 | 内容 |
| --- | --- |
| 目的 | 記録を消した後に、まだ消していないフォルダを持つ。 |
| 主キーの列構成 | path |
| 一意キーの列構成 | なし |
| キーの理由 | 同じフォルダを2回記録しない。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 件数が少ないため索引は要らない。 |
| 更新の単位 | 記録を消すトランザクションで追加し、フォルダを消せたら行を消す。 |
| 削除の単位と順序 | フォルダを消せたら消す。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| path | TEXT | false | なし | 消すフォルダの絶対パス。名前がプロジェクトのIDの形のフォルダに限る。作業フォルダを変えても古いプロジェクトのフォルダを消せるよう、今のprojects_rootとは比べない。 | 参照先なし。 | 非該当 | PK 1 |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| attempts | INTEGER | false | 0 | 消そうとした回数。 | 参照先なし。 | 非該当 | — |

#### folder_deletions

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  folder_deletions {
    TEXT path "path: TEXT"
    INTEGER created_at "created_at: INTEGER"
    INTEGER attempts "attempts: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T016"></a>
### pending_notifications

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役へまだ送れていない知らせを持つ。外したことの送り直しは置かず、devices.relay_syncedだけで持つ（人が決めた（2026-12-09、PR #258 の質問で答えた））。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | なし |
| キーの理由 | 知らせのIDで1件を識別する。取り次ぎ役もrelay_sent_notificationsの同じIDで二重の送信を防ぐ。 |
| 制約 | なし |
| 索引 | idx_pending_created(created_at) |
| 索引の採用理由 | 古い順に送るために使う。 |
| 更新の単位 | sentかskippedを受けたら1行を消す。failedなら残して送り直す。24時間たった行は消す。 |
| 削除の単位と順序 | 送れたら消す。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| kind | TEXT | false | なし | CHECK(kind IN ('notify'))。外したことの送り直しはこの表に置かず、devices.relay_syncedだけで持つ（人が決めた（2026-12-09、PR #258 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| body_json | TEXT | false | なし | 「知らせを送る（PCから取り次ぎ役へ）」の本文。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### pending_notifications

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  pending_notifications {
    TEXT id "id: TEXT"
    TEXT kind "kind: TEXT"
    TEXT body_json "body_json: TEXT"
    INTEGER created_at "created_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T017"></a>
### relay_pairing_codes

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役が持つつなぎ込みのコードである。 |
| 主キーの列構成 | code<br>pc_id |
| 一意キーの列構成 | なし |
| キーの理由 | コードとPCの組で識別する。有効なコードが同じ数字にならないことは、取り次ぎ役が作るときに確かめる。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 件数が少ないため索引は要らない。 |
| 更新の単位 | 1行ずつ、PCごとのDurable Objectの中で順に更新する。 |
| 削除の単位と順序 | 期限の1日後に消す。 |
| 移行手順 | 取り次ぎ役の保管はDurable ObjectsのSQLiteとする（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）。wranglerの設定のnew_sqlite_classesで作り、表はDurable Objectの初回の起動で作る。作れなければ要求を断る。 表の版はrelay_devicesの移行手順のとおり表meta（k='schema'）に持ち、metaは列k（TEXTの主キー）とv（INTEGERの版）で作る。relay_pairing_codesを版1とし、relay_devicesは「コードでスマホをつなぐ」（#75）で足す（人が決めた（2026-12-09、PR #251 の質問で答えた））。版の番号はrelayのmigrations.tsの並びに足した順で決まる。PR #251 で決めた版2は、公開の情報の表（#86 のrelay_public_mapsとrelay_public_images）が先に版2・3を使ったので、relay_devicesは版4にずらした。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| code | TEXT | false | なし | 6けたの数字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| pc_id | TEXT | false | なし | コードを作らせたPC。 | 参照先なし。 | 非該当 | PK 2 |
| state | TEXT | false | 'active' | active・used・invalidのどれか。 | 参照先なし。 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した | — |
| expires_at | INTEGER | false | なし | 取り次ぎ役の時計のUTCミリ秒。作った時刻+600000。 | 参照先なし。 | 非該当 | — |
| failed_attempts | INTEGER | false | 0 | このコードへの間違いの回数。5になったら遷移「active → invalid（期限が来た、作り直した、または間違いが5回になっ…）」でinvalidにする（公開の設計の判断「合言葉はPCアプリが自動で作る」）。 | 参照先なし。 | 非該当 | — |

#### relay_pairing_codes

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_pairing_codes {
    TEXT code "code: TEXT"
    TEXT pc_id "pc_id: TEXT"
    TEXT state "state: TEXT"
    INTEGER expires_at "expires_at: INTEGER"
    INTEGER failed_attempts "failed_attempts: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T018"></a>
### relay_devices

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役が持つつないだスマホと知らせの届け先である。 |
| 主キーの列構成 | device_id |
| 一意キーの列構成 | token_hash |
| キーの理由 | device_idで1件を識別し、鍵からスマホを引くためにtoken_hashの重複を許さない。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーと一意キーで読む。 |
| 更新の単位 | 1行ずつ更新する。 |
| 削除の単位と順序 | 外したら届け先を消し、行は残す。 |
| 移行手順 | 取り次ぎ役の保管はDurable ObjectsのSQLiteとする（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）。wranglerの設定のnew_sqlite_classesでクラスを作り、表は取り次ぎ役のコードが持つ版の一覧で作る。版は表meta（k='schema'）に持ち、Durable Objectの起動のたびにblockConcurrencyWhileの中で、足りない版だけを順に1つのトランザクションで当てる（PRAGMA user_versionは使わない）。版は足すだけで、列は加えるだけにする（wrangler rollbackで前のコードに戻しても読めるように）。PCは/pc/__schemaで今の版を読める（根拠「detailed-design/research.md の186〜194行目」）。列の名前push_subscription_jsonはWebプッシュの頃のままで、中身は{"fcm_token"}である。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| device_id | TEXT | false | 取り次ぎ役が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| pc_id | TEXT | false | なし | つないだPC。 | 参照先なし。 | 非該当 | — |
| token_hash | TEXT | false | なし | スマホの鍵のSHA-256の16進。 | 参照先なし。 | 非該当 | U1 1 |
| name | TEXT | false | なし | 1〜40文字。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'paired' | pairedかrevoked。 | 参照先なし。 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない | — |
| push_subscription_json | TEXT | true | NULL | 知らせの届け先のJSON（{"fcm_token": FCMのトークン}）。無ければ知らせない。 | 参照先なし。 | 非該当 | — |
| notify_done | INTEGER | false | 1 | 0か1。 | 参照先なし。 | 非該当 | — |
| notify_failed | INTEGER | false | 1 | 0か1。 | 参照先なし。 | 非該当 | — |
| paired_at | INTEGER | false | なし | UTCミリ秒。 | 参照先なし。 | 非該当 | — |

#### relay_devices

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_devices {
    TEXT device_id "device_id: TEXT"
    TEXT pc_id "pc_id: TEXT"
    TEXT token_hash "token_hash: TEXT"
    TEXT name "name: TEXT"
    TEXT state "state: TEXT"
    TEXT push_subscription_json "push_subscription_json: TEXT"
    INTEGER notify_done "notify_done: INTEGER"
    INTEGER notify_failed "notify_failed: INTEGER"
    INTEGER paired_at "paired_at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T022"></a>
### relay_wrangler_config

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役のWorkerの設定（wrangler.jsonc）である。配備の命令が雛形にドメインを入れて作る（「取り次ぎ役と画面を配備する（配備の命令）」）。項目ごとの値を列として示す。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | 配備の命令が配備のたびに作り直す。 |
| 削除の単位と順序 | 削除しない。 |
| 移行手順 | Durable Objectsの移行の前の版にはwrangler rollbackで戻せないため、migrationsを変える配備は前にwrangler devで試す。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| name | TEXT | false | 'learning-tree-relay' | Workerの名前。 | 参照先なし。 | 非該当 | — |
| main | TEXT | false | 'worker/index.js' | 取り次ぎ役の入口。開発の手元で relay/ を wrangler deploy --dry-run --outdir でまとめた index.js をアプリに同梱し（task build:deploy）、no_bundle を true にしてまとめ直さずに上げる。学習者の PC に TypeScript の元を置かず、dry-run で確かめたものをそのまま上げるため（人が決めた（2026-12-09、PR #241 の質問で答えた）。元は 'src/index.ts' で wrangler がまとめる案）。 | 参照先なし。 | 非該当 | — |
| compatibility_date | TEXT | false | 配備の命令の版に固定した日付 | 版を上げるときだけ変える。 | 参照先なし。 | 非該当 | — |
| assets | JSON | false | なし | {directory: './assets', binding: 'ASSETS', run_worker_first: ['/api/*', '/pc/*', '/pub/*'], not_found_handling: 'single-page-application'}。./assetsは公開ページのビルドの出力（_headersを含む）。雛形は Go の中で組み、名前・compatibility_date・assets・durable_objects・migrations が relay/wrangler.jsonc と同じかをテストで突き合わせる（人が決めた（2026-12-09、PR #241 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| routes | JSON | false | なし | [{pattern: '公開の住所', custom_domain: true}]。配備の設定では、workers_devとpreview_urlsをfalseにする（版の住所からは住所の振り分けが働かず、全て404になるため）。routesから外した住所は、配備のときにwranglerがcustom domainから外す。 | 参照先なし。 | 非該当 | — |
| durable_objects | JSON | false | なし | {bindings: [{name: 'RELAY', class_name: 'PcRelay'}]}。 | 参照先なし。 | 非該当 | — |
| migrations | JSON | false | なし | [{tag: 'v1', new_sqlite_classes: ['PcRelay']}]。表を変えるときは新しいtagを足し、消したり書き換えたりしない。 | 参照先なし。 | 非該当 | — |
| observability | JSON | false | {enabled: true} | Workersのログを残す（追加の提案）。 | 参照先なし。 | 非該当 | — |
| secrets | JSON | false | なし | {required: ['PC_ID', 'PC_KEY_SHA256', 'FCM_SERVICE_ACCOUNT']}（FCM_SERVICE_ACCOUNTは#83で足した）。Workerが使う秘密の値（表relay_secrets）の名前。初めての配備は--secrets-fileで入れ、2回目からはWorkerにあるものを引き継ぐ。FCM_SERVICE_ACCOUNTは初めrequiredに入れなかった（requiredにある値を入れない配備をwranglerが止めるため）。relay/wrangler.jsonc と同じかを、ほかの項目と一緒にテストで突き合わせる（人が決めた（2026-12-09、PR #244 の質問で答えた））。FCM_SERVICE_ACCOUNTは、知らせを送るissueで配備の命令が空の文字列を送るようにしてから足す（人が決めた（2026-12-09、PR #244 の質問で答えた））。ただし、空の文字列を送るのは、WorkerにFCM_SERVICE_ACCOUNTが無いときだけにする。Workerにあるときは送らず、Workerにあるものを引き継ぐ。どの配備でも送ると、--rekeyを含むすべての配備がWorkerにあるFCMの鍵を空の文字列で上書きし、知らせが届かなくなる（PR #256 の見直しの指摘で分かり、#81 で直した）。Workerに無いときは、秘密の値を送らない回（--secrets-fileを付けない回）でも送る。そうしないと、もうあるWorkerには値が無く、inheritで引き継げずに配備が止まる（PR #244 の2回目の見直しの指摘で直した）。#83 で、配備の命令はWorkerにあるかを`wrangler secret list`の名前だけで確かめ（値は読まない。Workerがまだ無ければ無いとし、ほかの失敗では配備を止める）、無いときだけ空の文字列を送るようにして、requiredに足した（作業役の案（人の確認待ち、#83））。 | 参照先なし。 | 非該当 | — |

#### relay_wrangler_config

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_wrangler_config {
    TEXT name "name: TEXT"
    TEXT main "main: TEXT"
    TEXT compatibility_date "compatibility_date: TEXT"
    JSON assets "assets: JSON"
    JSON routes "routes: JSON"
    JSON durable_objects "durable_objects: JSON"
    JSON migrations "migrations: JSON"
    JSON observability "observability: JSON"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T023"></a>
### relay_secrets

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役のWorkerの秘密の値である。配備の命令がwrangler deploy --secrets-fileで、コードと同じ版に入れる。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | PC_IDとPC_KEY_SHA256は初めての配備と--rekeyのときに配備の命令が入れる。FCM_SERVICE_ACCOUNTは学習者のFirebaseのプロジェクトを用意するときに入れる。入れない値は変わらない。 |
| 削除の単位と順序 | 削除しない。 |
| 移行手順 | 非該当。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| PC_ID | TEXT | false | なし | 受け付けるPCのUUID。 | 参照先なし。 | 非該当 | — |
| PC_KEY_SHA256 | TEXT | false | なし | PCの鍵のSHA-256の16進。鍵そのものは置かない。鍵の16進の文字列のバイト列のSHA-256とする（取り次ぎ役はAuthorizationの文字列を同じようにハッシュして比べる。人が決めた（2026-12-09、PR #241 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| FCM_SERVICE_ACCOUNT | TEXT | true | なし | 学習者のFirebaseのプロジェクトで作るサービスアカウントの鍵（JSON）。役割はFirebase Cloud Messagingの送信だけにする。無ければ知らせを送らない（「知らせを送る（PCから取り次ぎ役へ）」のfailed）。 | 参照先なし。 | 非該当 | — |

#### relay_secrets

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_secrets {
    TEXT PC_ID "PC_ID: TEXT"
    TEXT PC_KEY_SHA256 "PC_KEY_SHA256: TEXT"
    TEXT FCM_SERVICE_ACCOUNT "FCM_SERVICE_ACCOUNT: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T024"></a>
### os_credentials

| 項目 | 内容 |
| --- | --- |
| 目的 | このPCのOSの資格情報の保管（macOSはキーチェーン、Windowsは資格情報マネージャー）の項目である。サービスの名前はlearning-treeとし、アカウントの名前を列として示す。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | 1項目ずつ書き換える。 |
| 削除の単位と順序 | YouTubeのアカウントを外したときにyoutubeを消す。 |
| 移行手順 | 非該当。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| relay | JSON | true | NULL | {relay_url, pc_id, pc_key}。中核が取り次ぎ役への接続で使う。配備していなければ無い。前の版のapp_urlは読まずに捨てる。relay_urlは https://公開の住所、pc_idはUUIDの版4、pc_keyは32バイトの暗号の乱数の小文字の16進（64文字）とする（人が決めた（2026-12-09、PR #241 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| relay_next | JSON | true | NULL | relayと同じ形。配備の命令が秘密の値を送るときに配備の前に書き、PCアプリが新しい鍵でhello_okを受けたときにrelayへ移して消す（回復「配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…」）。配備が成功し、今回の値がrelayと同じなら、配備の命令も消す（人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。 | 参照先なし。 | 非該当 | — |
| relay_unpair | JSON | true | NULL | {pc_id}。配備の命令が新しいpc_idを作ったときに配備の前に書き、そのpc_idの配備が成功してPCのdevicesを全てrevokedにできたら消す（スマホを外すのを1回だけにする印。人が決めた（2026-12-09、PR #254 の質問で答えた））。置き場をアプリの記録ではなく資格情報の保管にしたのは、同じ時に書くrelay_nextと並べて置けて、アプリの記録のファイルが無い（アプリをまだ起動していない）ときも配備の命令が記録を作らずに済むため（人が決めた（2026-12-09、PR #254 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| youtube_client | JSON | true | NULL | 公開の設計の「YouTubeのアカウントをつなぐ」で学習者が選んだGoogle CloudのOAuthクライアント（デスクトップアプリ）の{client_id, client_secret}。アプリには同梱しない。 | 参照先なし。 | 非該当 | — |
| youtube | JSON | true | NULL | 公開の設計の「YouTubeのアカウントをつなぐ」で得たYouTubeの更新用の鍵。 中身は{refresh_token, channel_id, channel_title}とし、チャンネルの名前は設定の画面に示すために、IDはつなぎ直しで別のチャンネルになったかを比べるために置く（人が決めた（2026-12-09、PR #240 の質問で答えた））。 | 参照先なし。 | 非該当 | — |

#### os_credentials

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  os_credentials {
    JSON relay "relay: JSON"
    JSON relay_next "relay_next: JSON"
    JSON relay_unpair "relay_unpair: JSON"
    JSON youtube_client "youtube_client: JSON"
    JSON youtube "youtube: JSON"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T025"></a>
### app_data_folder

| 項目 | 内容 |
| --- | --- |
| 目的 | アプリのデータのフォルダ（判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」）の中身である。場所ごとに列として示す。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | 起動のときに無ければ作る。 |
| 削除の単位と順序 | アプリを消すときに学習者がフォルダごと消す。 |
| 移行手順 | 形を変えるときは、起動時に古い場所から移す。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| learning_tree_db | FILE | false | なし | learning-tree.db。SQLiteのアプリの記録（WALの形）。 | 参照先なし。 | 非該当 | — |
| runtime | DIR | false | なし | runtime/motion-deck/<版>/とruntime/local-tts/<版>/。同梱のものを版ごとに展開する（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。今の版を展開できた後に、今の版でない版のフォルダを消す（人が決めた、2026-12-07、PR #205）。 | 参照先なし。 | 非該当 | — |
| agents | DIR | false | なし | agents/。接続の部品のpackage.json・package-lock.jsonとnpm ciで取り込んだnode_modules（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 | 参照先なし。 | 非該当 | — |
| deploy | DIR | true | なし | deploy/。wranglerのpackage.json・package-lock.json・node_modulesと、取り次ぎ役のまとめた中身と設定（表relay_wrangler_config）。配備の命令を初めて使うときに作る。wrangler は作成の AI の接続の部品と同じく、版を固定した package.json と npm の package-lock.json をアプリに同梱し、初めて使うときに npm ci で取り込む（版は relay と同じ 4.158.0。人が決めた（2026-12-09、#69 の質問で答えた））。中身は worker/index.js・assets/・wrangler.json と、配備の間だけ置く秘密の値と wrangler の出力の一時のファイル（0600。終わったら消す。途中で止まって残ったものは次の配備の前に消す）（同梱の形は人が決めた（2026-12-09、PR #241 の質問で答えた）。一時のファイルの扱いはPR #241 の見直しの指摘で直した）。 | 参照先なし。 | 非該当 | — |
| codex_home | DIR | false | なし | codex-home/。Codexの設定のフォルダで、auth.jsonだけを学習者の~/.codex/auth.jsonへのリンクにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 | 参照先なし。 | 非該当 | — |
| agent_home | DIR | false | なし | agent-home/。Codexの部品に渡す空のHOME。 | 参照先なし。 | 非該当 | — |
| logs | DIR | false | なし | logs/app.log（10MiBで入れ替え、5つまで残す）と、logs/requests/<依頼のID>.log（依頼ごと）。依頼のログを残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。 | 参照先なし。 | 非該当 | — |
| tmp | DIR | false | なし | tmp/。起動のときに中身を消す。 | 参照先なし。 | 非該当 | — |

#### app_data_folder

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  app_data_folder {
    FILE learning_tree_db "learning_tree_db: FILE"
    DIR runtime "runtime: DIR"
    DIR agents "agents: DIR"
    DIR deploy "deploy: DIR"
    DIR codex_home "codex_home: DIR"
    DIR agent_home "agent_home: DIR"
    DIR logs "logs: DIR"
    DIR tmp "tmp: DIR"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T026"></a>
### phone_storage

| 項目 | 内容 |
| --- | --- |
| 目的 | スマホアプリが端末に持つ値である。スマホの鍵はアプリの中のGoが端末の暗号化した保管（WailsのMobile.SecureSet、名前learning-tree.device）に1つのJSONで置き、画面には渡さない。表示の明暗は端末に合わせるので保存しない（人が決めた（2026-12-07、PR #209））。公開ページは端末に何も保存しない。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | 1項目ずつ書き換える。 |
| 削除の単位と順序 | 外したとき（「スマホの操作を取り次ぐ」のop=unpair_selfか、UNAUTHORIZEDを受けたとき）にdevice_idとdevice_tokenを消す。notify_enabledは残す（人が決めた（2026-12-12、#293 の質問で答えた））。 |
| 移行手順 | 非該当。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| device_id | TEXT | true | NULL | 「コードでスマホをつなぐ」で受けたUUID。 | 参照先なし。 | 非該当 | — |
| device_token | TEXT | true | NULL | 「コードでスマホをつなぐ」で受けたスマホの鍵。端末の暗号化した保管に置く。長く残るかは未決「Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…」で確かめる。 保管の暗号の鍵はAndroid Keystoreにあってバックアップに入らず、バックアップから別の端末に戻すと保管を開けず、つなぎ直せなくなるため、AndroidManifest.xmlのandroid:allowBackupをfalseにしてバックアップを止める（人が決めた（2026-12-09、PR #254 の質問で答えた））。 targetSdkが31以上（今は36）のアプリがAndroid 12以上で動くと、端末によってはallowBackupをfalseにしても端末から端末への移し替えは止まらない。そのため、dataExtractionRules（res/xml/data_extraction_rules.xml）で保管（sharedprefのwails_secure.xml）をcloud-backupとdevice-transferの両方から外す。Android 11以下ではallowBackupのfalseで両方が止まるので、fullBackupContentは置かない（人が決めた（2026-12-09、PR #254 の質問で答えた）。根拠はAndroidの資料「Back up user data with Auto Backup」）。 | 参照先なし。 | 非該当 | — |
| push_token | TEXT | true | NULL | 「知らせの受け取りを登録する」で取り次ぎ役に置いたFCMのトークン。違うトークンが届いたら置き直す。 今のスイッチの値（notify_enabled）で置けたトークンだけを持ち、スイッチを切り替えたら空にして、置き直せたら書く（作業役の案（人の確認待ち、#293））。 | 参照先なし。 | 非該当 | — |
| notify_enabled | BOOLEAN | true | NULL | 設定の「お知らせ」の区画のスイッチ「できたら知らせる」の値。NULLは既定のオン。つなぐ前から置け、外したとき（device_idとdevice_tokenを消すとき）も残す（人が決めた（2026-12-12、#293 の質問で答えた））。 | 参照先なし。 | 非該当 | — |

#### phone_storage

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  phone_storage {
    TEXT device_id "device_id: TEXT"
    TEXT device_token "device_token: TEXT"
    TEXT push_token "push_token: TEXT"
    BOOLEAN notify_enabled "notify_enabled: BOOLEAN"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T027"></a>
### relay_sent_notifications

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役が、同じIDの知らせを2回送らないための記録（「知らせを送る（PCから取り次ぎ役へ）」）。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | なし |
| キーの理由 | 知らせのIDで1件を識別する。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで引くだけのため、索引を足さない。 |
| 更新の単位 | sentかskippedを返すときに1行を加える。 |
| 削除の単位と順序 | 加えるたびに、7日より古い行を消す。 |
| 移行手順 | 取り次ぎ役の表の版（表metaのk=schemaの値）の6番目で作る（表relay_devicesの移行の規則）。 版の番号はrelayのmigrations.tsの並びに足した順で決まり、#86 でrelay_public_mapsとrelay_public_imagesを版2・3に、#75 でrelay_devicesを版4に、公開ページの合言葉の間違いの記録（publish/data.mdのrelay_passphrase_attempts）を版5にしたので、#83 でこの表を版6で作った。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | なし | PCが作った知らせのUUID。 | 参照先なし。 | 非該当 | PK 1 |
| outcome | TEXT | false | なし | 前の答えのJSON（sentかskipped）。failedは記録しない。 | 参照先なし。 | 非該当 | — |
| at | INTEGER | false | なし | UTCミリ秒。取り次ぎ役の時計で取る。 | 参照先なし。 | 非該当 | — |

#### relay_sent_notifications

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_sent_notifications {
    TEXT id "id: TEXT"
    TEXT outcome "outcome: TEXT"
    INTEGER at "at: INTEGER"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。
