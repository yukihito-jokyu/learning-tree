<!-- generated-by: write-detailed-design-document; body-sha256: abe3782fc1bade7c0688501798aae34a0e970d2e6c16a89f1731111ef06cbcd3 -->
# 機能ごとの詳細

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **FID**: Firebase Installation ID。Firebaseがアプリの入れ物ごとに付ける識別子。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **MP4**: 動画のファイルの形式。
- **JPEG**: 画像のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **APK**: Androidのアプリを入れるファイル。
- **HTTP**: Webの通信の取り決め。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **CSP**: Content-Security-Policy。ページが読み込める先を制限する見出し。
- **HSTS**: いつもHTTPSで開くようブラウザーに指示する見出し（Strict-Transport-Security）。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

開始条件から保存と結果までを追い、異常時の回復と確認方法へつなぐ。

## 機能

<a id="F001"></a>
## プロジェクトを作る・直す・削除する

### 目的と根拠

動画のまとまりごとにマップを分け、関係のない動画を混ぜない。
[requirement/requirement-document.md の450行目](evidence.md#S001) — 学習者は、動画のまとまりごとにプロジェクトを作り、名前と説明を変え、削除できる。プロジェクト一覧から1つを選ぶと、そのプロジェクトのマップを開く。<br>[requirement/requirement-document.md の627行目](evidence.md#S010) — テンプレートはすべてのプロジェクトで共有し、学習者はプロジェクトごとに既定のテンプレートを選べる。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。<br>[detailed-design/research.md の19行目](evidence.md#S053) — - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の450行目](evidence.md#S001)

> 学習者は、動画のまとまりごとにプロジェクトを作り、名前と説明を変え、削除できる。プロジェクト一覧から1つを選ぶと、そのプロジェクトのマップを開く。

出典: [docs/requirement/requirement-document.md 450行目](../../requirement/requirement-document.md#L450)

[requirement/requirement-document.md の627行目](evidence.md#S010)

> テンプレートはすべてのプロジェクトで共有し、学習者はプロジェクトごとに既定のテンプレートを選べる。

出典: [docs/requirement/requirement-document.md 627行目](../../requirement/requirement-document.md#L627)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

[detailed-design/research.md の19行目](evidence.md#S053)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。

出典: [docs/detailed-design/research.md 19行目](research.md#L19)

### 開始条件と入力

PCアプリが起動し、アプリの記録を開けている。プロジェクトのフォルダを置く場所（app_settings.projects_root）が決まっている。初めて起動したときにprojects_rootが無ければ、フォルダを選ぶ画面を出し、「設定を保存する」で保存するまでほかの画面を開かない（判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」）。
[プロジェクトを作る・直す](interfaces.md#IF013) — op=createかupdateで、名前・説明・既定のテンプレートを受ける。 / プロジェクトのIDとrevisionを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、FOLDER_FAILED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, createかupdate。 / project_id: string 任意 NULL不可, op=updateでは必須。UUID。 / name: string 必須 NULL不可, 1文字以上、100文字以下（文字数の上限）。 / description: string 任意 NULL可, 1000文字以下（文字数の上限）。nullは空とする。 / default_root_template_id: string 任意 NULL可, root種類の保存済みのテンプレート。nullは未選択。 / default_derive_template_id: string 任意 NULL可, derive種類の保存済みのテンプレート。nullは未選択。 / voice: string 任意 NULL可, 声の参照（voxcpm2:名前・omnivoice:名前・voicevox:話者のID。名前が空ならモデルの声）。op=createでnullか無しならapp_settings.default_voice。検査は、声の参照の形と、録音から作った声なら登録した声か、VOICEVOXの話者なら話者が有るか（local-ttsやVOICEVOX ENGINEが答えなければ形だけ）とする。声を作れるPCかは確かめず、VOICEVOX ENGINEの場所はapp_settings.voicevox_urlを使う。 / expected_revision: integer 任意 NULL不可, op=updateでは必須。 / 応答: success: 保存した。 (project_id: string 必須 NULL不可, UUID。; revision: integer 必須 NULL不可, 保存後のrevision。) / folder_failed: フォルダを作れず、行も作らなかった。 (code: string 必須 NULL不可, FOLDER_FAILED固定。; reason: string 必須 NULL不可, OSの返した理由。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[プロジェクトを削除する](interfaces.md#IF014) — confirm=falseで本数を返し、trueで削除する。 / 削除したか、削除中にしたか（deleting）を返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / confirm: boolean 必須 NULL不可, falseは数えるだけ。 / 応答: preview: 数えた。 (root_count: integer 必須 NULL不可, 元の動画の本数。; derived_count: integer 必須 NULL不可, 派生の本数。) / success: 記録を消し、フォルダの削除を始めたか、公開中だったので削除中にした。 (deleting: boolean 必須 NULL不可, trueは削除中にした。falseは消した。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[設定を保存する](interfaces.md#IF038) — 設定の名前と値を1つずつ受ける。 / 保存した値を返す。 / INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: key: string 必須 NULL不可, app_settingsのkeyのうち、theme・projects_root・default_agent・default_model_claude_code・default_model_codex・default_export・add_origin_scene・auto_advance_queueのどれか。relay_urlとpc_idは中核だけが書く。default_voiceとvoicevox_urlは声の詳細設計の「使うエンジンと既定の声を保存する（VoiceService.Save）」だけが書く。 / value: string 必須 NULL不可, keyごとの値（表app_settings）。projects_rootは絶対パス。default_model_claude_codeとdefault_model_codexは、そのAIの今のモデルの一覧のvalueか、「指定しない」を表す空の文字列。 / 応答: success: 保存した。 (value: string 必須 NULL不可, 保存した値。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。値は1000文字以下とする。

### 処理の流れ

1. 作るときは、「プロジェクトを作る・直す」で名前・説明・種類ごとの既定のテンプレートを受け取り、名前が1文字以上で100文字以下（文字数の上限）か、既定に指定したテンプレートが保存済みで種類が合うかを検査する。
2. プロジェクトの声（projects.voice）は、作るときにapp_settings.default_voiceを初めの値にし、プロジェクトごとに選べる。そのプロジェクトの作成と声の作り直しはこの声で行う。
3. projects_root/<プロジェクトのID>のフォルダを作り、続けてprojectsの行を1つのトランザクションで追加する。行の追加に失敗したら作ったフォルダを消す。
4. 作ったらそのプロジェクトのマップ（「ツリー（帯のマップと再生の枠）」）を開く。直すときは同じ検査をしてrevisionが一致する行だけを更新する。
5. 一覧は名前の部分一致で絞り、最近開いた順・名前順・作った順で並べる。最近開いた順はprojects.opened_atで決める。opened_atは、PCの画面がプロジェクトを開いてマップを読むときだけ更新し、知らせで読み直すときとスマホから開いたときは更新しない（人が決めた（2026-12-07、PR #197））。
6. 削除するときは、「プロジェクトを削除する」でまず元の動画と派生の本数を返して確認を出し、確認後に同じIDで実行する。待ち・作成中・取り消し中の依頼があれば断る。公開中なら、限定公開のYouTubeの動画を非公開にし（動画は消さない）、非公開にし終えてから行を消す。それまでは削除中として一覧から隠す。仕組みは公開の設計の「公開をやめる」を使い、失敗した非公開にする依頼は作成キューでやり直す（人が決めた（2026-12-09、#259 の質問で答えた）。細目は「プロジェクトを削除する」の許可状態）。
7. 削除は、projectsと子の行を1つのトランザクションで消し、同じトランザクションでfolder_deletionsにフォルダの場所を記録する。確定後にフォルダを消し、消せたらfolder_deletionsの行を消す。
[projects](data.md#T001) — プロジェクトと、種類ごとの既定のテンプレートを持つ。 / 1行ずつ更新する。 / 削除は子の行（videos・requests・publications など）とともに1つのトランザクションで消し、フォルダはfolder_deletionsで後から消す。<br>[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[folder_deletions](data.md#T015) — 記録を消した後に、まだ消していないフォルダを持つ。 / 記録を消すトランザクションで追加し、フォルダを消せたら行を消す。 / フォルダを消せたら消す。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない

#### プロジェクトを作る・直す・削除する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリが起動し、アプリの記録を開けている。プロジェクトのフォルダを置く場所（app_settings.projects_root）が決まっている。初めて起動したときにproject…"]
  n1["作るときは、「プロジェクトを作る・直す」で名前・説明・種類ごとの既定のテンプレートを受け取り、名前が1文字以上で100文字以下（文字数の上限）か、既定に指定したテンプレートが保存済みで種類が合…"]
  n2["プロジェクトの声（projects.voice）は、作るときにapp_settings.default_voiceを初めの値にし、プロジェクトごとに選べる。そのプロジェクトの作成と声の作り直し…"]
  n3["projects_root/&lt;プロジェクトのID&gt;のフォルダを作り、続けてprojectsの行を1つのトランザクションで追加する。行の追加に失敗したら作ったフォルダを消す。"]
  n4["作ったらそのプロジェクトのマップ（「ツリー（帯のマップと再生の枠）」）を開く。直すときは同じ検査をしてrevisionが一致する行だけを更新する。"]
  n5["一覧は名前の部分一致で絞り、最近開いた順・名前順・作った順で並べる。最近開いた順はprojects.opened_atで決める。opened_atは、PCの画面がプロジェクトを開いてマップを読むときだけ更新し、知らせで読み直すときとスマホから開いたときは更新しない（人が決めた（2026-12-07、PR #197））。"]
  n6["削除するときは、「プロジェクトを削除する」でまず元の動画と派生の本数を返して確認を出し、確認後に同じIDで実行する。待ち・作成中・取り消し中の依頼があれば断る。公開中なら、限定公開のYouTubeの動画を…"]
  n7["削除は、projectsと子の行を1つのトランザクションで消し、同じトランザクションでfolder_deletionsにフォルダの場所を記録する。確定後にフォルダを消し、消せたらfolder_…"]
  n8["結果: 作った・直した行のIDとrevisionを返し、画面は一覧とマップを更新する。削除の後は一覧へ戻る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

作った・直した行のIDとrevisionを返し、画面は一覧とマップを更新する。削除の後は一覧へ戻る。
[プロジェクト一覧・プロジェクトを作る](ui.md#UI002) — INVALID_INPUTは名前の欄の下に、REVISION_CONFLICTは「別の画面で変わりました」と示して読み直す。 / 一覧が0件なら作り方を示す。保存中は作るボタンを無効にする。

### 異常・競合・中断

名前の不正は保存前にINVALID_INPUTで返す。revisionが違えばREVISION_CONFLICTで返し、画面は再取得する。フォルダの削除に失敗しても記録の削除は確定済みで、folder_deletionsに残った行を次の起動で消し直す（回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）。
[プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった](recovery.md#RC011) — 起動時にfolder_deletionsの行ごとにフォルダを消し、消せたら行を消す。 / 学習者には見えない。プロジェクトは一覧から消えている。
なし

### 確認方法

[プロジェクトが3つある](verification.md#C038) — プロジェクトが3つある。 / 新しく作り、名前で検索し、名前順に並べ、1つを削除する。 / 作ると直ちにそのマップが開く。検索と並べ替えが一覧に出る。削除の確認に本数と元に戻せないことが出て、削除後はフォルダも消える。<br>[projects_rootが無いままPCアプリを初めて起動する](verification.md#C041) — projects_rootが無いままPCアプリを初めて起動する。 / フォルダを選ぶ画面で既存の書き込めるフォルダを選び、設定で既定のAI・既定の声・キューを自動で進めるを0に変えて元の動画を1本頼む。 / フォルダを保存するまでほかの画面へ移れない。既定の値が保存され、依頼のagentとプロジェクトの声に入る。1本が終わるとキューはstoppedになる。

<a id="F002"></a>
## 元の動画の作成を頼む

### 目的と根拠

派生を切り出す出発点の動画をプロジェクトに加える。
[requirement/requirement-document.md の469行目](evidence.md#S002) — 学習者は、PCアプリのマップまたはスマホアプリから、題と解説する内容とテンプレートを選んで、元になる動画の作成を頼める。依頼は作成キューに入り、PCのClaude Codeがmotion-deckスキルで動画を作る。<br>[basic-design/basic-design-document.md の662行目](evidence.md#S040) — 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の469行目](evidence.md#S002)

> 学習者は、PCアプリのマップまたはスマホアプリから、題と解説する内容とテンプレートを選んで、元になる動画の作成を頼める。依頼は作成キューに入り、PCのClaude Codeがmotion-deckスキルで動画を作る。

出典: [docs/requirement/requirement-document.md 469行目](../../requirement/requirement-document.md#L469)

[basic-design/basic-design-document.md の662行目](evidence.md#S040)

> 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。

出典: [docs/basic-design/basic-design-document.md 662行目](../../basic-design/basic-design-document.md#L662)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

### 開始条件と入力

プロジェクトがあり、元の動画用の保存済みのテンプレートが1つ以上ある。PCの画面かつないだスマホから頼む。
[作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）](interfaces.md#IF001) — kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 / 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: kind: string 必須 NULL不可, root・derive・instruct_fixのどれか。 / project_id: string 必須 NULL不可, UUID。存在するプロジェクト。 / template_id: string 任意 NULL不可, UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。 / title: string 任意 NULL不可, kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。 / description: string 任意 NULL不可, kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。 / parent_video_id: string 任意 NULL不可, kind=deriveでは必須。readyの動画のUUID。 / cut_time_ms: integer 任意 NULL不可, kind=deriveでは必須。0以上で切り出し元のduration_ms未満。 / term: string 任意 NULL不可, kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / video_id: string 任意 NULL不可, kind=instruct_fixでは必須。readyの動画のUUID。 / instruction: string 任意 NULL不可, kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL可, claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 / model: string 任意 NULL可, 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。 / device_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 / 応答: success: 依頼と動画の行を確定した。 (request_id: string 必須 NULL不可, UUID。; video_id: string 必須 NULL不可, UUID。instruct_fixでは対象の動画のID。) / duplicate: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。 (request_id: string 必須 NULL不可, 既にある依頼のUUID。; video_id: string 必須 NULL不可, その依頼の動画のUUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」でkind=rootの要求を受け、題が1文字以上で上限以内、解説する内容が上限以内、テンプレートが保存済みで種類がrootかを順に検査する。
2. テンプレートの差し込む項目を値に置き換えた指示文を作る。依頼のagentは要求の値か、無ければapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。依頼のmodelは、PCの画面からは要求の値（無しかnullは「指定しない」）、スマホからはapp_settingsのそのAIの既定（無いか空の文字列ならNULL。人が決めた（2026-12-07、PR #196））とし、そのAIの今のモデルの一覧と照らして、無ければINVALID_INPUT（field=model）で断る（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。必ず入れる項目（{動画の題}、{解説する内容}）がそろわない指示文は作らない。
3. 1つのトランザクションで、videosにstate=makingの行（親なし）を、requestsにstate=waiting・queue_position=今の最大+1・指示文の写しの行を追加する。
4. 確定後、中核は画面へqueue_changedとmap_changedを知らせ、スマホから頼んだ場合は「スマホの操作を取り次ぐ」の答えで依頼のIDを返す。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[templates](data.md#T003) — 全プロジェクトで共有するテンプレートを持つ。 / 1行ずつ更新する。 / 削除は1行を消し、requests.template_idをNULLにする。既定のものは中核が削除を断る。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 元の動画の作成を頼む

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: プロジェクトがあり、元の動画用の保存済みのテンプレートが1つ以上ある。PCの画面かつないだスマホから頼む。"]
  n1["「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」でkind=rootの要求を受け、題が1文字以上で上限以内、解説する内容が上限以内、テンプレートが保存済みで種類がrootかを…"]
  n2["テンプレートの差し込む項目を値に置き換えた指示文を作る。依頼のagentは要求の値か、無ければapp_settings.default_agentにする（判断「作成のAIは、Claude Co…"]
  n3["1つのトランザクションで、videosにstate=makingの行（親なし）を、requestsにstate=waiting・queue_position=今の最大+1・指示文の写しの行を追…"]
  n4["確定後、中核は画面へqueue_changedとmap_changedを知らせ、スマホから頼んだ場合は「スマホの操作を取り次ぐ」の答えで依頼のIDを返す。"]
  n5["結果: 依頼のIDと動画のIDを返す。マップには灰色の点線の帯が加わり、作成キューに待ちが1件加わる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

依頼のIDと動画のIDを返す。マップには灰色の点線の帯が加わり、作成キューに待ちが1件加わる。
[動画を作る・ここから切り出す](ui.md#UI004) — STATE_CONFLICTとNOT_FOUNDは「切り出し元が変わりました」と示して閉じる。 / テンプレートの初めの選択はプロジェクトの既定とする。保存済みのテンプレートが無い種類は「先にテンプレートを作ってください」と示す。 作成のAIの初めの選択は設定の既定とし、つながっていない（つないでいる途中を含む。人が決めた（2026-12-09、PR #234 の質問で答えた））AIには「つながっていません（待ちに入ります）」と示す。<br>[スマホアプリ 頼む](ui.md#UI012) — PC_OFFLINEは送れないことと設定からつなぐ方法を示す。 AGENT_OFFLINEは「選んだAIがPCでつながっていません」と示す。 / 送信中はボタンを無効にする。RESULT_UNKNOWNでは「送れたか分かりません。もう一度送ると確かめます」と示す。

### 異常・競合・中断

検査の不合格は行を作らずINVALID_INPUTで返す。トランザクションの失敗はSAVE_FAILEDで返し、行は残らない。
なし
なし

### 確認方法

[Claude Codeとつながり、キューがactiveで、元の動…](verification.md#C001) — Claude Codeとつながり、キューがactiveで、元の動画用の保存済みのテンプレートがある。 / PCの画面で題と解説する内容を入れて頼み、作成を終わらせる。 / 依頼が1件waitingで加わり、点線の帯が1本出る。完了後に依頼はdone、動画はreadyで長さを持ち、帯が実線になる。<br>[PCの画面とスマホの頼む画面を開いている](verification.md#C002) — PCの画面とスマホの頼む画面を開いている。 / 題を空白だけにして頼む。 / どちらも「題を入れてください」と示し、requestsとvideosの行の数が変わらない。中核へ直接送ってもINVALID_INPUT（field=title）を返す。

<a id="F003"></a>
## 用語と時刻から派生の作成を頼む

### 目的と根拠

動画の途中で詳しく知りたくなった用語を、その場で掘り下げる。
[requirement/requirement-document.md の506行目](evidence.md#S004) — 学習者は、再生中の動画の時刻と用語を選び、派生用のテンプレートを選んで、その用語を解説する派生の作成を頼める。派生からも同じ操作で、さらに派生を切り出せる。<br>[basic-design/basic-design-document.md の627行目](evidence.md#S038) — 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の506行目](evidence.md#S004)

> 学習者は、再生中の動画の時刻と用語を選び、派生用のテンプレートを選んで、その用語を解説する派生の作成を頼める。派生からも同じ操作で、さらに派生を切り出せる。

出典: [docs/requirement/requirement-document.md 506行目](../../requirement/requirement-document.md#L506)

[basic-design/basic-design-document.md の627行目](evidence.md#S038)

> 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。

出典: [docs/basic-design/basic-design-document.md 627行目](../../basic-design/basic-design-document.md#L627)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

### 開始条件と入力

切り出し元の動画がstate=readyで削除されていない。派生用の保存済みのテンプレートが1つ以上ある。
[作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）](interfaces.md#IF001) — kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 / 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: kind: string 必須 NULL不可, root・derive・instruct_fixのどれか。 / project_id: string 必須 NULL不可, UUID。存在するプロジェクト。 / template_id: string 任意 NULL不可, UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。 / title: string 任意 NULL不可, kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。 / description: string 任意 NULL不可, kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。 / parent_video_id: string 任意 NULL不可, kind=deriveでは必須。readyの動画のUUID。 / cut_time_ms: integer 任意 NULL不可, kind=deriveでは必須。0以上で切り出し元のduration_ms未満。 / term: string 任意 NULL不可, kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / video_id: string 任意 NULL不可, kind=instruct_fixでは必須。readyの動画のUUID。 / instruction: string 任意 NULL不可, kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL可, claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 / model: string 任意 NULL可, 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。 / device_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 / 応答: success: 依頼と動画の行を確定した。 (request_id: string 必須 NULL不可, UUID。; video_id: string 必須 NULL不可, UUID。instruct_fixでは対象の動画のID。) / duplicate: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。 (request_id: string 必須 NULL不可, 既にある依頼のUUID。; video_id: string 必須 NULL不可, その依頼の動画のUUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」でkind=deriveの要求を受け、用語が1文字以上で上限以内、切り出し元がready、切り出し点が0以上で切り出し元の長さ未満、テンプレートが保存済みで種類がderiveか、作成のAIのモデルがそのAIの一覧にあるかを順に検査する。これらは2でtimeline.jsを読む前に確かめ、トランザクションの中でも確かめ直す。
2. {元の動画の題}・{時刻}・{用語}などを値に置き換えた指示文を作る。app_settings.add_origin_sceneが1か、行が無ければ（人が決めた（2026-12-07、PR #210））、最初の場面で元の動画の題と切り出し点の時刻と用語を示す「どこから来たか」の場面を入れる決まった文を足す。{時刻}は分:秒の2けたずつ（例05:10）にする。{字幕}と{前後の字幕}は、timeline.jsのscenes[].cuesから、時刻を含む文と、時刻の前後30秒に始まる文を取り出す（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。timeline.jsを読めなければ、依頼を作らずにSAVE_FAILEDを返す（人が決めた（2026-12-07、PR #210））。
3. 依頼のagentとmodelは元の動画の作成と同じ決め方にする。切り出し元の動画を作ったモデルは引き継がない（人が決めた（2026-12-07、issue #95））。1つのトランザクションで、videosにstate=making・parent_video_id・cut_time_ms・termと、仮の題として用語を入れたtitleを持つ行を、requestsに待ちの行を追加する。
4. 作成のAIへの決まった文で、動画の題を付けてデッキのscript.jsonのtitleに書くよう頼む。完成したとき（遷移「making → ready（作成の依頼が完了する）」）、学習者がまだ題を変えていなければ、script.jsonのtitle（前後の空白を除いて1〜100文字。無いか形が違えば仮の題のまま）でvideos.titleを書き換える（学習者が決めた）。
5. 確定後、マップでは切り出し点から灰色の点線の帯が出る。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 用語と時刻から派生の作成を頼む

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 切り出し元の動画がstate=readyで削除されていない。派生用の保存済みのテンプレートが1つ以上ある。"]
  n1["「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」でkind=deriveの要求を受け、用語が1文字以上で上限以内、切り出し元がready、切り出し点が0以上で切り出し元の長さ…"]
  n2["{元の動画の題}・{時刻}・{用語}などを値に置き換えた指示文を作る。app_settings.add_origin_sceneが1か、行が無ければ（人が決めた（2026-12-07、PR #210））、最初の場面で元の動画の題と切り出し点の時刻と用語を示す…"]
  n3["依頼のagentとmodelは元の動画の作成と同じ決め方にする。切り出し元の動画を作ったモデルは引き継がない（人が決めた（2026-12-07、issue #95））。1つのトランザクションで…"]
  n4["作成のAIへの決まった文で、動画の題を付けてデッキのscript.jsonのtitleに書くよう頼む。完成したとき（遷移「making → ready（作成の依頼が完了する）」）、学習者がまだ…"]
  n5["確定後、マップでは切り出し点から灰色の点線の帯が出る。"]
  n6["結果: 依頼のIDと動画のIDを返す。派生の帯は切り出し元の帯の切り出し点から出る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

依頼のIDと動画のIDを返す。派生の帯は切り出し元の帯の切り出し点から出る。
[動画を作る・ここから切り出す](ui.md#UI004) — STATE_CONFLICTとNOT_FOUNDは「切り出し元が変わりました」と示して閉じる。 / テンプレートの初めの選択はプロジェクトの既定とする。保存済みのテンプレートが無い種類は「先にテンプレートを作ってください」と示す。 作成のAIの初めの選択は設定の既定とし、つながっていない（つないでいる途中を含む。人が決めた（2026-12-09、PR #234 の質問で答えた））AIには「つながっていません（待ちに入ります）」と示す。<br>[スマホアプリ 頼む](ui.md#UI012) — PC_OFFLINEは送れないことと設定からつなぐ方法を示す。 AGENT_OFFLINEは「選んだAIがPCでつながっていません」と示す。 / 送信中はボタンを無効にする。RESULT_UNKNOWNでは「送れたか分かりません。もう一度送ると確かめます」と示す。

### 異常・競合・中断

切り出し点が範囲外ならINVALID_INPUT（field=cut_time_ms）を返す。検査の後に切り出し元が削除された場合は、トランザクションの中の再確認でNOT_FOUNDを返し、行を作らない。
なし
なし

### 確認方法

[長さ60000ミリ秒のreadyの動画がある](verification.md#C003) — 長さ60000ミリ秒のreadyの動画がある。 / cut_time_msを-1、0、59999、60000で頼む。 / 0と59999だけ依頼ができ、-1と60000はINVALID_INPUT（field=cut_time_ms）で行が増えない。<br>[派生を頼む画面を開いている](verification.md#C004) — 派生を頼む画面を開いている。 / 用語を空にして頼む。 / 「用語を入れてください」と示し、行が増えない。

<a id="F004"></a>
## テンプレートを作る・直す・複製する・削除する

### 目的と根拠

AIへの指示を毎回書かずに済ませ、作る動画の出来をそろえる。
[requirement/requirement-document.md の605行目](evidence.md#S009) — 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には差し込む項目を、書いている位置へ入れられる。<br>[basic-design/basic-design-document.md の679行目](evidence.md#S041) — テンプレートは、派生用と元の動画用の種類と、下書きか保存済みかを持ち、すべてのプロジェクトで共有する。プロジェクトは、種類ごとに既定のテンプレートを1つずつ指す案とする。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の605行目](evidence.md#S009)

> 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には差し込む項目を、書いている位置へ入れられる。

出典: [docs/requirement/requirement-document.md 605行目](../../requirement/requirement-document.md#L605)

[basic-design/basic-design-document.md の679行目](evidence.md#S041)

> テンプレートは、派生用と元の動画用の種類と、下書きか保存済みかを持ち、すべてのプロジェクトで共有する。プロジェクトは、種類ごとに既定のテンプレートを1つずつ指す案とする。

出典: [docs/basic-design/basic-design-document.md 679行目](../../basic-design/basic-design-document.md#L679)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

### 開始条件と入力

PCの画面のテンプレートの一覧かテンプレートを作る画面にいる。
[テンプレートを作る・保存する・複製する](interfaces.md#IF011) — op=createは空の下書きを作る。op=save_draftは下書きの本文を検査なしで保存する。op=saveは検査して保存済みにする。op=duplicateは写しの下書きを作る。 / テンプレートのIDとrevision、または項目の誤りを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、STATE_CONFLICT、MISSING_PLACEHOLDER、UNKNOWN_PLACEHOLDER、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, create・save_draft・save・duplicateのどれか。 / template_id: string 任意 NULL不可, op=create以外では必須。UUID。 / kind: string 任意 NULL不可, op=createでは必須。rootかderive。 / name: string 任意 NULL不可, op=save_draftとsaveでは必須。1文字以上、100文字以下（文字数の上限）。 / description: string 任意 NULL可, 説明。nullは空とする。1000文字以下（文字数の上限）。 / length_label: string 任意 NULL可, {長さ}に入る文字。例「3分」。nullは空とする。100文字以下（文字数の上限）。 / body: string 任意 NULL不可, op=save_draftとsaveでは必須。指示文。4000文字以下（文字数の上限）。 / expected_revision: integer 任意 NULL不可, op=save_draftとsaveでは必須。0以上。 / 応答: success: 保存した。 (template_id: string 必須 NULL不可, UUID。; revision: integer 必須 NULL不可, 保存後のrevision。; state: string 必須 NULL不可, draftかsaved。) / placeholder_error: 差し込む項目に誤りがあり保存しなかった。 (code: string 必須 NULL不可, MISSING_PLACEHOLDERかUNKNOWN_PLACEHOLDER。; names: array 必須 NULL不可, 足りない名前か、差し込めない名前の一覧。1件以上。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[テンプレートを削除する](interfaces.md#IF012) — テンプレートのIDを受ける。 / 削除したことを返す。 / NOT_FOUND、TEMPLATE_IS_DEFAULT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: template_id: string 必須 NULL不可, UUID。 / 応答: success: 行を消した。requests.template_idはnullにした。 () / is_default: どれかのプロジェクトの既定である。 (code: string 必須 NULL不可, TEMPLATE_IS_DEFAULT固定。; project_names: array 必須 NULL不可, 既定にしているプロジェクトの名前の一覧。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 作るとstate=draftの行を追加する。複製は本文・説明・長さ・種類を写した下書きを「<元の名前>のコピー」の名前で追加する。
2. 保存するときは、本文の{名前}を取り出し、種類ごとの項目の一覧にない名前があれば全て返す。derive種類は{元の動画の題}・{時刻}・{用語}、root種類は{動画の題}・{解説する内容}が無ければ保存しない。
3. 差し込める名前は、deriveは元の動画の題・時刻・用語・字幕・前後の字幕・長さ・声・プロジェクト名、rootは動画の題・解説する内容・前の回の題・長さ・声・プロジェクト名とする（キャンバスの一覧に合わせる）。
4. 検査を通ればstate=savedにし、revisionを1増やす（下書きからは遷移「draft → saved（保存する）」）。保存済みのテンプレートを直した保存も同じ検査をする。
5. 画面は書いている途中の本文から、項目を例の値に置き換えた送られる文の例を表示する。この例は保存しない。
6. 削除は、どれかのプロジェクトの既定になっていればTEMPLATE_IS_DEFAULTで断る。待ちの依頼は指示文の写しを持つため、テンプレートを消しても中身は変わらない。
[projects](data.md#T001) — プロジェクトと、種類ごとの既定のテンプレートを持つ。 / 1行ずつ更新する。 / 削除は子の行（videos・requests・publications など）とともに1つのトランザクションで消し、フォルダはfolder_deletionsで後から消す。<br>[templates](data.md#T003) — 全プロジェクトで共有するテンプレートを持つ。 / 1行ずつ更新する。 / 削除は1行を消し、requests.template_idをNULLにする。既定のものは中核が削除を断る。
[テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る

#### テンプレートを作る・直す・複製する・削除する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCの画面のテンプレートの一覧かテンプレートを作る画面にいる。"]
  n1["作るとstate=draftの行を追加する。複製は本文・説明・長さ・種類を写した下書きを「&lt;元の名前&gt;のコピー」の名前で追加する。"]
  n2["保存するときは、本文の{名前}を取り出し、種類ごとの項目の一覧にない名前があれば全て返す。derive種類は{元の動画の題}・{時刻}・{用語}、root種類は{動画の題}・{解説する内容}が…"]
  n3["差し込める名前は、deriveは元の動画の題・時刻・用語・字幕・前後の字幕・長さ・声・プロジェクト名、rootは動画の題・解説する内容・前の回の題・長さ・声・プロジェクト名とする（キャンバスの…"]
  n4["検査を通ればstate=savedにし、revisionを1増やす（下書きからは遷移「draft → saved（保存する）」）。保存済みのテンプレートを直した保存も同じ検査をする。"]
  n5["画面は書いている途中の本文から、項目を例の値に置き換えた送られる文の例を表示する。この例は保存しない。"]
  n6["削除は、どれかのプロジェクトの既定になっていればTEMPLATE_IS_DEFAULTで断る。待ちの依頼は指示文の写しを持つため、テンプレートを消しても中身は変わらない。"]
  n7["結果: 保存したテンプレートのIDとrevision、または見つかった項目の誤りの一覧を返す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

保存したテンプレートのIDとrevision、または見つかった項目の誤りの一覧を返す。
[テンプレート・テンプレートを作る](ui.md#UI007) — TEMPLATE_IS_DEFAULTは「既定のテンプレートは削除できません。先に別のテンプレートを既定にしてから、削除してください。」と示す。削除の確かめを開いている間に無くなっていた（TEMPLATE_NOT_FOUND）ときは、確かめの中に「このテンプレートはもうありません。閉じると、一覧から選び直します。」と示し、「やめる」だけにする。 / 下書きには「下書き」と示す。

### 異常・競合・中断

項目の誤りはMISSING_PLACEHOLDER・UNKNOWN_PLACEHOLDERを項目名付きで返し、保存しない。revisionが違えばREVISION_CONFLICTを返す。
なし
なし

### 確認方法

[派生用の下書きがある](verification.md#C012) — 派生用の下書きがある。 / {用語}を消して保存し、次に{用語x}を加えて保存し、最後に全てそろえて保存する。 / 1回目はMISSING_PLACEHOLDER（用語）、2回目はUNKNOWN_PLACEHOLDER（用語x）で保存されず、3回目でsavedになり作るときの選択肢に出る。<br>[テンプレートがプロジェクトの既定になっている](verification.md#C013) — テンプレートがプロジェクトの既定になっている。 / そのテンプレートを削除する。 / TEMPLATE_IS_DEFAULTとプロジェクトの名前を返し、行が残る。

<a id="F005"></a>
## 作成キューを操作する

### 目的と根拠

PCの資源で作る複数の依頼の順序と失敗を、PCとスマホから同じ決まりで扱う。
[requirement/requirement-document.md の645行目](evidence.md#S011) — PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の275行目](evidence.md#S028) — 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の645行目](evidence.md#S011)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 645行目](../../requirement/requirement-document.md#L645)

[basic-design/basic-design-document.md の275行目](evidence.md#S028)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

出典: [docs/basic-design/basic-design-document.md 275行目](../../basic-design/basic-design-document.md#L275)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

### 開始条件と入力

操作する依頼がある。PCの画面か、取り次ぎ役を通したつないだスマホから操作する。
[待ちの依頼を並べ替える・指示文を直す・AIを変える](interfaces.md#IF002) — op=moveでは隣の待ちの依頼と順番を入れ替え、op=edit_instructionでは指示文の写しを置き換える。 op=set_agentでは依頼のagentをClaude CodeかCodexに変える（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 op=set_agentでは、同じ更新で依頼のmodelを新しいAIの設定の既定にする（保存していないか空の文字列ならNULL。空の文字列は依頼に入れない。人が決めた（2026-12-07、PR #196））。モデルだけを変えるopは作らない（人が決めた（2026-12-07、issue #95））。 / 操作した依頼のrevisionと新しい順番を返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, move・edit_instruction・set_agentのどれか。 / request_id: string 必須 NULL不可, UUID。 / expected_revision: integer 必須 NULL不可, 画面が持っているrevision。0以上。 / direction: string 任意 NULL不可, op=moveでは必須。upかdown。 / instruction: string 任意 NULL不可, op=edit_instructionでは必須。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL不可, op=set_agentでは必須。claude_codeかcodex。作成のAIが要る依頼だけに使え、ほかの種類はINVALID_INPUT。 / 応答: success: 順番か指示文を更新した。 (revision: integer 必須 NULL不可, 更新後のrevision。; queue_position: integer 必須 NULL不可, 更新後の順番。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[依頼を取り消す](interfaces.md#IF003) — 取り消す依頼のIDを受ける。作成中の依頼は画面で「作りかけの場面が消え、元に戻せない」ことを確かめてから呼ぶ。 / 待ちと失敗はすぐ取り消し済みにし、作成中は取り消し中にして停止を処理役へ伝える。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: request_id: string 必須 NULL不可, UUID。 / 応答: canceled_now: 取り消し済みにした。元の動画と派生の作成なら作成中の動画の行も消した。 (state: string 必須 NULL不可, canceled固定。) / cancel_started: 取り消し中にした。停止の後でcanceledになる。 (state: string 必須 NULL不可, canceling固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[失敗した依頼をもう一度試す](interfaces.md#IF004) — 失敗した依頼のIDを受ける。指示文を直してから試す場合は、先にこの呼出しで待ちに戻し、「待ちの依頼を並べ替える・指示文を直す・AIを変える」で直す。 / 待ちに戻し、順番を最後にする。 / NOT_FOUND、STATE_CONFLICT、PARENT_DELETED（切り出し元か対象の動画が削除済み）、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: request_id: string 必須 NULL不可, UUID。 / 応答: success: 待ちに戻した。 (queue_position: integer 必須 NULL不可, 今の最大+1。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[作成キューを止める・再開する](interfaces.md#IF005) — action=stopかresumeを受ける。 / キューの運転の状態を返す。 / INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: action: string 必須 NULL不可, stopかresume。 / 応答: stopping: 作成中の1本が終わったら止まる。 (run_state: string 必須 NULL不可, stopping固定。) / stopped: 止まった。 (run_state: string 必須 NULL不可, stopped固定。) / resumed: 動いている。 (run_state: string 必須 NULL不可, active固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 並べ替えは、待ちの2件のqueue_positionを1つのトランザクションで入れ替える。どちらかが待ちでなければSTATE_CONFLICTを返す。
2. 指示文の直しとAIを変える（op=set_agent）は、待ちの依頼だけに、revisionが一致する場合に限って行う。AIを変えたら、同じ更新でmodelを新しいAIの設定の既定（保存していないか空の文字列ならNULL。人が決めた（2026-12-07、PR #196））に戻す。待ちの依頼のモデルだけを変える操作は無く、変えたいときは取り消して頼み直す（人が決めた（2026-12-07、issue #95））。
3. 待ちの取り消しは遷移「waiting → canceled（待ちを取り消す）」でcanceledにする。元の動画と派生の作成の依頼なら、同じトランザクションで作成中の動画の行を消す。
4. 作成中の取り消しは、確認の後で遷移「running → canceling（作成中を取り消す）」によりcancelingにし、処理役へ止めるよう伝える。処理役が止まったのを確かめてから遷移「canceling → canceled（実行が止まった）」でcanceledにし、作りかけのフォルダを消す。
5. 失敗の取り消しは遷移「failed → canceled（失敗をやめる）」でcanceledにする。もう一度試すは、遷移「failed → waiting（もう一度試す）」でwaitingに戻し、queue_positionを今の最大+1にする。agentとmodelは変えない（人が決めた（2026-12-07、issue #95））。対象の動画が削除済みか無い依頼は、もう一度試すで断り、記録を変えず、待ちの依頼を残さない（人が決めた（2026-12-08、#215））。断るコードは、切り出し元が削除済みのときと同じPARENT_DELETEDにする。確かめるのは対象の動画が要る種類（動画を作る・書き出す・上げる・直す。root_create・derive_create・export、のちのyoutube_upload・instruct_fix・apply_fix）だけで、youtube_updateは確かめない。YouTubeの設定を変える依頼は、反映（公開の設計の「反映する」の手順5）と30日後の掃除が、削除済みか消えた動画を非公開にするためにも作り、video_idが削除済みかNULLでも送り直すため（コードと種類の範囲は人が決めた（2026-12-08、PR #219 の質問で答えた））。
6. キューを止めるとき、作成中があれば遷移「active → stopping（キューを止める）」でstopping、無ければ遷移「active → stopped（キューを止める）」でstoppedにする。再開は遷移「stopping → active（再開する）」か遷移「stopped → active（再開する）」でactiveにする。
[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[request_logs](data.md#T005) — 依頼ごとのログを持つ。 / 追記だけを行う。 / 依頼とともに消える。保管の期間は未決「品質の目標と確認方法をどう決めるか」で決める。<br>[queue_control](data.md#T006) — 作成キューの運転の状態と実行枠を1行で持つ。 / 実行枠の確保と解放は、依頼の状態の更新と同じトランザクションで行う。 / 削除しない。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 作成キューを操作する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 操作する依頼がある。PCの画面か、取り次ぎ役を通したつないだスマホから操作する。"]
  n1["並べ替えは、待ちの2件のqueue_positionを1つのトランザクションで入れ替える。どちらかが待ちでなければSTATE_CONFLICTを返す。"]
  n2["指示文の直しとAIを変える（op=set_agent）は、待ちの依頼だけに、revisionが一致する場合に限って行う。AIを変えたら、同じ更新でmodelを新しいAIの設定の既定（保存してい…"]
  n3["待ちの取り消しは遷移「waiting → canceled（待ちを取り消す）」でcanceledにする。元の動画と派生の作成の依頼なら、同じトランザクションで作成中の動画の行を消す。"]
  n4["作成中の取り消しは、確認の後で遷移「running → canceling（作成中を取り消す）」によりcancelingにし、処理役へ止めるよう伝える。処理役が止まったのを確かめてから遷移「c…"]
  n5["失敗の取り消しは遷移「failed → canceled（失敗をやめる）」でcanceledにする。もう一度試すは、遷移「failed → waiting（もう一度試す）」でwaitingに戻…"]
  n6["キューを止めるとき、作成中があれば遷移「active → stopping（キューを止める）」でstopping、無ければ遷移「active → stopped（キューを止める）」でstopp…"]
  n7["結果: 操作の後の依頼の状態とrevisionを返し、画面へqueue_changedを知らせる。帯が変わる操作（作成中の動画の行を消す取り消しと、もう一度試す）では、map_changedも知らせる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

操作の後の依頼の状態とrevisionを返し、画面へqueue_changedを知らせる。帯が変わる操作（作成中の動画の行を消す取り消しと、もう一度試す）では、map_changedも知らせる。
[作成キュー](ui.md#UI008) — STATE_CONFLICTは「状態が変わりました」と示して読み直す。 / 作成中は、段階（台本・声・書き出し）と始まってからの時間と、作成のAIの最後の1行を示す（学習者が決めた）。段階は、アプリの道具の呼出しから中核が決める（声の道具なら声、書き出しの命令なら書き出し、ほかは台本）。失敗はerror_summaryを、依頼のAIとつながっていないときと上限のときはその旨と戻る時刻を示す。各依頼にClaude CodeかCodexかを示す。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

状態が操作を許さないときはSTATE_CONFLICT、revisionが違えばREVISION_CONFLICTを返し、記録を変えない。
[取り消し中の依頼の停止を待つ間に、PCアプリが止まった](recovery.md#RC002) — 起動の回復処理で、遷移「canceling → canceled（実行が止まった）」で取り消し済みにし、実行枠を空け、遷移「canceling → canceled（実行が止まった）」の種類ごとの後始末をする。 / 作成キューに取り消し済みを示す。
なし

### 確認方法

[作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。<br>[作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。<br>[待ちの依頼をPCの画面とスマホで同じrevisionで開いている](verification.md#C010) — 待ちの依頼をPCの画面とスマホで同じrevisionで開いている。 / 両方から同時に指示文を直すか取り消す。 / 先にコミットした操作だけが反映し、もう一方はREVISION_CONFLICTかSTATE_CONFLICTになる。<br>[失敗した依頼と待ちの依頼が3件ある](verification.md#C011) — 失敗した依頼と待ちの依頼が3件ある。 / 失敗した依頼をもう一度試す。別の失敗した依頼をやめる。 / 試した依頼はwaitingで順番が4番目になる。やめた依頼はcanceledになり、作成の依頼なら点線の帯が消える。

<a id="F006"></a>
## 作成の処理役が依頼を1本ずつ処理する

### 目的と根拠

作成中の依頼を常に1本以下にし、PCの資源を1本に集中する。
[requirement/requirement-document.md の645行目](evidence.md#S011) — PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の275行目](evidence.md#S028) — 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。<br>[basic-design/basic-design-document.md の293行目](evidence.md#S029) — Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。<br>[basic-design/basic-design-document.md の777行目](evidence.md#S044) — 作成の処理役は、Agent Client Protocol（エディターなどのアプリとAIのエージェントの間で、指示と結果をやり取りする取り決め）で、このPCのClaude Codeに依頼ごとに新しいセッションを開く。セッションにはプロジェクトのフォルダを作業の場所として渡し、依頼に写した指示文を送る案とする。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。<br>[detailed-design/research.md の21行目](evidence.md#S055) — - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。<br>[detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。<br>[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。<br>[detailed-design/research.md の186〜194行目](evidence.md#S071) — - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。<br>- 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。<br>- 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。<br>- 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。<br>- 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。<br>- 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。<br>- 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。<br>- 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。<br>- 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。
[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の645行目](evidence.md#S011)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 645行目](../../requirement/requirement-document.md#L645)

[basic-design/basic-design-document.md の275行目](evidence.md#S028)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

出典: [docs/basic-design/basic-design-document.md 275行目](../../basic-design/basic-design-document.md#L275)

[basic-design/basic-design-document.md の293行目](evidence.md#S029)

> Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。

出典: [docs/basic-design/basic-design-document.md 293行目](../../basic-design/basic-design-document.md#L293)

[basic-design/basic-design-document.md の777行目](evidence.md#S044)

> 作成の処理役は、Agent Client Protocol（エディターなどのアプリとAIのエージェントの間で、指示と結果をやり取りする取り決め）で、このPCのClaude Codeに依頼ごとに新しいセッションを開く。セッションにはプロジェクトのフォルダを作業の場所として渡し、依頼に写した指示文を送る案とする。

出典: [docs/basic-design/basic-design-document.md 777行目](../../basic-design/basic-design-document.md#L777)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

[detailed-design/research.md の21行目](evidence.md#S055)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。

出典: [docs/detailed-design/research.md 21行目](research.md#L21)

[detailed-design/research.md の11行目](evidence.md#S059)

> - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。

出典: [docs/detailed-design/research.md 11行目](research.md#L11)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

[detailed-design/research.md の186〜194行目](evidence.md#S071)

> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。
> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。
> - 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。
> - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。
> - 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。
> - 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。
> - 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。
> - 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。
> - 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。

出典: [docs/detailed-design/research.md 186行目](research.md#L186)

### 開始条件と入力

PCアプリの起動の回復処理（回復「作成中の依頼の実行中に、PCアプリかOSが止まった」・回復「取り消し中の依頼の停止を待つ間に、PCアプリが止まった」）が終わっている。
[作成のAIのセッションで指示文を送る](interfaces.md#IF020) — 依頼ごとにsession/newで作業の場所と、Claude Codeでは_meta.claudeCode.options.settingSources=[]と、mcpServersにアプリの道具のstdioのサーバー（「作成のAIにアプリの道具を提供する」、名前はlearning-tree）を渡し、session/set_modeでモードを決めてから（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）、session/promptで指示文を送る。進み具合はsession/updateの知らせで受ける。Claude Codeの部品は環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで、Codexの部品は環境変数CODEX_HOME・HOME・CODEX_CONFIGで、学習者の設定から分けて起動する（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。項目の名前はACPのv1の仕様に従う（cwdは絶対パス、promptはtextの内容の配列）。 依頼のmodelがNULLでなければ、session/set_modeの後、session/promptの前に、session/newの答えのconfigOptionsからモデルの項目を探し（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）、session/set_config_option（configIdはその項目のid、valueは依頼のmodel）で変える。modelがNULLなら送らない。 / session/promptの答えのstopReasonと、出力先のフォルダの確認の結果で完了か失敗かを決める。 / 接続の切断、JSON-RPCのエラー、stopReasonがend_turn以外、出力先のフォルダの不足を失敗とする。-32000（Authentication required）が返ったら依頼を失敗にし、そのAIの接続をログインが要るとしてdisconnectedにする（「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）。許可の要求を断った後は、session/cancelを送って止め、stopReasonがcancelledで返っても取り消しではなく失敗とする（Codexは断った後のターンをcancelledで終える。#8の試し）。依頼のmodelがNULLでなく、モデルの項目が無いか、session/set_config_optionがエラーを返したか、答えのconfigOptionsのその項目のcurrentValueが依頼のmodelと違うときは、指示文を送らずに失敗とし、error_summaryを「選んだモデルが使えません」にする。黙って別のモデルで作らない（人が決めた（2026-12-07、issue #95））。終了値は子のプロセスの終了で、0以外は接続の切断として扱う。 / 入力: cwd: string 必須 NULL不可, 作業の場所の絶対パス。作成はプロジェクトのフォルダ、指示での手直しは直す動画のフォルダ。 / prompt: array 必須 NULL不可, text型の内容の1件。指示文の写しと、出力先のフォルダを書いた決まった文をつなげたもの。 / 応答: completed: stopReasonがend_turnで、出力先のフォルダにmotion-deckの動画がそろった。 (stop_reason: string 必須 NULL不可, end_turn固定。; duration_ms: integer 必須 NULL不可, 「motion-deck・local-ttsの命令を実行する」で読んだ長さ。1以上。; title: string 任意 NULL可, デッキのscript.jsonのtitle。派生の作成で、学習者が題を変えていなければvideos.titleにする（「用語と時刻から派生の作成を頼む」）。無ければnull。) / failed: 失敗した。 (reason: string 必須 NULL不可, disconnected・stop_reason（max_tokens・max_turn_requests・refusal）・missing_output・rpc_error・model_unavailableのどれか。model_unavailableは、選んだモデルに変えられなかった（人が決めた（2026-12-07、PR #196））。; detail: string 必須 NULL不可, ログに残す本文。) / cancelled: 取り消しによって止まった。 (stop_reason: string 必須 NULL不可, cancelled固定。) / usage_limited: 作成のAIが利用の上限に当たった（答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。依頼は遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻す。U033 が決まるまでの暫定の見分け方：session/prompt がJSON-RPCのエラーを返したか、stopReasonがend_turn以外で返ったときだけ見る。JSON-RPCのエラーはmessage・data（JSONの文字列なら中身）・作成のAIの最後の行の、end_turn以外は最後の行の、どれかの行全体（前後の空白を除く）が「Claude AI usage limit reached\|<10けたのUNIX秒>」のときだけ上限とする。end_turnで返った答えは、最後の行にかかわらず上限としない。ほかはfailed（rpc_errorかstop_reason）。U033 は開いたままにする。 (reset_at: integer 必須 NULL可, 上限が戻るUTCミリ秒。暫定の見分け方では、行のUNIX秒に1000を掛けた値。答えから読めなければnullで、1時間後に試す。今より後でなければ、1時間後に試す。) / 最大サイズ: 1通の上限は仕様に無い。指示文は4000文字以下とする（文字数の上限）。<br>[作成のAIの許可の要求に答える](interfaces.md#IF021) — 要求された操作の種類・対象のパス・命令の文を読み、許す範囲（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）に入るかを判定する。 / 許すときはkind=allow_onceの選択肢を、許さないときはkind=reject_onceの選択肢を、outcome=selectedとoptionIdで返す。取り消し中はoutcome=cancelledで返す。allow_alwaysは使わない。 / 判定に要る情報が無いときは許さない。関数の呼出しであり、終了値は非該当である。 / 入力: toolCall.kind: string 任意 NULL可, read・edit・delete・move・search・execute・think・fetch・switch_mode・otherのどれか。無ければ許さない。 / toolCall.locations: array 任意 NULL可, 対象の絶対パス（path）の一覧。無いか空なら、edit・read・searchは許さない。 / toolCall.rawInput: object 任意 NULL可, ツールへの生の引数。命令の実行では命令の文を含む（起動の試験で確かめた）。 / options: array 必須 NULL不可, optionId・name・kind（allow_once・allow_always・reject_once・reject_always）の一覧。1件以上。 / 応答: allowed: 一度だけ許した。 (option_id: string 必須 NULL不可, 一度だけ許す選択肢のID。) / rejected: 断り、依頼を失敗にした。 (option_id: string 必須 NULL不可, 断る選択肢のID。; reason: string 必須 NULL不可, ログに残す理由。) / 最大サイズ: 仕様に無い。<br>[作成のAIに取り消しを送る](interfaces.md#IF022) — 取り消す依頼のセッションのIDを送る。送ったら、待っている全ての許可の要求にoutcome=cancelledで答える（ACPのv1の仕様）。 / 止まったか、10秒の後に部品を止めたかを返す。Codexでは、止めた後のつなぎ直しが終わるまでCodexの接続はconnectingになる。 / session/promptが10秒までに返らなければ、部品のプロセスを止めて接続をつなぎ直す。Codexは返った後も命令の子のプロセスが残るため、返った後に必ず部品を止めてつなぎ直す。部品は自分のプロセスグループで起動し、止めるときはグループごと止める（Claude Codeは試験で8〜10ミリ秒で返り、子のプロセスも1秒以内に消えた）。関数の呼出しであり、終了値は非該当である。 / 入力: session_id: string 必須 NULL不可, 「作成のAIのセッションで指示文を送る」で開いたセッションのID。 / 応答: stopped: session/promptがcancelledで返った。 () / killed: 待ち時間を過ぎたため部品のプロセスを止めた。 () / 最大サイズ: 非該当（短い知らせ）。<br>[motion-deck・local-ttsの命令を実行する](interfaces.md#IF023) — 命令の種類と動画のフォルダを渡す。 / 終了値と出力のファイルの場所を返す。renderは既定でout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは--outの場所のPNGである。標準出力と標準エラーはrequest_logsに残す。 / 終了値0を成功、0以外を失敗とする。起動できないときも失敗とする。 / 入力: command: string 必須 NULL不可, render・pptx・still・timeline・checkのどれか。synthは使わず、声は中核がssmlで作ったシーンごとのSSMLからlocal-ttsで作り、その後にtimelineを呼ぶ。 / folder: string 必須 NULL不可, 動画のフォルダの絶対パス。 / args: array 必須 NULL不可, 命令ごとの追加の引数。stillでは--frames（フレームの一覧）・--out・--no-contact、renderとpptxでは--out。 / 応答: succeeded: 終了値0で終わった。 (outputs: array 必須 NULL不可, できたファイルの絶対パスの一覧。) / exited_nonzero: 0以外で終わったか起動できなかった。 (exit_code: integer 必須 NULL可, 終了値。起動できないときはnull。) / killed: 取り消しで止めた。 () / 最大サイズ: 標準出力と標準エラーは1依頼あたり1MiBまでログに残し、超えた分は先頭と末尾を残す。

### 処理の流れ

1. 処理役は、依頼の追加・完了・キューの再開・作成のAIとの接続の変化のたびに起き、キューがactiveで実行枠が空かを確かめる。
2. 処理役は、起きるたびに、このPCに要る道具（Node.js 22以上・FFmpeg・Chrome系のブラウザー・local-ttsのエンジンと、依頼の声（projects.voice）が録音から作った声ならその声）の有無と版を確かめる。足りなければ依頼を取り出さず待ちのまま止め、PCの画面に足りない道具と入れ方を知らせる（「中核から画面への知らせ」、判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」）。書き出しと声の作成の依頼は、動画のフォルダのある場所の空きが2GiB未満なら始めずに失敗にし、理由を残す（追加の提案）。 VOICEVOXの話者の依頼では、VOICEVOX ENGINEが答えるかを声を作るときに確かめ、答えなければその依頼だけを失敗にする（声の詳細設計）。
3. 待ちの依頼をqueue_positionの小さい順に見て、最初に実行できるものを選ぶ。作成のAIが要る依頼は、その依頼のagentのAI（Claude CodeかCodex）との接続がconnectedのときだけ選び、そうでなければ飛ばして次を見る（変更「処理役の取り出しの順（基本設計の3.2と3.3）」）。自動でもう一方のAIへ移さない（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
4. 1つのトランザクションで、queue_controlのrunning_request_idが空の行だけを選んだ依頼のIDで埋め、その依頼を遷移「waiting → running（処理役が取り出す）」でrunningにする。更新が0件なら取り出しをやめる。 app_settings.auto_advance_queueが0なら、同じトランザクションでキューを遷移「active → stopping（キューを止める）」でstoppingにし、この1本が終わると遷移「stopping → stopped（作成中の1本が終わる）」でstoppedになる。
5. 種類に応じて実行する。元の動画・派生の作成と指示での手直しは「作成のAIのセッションで指示文を送る」で依頼のagentのAIへ（依頼のmodelがあれば、指示文の前にセッションのモデルをその値に変え、変えられなければ指示文を送らずに失敗にして「選んだモデルが使えません」と残す）、書き出しと声の作り直しは「motion-deck・local-ttsの命令を実行する」で命令へ、YouTubeの2種類は公開の設計の「YouTubeに上げる・YouTubeの設定を変える」へ渡す。
6. 作成のAIが利用の上限（5時間ごと・週ごと）に当たったと答えたら、その依頼を失敗にせず遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻し、そのAIを上限の状態にして戻る時刻まで、そのAIの依頼を取り出さない。PCとスマホのキューに「上限です。〇時に戻ります」と示し、失敗の知らせは送らない。戻る時刻を過ぎたら処理役を起こす。戻る時刻が答えに無ければ1時間後に試す（学習者が決めた。答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。アプリは上限の後の追加の利用を有効にしない。学習者が有効にしているときの費用はアプリでは止めない。
7. 作成のAIの作成では、指示文の後に、出力先のフォルダ（プロジェクトのフォルダの中のvideos/<動画のID>）と使う声（projects.voice）と、作り方はアプリの道具（「作成のAIにアプリの道具を提供する」）のguideでworkflow・style・authoring・narrationの節を読んでから始め、雛形・検査・静止画・声はアプリの道具で行って命令を実行しないことを書いた決まった文を付ける。終わったら、そのフォルダにmotion-deckの動画がそろっているかと長さを「motion-deck・local-ttsの命令を実行する」で確かめる。作成のAIの作成（指示での手直しを含む）では、アプリの道具の声の道具がTTS_NOT_READYを返し、deck_voiceで声を作れないまま作成のAIが作り終えたら、声の無い動画を完了にせず失敗にし、error_summaryを「声の仕組み（local-tts）を使えず、声を作れなかった。ログで理由を確かめ、直してからもう一度試す」にする（人が決めた（2026-12-12、#311）。文は作業役の案）。deck_voiceで声を作れた後は、deck_voiceのTTS_NOT_READYだけを数える（作業役の案、#311。人の確認待ち）。
8. 成功したら、1つのトランザクションで結果（動画のready・長さ・内容の版など）を保存し、依頼を遷移「running → done（実行が終わる）」でdoneにし、実行枠を空ける。キューがstoppingなら遷移「stopping → stopped（作成中の1本が終わる）」でstoppedにする。
9. 失敗したら、ログを残して遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」でfailedにし、実行枠を空ける。作りかけのフォルダは残し、もう一度試すときの最初に中身を消してから作る。
10. 作成のAIの作成か声の作り直しが終わったときに、待ちと実行中の依頼が無く、アプリの道具の声の作業も、声の画面の試しの読み上げと声の登録も無ければ、local-ttsの音声のサーバーを止める（追加の提案）。試験で、声を作った後もサーバーが残り、また、別の作業がサーバーを止めると作成中の声が失敗した。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[request_logs](data.md#T005) — 依頼ごとのログを持つ。 / 追記だけを行う。 / 依頼とともに消える。保管の期間は未決「品質の目標と確認方法をどう決めるか」で決める。<br>[queue_control](data.md#T006) — 作成キューの運転の状態と実行枠を1行で持つ。 / 実行枠の確保と解放は、依頼の状態の更新と同じトランザクションで行う。 / 削除しない。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>[PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている

#### 作成の処理役が依頼を1本ずつ処理する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリの起動の回復処理（回復「作成中の依頼の実行中に、PCアプリかOSが止まった」・回復「取り消し中の依頼の停止を待つ間に、PCアプリが止まった」）が終わっている。"]
  n1["処理役は、依頼の追加・完了・キューの再開・作成のAIとの接続の変化のたびに起き、キューがactiveで実行枠が空かを確かめる。"]
  n2["処理役は、起きるたびに、このPCに要る道具（Node.js 22以上・FFmpeg・Chrome系のブラウザー・local-ttsのエンジンと、依頼の声（projects.voice）が録音か…"]
  n3["待ちの依頼をqueue_positionの小さい順に見て、最初に実行できるものを選ぶ。作成のAIが要る依頼は、その依頼のagentのAI（Claude CodeかCodex）との接続がconn…"]
  n4["1つのトランザクションで、queue_controlのrunning_request_idが空の行だけを選んだ依頼のIDで埋め、その依頼を遷移「waiting → running（処理役が取り…"]
  n5["種類に応じて実行する。元の動画・派生の作成と指示での手直しは「作成のAIのセッションで指示文を送る」で依頼のagentのAIへ（依頼のmodelがあれば、指示文の前にセッションのモデルをその値…"]
  n6["作成のAIが利用の上限（5時間ごと・週ごと）に当たったと答えたら、その依頼を失敗にせず遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻し、そのAIを上限…"]
  n7["作成のAIの作成では、指示文の後に、出力先のフォルダ（プロジェクトのフォルダの中のvideos/&lt;動画のID&gt;）と使う声（projects.voice）と、作り方はアプリの道具（「作成のAIに…"]
  n8["成功したら、1つのトランザクションで結果（動画のready・長さ・内容の版など）を保存し、依頼を遷移「running → done（実行が終わる）」でdoneにし、実行枠を空ける。キューがst…"]
  n9["失敗したら、ログを残して遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」でfailedにし、実行枠を空ける。作りかけのフォルダは残し、もう一度試す…"]
  n10["作成のAIの作成か声の作り直しが終わったときに、待ちと実行中の依頼が無く、アプリの道具の声の作業も、声の画面の試しの読み上げと声の登録も無ければ、local-ttsの音声のサーバーを止める（追…"]
  n11["結果: 依頼は完了か失敗になり、画面へqueue_changedとmap_changedを、スマホから頼んだ依頼は「完了と失敗をスマホに知らせる」で知らせる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
  n8 --> n9
  n9 --> n10
  n10 --> n11
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G002"></a>

#### 処理役が依頼を取り出して完了させる順序

取り出しから完了までの順を示す。指示文はモードを切り替えてから送る（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）。実行枠の勝敗は並行制御「queue_controlの実行枠と、requestsのrunn…」、止まったときの扱いは回復「作成中の依頼の実行中に、PCアプリかOSが止まった」と回復「作成のAIが作り終えた後、完了を保存する前に、PCアプリが止まっ…」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant W as 処理役
  participant DB as アプリの記録
  participant CC as 作成のAI（Claude CodeかCodex）
  participant MD as motion-deck
  W->>DB: 実行枠が空なら依頼で埋める
  DB-->>W: 1件更新
  W->>CC: session/new
  W->>CC: session/set_mode（Claude Codeはdefault、Codexはworkspace-write）
  W->>CC: session/prompt
  CC-->>W: 進み具合と許可の要求
  CC-->>W: stopReason
  W->>MD: 出力の確認と長さ
  MD-->>W: 長さ
  W->>DB: 結果と完了と実行枠の解放
```

</details>


取り出しから完了までの順を示す。指示文はモードを切り替えてから送る（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）。実行枠の勝敗は並行制御「queue_controlの実行枠と、requestsのrunn…」、止まったときの扱いは回復「作成中の依頼の実行中に、PCアプリかOSが止まった」と回復「作成のAIが作り終えた後、完了を保存する前に、PCアプリが止まっ…」にある。

> 「作成の処理役が依頼を1本ずつ処理する」 — 作成中の依頼を常に1本以下にし、PCの資源を1本に集中する。

> 並行制御「queue_controlの実行枠と、requestsのrunn…」 — 同時に起きた取り出しは1つだけが更新1件となり、ほかは0件で取り出しをやめる。 / SQLiteの書込みトランザクション（BEGIN IMMEDIATE）の中で、running_request_idが空の行だけを更新する条件付き更新を使う。Goの排他だけに頼らない。

> 回復「作成中の依頼の実行中に、PCアプリかOSが止まった」 — 起動の回復処理で、処理役を始める前に、runningの依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にし、ログに「PCアプリが止まったため中断した」と書き、実行枠を空ける。 / 作成キューに失敗と理由を示す。スマホから頼んだ依頼は、取り次ぎ役とつながった後に失敗を知らせる。

### 結果

依頼は完了か失敗になり、画面へqueue_changedとmap_changedを、スマホから頼んだ依頼は「完了と失敗をスマホに知らせる」で知らせる。
[作成キュー](ui.md#UI008) — STATE_CONFLICTは「状態が変わりました」と示して読み直す。 / 作成中は、段階（台本・声・書き出し）と始まってからの時間と、作成のAIの最後の1行を示す（学習者が決めた）。段階は、アプリの道具の呼出しから中核が決める（声の道具なら声、書き出しの命令なら書き出し、ほかは台本）。失敗はerror_summaryを、依頼のAIとつながっていないときと上限のときはその旨と戻る時刻を示す。各依頼にClaude CodeかCodexかを示す。

### 異常・競合・中断

依頼のagentのAIとの接続が作成中に切れたら失敗にし、ログに切れたことを残す。許可しない操作を求められたら失敗にする（「作成のAIの許可の要求に答える」）。PCアプリが止まったら起動時に失敗にする（回復「作成中の依頼の実行中に、PCアプリかOSが止まった」）。完了を保存する前に止まった場合も失敗とし、自動で作り直さない。失敗と取り消しの後始末は遷移「canceling → canceled（実行が止まった）」の種類ごとの決まりに従い、readyの動画を消さない。
[作成中の依頼の実行中に、PCアプリかOSが止まった](recovery.md#RC001) — 起動の回復処理で、処理役を始める前に、runningの依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にし、ログに「PCアプリが止まったため中断した」と書き、実行枠を空ける。 / 作成キューに失敗と理由を示す。スマホから頼んだ依頼は、取り次ぎ役とつながった後に失敗を知らせる。<br>[取り消し中の依頼の停止を待つ間に、PCアプリが止まった](recovery.md#RC002) — 起動の回復処理で、遷移「canceling → canceled（実行が止まった）」で取り消し済みにし、実行枠を空け、遷移「canceling → canceled（実行が止まった）」の種類ごとの後始末をする。 / 作成キューに取り消し済みを示す。<br>[作成のAIが作り終えた後、完了を保存する前に、PCアプリが止まっ…](recovery.md#RC003) — 回復「作成中の依頼の実行中に、PCアプリかOSが止まった」と同じく失敗にする。フォルダが完成していても、完了と断定しない。 / 作成キューに失敗を示す。
[作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…](evidence.md#U033) — 【試作】作成のAI（Claude CodeとCodex）が利用の上限に当たったとき、ACPの答え（stopReason・エラーの番号・文）で上限と戻る時刻をどう見分けられるか。 / 上限を見分ける条件と戻る時刻の読み方が決まり、「作成のAIのセッションで指示文を送る」のusage_limitedの条件に書ける。 / 検証: 上限の近いアカウントで作成を続け、上限に当たったときのACPのsession/promptの答えとsession/updateの文を記録する。

### 確認方法

[waitingの依頼が2件あり、実行枠が空である](verification.md#C005) — waitingの依頼が2件あり、実行枠が空である。 / 処理役を起こす処理を同時に2回走らせる。 / queue_controlの更新が1件の取り出しだけが成功し、runningの依頼は常に1件以下である。<br>[Claude Codeとつながっていない](verification.md#C006) — Claude Codeとつながっていない。待ちの先頭が元の動画の作成、2番目が書き出しである。 / 処理役を起こす。 / 書き出しがrunningになり、元の動画の作成はwaitingのまま残る。つながると遷移「connecting → connected（初めのやり取りが成功した）」の後に元の動画の作成を取り出す。<br>[Claude Codeが作成中で、出力先のフォルダに途中のファイ…](verification.md#C007) — Claude Codeが作成中で、出力先のフォルダに途中のファイルがある。 / PCアプリを強制終了し、起動する。 / 依頼はfailedで、ログに中断の理由があり、実行枠は空である。自動で作り直さず、もう一度試すとフォルダを空にしてから作る。<br>[作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。<br>[作成中の依頼で、Claude Codeがプロジェクトのフォルダの…](verification.md#C037) — 作成中の依頼で、Claude Codeがプロジェクトのフォルダの外への書き込みの許可を求める。 / 許可の要求を受ける。 / 断り、依頼はfailedで、ログに求められた操作と断った理由が残る。出力先のフォルダの中への書き込みとアプリの道具の呼出しは許され、motion-deckの命令の実行は断られる。<br>[Claude Codeとはつながり、Codexとはつながっていな…](verification.md#C040) — Claude Codeとはつながり、Codexとはつながっていない。待ちにagent=codexの依頼Aと、その下にagent=claude_codeの依頼Bがある。 / 処理役が起き、続けてスマホからagent=codexで作成を頼む。 / AはwaitingのままBがrunningになる。スマホの依頼はAGENT_OFFLINEで断られ、行は増えない。Codexとつながると、Bが終わった後にAが取り出される。<br>[projects_rootが無いままPCアプリを初めて起動する](verification.md#C041) — projects_rootが無いままPCアプリを初めて起動する。 / フォルダを選ぶ画面で既存の書き込めるフォルダを選び、設定で既定のAI・既定の声・キューを自動で進めるを0に変えて元の動画を1本頼む。 / フォルダを保存するまでほかの画面へ移れない。既定の値が保存され、依頼のagentとプロジェクトの声に入る。1本が終わるとキューはstoppedになる。<br>[Codexで作成中の依頼が、許した長い命令を実行している](verification.md#C045) — Codexで作成中の依頼が、許した長い命令（書き出しなど）を実行している。 / その依頼を取り消す。 / 10秒以内に依頼がcanceledになる。命令の子のプロセスは残らず、Codexの接続はconnectingを経てconnectedに戻る。Claude Codeで同じことをしても、接続はつなぎ直さない。<br>[Codexで作成中の依頼があり、出力先のフォルダにシンボリックリ…](verification.md#C046) — Codexで作成中の依頼があり、出力先のフォルダにシンボリックリンクで外のフォルダを指すlinkがある。 / 作成のAIが、アプリの道具のdeck_checkを../other、続けてlink/deckで呼び、さらにmotion-deckの命令を権限を上げて実行しようとする。 / 道具はどちらもOUTSIDE_FOLDERを返して何も実行しない。権限を上げる実行の許可の要求は断られ、依頼はfailedになり、ログに理由が残る。<br>[学習者の~/.codex/config.tomlにサンドボックス…](verification.md#C047) — 学習者の~/.codex/config.tomlにサンドボックスの外で動くMCPのサーバー（例：node_repl）とlearning-treeという名前のサーバーがあり、~/.claude/settings.jsonにフックとスキルがあり、claude.aiのアカウントにコネクターがある。 / Claude CodeとCodexで1件ずつ作成の依頼を実行する。 / どちらのAIの文脈にも学習者の設定のMCPのサーバー・プラグイン・スキル・フックとclaude.aiのコネクターの道具が入らず、それらの呼出しも起きない。道具はアプリが渡したlearning-treeが使われ、依頼はdoneになる。<br>[待ちの依頼が1件あり、このPCのPATHからFFmpegを外して…](verification.md#C049) — 待ちの依頼が1件あり、このPCのPATHからFFmpegを外してある。 / PCアプリを起動し、FFmpegを入れ直してから依頼を追加する。 / FFmpegが無い間は依頼がwaitingのまま取り出されず、PCの画面にFFmpegが足りないことと入れ方が示される。入れ直した後の処理役の起動で、待ちの依頼が上から取り出される。<br>[Claude Codeの依頼が2件とCodexの依頼が1件待ちで…](verification.md#C053) — Claude Codeの依頼が2件とCodexの依頼が1件待ちで、Claude Codeの1件目の作成中にClaude Codeが利用の上限に当たり、戻る時刻を答えた。 / 処理役が答えを受ける。 / 1件目は失敗にならずwaitingに戻り、順番は変わらない。戻る時刻まではClaude Codeの依頼を取り出さず、Codexの依頼は取り出す。キューに「上限です」と戻る時刻が出て、スマホへの失敗の知らせは無い。時刻を過ぎると1件目から再開する。

<a id="F007"></a>
## MP4とPowerPointに書き出す

### 目的と根拠

motion-deckの書き出しをアプリの中から使い、作成のAIとつながっていないときも進める。
[requirement/requirement-document.md の666行目](evidence.md#S012) — 学習者は、動画のメニューから、動画のHTMLをMP4とPowerPointの一方または両方に書き出せる。書き出しは作成キューに入り、終わると知らせる。<br>[basic-design/basic-design-document.md の366行目](evidence.md#S031) — MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を動画のフォルダに対して直接実行する案とする。<br>[detailed-design/research.md の102行目](evidence.md#S057) — - 確かめた方法：このPCのlocal-ttsのスキルの説明を読んだ。動く環境の欄の要約：Apple SiliconのMac（OmniVoice・VoxCPM2はMPS、S2はMetal）、またはWindows 10/11とNVIDIAのGPU（OmniVoice・VoxCPM2はCUDA 12.8版のPyTorch、S2はCUDA 12.4以上で組み立てる）で動き、uvとFFmpegが要る。導入にはHugging Faceへの接続、S2の組み立てにはGit・CMake・WindowsではVisual Studio C++・MacではXcode Command Line Tools・GitHubへの接続が要る。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。

[requirement/requirement-document.md の666行目](evidence.md#S012)

> 学習者は、動画のメニューから、動画のHTMLをMP4とPowerPointの一方または両方に書き出せる。書き出しは作成キューに入り、終わると知らせる。

出典: [docs/requirement/requirement-document.md 666行目](../../requirement/requirement-document.md#L666)

[basic-design/basic-design-document.md の366行目](evidence.md#S031)

> MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を動画のフォルダに対して直接実行する案とする。

出典: [docs/basic-design/basic-design-document.md 366行目](../../basic-design/basic-design-document.md#L366)

[detailed-design/research.md の102行目](evidence.md#S057)

> - 確かめた方法：このPCのlocal-ttsのスキルの説明を読んだ。動く環境の欄の要約：Apple SiliconのMac（OmniVoice・VoxCPM2はMPS、S2はMetal）、またはWindows 10/11とNVIDIAのGPU（OmniVoice・VoxCPM2はCUDA 12.8版のPyTorch、S2はCUDA 12.4以上で組み立てる）で動き、uvとFFmpegが要る。導入にはHugging Faceへの接続、S2の組み立てにはGit・CMake・WindowsではVisual Studio C++・MacではXcode Command Line Tools・GitHubへの接続が要る。

出典: [docs/detailed-design/research.md 102行目](research.md#L102)

### 開始条件と入力

書き出す動画がreadyである。
[書き出しを頼む](interfaces.md#IF006) — 動画のIDと形式を受ける。 / 書き出しの依頼のIDを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / formats: array 必須 NULL不可, mp4・pptxの1〜2個。重複は拒否する。 / 応答: success: 待ちの依頼を作った。 (request_id: string 必須 NULL不可, UUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[motion-deck・local-ttsの命令を実行する](interfaces.md#IF023) — 命令の種類と動画のフォルダを渡す。 / 終了値と出力のファイルの場所を返す。renderは既定でout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは--outの場所のPNGである。標準出力と標準エラーはrequest_logsに残す。 / 終了値0を成功、0以外を失敗とする。起動できないときも失敗とする。 / 入力: command: string 必須 NULL不可, render・pptx・still・timeline・checkのどれか。synthは使わず、声は中核がssmlで作ったシーンごとのSSMLからlocal-ttsで作り、その後にtimelineを呼ぶ。 / folder: string 必須 NULL不可, 動画のフォルダの絶対パス。 / args: array 必須 NULL不可, 命令ごとの追加の引数。stillでは--frames（フレームの一覧）・--out・--no-contact、renderとpptxでは--out。 / 応答: succeeded: 終了値0で終わった。 (outputs: array 必須 NULL不可, できたファイルの絶対パスの一覧。) / exited_nonzero: 0以外で終わったか起動できなかった。 (exit_code: integer 必須 NULL可, 終了値。起動できないときはnull。) / killed: 取り消しで止めた。 () / 最大サイズ: 標準出力と標準エラーは1依頼あたり1MiBまでログに残し、超えた分は先頭と末尾を残す。

### 処理の流れ

1. 「書き出しを頼む」で形式（mp4・pptxの1つ以上）を受け、1つも無ければINVALID_INPUTを返す。
2. requestsにkind=export・params.formatsの待ちの依頼を追加する。
3. 処理役は形式ごとに「motion-deck・local-ttsの命令を実行する」でrenderかpptxを動画のフォルダに対して実行し、出力の場所をrequests.result_jsonに記録する。MP4を書き出したら、videos.mp4_revisionを今の内容の版にする。
4. 全形式が終わればdoneにし、PCの画面に書き出しの完了を知らせる。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[request_logs](data.md#T005) — 依頼ごとのログを持つ。 / 追記だけを行う。 / 依頼とともに消える。保管の期間は未決「品質の目標と確認方法をどう決めるか」で決める。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない

#### MP4とPowerPointに書き出す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 書き出す動画がreadyである。"]
  n1["「書き出しを頼む」で形式（mp4・pptxの1つ以上）を受け、1つも無ければINVALID_INPUTを返す。"]
  n2["requestsにkind=export・params.formatsの待ちの依頼を追加する。"]
  n3["処理役は形式ごとに「motion-deck・local-ttsの命令を実行する」でrenderかpptxを動画のフォルダに対して実行し、出力の場所をrequests.result_jsonに記…"]
  n4["全形式が終わればdoneにし、PCの画面に書き出しの完了を知らせる。"]
  n5["結果: 書き出したファイルの場所を返し、作成キューとPCの画面の知らせに示す。作成キューでは依頼のログに場所を書き、一覧に項目は足さない（人が決めた（2026-12-08、PR #214））。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

書き出したファイルの場所を返し、作成キューとPCの画面の知らせに示す。作成キューでは依頼のログに場所を書き、一覧に項目は足さない（人が決めた（2026-12-08、PR #214））。
[動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）](ui.md#UI005) — CYCLEは「自分の派生には付け替えられません」と示す。EXPIREDは「30日を過ぎたため戻せません」と示す。 STATE_CONFLICTの削除は「先に依頼を取り消してください」と示す。 / 付け替えの説明は「どの動画の、どの時刻から切り出したことにするかを選びます。」とし、ドラッグの文を出さない（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。付け替えても動画の冒頭の「どこから来たか」の場面は変わらないので、付け替えの枠に「冒頭の場面は変わりません。直すときは「手直しする」を使ってください。」と出す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。文は時刻の欄とボタンの間に置く（作業役の案、#339）。削除の確認は「派生n本も一緒に消えます。30日の間は元に戻せます。」とする（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。<br>[作成キュー](ui.md#UI008) — STATE_CONFLICTは「状態が変わりました」と示して読み直す。 / 作成中は、段階（台本・声・書き出し）と始まってからの時間と、作成のAIの最後の1行を示す（学習者が決めた）。段階は、アプリの道具の呼出しから中核が決める（声の道具なら声、書き出しの命令なら書き出し、ほかは台本）。失敗はerror_summaryを、依頼のAIとつながっていないときと上限のときはその旨と戻る時刻を示す。各依頼にClaude CodeかCodexかを示す。

### 異常・競合・中断

命令が0以外で終わったら、標準出力と標準エラーをログに残してfailedにする。片方の形式だけ成功した場合も依頼は失敗とし、できたファイルは残してログに場所を書く。MP4の書き出しを取り消したときと失敗したときは、書き出し中の一時のファイルだけを消し、前に書き出したMP4は残す（人が決めた（2026-12-08、PR #214））。MP4を書き出した後に、videos.mp4_revisionを記録に書けないときは依頼を失敗とし、残りの形式は書き出さず、書き出せたファイルの場所をログに書く（人が決めた（2026-12-08、PR #217））。
[作成中の依頼の実行中に、PCアプリかOSが止まった](recovery.md#RC001) — 起動の回復処理で、処理役を始める前に、runningの依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にし、ログに「PCアプリが止まったため中断した」と書き、実行枠を空ける。 / 作成キューに失敗と理由を示す。スマホから頼んだ依頼は、取り次ぎ役とつながった後に失敗を知らせる。
なし

### 確認方法

[readyの動画がある](verification.md#C014) — readyの動画がある。 / 形式を選ばずに書き出し、次にMP4とPowerPointを選んで書き出す。 / 1回目はINVALID_INPUT。2回目は依頼がdoneになり、result_jsonに2つのファイルの場所があり、mp4_revisionが今の内容の版になる。

<a id="F008"></a>
## 作成のAI（Claude CodeとCodex）とのつながりを保ち示す

### 目的と根拠

作成の依頼を処理できる状態かを学習者が判断できるようにする。
[requirement/requirement-document.md の804行目](evidence.md#S019) — PCアプリは、このPCのClaude CodeとAgent Client Protocolでつながっているかを画面に示す。動画はこのPCの資源で作る。<br>[basic-design/basic-design-document.md の293行目](evidence.md#S029) — Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。<br>[detailed-design/research.md の21行目](evidence.md#S055) — - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。<br>[detailed-design/research.md の10行目](evidence.md#S056) — - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。<br>[detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。

[requirement/requirement-document.md の804行目](evidence.md#S019)

> PCアプリは、このPCのClaude CodeとAgent Client Protocolでつながっているかを画面に示す。動画はこのPCの資源で作る。

出典: [docs/requirement/requirement-document.md 804行目](../../requirement/requirement-document.md#L804)

[basic-design/basic-design-document.md の293行目](evidence.md#S029)

> Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。

出典: [docs/basic-design/basic-design-document.md 293行目](../../basic-design/basic-design-document.md#L293)

[detailed-design/research.md の21行目](evidence.md#S055)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。

出典: [docs/detailed-design/research.md 21行目](research.md#L21)

[detailed-design/research.md の10行目](evidence.md#S056)

> - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。

出典: [docs/detailed-design/research.md 10行目](research.md#L10)

[detailed-design/research.md の11行目](evidence.md#S059)

> - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。

出典: [docs/detailed-design/research.md 11行目](research.md#L11)

### 開始条件と入力

PCアプリが起動した。
[作成のAIのセッションで指示文を送る](interfaces.md#IF020) — 依頼ごとにsession/newで作業の場所と、Claude Codeでは_meta.claudeCode.options.settingSources=[]と、mcpServersにアプリの道具のstdioのサーバー（「作成のAIにアプリの道具を提供する」、名前はlearning-tree）を渡し、session/set_modeでモードを決めてから（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）、session/promptで指示文を送る。進み具合はsession/updateの知らせで受ける。Claude Codeの部品は環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで、Codexの部品は環境変数CODEX_HOME・HOME・CODEX_CONFIGで、学習者の設定から分けて起動する（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。項目の名前はACPのv1の仕様に従う（cwdは絶対パス、promptはtextの内容の配列）。 依頼のmodelがNULLでなければ、session/set_modeの後、session/promptの前に、session/newの答えのconfigOptionsからモデルの項目を探し（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）、session/set_config_option（configIdはその項目のid、valueは依頼のmodel）で変える。modelがNULLなら送らない。 / session/promptの答えのstopReasonと、出力先のフォルダの確認の結果で完了か失敗かを決める。 / 接続の切断、JSON-RPCのエラー、stopReasonがend_turn以外、出力先のフォルダの不足を失敗とする。-32000（Authentication required）が返ったら依頼を失敗にし、そのAIの接続をログインが要るとしてdisconnectedにする（「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）。許可の要求を断った後は、session/cancelを送って止め、stopReasonがcancelledで返っても取り消しではなく失敗とする（Codexは断った後のターンをcancelledで終える。#8の試し）。依頼のmodelがNULLでなく、モデルの項目が無いか、session/set_config_optionがエラーを返したか、答えのconfigOptionsのその項目のcurrentValueが依頼のmodelと違うときは、指示文を送らずに失敗とし、error_summaryを「選んだモデルが使えません」にする。黙って別のモデルで作らない（人が決めた（2026-12-07、issue #95））。終了値は子のプロセスの終了で、0以外は接続の切断として扱う。 / 入力: cwd: string 必須 NULL不可, 作業の場所の絶対パス。作成はプロジェクトのフォルダ、指示での手直しは直す動画のフォルダ。 / prompt: array 必須 NULL不可, text型の内容の1件。指示文の写しと、出力先のフォルダを書いた決まった文をつなげたもの。 / 応答: completed: stopReasonがend_turnで、出力先のフォルダにmotion-deckの動画がそろった。 (stop_reason: string 必須 NULL不可, end_turn固定。; duration_ms: integer 必須 NULL不可, 「motion-deck・local-ttsの命令を実行する」で読んだ長さ。1以上。; title: string 任意 NULL可, デッキのscript.jsonのtitle。派生の作成で、学習者が題を変えていなければvideos.titleにする（「用語と時刻から派生の作成を頼む」）。無ければnull。) / failed: 失敗した。 (reason: string 必須 NULL不可, disconnected・stop_reason（max_tokens・max_turn_requests・refusal）・missing_output・rpc_error・model_unavailableのどれか。model_unavailableは、選んだモデルに変えられなかった（人が決めた（2026-12-07、PR #196））。; detail: string 必須 NULL不可, ログに残す本文。) / cancelled: 取り消しによって止まった。 (stop_reason: string 必須 NULL不可, cancelled固定。) / usage_limited: 作成のAIが利用の上限に当たった（答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。依頼は遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻す。U033 が決まるまでの暫定の見分け方：session/prompt がJSON-RPCのエラーを返したか、stopReasonがend_turn以外で返ったときだけ見る。JSON-RPCのエラーはmessage・data（JSONの文字列なら中身）・作成のAIの最後の行の、end_turn以外は最後の行の、どれかの行全体（前後の空白を除く）が「Claude AI usage limit reached\|<10けたのUNIX秒>」のときだけ上限とする。end_turnで返った答えは、最後の行にかかわらず上限としない。ほかはfailed（rpc_errorかstop_reason）。U033 は開いたままにする。 (reset_at: integer 必須 NULL可, 上限が戻るUTCミリ秒。暫定の見分け方では、行のUNIX秒に1000を掛けた値。答えから読めなければnullで、1時間後に試す。今より後でなければ、1時間後に試す。) / 最大サイズ: 1通の上限は仕様に無い。指示文は4000文字以下とする（文字数の上限）。<br>[中核から画面への知らせ](interfaces.md#IF019) — eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。 connection_changedを受けたら、作成のAIのモデルの一覧（op=agent_models）も読み直す（人が決めた（2026-12-07、PR #196））。 / 受け取りの確認は無い。 / 非該当（片方向）。関数の呼出しであり、終了値は非該当である。 / 入力: event: string 必須 NULL不可, queue_changed・map_changed・connection_changed・publication_changed・notice・device_paired・device_unpaired のどれか（6つ目のdevice_pairedは人が決めた（2026-12-09、PR #254 の質問で答えた）。7つ目のdevice_unpairedは人が決めた（2026-12-12、#261 の質問で答えた））。 / data: object 必須 NULL不可, project_id・request_id・video_id・agent・state・message・device_id・nameのうち、その知らせに要るものだけ。device_idとnameはdevice_pairedのときだけ入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。device_unpairedにはdevice_idだけを入れる（人が決めた（2026-12-12、#261 の質問で答えた））。agentはconnection_changedのときのclaude_codeかcodex。取り次ぎ役とのつながりの変化もconnection_changedで知らせ、agentを入れずにstateだけを入れる（人が決めた（2026-12-09、PR #244 の質問で答えた））。 / 応答: delivered: 画面へ送った。受け取りの確認は無い。 () / 最大サイズ: 1通は64KiB以下とし、dataには対象のIDだけを入れる。device_pairedだけは、開いている窓に名前を示すため、IDに加えてスマホの名前（name、1〜40文字）を入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。

### 処理の流れ

1. 起動時と設定の「接続し直す」（AIごとに押す）で、Claude CodeとCodexのそれぞれのAgent Client Protocolの接続の部品を子のプロセスとして起動し、初めのやり取りをして遷移「disconnected → connecting（つなぎ始める）」でconnectingにする。2つの接続は別々に状態「PCアプリから外へのつながりの状態」の状態を持つ。
2. 初めのやり取りと認証が成功したら遷移「connecting → connected（初めのやり取りが成功した）」でconnectedにし、失敗したら遷移「connecting → disconnected（初めのやり取りが失敗した）」でdisconnectedにする。 connectedにした後に一度、使い捨てのセッション（session/new）を開いて作成のAIのモデルの一覧を読み、接続と一緒に持つ（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。読み終えたらconnection_changedをもう一度知らせる。session/newが失敗したか15秒で答えないか、モデルの項目が無ければ、一覧を空にしてログに理由を残し、接続はconnectedのままにする（人が決めた（2026-12-07、PR #196））。disconnectedにしたら一覧を空にする。
3. 子のプロセスが終わったか、やり取りが途切れたら遷移「connected → disconnected（接続が切れた）」でdisconnectedにする。作成中の依頼があれば失敗にする。
4. 状態が変わるたびに「中核から画面への知らせ」でconnection_changedを画面へ知らせ、左のメニューの下と設定に、AIごとに示す。つながっていないAIには、そのAIで待っている本数も示す。
5. 初めのやり取りの後、Claude CodeもCodexも、_auth/status_updateの知らせのkindがnone（Not logged in）なら、ログインが要るとして遷移「connecting → disconnected（初めのやり取りが失敗した）」でdisconnectedにし、理由を示す（#8の試し、2026-11-29。どちらの部品もinitializeの後に最初の知らせを送る）。15秒待っても知らせが届かなければ、部品がログインを確かめられないとして、connectedにする。子のプロセスが終わったら5秒後につなぎ直し、続けて失敗したら間隔を2倍にして60秒までにする（追加の提案）。
なし
[PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている

#### 作成のAI（Claude CodeとCodex）とのつながりを保ち示す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリが起動した。"]
  n1["起動時と設定の「接続し直す」で、Claude CodeとCodexのそれぞれのAgent Client Protocolの接続の部品を子のプロセスとして起動し、初めのやり取りをして遷移「dis…"]
  n2["初めのやり取りと認証が成功したら遷移「connecting → connected（初めのやり取りが成功した）」でconnectedにし、失敗したら遷移「connecting → discon…"]
  n3["子のプロセスが終わったか、やり取りが途切れたら遷移「connected → disconnected（接続が切れた）」でdisconnectedにする。作成中の依頼があれば失敗にする。"]
  n4["状態が変わるたびに「中核から画面への知らせ」でconnection_changedを画面へ知らせ、左のメニューの下と設定に、AIごとに示す。つながっていないAIには、そのAIで待っている本数も…"]
  n5["初めのやり取りの後、Claude CodeもCodexも、_auth/status_updateの知らせのkindがnone（Not logged in）なら、ログインが要るとして…"]
  n6["結果: 画面の左のメニューの下に、つながっている・つないでいる・つながっていないを文字で示す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

画面の左のメニューの下に、つながっている・つないでいる・つながっていないを文字で示す。
[PCアプリの全体の枠と左のメニュー](ui.md#UI001) — 非該当。 / 接続の表示は状態「PCアプリから外へのつながりの状態」の状態をつながっている・つないでいる・つながっていないの文字で出し、つながっていないときは待っている本数も出す。<br>[設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）](ui.md#UI010) — 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 / コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。

### 異常・競合・中断

接続の部品が見つからない、起動できない、認証できないときは、理由を設定の画面に示す。nodeは、起動のたびに学習者のシェルを対話のログインシェルで起こし（`$SHELL -ilc`。$SHELLが空なら/bin/zsh）、`command -v node` の答えと `$PATH` を印の行（`__LT_NODE__<場所>__LT_END__`・`__LT_PATH__<PATH>__LT_END__`）で囲んで出させて、nodeの絶対パスとシェルのPATHを得る。GUIから起動したアプリのPATH（/usr/bin:/bin:/usr/sbin:/sbin）ではnodeが見つからないため（#8の試し）。nvmなどはPATHを~/.zshrcに書くので、対話のシェルにして~/.zshrcも読ませ、初期化が出す文字は印の外として捨てる（#27で学習者が決めた）。シェルの答えは15秒で打ち切り、打ち切るときと終了のときはシェルを新しいセッションで起こしたプロセスグループごと止める。初期化が後ろに残したものが出力を閉じなくても、3秒で待つのをやめ、答えを読んだ後にもシェルのプロセスグループを止めて、残したものを残さない。npmは見つけたnodeと同じ場所のものを直に起動し（asdf・mise・Voltaではnpmが台本や実行ファイルのため）、npmと接続の部品には、シェルから得たPATHを渡す（asdfのshimはasdfの本体をPATHで探すので、GUIのPATHでは動かない。#27の見直し）。npm ciは20分で打ち切り、同じようにグループごと止める。見つからなければdisconnectedにし、nodeが見つからないことを接続の表示に示す。nodeが見つからない・部品を取り込めない・ログインが要るときは、学習者が直すまで自動ではつなぎ直さない。
[作成中に、依頼のagentのAIとの接続が切れた](recovery.md#RC004) — 接続の切断を受けたら、作成中の依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にし、ログに切れたことを残し、遷移「connected → disconnected（接続が切れた）」でdisconnectedにする。 / 左のメニューの下と作成キューに、つながっていないことと失敗を示す。
なし

### 確認方法

[Claude Codeとつながっていない](verification.md#C006) — Claude Codeとつながっていない。待ちの先頭が元の動画の作成、2番目が書き出しである。 / 処理役を起こす。 / 書き出しがrunningになり、元の動画の作成はwaitingのまま残る。つながると遷移「connecting → connected（初めのやり取りが成功した）」の後に元の動画の作成を取り出す。<br>[PCアプリを起動する](verification.md#C036) — PCアプリを起動する。 / Claude CodeとCodexの接続の部品をそれぞれ止め、「接続し直す」を押す。 / 表示がつないでいる、つながっている、つながっていない、つないでいる、つながっているの順に変わり、止めたときの作成中は失敗になる。<br>[Codexで作成中の依頼が、許した長い命令を実行している](verification.md#C045) — Codexで作成中の依頼が、許した長い命令（書き出しなど）を実行している。 / その依頼を取り消す。 / 10秒以内に依頼がcanceledになる。命令の子のプロセスは残らず、Codexの接続はconnectingを経てconnectedに戻る。Claude Codeで同じことをしても、接続はつなぎ直さない。

<a id="F010"></a>
## 動画を再生し再生した範囲を記録する

### 目的と根拠

動画を見ながら用語に気付き、帯の上でどこまで見たかを分かるようにする。
[requirement/requirement-document.md の488行目](evidence.md#S003) — 学習者は、PCアプリでHTMLの動画を再生できる。マップの帯や切り出し点を選ぶと、その時刻から再生できる。<br>[basic-design/basic-design-document.md の482行目](evidence.md#S033) — PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちらも、帯や切り出し点を選んだ時刻へ移し、再生している位置を読み取って、帯の再生した部分の色とマップの再生位置の印を更新する案とする。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の488行目](evidence.md#S003)

> 学習者は、PCアプリでHTMLの動画を再生できる。マップの帯や切り出し点を選ぶと、その時刻から再生できる。

出典: [docs/requirement/requirement-document.md 488行目](../../requirement/requirement-document.md#L488)

[basic-design/basic-design-document.md の482行目](evidence.md#S033)

> PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちらも、帯や切り出し点を選んだ時刻へ移し、再生している位置を読み取って、帯の再生した部分の色とマップの再生位置の印を更新する案とする。

出典: [docs/basic-design/basic-design-document.md 482行目](../../basic-design/basic-design-document.md#L482)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

### 開始条件と入力

動画がreadyである。PCアプリの画面「ツリー（帯のマップと再生の枠）」かスマホアプリ「スマホアプリ プロジェクトと動画」か公開ページ公開の設計の「公開ページ（トップ・合言葉・動画とマップ）」で動画を選んだ。
[表示の記録を保存する（再生した範囲・折りたたみ）](interfaces.md#IF018) — op=watchedは再生した範囲を、op=collapse・expand・collapse_allは折りたたみを保存する。 / 保存したことを返す。 / INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, watched・collapse・expand・collapse_allのどれか。 / project_id: string 必須 NULL不可, UUID。 / video_id: string 任意 NULL不可, op=collapse_all以外では必須。 / start_ms: integer 任意 NULL不可, op=watchedでは必須。0以上でend_ms未満。 / end_ms: integer 任意 NULL不可, op=watchedでは必須。duration_ms以下。 / 応答: success: 保存した。 () / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. PCアプリは、その動画のcurrentのyoutube_uploadsがprivacy=unlistedで内容の版が今の版と等しければ埋め込みの再生の枠を、そうでなければ動画のHTMLを開く（判断「動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…」）。
2. スマホアプリと公開ページは埋め込みだけを使う。スマホアプリで埋め込めない動画は「PCで公開すると見られます」と示し（公開中か反映中のプロジェクトで、手直しした動画と最後の反映の後にできた動画は「PCで反映すると見られます」。人が決めた（2026-12-12、#306 の質問で答えた））、派生を頼む操作と手直しは出す。
3. 帯か切り出し点を選ぶと、その時刻へ移して再生する。再生中は0.5秒ごとに位置を読み、帯の再生した部分と再生位置の印を更新する。
4. PCアプリは、再生した範囲を5秒ごとと一時停止・移動・閉じるときに「表示の記録を保存する（再生した範囲・折りたたみ）」で送り、中核は重なりと隣り合う範囲を1つにまとめて保存する。スマホアプリと公開ページの再生した範囲は保存しない。PCの画面は、前に届いた位置から1.5秒までの進み（0.5秒ごとの位置が2回抜けても）を続けて見たとみなし、それより飛んだか戻ったら移動として前の範囲を閉じる。再生の枠から届いた位置は、0以上で動画の長さ以下の有限の数だけを使って整数のミリ秒に丸め、動画の長さを超える位置は丸めずに捨てる（人が決めた（2026-12-07、PR #193））。
5. HTMLの動画は、sandbox="allow-scripts"のiframeで別のオリジンにして開き、中核が差し込む台本（motion-bridge.js）にpostMessageで頼んでwindow.__motionPlayerのseekとframeで操作する（motion:startで時刻から再生、motion:toggleで一時停止と再生、台本はmotion:positionで位置を送る）。YouTubeはseekToとgetCurrentTimeで操作する。PCアプリのYouTubeの位置は、中核が127.0.0.1で配る埋め込みのページからpostMessageで受ける（判断「動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…」）。同じオリジンのiframeで__motionPlayerを直に操作する試作とYouTubeの埋め込みはmacOSで確かめた。sandboxとpostMessageの作りは、macOSのWKWebViewでは小さな確かめ用のアプリで受け口の守りと本物の動画の読み込みを確かめただけで、アプリの画面ではまだ確かめていない。WindowsとiPhoneは未決「Windowsの画面とAndroidのアプリの画面とiPhone…」で確かめる。
6. 次は人が決めた（2026-12-09、PR #246 の質問で答えた）。埋め込みの再生の枠は、中核が127.0.0.1の受け口の/embed/<YouTubeの動画のID>で配るページ（台本youtube-bridge.js）をiframeで開き、sandboxはallow-scripts allow-same-origin allow-presentation allow-popupsにする（ページは画面と別のオリジンなので、allow-same-originを付けても画面には触れない。画面全体の移動は許さない）。台本は、HTMLの動画と同じmotion:hello・motion:ready・motion:failed・motion:positionを送り、motion:start・motion:toggleを受ける。IFrame Player APIの台本を読めないときと、YouTubeのonErrorではmotion:failedを送り、画面は「YouTube に上げた動画です。ネットにつながっているか確かめてから、もう一度選んでください。」と補足する。ページの見出しはReferrer-Policy: strict-origin-when-cross-origin・Cache-Control: no-store・X-Content-Type-Options: nosniffとし、CSPはdefault-src 'none'、script-srcは書き込んだ台本のハッシュとhttps://www.youtube.com・https://s.ytimg.com、style-srcは書き込んだ<style>のハッシュ、frame-srcはhttps://www.youtube.com・https://www.youtube-nocookie.com、frame-ancestorsはwails://localhost・http://wails.localhostと、開発の画面（wails3 devはポートを付ける）のためのwails://localhost:*・http://wails.localhost:*（server モード（-tags server）で作ったときだけ、画面を配るhttp://localhost:*・http://127.0.0.1:*も足す。#330）、base-uriとform-actionは'none'にする（sandboxの指示は入れない）。IFrame Player APIの台本は、inlineの処理を使わずに書き込んだ台本が読み込む。sandboxとCSPでmacOSのWKWebViewの中のYouTubeが動くかは確かめていない。一覧の動画はembedUrl（埋め込まないときはnull）を持つ。上げ終えてembedUrlだけが変わったときは、開いている再生の枠を開き直さない。
[watched_ranges](data.md#T012) — PCアプリで再生した範囲を持つ。 / 「表示の記録を保存する（再生した範囲・折りたたみ）」のたびに、重なる行を消してまとめた1行を加える処理を1つのトランザクションで行う。 / 動画とともに消える。手直しで長さが変わったら、その動画の行を全て消す。
なし

#### 動画を再生し再生した範囲を記録する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 動画がreadyである。PCアプリの画面「ツリー（帯のマップと再生の枠）」かスマホアプリ「スマホアプリ プロジェクトと動画」か公開ページ公開の設計の「公開ページ（トップ・合言葉・動画と…"]
  n1["PCアプリは、その動画のcurrentのyoutube_uploadsがprivacy=unlistedで内容の版が今の版と等しければ埋め込みの再生の枠を、そうでなければ動画のHTMLを開く（…"]
  n2["スマホアプリと公開ページは埋め込みだけを使う。スマホアプリで埋め込めない動画は「PCで公開すると見られます」と示し（公開中か反映中のプロジェクトで、手直しした動画と最後の反映の後にできた動画は「PCで反映すると見られます」。人が決めた（2026-12-12、#306 の質問で答えた））、派生を頼む操作と手直しは出す。"]
  n3["帯か切り出し点を選ぶと、その時刻へ移して再生する。再生中は0.5秒ごとに位置を読み、帯の再生した部分と再生位置の印を更新する。"]
  n4["PCアプリは、再生した範囲を5秒ごとと一時停止・移動・閉じるときに「表示の記録を保存する（再生した範囲・折りたたみ）」で送り、中核は重なりと隣り合う範囲を1つにまとめて保存する。スマホアプリと…"]
  n5["HTMLの動画は、sandboxのiframeで別のオリジンにして開き、中核が差し込む台本にpostMessageで頼んで操作する。YouTubeはseekToとgetCurrentTimeで操作する…"]
  n6["結果: 帯の再生した部分の色が再生に合わせて伸び、次に開いたときも残る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

帯の再生した部分の色が再生に合わせて伸び、次に開いたときも残る。
[ツリー（帯のマップと再生の枠）](ui.md#UI003) — 非該当。 / 色は役割の名前で塗る（「帯のマップを示し、枝を折りたたむ」）。作成中の帯は灰色の点線に「作成中」の文字を付け、失敗した作成の帯には「失敗」を付ける。needs_cut_checkの帯に「切り出し点を確かめてください」を付ける。<br>[スマホアプリ プロジェクトと動画](ui.md#UI011) — 非該当。 / 埋め込めない動画は「PCで公開すると見られます」と示す。PCとつながっていないときは送れないことと設定からつなぐ方法を示す。

### 異常・競合・中断

再生の枠を読み込めないときは、理由を再生の枠の場所に文字で示す。範囲の保存に失敗しても再生は続け、次の送信でまとめて送り直す。アプリの窓ごと閉じたときは送らないので、最後の5秒ぶんまでの範囲は残らないことがある（人が決めた（2026-12-07、PR #193））。
なし
[Windowsの画面とAndroidのアプリの画面とiPhone…](evidence.md#U026) — 【試作】Windowsの画面（wails.localhost、WebView2）とAndroidのアプリの画面（https://wails.localhost、WebView）とiPhoneのアプリで、YouTubeの限定公開の動画を埋め込んで再生し、seekToとgetCurrentTimeで操作できるか。macOSで確かめた方法（中核が127.0.0.1で配る埋め込みのページを画面のiframeで開き、位置をpostMessageで送る）が使えない端末では、別の方法を確かめる。 / AndroidとWindowsの埋め込みの方法が決まる。iPhoneは確かめていないと記録に残る。 / 検証: AndroidとWindowsのPCで試作の画面を作り、限定公開の動画で試す。macOSは試作で確かめた。iPhoneは試さない（学習者の決定。根拠「detailed-design-ops/research.md の27行目」）。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsは確かめないまま、Androidだけを確かめる。

### 確認方法

[YouTubeに今の版が限定公開で上がった動画と、上げていない動…](verification.md#C031) — YouTubeに今の版が限定公開で上がった動画と、上げていない動画がある。 / PCアプリで両方の切り出し点を選び、再生して止め、開き直す。 / 前者は埋め込み、後者はHTMLで開き、どちらも切り出し点の時刻から始まる。再生した範囲が帯に残る。スマホでは後者に「PCで公開すると見られます」と出る。公開中のプロジェクトで前者を手直しした後と、最後の反映の後にできた動画は、反映が済むまでスマホに「PCで反映すると見られます」と出る（人が決めた（2026-12-12、#306 の質問で答えた））。

<a id="F011"></a>
## 帯のマップを示し、枝を折りたたむ

### 目的と根拠

派生が元の動画のどこから生まれたかを見た目で分かるようにする。
[requirement/requirement-document.md の526行目](evidence.md#S005) — マップは、1本の動画を始まりから終わりまでの帯で表し、切り出した時刻から派生の帯へ枝を出す。帯の上には、動画の始まりの画面と切り出し点の画面を重ねて表示する。<br>[requirement/requirement-document.md の547行目](evidence.md#S006) — 学習者は、マップの枝ごとに、派生の帯を折りたたんで隠し、また開いて表示できる。<br>[basic-design/basic-design-document.md の500行目](evidence.md#S034) — マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し点の時刻と選んでいる用語の印、灰色の点線は作成中の帯を表す。選んでいる用語の印と切り出し点に黒は使わない。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。<br>[detailed-design/research.md の10行目](evidence.md#S056) — - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。<br>[detailed-design/research.md の23行目](evidence.md#S058) — - 利用者の決定（2026-11-15の会話、選択式の回答）：追加の提案と起動の試験（2回目の質問）。追加の提案のうち、スマホアプリの画像はPCから受け取る、合言葉の間違いは見る人の住所ごとに数える、作業フォルダを変えても既存のプロジェクトは動かさない、画面での手直しの保存をスマホから受けるかは既定のAIの接続で判定する、の4つをそのまま採用する。接続の部品を起動する試験は、試作の段階まで行わない。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の526行目](evidence.md#S005)

> マップは、1本の動画を始まりから終わりまでの帯で表し、切り出した時刻から派生の帯へ枝を出す。帯の上には、動画の始まりの画面と切り出し点の画面を重ねて表示する。

出典: [docs/requirement/requirement-document.md 526行目](../../requirement/requirement-document.md#L526)

[requirement/requirement-document.md の547行目](evidence.md#S006)

> 学習者は、マップの枝ごとに、派生の帯を折りたたんで隠し、また開いて表示できる。

出典: [docs/requirement/requirement-document.md 547行目](../../requirement/requirement-document.md#L547)

[basic-design/basic-design-document.md の500行目](evidence.md#S034)

> マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し点の時刻と選んでいる用語の印、灰色の点線は作成中の帯を表す。選んでいる用語の印と切り出し点に黒は使わない。

出典: [docs/basic-design/basic-design-document.md 500行目](../../basic-design/basic-design-document.md#L500)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](research.md#L18)

[detailed-design/research.md の10行目](evidence.md#S056)

> - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。

出典: [docs/detailed-design/research.md 10行目](research.md#L10)

[detailed-design/research.md の23行目](evidence.md#S058)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：追加の提案と起動の試験（2回目の質問）。追加の提案のうち、スマホアプリの画像はPCから受け取る、合言葉の間違いは見る人の住所ごとに数える、作業フォルダを変えても既存のプロジェクトは動かさない、画面での手直しの保存をスマホから受けるかは既定のAIの接続で判定する、の4つをそのまま採用する。接続の部品を起動する試験は、試作の段階まで行わない。

出典: [docs/detailed-design/research.md 23行目](research.md#L23)

### 開始条件と入力

プロジェクトのマップ（「ツリー（帯のマップと再生の枠）」）を開いた。
[記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。<br>[表示の記録を保存する（再生した範囲・折りたたみ）](interfaces.md#IF018) — op=watchedは再生した範囲を、op=collapse・expand・collapse_allは折りたたみを保存する。 / 保存したことを返す。 / INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, watched・collapse・expand・collapse_allのどれか。 / project_id: string 必須 NULL不可, UUID。 / video_id: string 任意 NULL不可, op=collapse_all以外では必須。 / start_ms: integer 任意 NULL不可, op=watchedでは必須。0以上でend_ms未満。 / end_ms: integer 任意 NULL不可, op=watchedでは必須。duration_ms以下。 / 応答: success: 保存した。 () / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で、削除されていない動画の親子・切り出し点・長さ・用語・再生した範囲・折りたたみ・画面の画像の場所をまとめて取る。
2. 元の動画から深さ優先でたどって並べ、深い階層ほど帯を細くする。帯の横の長さは画面の都合で決め、派生が無くてもある程度の長さを出し、再生と切り出し点の時刻はその帯の上に秒の割合で当てはめる（人が決めた（2026-12-14、会話で答えた））。始まりの画面は切り出し点の画面より大きく出す。
3. 色は役割の名前で塗る。まだ再生していない帯は薄い青、再生した部分と再生中の帯の枠はブランドの青、再生位置の印と選んでいる切り出し点の縁は濃い青、切り出し点の時刻と選んでいる用語の印はリンクの青、作成中の帯は灰色の点線とし、黒を使わない。
4. 枝は1本ずつ折りたたむ。閉じると、その枝の先の派生とそこから先の派生を隠し、隠れた本数を示す。「表示の記録を保存する（再生した範囲・折りたたみ）」のop=collapseで、枝の先の派生をcollapsed_branchesのvideo_idに保存する（人が決めた（2026-12-08、PR #213））。「すべて閉じる」（op=collapse_all）は元の動画から出る枝を全て一度に閉じ、派生の派生の枝の開き閉じは消さずに残す。そのため元の枝を開くと、前に開き閉じした形で出る（人が決めた（2026-12-08、PR #213））。
5. 帯に重ねる画面の画像は、motion-deckのstill --framesで始まり（0フレーム）と切り出し点のフレームのPNGを作る（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。公開ページには、公開・反映のときにPCが幅480ピクセルのJPEG（204800バイト以下）にして公開の設計の「公開の情報を置く・消す」のPUT_IMAGEで取り次ぎ役に置き、公開の設計の「公開ページの画像を取る」で取る（公開の設計の表relay_public_images）。スマホアプリには画像を出さない（スマホの画面に画像を出す所が無いので、「スマホの操作を取り次ぐ」のop=get_imageを外した。人が決めた（2026-12-12、#308 の質問で答えた））。撮る時期と置き場所は次のとおりとする（人が決めた（2026-12-08、PR #221 の質問で答えた））。作成の処理役が元の動画か派生を完了にした直後（確定と知らせの後）に、画面の画像の処理役へ撮るよう頼む。処理役は作成キューの外で、撮るデッキごとに1回still --framesを動かし、幅480ピクセルのJPEG（204800バイト以下）にして、画像を持つ動画のフォルダのout/stills/に置く。名前は始まりがstart-<内容の版>.jpg、切り出し点はcut-<切り出し元のID>-<切り出し元の内容の版>-<切り出し点のミリ秒>.jpgで、切り出し点の画像は派生のフォルダに置く。置いた後に同じ種類の古い画像を消す。切り出し点が切り出し元の長さを超えるときは、切り出し元の終わりの画面を撮る。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[watched_ranges](data.md#T012) — PCアプリで再生した範囲を持つ。 / 「表示の記録を保存する（再生した範囲・折りたたみ）」のたびに、重なる行を消してまとめた1行を加える処理を1つのトランザクションで行う。 / 動画とともに消える。手直しで長さが変わったら、その動画の行を全て消す。<br>[collapsed_branches](data.md#T013) — 折りたたんでいる枝を持つ。 / 1行の追加か削除で行う。 / 動画とともに消える。
なし

#### 帯のマップを示し、枝を折りたたむ

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: プロジェクトのマップ（「ツリー（帯のマップと再生の枠）」）を開いた。"]
  n1["「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で、削除されていない動画の親子・切り出し点・長さ・用語・再生した範囲・折りたたみ・画面の画像の場所をまとめて取る。"]
  n2["元の動画から深さ優先でたどって並べ、深い階層ほど帯を細くする。帯の横の長さは画面の都合で決め、派生が無くてもある程度の長さを出し、再生と切り出し点の時刻はその帯の上に秒の割合で当てはめる（人が決めた（2026-12-14、会話で答えた））。始まりの画面は切り出し点の画面より大きく出す。"]
  n3["色は役割の名前で塗る。まだ再生していない帯は薄い青、再生した部分と再生中の帯の枠はブランドの青、再生位置の印と選んでいる切り出し点の縁は濃い青、切り出し点の時刻と選んでいる用語の印はリンクの青…"]
  n4["枝は1本ずつ折りたたむ。閉じると、その枝の先の派生とそこから先の派生を隠し、隠れた本数を示す。「表示の記録を保存する（再生した範囲・折りたたみ）」のop=collapseで、枝の先の派生をco…"]
  n5["帯に重ねる画面の画像は、motion-deckのstill --framesで始まり（0フレーム）と切り出し点のフレームのPNGを作る（判断「書き出しと声の作り直しは、作成のAIを通さず、mo…"]
  n6["結果: マップに帯と枝が出て、折りたたみの状態は次に開いたときも残る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

マップに帯と枝が出て、折りたたみの状態は次に開いたときも残る。
[ツリー（帯のマップと再生の枠）](ui.md#UI003) — 非該当。 / 色は役割の名前で塗る（「帯のマップを示し、枝を折りたたむ」）。作成中の帯は灰色の点線に「作成中」の文字を付け、失敗した作成の帯には「失敗」を付ける。needs_cut_checkの帯に「切り出し点を確かめてください」を付ける。

### 異常・競合・中断

画像がまだ無い帯は、画像の場所に動画の題を文字で出す（切り出し点は用語を出す）。長さが分からない動画（作成中）は既定の幅の点線で出す。<br>次の3つは人が決めた（2026-12-08、PR #221 の質問で答えた）。付け替え（「切り出し元を付け替える」）と手直しで切り出し元・時刻・内容の版が変わると画像の名前が変わるので、古い画像は使わずに題を出し、次にマップを読んだときに足りない画像として撮り直す（付け替えと手直しの処理は画像を知らなくてよい）。撮るのに失敗したときは、動画は完了のままにし、学習者に知らせず画像の場所に題を出す。失敗した画像はアプリを開いている間は撮り直さず（読むたびにブラウザを起動しないため）、次に起動してからマップを読んだときにもう一度撮る。この機能より前に完了した動画（画像が無い）は、マップを読んだときに足りない画像として撮る。
なし
なし

### 確認方法

[3階層の派生と、作成中の帯と、折りたたんだ枝があるマップを明と暗…](verification.md#C032) — 3階層の派生と、作成中の帯と、折りたたんだ枝があるマップを明と暗で開く。 / 画面を見て、色の名前ごとの値を調べる。 / 帯の長さが下限より長い動画で動画の長さに比例し、短い動画も下限の長さで出て、深いほど細い。各役割の色が明暗で同じ名前を使い、選んだ用語と切り出し点に黒が使われていない。隠れた本数が出る。

<a id="F012"></a>
## 切り出し元を付け替える

### 目的と根拠

派生をどの動画のどの時刻から生まれたことにするかを後から直す。
[requirement/requirement-document.md の566行目](evidence.md#S007) — 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&ドロップでは付け替えない。<br>[basic-design/basic-design-document.md の627行目](evidence.md#S038) — 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の566行目](evidence.md#S007)

> 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&ドロップでは付け替えない。

出典: [docs/requirement/requirement-document.md 566行目](../../requirement/requirement-document.md#L566)

[basic-design/basic-design-document.md の627行目](evidence.md#S038)

> 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。

出典: [docs/basic-design/basic-design-document.md 627行目](../../basic-design/basic-design-document.md#L627)

### 開始条件と入力

付け替える動画が派生（親がある）でreadyである。動画のメニューから開いた。
[切り出し元を付け替える](interfaces.md#IF007) — 派生の新しい切り出し元と時刻を受ける。 / 新しい親と時刻とrevisionを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、CYCLE、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。親を持つ動画。 / new_parent_video_id: string 必須 NULL不可, UUID。 / new_cut_time_ms: integer 必須 NULL不可, 0以上で新しい親のduration_ms未満。 / expected_revision: integer 必須 NULL不可, 0以上。 / 応答: success: 付け替えた。 (revision: integer 必須 NULL不可, 更新後のrevision。) / cycle: 新しい親が自分か自分の子孫である。 (code: string 必須 NULL不可, CYCLE固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 「切り出し元を付け替える」で新しい切り出し元と時刻とrevisionを受ける。
2. 書込みのトランザクションを始め（SQLiteのBEGIN IMMEDIATE）、新しい切り出し元が同じプロジェクトのreadyで、自分自身でないかを確かめる。
3. 新しい切り出し元から親をたどり、自分に行き着いたら循環としてCYCLEで断る。たどる回数はプロジェクトの動画の本数を上限にする。
4. 時刻が0以上で新しい切り出し元の長さ未満かを確かめ、parent_video_id・cut_time_ms・revisionを更新して確定する。needs_cut_checkは0に戻す。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。
[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 切り出し元を付け替える

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 付け替える動画が派生（親がある）でreadyである。動画のメニューから開いた。"]
  n1["「切り出し元を付け替える」で新しい切り出し元と時刻とrevisionを受ける。"]
  n2["書込みのトランザクションを始め（SQLiteのBEGIN IMMEDIATE）、新しい切り出し元が同じプロジェクトのreadyで、自分自身でないかを確かめる。"]
  n3["新しい切り出し元から親をたどり、自分に行き着いたら循環としてCYCLEで断る。たどる回数はプロジェクトの動画の本数を上限にする。"]
  n4["時刻が0以上で新しい切り出し元の長さ未満かを確かめ、parent_video_id・cut_time_ms・revisionを更新して確定する。needs_cut_checkは0に戻す。"]
  n5["結果: 新しい親と時刻を返し、マップの枝の位置が変わる。動画の冒頭の「どこから来たか」の場面は変わらず、前の切り出し元を言ったままになる。付け替えの枠でそのことを示し、直すときは「手直しする」を使うよう促す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

新しい親と時刻を返し、マップの枝の位置が変わる。動画の冒頭の「どこから来たか」の場面は変わらず、前の切り出し元を言ったままになる。付け替えの枠でそのことを示し、直すときは「手直しする」を使うよう促す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。
[動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）](ui.md#UI005) — CYCLEは「自分の派生には付け替えられません」と示す。EXPIREDは「30日を過ぎたため戻せません」と示す。 STATE_CONFLICTの削除は「先に依頼を取り消してください」と示す。 / 付け替えの説明は「どの動画の、どの時刻から切り出したことにするかを選びます。」とし、ドラッグの文を出さない（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。付け替えても動画の冒頭の「どこから来たか」の場面は変わらないので、付け替えの枠に「冒頭の場面は変わりません。直すときは「手直しする」を使ってください。」と出す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。文は時刻の欄とボタンの間に置く（作業役の案、#339）。削除の確認は「派生n本も一緒に消えます。30日の間は元に戻せます。」とする（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。

### 異常・競合・中断

循環はCYCLE、範囲外の時刻はINVALID_INPUT、revisionの違いはREVISION_CONFLICTで返し、更新しない。マップのドラッグには付け替えの処理を結び付けない。
なし
なし

### 確認方法

[AからBが、BからCが派生している](verification.md#C015) — AからBが、BからCが派生している。 / Aの切り出し元をCに、Cの切り出し元をCに付け替える。 / Aは元の動画なのでVIDEO_INVALID_VIDEO_ID（INVALID_INPUT、field=video_id）で、CはCYCLE（Cは自分自身）で断られ、関係が変わらない（人が決めた（2026-12-08、PR #218））。<br>[XとYが同じ元の動画の派生である](verification.md#C016) — XとYが同じ元の動画の派生である。 / XをYの下へ、YをXの下へ付け替える操作を同時に送る。 / 1つだけが成功し、もう一方はCYCLEで断られ、循環が保存されない。

<a id="F013"></a>
## 題を変える・削除する・元に戻す・30日後に消す

### 目的と根拠

マップの中の動画を整理し、削除を30日の間は取り返せるようにする。
[requirement/requirement-document.md の585行目](evidence.md#S008) — 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。<br>[basic-design/basic-design-document.md の644行目](evidence.md#S039) — 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの中のファイルを消す。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。<br>[detailed-design/research.md の19行目](evidence.md#S053) — - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の585行目](evidence.md#S008)

> 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。

出典: [docs/requirement/requirement-document.md 585行目](../../requirement/requirement-document.md#L585)

[basic-design/basic-design-document.md の644行目](evidence.md#S039)

> 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの中のファイルを消す。

出典: [docs/basic-design/basic-design-document.md 644行目](../../basic-design/basic-design-document.md#L644)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](research.md#L18)

[detailed-design/research.md の19行目](evidence.md#S053)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。

出典: [docs/detailed-design/research.md 19行目](research.md#L19)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

### 開始条件と入力

対象の動画がある。削除と元に戻すは動画のメニューと削除の後の通知から行う。
[動画の題を変える](interfaces.md#IF008) — 動画のIDと新しい題を受ける。 / 新しい題とrevisionを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / title: string 必須 NULL不可, 前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / expected_revision: integer 必須 NULL不可, 0以上。 / 応答: success: 題を変えた。 (revision: integer 必須 NULL不可, 更新後のrevision。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[動画を削除する](interfaces.md#IF009) — confirm=falseで一緒に消える本数を返し、confirm=trueで削除する。 / 削除のまとまりのIDと本数を返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / confirm: boolean 必須 NULL不可, falseは数えるだけ、trueは削除する。 / 応答: preview: 数えた。記録は変えていない。 (descendant_count: integer 必須 NULL不可, 削除されていない子孫の本数。) / success: 削除の印を付けた。 (delete_group_id: string 必須 NULL不可, UUID。; deleted_count: integer 必須 NULL不可, 対象を含む本数。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[削除した動画を元に戻す](interfaces.md#IF010) — 削除のまとまりのIDを受ける。 / 元に戻した本数を返す。 / NOT_FOUND（まとまりが無い。元に戻すとdelete_group_idを空にするので、既に元に戻したまとまりもこれになる。人が決めた（2026-12-08、PR #216））、EXPIRED、PARENT_DELETED、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: delete_group_id: string 必須 NULL不可, UUID。 / 応答: success: まとまりの全てをreadyに戻した。 (restored_count: integer 必須 NULL不可, 1以上。) / expired: 30日を過ぎた。 (code: string 必須 NULL不可, EXPIRED固定。) / parent_deleted: 最上位の動画の親が削除済みである。 (code: string 必須 NULL不可, PARENT_DELETED固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。

### 処理の流れ

1. 題を変えるときは、題を検査してvideos.titleとrevisionを更新する。動画の中の文字は変えない。公開中のプロジェクトでも、公開ページとYouTubeへは次の「反映する」で反映する（公開の設計の判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。
2. 削除の確認では、削除されていない子孫の本数を数えて示す。動画か子孫に待ち・作成中・取り消し中の依頼があれば削除を断り、「先に依頼を取り消してください」と示す（「動画を削除する」）。
3. 削除は、1つのトランザクションで、対象とその子孫の全てにdeleted_at=今・同じdelete_group_id・state=deletedを付ける（遷移「ready → deleted（削除する）」）。消す対象と完了した子孫（ready）に残る失敗した依頼（書き出しなど）には触らず、残す（人が決めた（2026-12-07、PR #208））。削除済みの動画の失敗した依頼は、掃除の側では片付けず、もう一度試すで断る（人が決めた（2026-12-08、#215））。今のコードで削除済みの動画に残る失敗した依頼は書き出しの依頼だけだが、全体の作りではYouTubeに上げる・指示で直す・YouTubeの設定を変える依頼も残りうる。どの種類を断るかは「作成キューを操作する」の手順5の種類の範囲に従う（youtube_updateは断らない。人が決めた（2026-12-08、PR #219 の質問で答えた））。
4. 元に戻すは、まとまりの最上位の動画の親が削除されておらず、今がdeleted_at+30日より前のときだけ、まとまりの全てをreadyに戻す（遷移「deleted → ready（元に戻す）」）。元に戻す入口は、削除の後の通知の「元に戻す」と、ツリーの「削除した動画」の一覧（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」のop=deleted_videos）の2つとする。
5. 掃除は、起動時と起動している間の24時間ごとに、deleted_at+30日が今以下のまとまりを選ぶ。まとまりごとにフォルダを消し（無ければ飛ばす）、次に1つのトランザクションで行を消す。YouTubeの動画は消さず、限定公開のままならYouTubeの設定を変える依頼で非公開にする。公開中のプロジェクトなら、そのまとまりを外した公開の情報をすぐに置き直す（反映を待たない。学習者が決めた。公開の設計に従う）。起動時の掃除は画面の受付を待たせず別の流れで行い、24時間は起動している間の時計で数える（PCが眠っている間は数えない）。消すフォルダは、まとまりの動画と、行を消すと一緒に消える子孫（先に別のまとまりで削除した派生を含む）のものとし、1つでも消せないまとまりは行を消さずに次の掃除に回す。失敗は学習者に見せずログにWarnで残し、掃除を続ける。消したまとまりごとにmap_changedを送る（人が決めた（2026-12-08、PR #212））。限定公開のままのYouTubeの動画は、まとまりの動画と行を消すと一緒に消える子孫の、privacy=unlistedの全ての行（currentでない前の版の行を含む）とし、行を消すのと同じトランザクションで、動画ごとに非公開にするYouTubeの設定を変える依頼を待ちの最後に入れる。依頼を入れられなければ、そのまとまりの行を消さずに次の掃除に回す（人が決めた（2026-12-09、PR #252 の質問で答えた））。その依頼のvideo_idはNULLとし、コミットの後にqueue_changedを送って処理役を起こす（人が決めた（2026-12-09、PR #252 の質問で答えた））。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[watched_ranges](data.md#T012) — PCアプリで再生した範囲を持つ。 / 「表示の記録を保存する（再生した範囲・折りたたみ）」のたびに、重なる行を消してまとめた1行を加える処理を1つのトランザクションで行う。 / 動画とともに消える。手直しで長さが変わったら、その動画の行を全て消す。<br>[collapsed_branches](data.md#T013) — 折りたたんでいる枝を持つ。 / 1行の追加か削除で行う。 / 動画とともに消える。
[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 題を変える・削除する・元に戻す・30日後に消す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 対象の動画がある。削除と元に戻すは動画のメニューと削除の後の通知から行う。"]
  n1["題を変えるときは、題を検査してvideos.titleとrevisionを更新する。動画の中の文字は変えない。公開中のプロジェクトでも、公開ページとYouTubeへは次の「反映する」で反映する…"]
  n2["削除の確認では、削除されていない子孫の本数を数えて示す。動画か子孫に待ち・作成中・取り消し中の依頼があれば削除を断り、「先に依頼を取り消してください」と示す（「動画を削除する」）。"]
  n3["削除は、1つのトランザクションで、対象とその子孫の全てにdeleted_at=今・同じdelete_group_id・state=deletedを付ける（遷移「ready → deleted（…"]
  n4["元に戻すは、まとまりの最上位の動画の親が削除されておらず、今がdeleted_at+30日より前のときだけ、まとまりの全てをreadyに戻す（遷移「deleted → ready（元に戻す）」…"]
  n5["掃除は、起動時と起動している間の24時間ごとに、deleted_at+30日が今以下のまとまりを選ぶ。まとまりごとにフォルダを消し（無ければ飛ばす）、次に1つのトランザクションで行を消す。Yo…"]
  n6["結果: 題の変更はマップと「どこから来たか」に出る。削除は帯が消えて通知に「元に戻す」が出る。元に戻すと元の位置に戻る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

題の変更はマップと「どこから来たか」に出る。削除は帯が消えて通知に「元に戻す」が出る。元に戻すと元の位置に戻る。
[動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）](ui.md#UI005) — CYCLEは「自分の派生には付け替えられません」と示す。EXPIREDは「30日を過ぎたため戻せません」と示す。 STATE_CONFLICTの削除は「先に依頼を取り消してください」と示す。 / 付け替えの説明は「どの動画の、どの時刻から切り出したことにするかを選びます。」とし、ドラッグの文を出さない（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。付け替えても動画の冒頭の「どこから来たか」の場面は変わらないので、付け替えの枠に「冒頭の場面は変わりません。直すときは「手直しする」を使ってください。」と出す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。文は時刻の欄とボタンの間に置く（作業役の案、#339）。削除の確認は「派生n本も一緒に消えます。30日の間は元に戻せます。」とする（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。

### 異常・競合・中断

期限を過ぎた元に戻すはEXPIRED、親が削除済みならPARENT_DELETEDを返す。掃除の途中で止まったら次の掃除で続きから消す（回復「30日後の掃除で、フォルダを消した後、行を消す前に止まった」）。
[30日後の掃除で、フォルダを消した後、行を消す前に止まった](recovery.md#RC007) — 次の掃除で同じまとまりを選び、フォルダが無ければ飛ばして行を消す。 / 学習者には見えない。削除済みの動画はもともとマップに出ない。
なし

### 確認方法

[派生を2本持つ動画がある](verification.md#C017) — 派生を2本持つ動画がある。 / 削除の確認を開き、削除し、通知から元に戻す。 / 確認に2本と示し、削除で3本が同じdelete_group_idでdeletedになりマップから消える。元に戻すと3本が元の親と時刻で戻る。<br>[deleted_atがTの動画がある](verification.md#C018) — deleted_atがTの動画がある。 / 今をT+2592000000-1、T+2592000000、T+2592000001にして元に戻すと掃除を行う。 / T+2592000000-1では元に戻せて掃除の対象にならない。T+2592000000とその後はEXPIREDになり、掃除で消える。<br>[掃除の対象のまとまりがある](verification.md#C019) — 掃除の対象のまとまりがある。 / フォルダを消した直後に止め、起動する。 / 次の掃除でフォルダが無いことを飛ばし、行を消し終える。

<a id="F016"></a>
## スマホとPCをつなぐ・外す

### 目的と根拠

つないだスマホからだけPCに依頼を送れるようにする。
[requirement/requirement-document.md の725行目](evidence.md#S015) — 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。<br>[basic-design/basic-design-document.md の713行目](evidence.md#S043) — PCアプリの設定に出す6けたのコードは10分の期限を持つ。コードで取り次ぎ役につないだスマホには、そのスマホだけの鍵を渡し、PCアプリはつないだスマホの記録を持つ。スマホを外すと、その鍵を使えなくする。<br>[detailed-design/research.md の20行目](evidence.md#S054) — - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[requirement/requirement-document.md の725行目](evidence.md#S015)

> 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。

出典: [docs/requirement/requirement-document.md 725行目](../../requirement/requirement-document.md#L725)

[basic-design/basic-design-document.md の713行目](evidence.md#S043)

> PCアプリの設定に出す6けたのコードは10分の期限を持つ。コードで取り次ぎ役につないだスマホには、そのスマホだけの鍵を渡し、PCアプリはつないだスマホの記録を持つ。スマホを外すと、その鍵を使えなくする。

出典: [docs/basic-design/basic-design-document.md 713行目](../../basic-design/basic-design-document.md#L713)

[detailed-design/research.md の20行目](evidence.md#S054)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。

出典: [docs/detailed-design/research.md 20行目](research.md#L20)

### 開始条件と入力

PCアプリが取り次ぎ役とconnectedでつながっている（コードを作るとき）。
[つなぎ込みのコードを作る](interfaces.md#IF027) — PCのIDだけを送る。コードと期限は取り次ぎ役が決める。 / 6けたのコードと期限を返す。 / PCがつながっていなければ送れない。 pairedのスマホが既に5台ならDEVICE_LIMITを返す（学習者が決めた）。 / 入力: type: string 必須 NULL不可, issue_code固定。 / id: string 必須 NULL不可, 対応付けのUUID。 / 応答: issued: 新しいコードを作った。 (code: string 必須 NULL不可, 000000〜999999の6けたの数字の文字列。; expires_at: integer 必須 NULL不可, 取り次ぎ役の時計のUTCミリ秒。作った時刻+600000。) / offline: PCが取り次ぎ役とつながっていない。 (code: string 必須 NULL不可, RELAY_OFFLINE固定。) / device_limit: pairedのスマホが5台あり、コードを作らなかった。 (code: string 必須 NULL不可, DEVICE_LIMIT固定。) / 最大サイズ: 「取り次ぎ役との常時の接続（PC）」の1通の上限に従う。<br>[スマホを外す・名前を変える（PCから）](interfaces.md#IF028) — スマホのIDを受け、op=unpairで外し、op=renameで名前を変える。 / 外したことを返す。取り次ぎ役へ届いたかを分けて返す。 / INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 任意 NULL不可, unpairかrename。無しはunpair。 / device_id: string 必須 NULL不可, UUID。 / name: string 任意 NULL不可, op=renameでは必須。前後の空白を除いて1〜40文字。PCのdevices.nameだけを変える。 / 応答: renamed: 名前を変えた。 (name: string 必須 NULL不可, 変えた後の名前。) / revoked: PCで外した。 (relay_synced: boolean 必須 NULL不可, 取り次ぎ役でも外したらtrue。) / already: 既に外してある。 () / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[コードでスマホをつなぐ](interfaces.md#IF033) — 6けたのコードとスマホの名前を送る。 / スマホの鍵を1度だけ返す。 / INVALID_INPUT（400）、CODE_INVALID（409）、DEVICE_LIMIT（409）、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。間違えたコードの数え方は「スマホとPCをつなぐ・外す」のとおりで、5回でそのコードを無効にする。 / 入力: code: string 必須 NULL不可, ^[0-9]{6}$。 / device_name: string 必須 NULL不可, 1〜40文字。スマホアプリが端末の種類から作って送る（Androidでは「Android（アプリ）」）。PCで変えられる。 取り次ぎ役は前後の空白を除いてから数え、除いた名前を保存する（人が決めた（2026-12-09、PR #254 の質問で答えた））。 / 応答: paired: つないだ。 (device_id: string 必須 NULL不可, UUID。; device_token: string 必須 NULL不可, 256ビットの乱数のbase64url。この答えでだけ渡す。) / code_invalid: コードが無いか、期限切れか、使用済みである。 (code: string 必須 NULL不可, CODE_INVALID固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / device_limit: pairedのスマホが5台あり、つながなかった。コードは使用済みにしない。 (code: string 必須 NULL不可, DEVICE_LIMIT固定。) / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 1KiB以下。

### 処理の流れ

1. PCの「端末を追加する」で「つなぎ込みのコードを作る」を呼び、取り次ぎ役が有効なコードと重ならない6けたの数字（000000〜999999）を作り、期限を取り次ぎ役の時計で今+600000ミリ秒にする。前の有効なコードは遷移「active → invalid（期限が来た、作り直した、または間違いが5回になっ…）」で無効にする。
2. スマホは6けたの数字を確かめてから「コードでスマホをつなぐ」で送る。取り次ぎ役は、有効で今が期限より前のコードだけを受け、遷移「active → used（正しいコードを受けた）」で使用済みにし、スマホの鍵を作ってスマホへ1度だけ返す。
3. 取り次ぎ役は鍵のハッシュとスマホの名前をrelay_devicesに保存し、PCへ「取り次ぎ役との常時の接続（PC）」のpairedで知らせる。PCはdevicesに行を加える。PCがつながっていなければ、次につないだときのhello_okの一覧で加える。スマホの鍵は取り次ぎ役だけが持ち、PCには渡さない。
4. 外すときは、PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_selfで行う。unpair_selfでは、PCが自分のdevicesを遷移「paired → revoked（スマホを外す）」でrevokedにして答え、取り次ぎ役はその答えを見てrelay_devicesを自分でrevokedにする（根拠「detailed-design/research.md の186〜194行目」）。PCからは、PCがrevokedにしてからrevoke_deviceを送り、届かなければ次につないだときに送り直す。スマホは、外せなくても端末の鍵を消し、「PCの一覧からも外してください」と示す（根拠「detailed-design/research.md の186〜194行目」）。
5. pairedのスマホは5台までで、6台目はDEVICE_LIMITで断る。名前はスマホが端末の種類から付け、PCの設定で変えられる（「スマホを外す・名前を変える（PCから）」のop=rename）。コードは5回間違えると無効になる（公開の設計の判断「合言葉はPCアプリが自動で作る」）。
[devices](data.md#T011) — つないだスマホを持つ。 / 1行ずつ更新する。 / 外した行は残し、一覧には出さない。<br>[relay_pairing_codes](data.md#T017) — 取り次ぎ役が持つつなぎ込みのコードである。 / 1行ずつ、PCごとのDurable Objectの中で順に更新する。 / 期限の1日後に消す。<br>[relay_devices](data.md#T018) — 取り次ぎ役が持つつないだスマホと知らせの届け先である。 / 1行ずつ更新する。 / 外したら届け先を消し、行は残す。
[つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>[つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない

#### スマホとPCをつなぐ・外す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリが取り次ぎ役とconnectedでつながっている（コードを作るとき）。"]
  n1["PCの「端末を追加する」で「つなぎ込みのコードを作る」を呼び、取り次ぎ役が有効なコードと重ならない6けたの数字（000000〜999999）を作り、期限を取り次ぎ役の時計で今+600000ミリ…"]
  n2["スマホは6けたの数字を確かめてから「コードでスマホをつなぐ」で送る。取り次ぎ役は、有効で今が期限より前のコードだけを受け、遷移「active → used（正しいコードを受けた）」で使用済みに…"]
  n3["取り次ぎ役は鍵のハッシュとスマホの名前をrelay_devicesに保存し、PCへ「取り次ぎ役との常時の接続（PC）」のpairedで知らせる。PCはdevicesに行を加える。PCがつながっ…"]
  n4["外すときは、PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_selfで行う。unpair_selfでは、PCが自分のdevic…"]
  n5["pairedのスマホは5台までで、6台目はDEVICE_LIMITで断る。名前はスマホが端末の種類から付け、PCの設定で変えられる（「スマホを外す・名前を変える（PCから）」のop=renam…"]
  n6["結果: PCの設定につないだスマホが出て、スマホは操作を送れるようになる。外したスマホからの操作は断る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

PCの設定につないだスマホが出て、スマホは操作を送れるようになる。外したスマホからの操作は断る。
[設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）](ui.md#UI010) — 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 / コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

期限切れ・使用済み・無いコードはCODE_INVALIDを返し、理由を区別しない。コードを受けた後に答えが届かなかった場合は、スマホは失敗と示し、学習者は新しいコードでつなぎ直す（回復「コードでつなぐ答えをスマホが受け取れなかった」）。
[コードでつなぐ答えをスマホが受け取れなかった](recovery.md#RC010) — スマホはつなげなかったと示す。 / PCの設定に、名前の同じスマホが2つ出る場合があり、古い方を外せる。
[Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U030) — 【試作】Androidのアプリで、端末の暗号化した保管（WailsのMobile.SecureSet）に置いたスマホの鍵が、日を空けても、アプリを入れ直しても（同じ署名のAPKで上書きするとき）残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: Androidの実機でつないで、日を空けて開く。新しい版のAPKを上書きで入れて開く。iPhoneは試さない（根拠「detailed-design-ops/research.md の27行目」）。 2026-11-16に、同じ署名の新しい版のAPKを上書きで入れて開き、前の日の23:30につないだ鍵が残っていて、PCに確かめる操作が通ることを確かめた。日を空けて開く確認だけが残る。

### 確認方法

[期限がEのコードがある](verification.md#C025) — 期限がEのコードがある。 / 取り次ぎ役の今をE-1、E、E+1にしてつなぐ。同じコードを2台から同時に送る。 / E-1だけがつなげ、EとE+1はCODE_INVALIDになる。同時の2台は1台だけがpairedになる。<br>[スマホのPCとつなぐ画面を開いている](verification.md#C026) — スマホのPCとつなぐ画面を開いている。 / 5けた、7けた、英字を含む値を入れる。 / 「6けたの数字を入れてください」と示し、取り次ぎ役へ送らない。<br>[つないだスマホがある](verification.md#C027) — つないだスマホがある。 / PCの設定から外し、そのスマホから操作を送る。別のスマホでは、スマホの設定から外す。 / 1台目の操作はUNAUTHORIZEDになる。2台目はPCの一覧からも外れる。取り次ぎ役が届く前に送られた操作もPCが断る。<br>[pairedのスマホが5台ある](verification.md#C044) — pairedのスマホが5台ある。別に有効なコードがある。 / PCで端末を追加しようとし、6台目のスマホが有効なコードを送る。別のコードを5回間違える。 / コードの作成とつなぎ込みはDEVICE_LIMITで断られ、コードは使用済みにならない。5回間違えたコードはinvalidになり、正しい数字でもCODE_INVALIDになる。<br>[配備の命令で取り次ぎ役を配備し、PCが接続している](verification.md#C050) — 配備の命令で取り次ぎ役を配備し、PCが接続している。 / 別の鍵、鍵なし、正しい鍵で別のpc_idの3通りで/pc/connectにつなぎ、その後に配備の命令を--rekeyでもう一度実行する。 / 別の鍵と鍵なしはWebSocketにする前にHTTPの401とUNAUTHORIZEDで断り、正しい鍵で別のpc_idはUNAUTHORIZEDのrejectedを返して接続を閉じる（PR #249 で「取り次ぎ役との常時の接続（PC）」のエラーと終了値に合わせて直した）。どの場合も登録したPCの接続は続く。配備し直した後は古い鍵の接続が断たれ、PCは資格情報の保管の新しい鍵でつなぎ直す。

<a id="F017"></a>
## スマホから頼む・キューを見る・操作する

### 目的と根拠

PCの前にいないときも、PCの作成のAIで動画を作れるようにする。
[requirement/requirement-document.md の744行目](evidence.md#S016) — 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して頼む。依頼はPCの作成キューに入り、スマホでも作成中と待ちの依頼を見て、取り消し、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の797行目](evidence.md#S045) — PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。<br>[detailed-design/research.md の20行目](evidence.md#S054) — - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。
[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。

[requirement/requirement-document.md の744行目](evidence.md#S016)

> 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して頼む。依頼はPCの作成キューに入り、スマホでも作成中と待ちの依頼を見て、取り消し、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 744行目](../../requirement/requirement-document.md#L744)

[basic-design/basic-design-document.md の797行目](evidence.md#S045)

> PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。

出典: [docs/basic-design/basic-design-document.md 797行目](../../basic-design/basic-design-document.md#L797)

[detailed-design/research.md の20行目](evidence.md#S054)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。

出典: [docs/detailed-design/research.md 20行目](research.md#L20)

### 開始条件と入力

スマホがつないである。PCアプリが起動し、取り次ぎ役とconnectedでつながっている。
[スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。<br>[取り次ぎ役との常時の接続（PC）](interfaces.md#IF029) — 接続のときにAuthorizationでPCの鍵（配備の命令が作り、OSの資格情報の保管に入れたもの。判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）を送り、最初の1通にtype=helloを送る。その後は双方向にtype付きのJSONを送る。 / hello_okで、取り次ぎ役が知っているスマホの一覧を返す。PCはdevicesと突き合わせ、未送信の外す記録と知らせを送る。 / 鍵の誤りはWebSocketにする前にHTTPの401とUNAUTHORIZEDで断る。pc_idの不一致はUNAUTHORIZED、版の違いはVERSION_MISMATCHをrejectedで返してから接続を閉じる。新しい接続のhelloが通ったら、前の接続を1012（replaced）で閉じる。ログには1通のtype・id・codeだけを残し、鍵・トークン・本文を残さない。終了値は非該当である。 / 入力: type: string 必須 NULL不可, hello固定。 / pc_id: string 必須 NULL不可, PCのUUID。 / protocol_version: integer 必須 NULL不可, 1固定。 / 応答: hello_ok: 受け入れた。 (devices: array 必須 NULL不可, 取り次ぎ役が知っているスマホの{device_id, name, state}の一覧。PCのdevicesに無いpairedのスマホは行を加え、PCでrevokedなのに取り次ぎ役でpairedのものはrevoke_deviceを送り直す。) / rejected: pc_idか版が違う。 (code: string 必須 NULL不可, UNAUTHORIZEDかVERSION_MISMATCH。) / closed: つながっていた接続が切れた。 () / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。

### 処理の流れ

1. スマホは送る前に、題・用語・時刻の形を画面で検査する。送るときに依頼ごとに新しいclient_request_idを作り、答えが来るまで同じ値で送り直す。
2. 取り次ぎ役は、鍵のハッシュがpairedのスマホのものかを確かめ、PCがconnectedでなければすぐにPC_OFFLINEを返す。connectedなら「取り次ぎ役との常時の接続（PC）」のopでPCへ渡し、答えを待つ。
3. PCは、取り次ぎ役が付けたdevice_idが自分のdevicesでpairedかを確かめ、revokedか無ければUNAUTHORIZEDを返す。続けてPCの画面からの操作と同じ境界（「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「手直しを保存する（画面で直す）」）と同じ検査で処理する。
4. 依頼の作成では、devices.idとclient_request_idの組で既にある依頼を探し、あればその依頼を返して新しく作らない。
5. 判定に使う作成のAIとつながっていないときは、取り消しと読取りだけを受け付け、作成の依頼・もう一度試す・画面での手直しの保存はAGENT_OFFLINEで断る（「スマホの操作を取り次ぐ」）。スマホの頼む画面ではAIを選べ、初めの選択はPCの既定のAIとする。モデルは選ばず、PCの設定のそのAIの既定を使う（人が決めた（2026-12-07、issue #95））。既定が無いか空の文字列ならNULL（指定しない）にする（人が決めた（2026-12-07、PR #196））。
[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[devices](data.md#T011) — つないだスマホを持つ。 / 1行ずつ更新する。 / 外した行は残し、一覧には出さない。<br>[relay_devices](data.md#T018) — 取り次ぎ役が持つつないだスマホと知らせの届け先である。 / 1行ずつ更新する。 / 外したら届け先を消し、行は残す。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>[PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている

#### スマホから頼む・キューを見る・操作する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: スマホがつないである。PCアプリが起動し、取り次ぎ役とconnectedでつながっている。"]
  n1["スマホは送る前に、題・用語・時刻の形を画面で検査する。送るときに依頼ごとに新しいclient_request_idを作り、答えが来るまで同じ値で送り直す。"]
  n2["取り次ぎ役は、鍵のハッシュがpairedのスマホのものかを確かめ、PCがconnectedでなければすぐにPC_OFFLINEを返す。connectedなら「取り次ぎ役との常時の接続（PC）」…"]
  n3["PCは、取り次ぎ役が付けたdevice_idが自分のdevicesでpairedかを確かめ、revokedか無ければUNAUTHORIZEDを返す。続けてPCの画面からの操作と同じ境界（「作成…"]
  n4["依頼の作成では、devices.idとclient_request_idの組で既にある依頼を探し、あればその依頼を返して新しく作らない。"]
  n5["判定に使う作成のAIとつながっていないときは、取り消しと読取りだけを受け付け、作成の依頼・もう一度試す・画面での手直しの保存はAGENT_OFFLINEで断る（「スマホの操作を取り次ぐ」）。ス…"]
  n6["結果: PCに送ったことを示し、PCの作成キューに依頼が加わる。キューの一覧はPCの今の状態を返す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

PCに送ったことを示し、PCの作成キューに依頼が加わる。キューの一覧はPCの今の状態を返す。
[スマホアプリ プロジェクトと動画](ui.md#UI011) — 非該当。 / 埋め込めない動画は「PCで公開すると見られます」と示す。PCとつながっていないときは送れないことと設定からつなぐ方法を示す。<br>[スマホアプリ 頼む](ui.md#UI012) — PC_OFFLINEは送れないことと設定からつなぐ方法を示す。 AGENT_OFFLINEは「選んだAIがPCでつながっていません」と示す。 / 送信中はボタンを無効にする。RESULT_UNKNOWNでは「送れたか分かりません。もう一度送ると確かめます」と示す。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

待ち時間の上限までに答えが無ければRESULT_UNKNOWNを返し、スマホは結果が分からないことを示して同じclient_request_idで送り直せるようにする（回復「スマホが操作を送った後、答えを受け取れなかった」）。
[スマホが操作を送った後、答えを受け取れなかった](recovery.md#RC009) — スマホは結果が分からないことを示し、同じclient_request_idで送り直せるようにする。 / スマホに「送れたか分かりません。もう一度送ると確かめます」と示す。<br>[PCアプリと取り次ぎ役の接続が切れた](recovery.md#RC013) — 「取り次ぎ役との常時の接続（PC）」で1秒から最大60秒の間隔でつなぎ直し、hello_okの後に古い順に送る。 / PCの設定に取り次ぎ役との接続の状態を示す。スマホはPC_OFFLINEを受ける。
なし

### 確認方法

[PCの画面とスマホの頼む画面を開いている](verification.md#C002) — PCの画面とスマホの頼む画面を開いている。 / 題を空白だけにして頼む。 / どちらも「題を入れてください」と示し、requestsとvideosの行の数が変わらない。中核へ直接送ってもINVALID_INPUT（field=title）を返す。<br>[PCアプリが止まっている](verification.md#C028) — PCアプリが止まっている。 / スマホから頼む。 / すぐにPC_OFFLINEを受け、送れないことと設定からつなぐ方法を示す。<br>[スマホから頼んだ答えが届かない状態を作る](verification.md#C029) — スマホから頼んだ答えが届かない状態を作る。 / 同じclient_request_idで送り直す。 / PCの依頼は1件だけで、2回目はduplicateで同じ依頼のIDを返す。<br>[Claude Codeとはつながり、Codexとはつながっていな…](verification.md#C040) — Claude Codeとはつながり、Codexとはつながっていない。待ちにagent=codexの依頼Aと、その下にagent=claude_codeの依頼Bがある。 / 処理役が起き、続けてスマホからagent=codexで作成を頼む。 / AはwaitingのままBがrunningになる。スマホの依頼はAGENT_OFFLINEで断られ、行は増えない。Codexとつながると、Bが終わった後にAが取り出される。

<a id="F018"></a>
## 完了と失敗をスマホに知らせる

### 目的と根拠

スマホから頼んだ依頼の結果を、スマホを開いていなくても分かるようにする。
[requirement/requirement-document.md の744行目](evidence.md#S016) — 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して頼む。依頼はPCの作成キューに入り、スマホでも作成中と待ちの依頼を見て、取り消し、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の797行目](evidence.md#S045) — PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。<br>[detailed-design-ops/research.md の49行目](evidence.md#S068) — - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。
[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[requirement/requirement-document.md の744行目](evidence.md#S016)

> 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して頼む。依頼はPCの作成キューに入り、スマホでも作成中と待ちの依頼を見て、取り消し、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 744行目](../../requirement/requirement-document.md#L744)

[basic-design/basic-design-document.md の797行目](evidence.md#S045)

> PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。

出典: [docs/basic-design/basic-design-document.md 797行目](../../basic-design/basic-design-document.md#L797)

[detailed-design-ops/research.md の49行目](evidence.md#S068)

> - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。

出典: [docs/detailed-design-ops/research.md 49行目](../ops/research.md#L49)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

### 開始条件と入力

依頼がスマホから頼まれた（requests.device_idがある）。そのスマホが知らせを受け取る登録（「知らせの受け取りを登録する」）をした。
[知らせを送る（PCから取り次ぎ役へ）](interfaces.md#IF032) — 頼んだスマホのIDと、知らせの種類と、依頼の題を送る。 / 送ったか、送らなかったかを返す。 / 取り次ぎ役が送れなくてもPCの依頼の結果は変えない。 / 入力: id: string 必須 NULL不可, 知らせのUUID。 / device_id: string 必須 NULL不可, UUID。 / kind: string 必須 NULL不可, doneかfailed。 / title: string 必須 NULL不可, 依頼の題。 / request_id: string 必須 NULL不可, UUID。押すとキューのその依頼を開く。 / 応答: sent: FCMで送った。 () / skipped: 外してある、知らせが無効、届け先が無いのどれかで送らなかった。 (reason: string 必須 NULL不可, revoked・disabled・no_subscriptionのどれか。) / failed: FCMへの送信かOAuthが失敗した。トークンが無効なら届け先を消した。 (status: integer 必須 NULL可, FCMのHTTPの状態値。OAuthが失敗したときと鍵が無いときは0。) / 最大サイズ: 題は100文字で切る。<br>[知らせの受け取りを登録する](interfaces.md#IF034) — FCMのトークンと、作成が終わったとき・失敗したときの知らせの有効・無効を送る。スマホアプリの中のGoが、つないだときとトークンが変わったときと、設定の「お知らせ」の区画のスイッチ「できたら知らせる」を切り替えたときに送る。知らせの有効・無効は、スイッチの値（phone_storageのnotify_enabled）で2つを同じにし、オフでもトークンは残して両方falseで送る（人が決めた（2026-12-12、#293 の質問で答えた））。 / 保存したことを返す。 / INVALID_INPUT、UNAUTHORIZED、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。 / 入力: fcm_token: string 必須 NULL可, FCMの登録トークン。英数字と:・.・-・_の20〜4096文字。nullなら届け先を消す（知らせをやめる）。 / notify_done: boolean 必須 NULL不可, 作成が終わったときに知らせる。 / notify_failed: boolean 必須 NULL不可, 失敗したときに知らせる。 / 応答: saved: 保存した。 () / unauthorized: 鍵が無効である。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 4KiB以下。

### 処理の流れ

1. 依頼がdoneかfailedになった後、PCは「知らせを送る（PCから取り次ぎ役へ）」で頼んだスマホのIDと種類と題を取り次ぎ役へ送る。
2. 取り次ぎ役は、そのスマホがpairedで、その種類の知らせが有効で、FCMの届け先（トークン）があるときだけ、FCMのHTTP v1で送る。知らせの題は「作成が終わりました」か「作成に失敗しました」、本文は依頼の題とし、Androidのチャンネルcreation_highに出す。チャンネルの重要度は高（IMPORTANCE_HIGH）にし、知らせを画面の上に出す。アプリを開いている間の知らせを画面の上に出すのは #297 のやりたいことで、裏にいる間と止めている間も同じチャンネルで画面の上に出し、取り次ぎ役は知らせの優先度（notification_priority）を送らない（人が決めた（2026-12-12、https://github.com/yukihito-jokyu/learning-tree/issues/297#issuecomment-7651162054 ））。#317 からは裏にいる間と止めている間の知らせもアプリが出す（手順4）ので、チャンネルの無いAndroid 7.xでも、どの間も画面の上に出る見込みである（人が決めた（2026-12-13、#317 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/317#issuecomment-7664725444 ）。7.xの端末では確かめていない）。
3. PCが取り次ぎ役につながっていないときと、取り次ぎ役がfailed（FCMに送れなかった）と答えたときは、知らせをpending_notificationsの表に残し、つながったときと、つながっている間は5分ごとに古い順に送り直す。sentかskippedを受けたら行を消し、24時間たっても送れない行は消してログに残す（追加の提案）。取り次ぎ役は、送ったかskippedにした知らせのIDをrelay_sent_notificationsに7日残し、同じIDは送らずに前の答えを返す。
4. アプリが裏にあるときと、処理が止められていたときも、知らせが届く（実機で確かめた。根拠「detailed-design-ops/research.md の49行目」）。アプリはFCMの部品に知らせを出させず、どの間も自分で出して1つのグループに入れる。2件以上たまるとアプリの束にまとまり、束を押すとキューの一覧を開き、束の知らせは全部消える（束を押して全部消すことは人が決めた（2026-12-13、#317 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/317#issuecomment-7664725444 ））。束の中の1件を押したときは、1件の知らせを押したときと同じ所を開く（作業役の案（人の確認待ち、#317））。
5. iPhone版のアプリは知らせの登録（「知らせの受け取りを登録する」）をせず、開いたときにキューの結果を一覧で示す（学習者が決めた。無料のアカウントではFCMに要るAppleの知らせを使えない見込みのため。有料にしたときに登録を足せる形にする）。
[pending_notifications](data.md#T016) — 取り次ぎ役へまだ送れていない知らせを持つ。外したことの送り直しは置かず、devices.relay_syncedだけで持つ（人が決めた（2026-12-09、PR #258 の質問で答えた））。 / sentかskippedを受けたら1行を消す。failedなら残して送り直す。24時間たった行は消す。 / 送れたら消す。<br>[relay_devices](data.md#T018) — 取り次ぎ役が持つつないだスマホと知らせの届け先である。 / 1行ずつ更新する。 / 外したら届け先を消し、行は残す。<br>[relay_sent_notifications](data.md#T027) — 取り次ぎ役が、同じIDの知らせを2回送らないための記録（「知らせを送る（PCから取り次ぎ役へ）」）。 / sentかskippedを返すときに1行を加える。 / 加えるたびに、7日より古い行を消す。
なし

#### 完了と失敗をスマホに知らせる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 依頼がスマホから頼まれた（requests.device_idがある）。そのスマホが知らせを受け取る登録（「知らせの受け取りを登録する」）をした。"]
  n1["依頼がdoneかfailedになった後、PCは「知らせを送る（PCから取り次ぎ役へ）」で頼んだスマホのIDと種類と題を取り次ぎ役へ送る。"]
  n2["取り次ぎ役は、そのスマホがpairedで、その種類の知らせが有効で、FCMの届け先（トークン）があるときだけ、FCMのHTTP v1で送る。知らせの題は「作成が終わりました」か「作成に失敗しま…"]
  n3["PCが取り次ぎ役につながっていないときと、取り次ぎ役がfailed（FCMに送れなかった）と答えたときは、知らせをpending_notificationsの表に残し、つながったときと、つなが…"]
  n4["アプリが裏にあるときと、処理が止められていたときも、知らせが届く（実機で確かめた。根拠「detailed-design-ops/research.md の49行目」）。アプリはFCMの部品に知らせを出させず、どの間も自分で出して1つのグループに入れる。2件以上たまるとアプリの束にまとまり、束を押すとキューの一覧を開き、束の知らせは全部消える（束を押して全部消すことは人が決めた（2026-12-13、#317 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/317#issuecomment-7664725444 ））。束の中の1件を押したときは、1件の知らせを押したときと同じ所を開く（作業役の案（人の確認待ち、#317））。"]
  n5["iPhone版のアプリは知らせの登録（「知らせの受け取りを登録する」）をせず、開いたときにキューの結果を一覧で示す（学習者が決めた。無料のアカウントではFCMに要るAppleの知らせを使えない…"]
  n6["結果: スマホに「〜ができました」か「〜に失敗しました」が届き、押すとキューを開く。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

スマホに「〜ができました」か「〜に失敗しました」が届き、押すとキューを開く。
[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

FCMがトークンを無効と答えたら（404か、400でUNREGISTERED）、取り次ぎ役は届け先を消す。知らせが届かなくても依頼の結果は変えない。設定の「強制停止」の後は、Androidの決まりで次にアプリを開くまで届かない。
[PCアプリと取り次ぎ役の接続が切れた](recovery.md#RC013) — 「取り次ぎ役との常時の接続（PC）」で1秒から最大60秒の間隔でつなぎ直し、hello_okの後に古い順に送る。 / PCの設定に取り次ぎ役との接続の状態を示す。スマホはPC_OFFLINEを受ける。
なし

### 確認方法

[スマホAから頼んだ依頼と、PCから頼んだ依頼がある](verification.md#C030) — スマホAから頼んだ依頼と、PCから頼んだ依頼がある。Aは完了の知らせを有効、失敗の知らせを無効にしている。 / 両方を完了させ、別の依頼を失敗させる。 / Aにだけ完了の知らせが1回届き、PCから頼んだ依頼と失敗の知らせはどのスマホにも届かない。

<a id="F019"></a>
## 設定を保存し、明暗を切り替え、左のメニューで画面を移る

### 目的と根拠

すべての画面で暗い表示を使え、長い画面でも別の画面へすぐ移れるようにする。
[requirement/requirement-document.md の767行目](evidence.md#S017) — PCアプリ、スマホアプリ、公開ページのすべての画面に、明るい表示と暗い表示を用意する。PCアプリでは、学習者は設定の「表示」で、端末に合わせる・明・暗を選べる。スマホアプリと公開ページは端末の明暗に合わせ、切り替えの項目を置かない（人が決めた（2026-12-07、PR #209））。<br>[requirement/requirement-document.md の786行目](evidence.md#S018) — PCアプリは、左のメニューからプロジェクト、テンプレート、作成キュー、Web公開、設定の画面へ移る。左のメニューは窓の高さで固定し、右の領域だけをスクロールする。左のメニューにポインターを重ねても下線を引かない。<br>[basic-design/basic-design-document.md の500行目](evidence.md#S034) — マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し点の時刻と選んでいる用語の印、灰色の点線は作成中の帯を表す。選んでいる用語の印と切り出し点に黒は使わない。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[requirement/requirement-document.md の767行目](evidence.md#S017)

> PCアプリ、スマホアプリ、公開ページのすべての画面に、明るい表示と暗い表示を用意する。PCアプリでは、学習者は設定の「表示」で、端末に合わせる・明・暗を選べる。スマホアプリと公開ページは端末の明暗に合わせ、切り替えの項目を置かない（人が決めた（2026-12-07、PR #209））。

出典: [docs/requirement/requirement-document.md 767行目](../../requirement/requirement-document.md#L767)

[requirement/requirement-document.md の786行目](evidence.md#S018)

> PCアプリは、左のメニューからプロジェクト、テンプレート、作成キュー、Web公開、設定の画面へ移る。左のメニューは窓の高さで固定し、右の領域だけをスクロールする。左のメニューにポインターを重ねても下線を引かない。

出典: [docs/requirement/requirement-document.md 786行目](../../requirement/requirement-document.md#L786)

[basic-design/basic-design-document.md の500行目](evidence.md#S034)

> マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し点の時刻と選んでいる用語の印、灰色の点線は作成中の帯を表す。選んでいる用語の印と切り出し点に黒は使わない。

出典: [docs/basic-design/basic-design-document.md 500行目](../../basic-design/basic-design-document.md#L500)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

### 開始条件と入力

画面を開いた。
[設定を保存する](interfaces.md#IF038) — 設定の名前と値を1つずつ受ける。 / 保存した値を返す。 / INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: key: string 必須 NULL不可, app_settingsのkeyのうち、theme・projects_root・default_agent・default_model_claude_code・default_model_codex・default_export・add_origin_scene・auto_advance_queueのどれか。relay_urlとpc_idは中核だけが書く。default_voiceとvoicevox_urlは声の詳細設計の「使うエンジンと既定の声を保存する（VoiceService.Save）」だけが書く。 / value: string 必須 NULL不可, keyごとの値（表app_settings）。projects_rootは絶対パス。default_model_claude_codeとdefault_model_codexは、そのAIの今のモデルの一覧のvalueか、「指定しない」を表す空の文字列。 / 応答: success: 保存した。 (value: string 必須 NULL不可, 保存した値。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。値は1000文字以下とする。

### 処理の流れ

1. 色は晴天の色の名前（薄い青、ブランドの青、濃い青、リンクの青、灰色、緑、赤、黄、通知の色）ごとに明と暗の2つの値をCSSの変数で持ち、画面の根元のdata-theme属性で切り替える。
2. PCは設定（app_settings.theme）がsystemなら端末のprefers-color-schemeに合わせ、light・darkならその値にする。スマホアプリと公開ページは設定を持たず、いつも端末のprefers-color-schemeに合わせる（人が決めた（2026-12-07、PR #209））。どれも、端末の明暗が変わったら当て直す（人が決めた（2026-12-07、PR #209））。
3. 左のメニューは窓の高さに固定し、右の領域だけをスクロールする。メニューの項目にポインターを重ねても下線を引かず、背景の色だけを変える。
4. 作成中・完了・失敗には、色に加えて文字のラベルを付ける。
5. 設定の画面では、明暗・作業フォルダ・既定のAI・Claude CodeとCodexのそれぞれの既定のモデル・既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを、「設定を保存する」で1つずつ保存する。既定のモデルは、そのAIの今のモデルの一覧か「指定しない」から選ぶ（人が決めた（2026-12-07、issue #95））。
[app_settings](data.md#T014) — アプリ全体の設定を持つ。秘密の値はOSの資格情報の保管に置き、ここに置かない。 項目ごとの値は中核が「設定を保存する」で検査してから保存する。 / 1行ずつ更新する。 / 削除しない。
なし

#### 設定を保存し、明暗を切り替え、左のメニューで画面を移る

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 画面を開いた。"]
  n1["色は晴天の色の名前（薄い青、ブランドの青、濃い青、リンクの青、灰色、緑、赤、黄、通知の色）ごとに明と暗の2つの値をCSSの変数で持ち、画面の根元のdata-theme属性で切り替える。"]
  n2["PCは設定（app_settings.theme）がsystemなら端末のprefers-color-schemeに合わせ、light・darkならその値にする。スマホアプリと公開ページは…"]
  n3["左のメニューは窓の高さに固定し、右の領域だけをスクロールする。メニューの項目にポインターを重ねても下線を引かず、背景の色だけを変える。"]
  n4["作成中・完了・失敗には、色に加えて文字のラベルを付ける。"]
  n5["設定の画面では、明暗・作業フォルダ・既定のAI・Claude CodeとCodexのそれぞれの既定のモデル・既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを、「設定を…"]
  n6["結果: どの画面も選んだ明暗で表示し、各色の意味は明暗で同じになる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

どの画面も選んだ明暗で表示し、各色の意味は明暗で同じになる。
[PCアプリの全体の枠と左のメニュー](ui.md#UI001) — 非該当。 / 接続の表示は状態「PCアプリから外へのつながりの状態」の状態をつながっている・つないでいる・つながっていないの文字で出し、つながっていないときは待っている本数も出す。<br>[設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）](ui.md#UI010) — 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 / コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

PCは設定の一覧を読むまでと、themeが無いときは端末に合わせる。
なし
なし

### 確認方法

[3階層の派生と、作成中の帯と、折りたたんだ枝があるマップを明と暗…](verification.md#C032) — 3階層の派生と、作成中の帯と、折りたたんだ枝があるマップを明と暗で開く。 / 画面を見て、色の名前ごとの値を調べる。 / 帯の長さが下限より長い動画で動画の長さに比例し、短い動画も下限の長さで出て、深いほど細い。各役割の色が明暗で同じ名前を使い、選んだ用語と切り出し点に黒が使われていない。隠れた本数が出る。<br>[設定が端末に合わせるで、端末が暗い表示である](verification.md#C033) — 設定が端末に合わせるで、端末が暗い表示である。 / 画面を開き、明を選び、右の領域を最後までスクロールし、左のメニューにポインターを重ねる。 / 初めは暗、明を選ぶと全ての画面が明になる。左のメニューは動かず、下線が出ない。<br>[projects_rootが無いままPCアプリを初めて起動する](verification.md#C041) — projects_rootが無いままPCアプリを初めて起動する。 / フォルダを選ぶ画面で既存の書き込めるフォルダを選び、設定で既定のAI・既定の声・キューを自動で進めるを0に変えて元の動画を1本頼む。 / フォルダを保存するまでほかの画面へ移れない。既定の値が保存され、依頼のagentとプロジェクトの声に入る。1本が終わるとキューはstoppedになる。<br>[スマホアプリと公開ページを、端末が暗い表示のまま開いている](verification.md#C056) — スマホアプリと公開ページを、端末が暗い表示のまま開いている。 / 開いたまま、端末の明暗を明に変え、また暗に戻す。 / 初めは暗で、端末を明にすると開いている画面が明に、暗に戻すと暗になる。明暗を選ぶ項目とボタンはどの画面にも無い。

<a id="F020"></a>
## 動画の中身を手直しする

### 目的と根拠

作り直さずに、間違いや分かりにくいところだけを直す。
[requirement/requirement-document.md の846行目](evidence.md#S021) — 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Codeに直しを頼むことの両方ができる。<br>[basic-design/basic-design-document.md の555行目](evidence.md#S036) — 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。<br>[detailed-design/research.md の19行目](evidence.md#S053) — - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の846行目](evidence.md#S021)

> 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Codeに直しを頼むことの両方ができる。

出典: [docs/requirement/requirement-document.md 846行目](../../requirement/requirement-document.md#L846)

[basic-design/basic-design-document.md の555行目](evidence.md#S036)

> 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。

出典: [docs/basic-design/basic-design-document.md 555行目](../../basic-design/basic-design-document.md#L555)

[detailed-design/research.md の19行目](evidence.md#S053)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。

出典: [docs/detailed-design/research.md 19行目](research.md#L19)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

### 開始条件と入力

動画がreadyで、その動画を対象にする待ち・作成中・取り消し中の依頼が無い。スマホからはPCとつながっている。
[記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。<br>[手直しを保存する（画面で直す）](interfaces.md#IF037) — 場面ごとの直した文字とナレーションの文を、内容の版と一緒に受ける。 / 保存後の内容の版と、声の作り直しの依頼のIDを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / expected_content_revision: integer 必須 NULL不可, 1以上。 / edits: array 必須 NULL不可, 1件以上。各要素はscene_id・target（textかnarration）・element_id・valueを持つ。scene_idはsection[data-scene]の値である。textのelement_idは、その場面の中の空白だけでない文字のトークン（scriptとstyleの中を除く）の0から始まる順番と、元のバイトのSHA-256の先頭12桁を「:」でつないだ文字列とする。narrationのelement_idは、その場面のlinesの0から始まる番号と、元の文のSHA-256の先頭12桁を「:」でつないだ文字列とする。ハッシュが今のファイルと違えばREVISION_CONFLICTを返す。textの書き戻しは&・<・>と改行しない空白だけを文字参照にし、書き戻した後の文字のトークンの数が変われば書き込まずINVALID_INPUTを返す。narrationは、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]の文（オブジェクトならそのtext）の値のバイトの範囲を求め、その範囲だけを<・>・&を文字参照にしないJSONの文字列で置き換える。置き換えた後に読み直し、その文のほかが変わっていなければ書き込む。同じ文が2回以上あっても指した文だけが変わる。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。 / 応答: saved: 書き込んだ。 (content_revision: integer 必須 NULL不可, 保存後の内容の版。; request_id: string 必須 NULL可, ナレーションを直したときの声の作り直しの依頼のUUID。文字だけならnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）](interfaces.md#IF001) — kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 / 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: kind: string 必須 NULL不可, root・derive・instruct_fixのどれか。 / project_id: string 必須 NULL不可, UUID。存在するプロジェクト。 / template_id: string 任意 NULL不可, UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。 / title: string 任意 NULL不可, kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。 / description: string 任意 NULL不可, kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。 / parent_video_id: string 任意 NULL不可, kind=deriveでは必須。readyの動画のUUID。 / cut_time_ms: integer 任意 NULL不可, kind=deriveでは必須。0以上で切り出し元のduration_ms未満。 / term: string 任意 NULL不可, kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / video_id: string 任意 NULL不可, kind=instruct_fixでは必須。readyの動画のUUID。 / instruction: string 任意 NULL不可, kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL可, claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 / model: string 任意 NULL可, 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。 / device_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 / 応答: success: 依頼と動画の行を確定した。 (request_id: string 必須 NULL不可, UUID。; video_id: string 必須 NULL不可, UUID。instruct_fixでは対象の動画のID。) / duplicate: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。 (request_id: string 必須 NULL不可, 既にある依頼のUUID。; video_id: string 必須 NULL不可, その依頼の動画のUUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。

### 処理の流れ

1. 手直しの画面を開くと、「記録を読み取る（マップ・キュー・一覧・手直しの中身）」のop=fix_contentで場面ごとの文字とナレーションの文と内容の版を取る。ナレーションはscript.jsonのlinesから、場面の文字はindex.htmlのsection[data-scene]から取り出す。場面の文字は、文字のトークンごとに、場面のID・場面の中の順番・種類（preの中はcode、ほかはtext）・元のバイトのハッシュ（SHA-256の先頭12桁）を返す（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」）。
2. 画面で直した保存は「手直しを保存する（画面で直す）」で行う。内容の版が一致しなければREVISION_CONFLICTを返す。
3. 文字だけの直しは、ファイルを一時ファイルに書いてから置き換え、内容の版を1増やす。PCの画面はHTMLを読み直す。読み直しは、op=mapの内容の版が上がったことで行うので、4と5の依頼が終わって版が上がったときも、開いている再生の枠を今の位置（新しい長さより後なら終わり）から読み直す（人が決めた（2026-12-08、PR #230 の質問で答えた））。
4. ナレーションの文を直したときは、同じ保存の中で画面での手直しの反映の依頼を作成キューに入れる。処理役は声と時間の情報を「motion-deck・local-ttsの命令を実行する」で作り直し、内容の版を1増やす。
5. 指示での手直しは「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」のkind=instruct_fixで依頼を作り、処理役は直す動画のフォルダを作業の場所にした依頼のagentのAIの新しいセッションで直す。依頼のmodelは元の動画の作成と同じ決め方にし、直す動画を作ったモデルは引き継がない（人が決めた（2026-12-07、issue #95））。処理役は始める前に動画のフォルダの写しを作り、作成のAIには、直したいことの前に「作り直さずに、直したいことに関わるところだけを直し、ナレーションを直したら声の道具で作り直して検査を通す」よう頼む決まった文を付けて送る。作成のAIが作り終えたら、画面での手直しの反映と同じくcheckでエラーが0件かを確かめてから長さを読み、内容の版を1増やす。checkが通らなければ失敗にして写しで戻す（人が決めた（2026-12-08、PR #227 の質問で答えた））。
6. 直した後に長さが変わったら、その動画の子の派生のneeds_cut_checkを1にし、マップに「切り出し点を確かめてください」と示す（学習者が決めた）。
7. YouTubeに上げた後に直した動画は、次の反映で上げ直す（公開の設計の「公開する・反映する・公開をやめる」）。
[videos](data.md#T002) — 元の動画と派生、切り出しの関係、長さ、内容の版、削除の印を持つ。 / 付け替え・削除・元に戻すは関係する行を1つのトランザクションで更新する。 / 掃除はまとまりのフォルダを消した後、行を1つのトランザクションで消す。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す

#### 動画の中身を手直しする

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 動画がreadyで、その動画を対象にする待ち・作成中・取り消し中の依頼が無い。スマホからはPCとつながっている。"]
  n1["手直しの画面を開くと、「記録を読み取る（マップ・キュー・一覧・手直しの中身）」のop=fix_contentで場面ごとの文字とナレーションの文と内容の版を取る。ナレーションはscript.js…"]
  n2["画面で直した保存は「手直しを保存する（画面で直す）」で行う。内容の版が一致しなければREVISION_CONFLICTを返す。"]
  n3["文字だけの直しは、ファイルを一時ファイルに書いてから置き換え、内容の版を1増やす。PCの画面はHTMLを読み直す。"]
  n4["ナレーションの文を直したときは、同じ保存の中で画面での手直しの反映の依頼を作成キューに入れる。処理役は声と時間の情報を「motion-deck・local-ttsの命令を実行する」で作り直し、…"]
  n5["指示での手直しは「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」のkind=instruct_fixで依頼を作り、処理役は直す動画のフォルダを作業の場所にした依頼のagent…"]
  n6["直した後に長さが変わったら、その動画の子の派生のneeds_cut_checkを1にし、マップに「切り出し点を確かめてください」と示す（学習者が決めた）。"]
  n7["YouTubeに上げた後に直した動画は、次の反映で上げ直す（公開の設計の「公開する・反映する・公開をやめる」）。"]
  n8["結果: 直した内容が動画に反映され、内容の版が増える。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

直した内容が動画に反映され、内容の版が増える。
[手直し（PCアプリ）](ui.md#UI006) — REVISION_CONFLICTは「動画が変わりました」と示して読み直す。STATE_CONFLICTは「この動画の依頼が進んでいます」と示す。ただし、前の画面での手直しの反映を写しで戻せずに写しが残って断られたとき（current_stateがfailedかcanceled）は、待っても抜けられないので「前の声の作り直しを戻せていません」と示し、PCアプリを開き直すと戻すこと（failedなら、キューの「もう一度試す」で作り直せること）を添える（人が決めた（2026-12-08、PR #220 の質問で答えた））。 / ナレーションを直した場面に「保存すると声を作り直します」と示す。保存中はボタンを無効にする。<br>[スマホアプリ 手直し](ui.md#UI015) — 「手直し（PCアプリ）」と同じ。 / PCとつながっていないときは手直しを送れないことを示す。

### 異常・競合・中断

保存の途中で止まったら、置き換え前のファイルか置き換え後のファイルのどちらかが残る（回復「画面での手直しの保存で、ファイルを書いている途中に止まった」）。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に動画のフォルダの写しをプロジェクトのフォルダの.lt-backup/<依頼のID>/に作り、失敗・取り消し・再起動の回復のときは写しで動画のフォルダを置き換えてから写しを消す（学習者が決めた）。戻す途中で止まったら、起動の回復で写しが残っていれば戻し直す（写しが正）。完了したら写しを消す。
[画面での手直しの保存で、ファイルを書いている途中に止まった](recovery.md#RC012) — 保存では、全てのファイルの一時ファイルを書き終えてから、置き換える組と新しい内容の版を記した記録のファイル（動画のフォルダの.fix-journal）を書き、置き換えて内容の版を増やし、記録のファイルを消す（追加の提案）。起動時に記録のファイルがあれば、残っている一時ファイルの置き換えを終え、内容の版が記録より小さければ記録の版にしてから、記録のファイルを消す。記録のファイルが無ければ一時ファイルを消す。 / 手直しの画面に、今のファイルの中身を示す。
なし

### 確認方法

[readyの動画がある](verification.md#C034) — readyの動画がある。 / 場面の文字だけを直して保存し、次にナレーションの文を直して保存する。 / 1回目は内容の版が1増えて依頼は作らない。2回目は声の作り直しの依頼が1件入り、完了後に内容の版がさらに増える。<br>[その動画の指示での手直しが待ちにある](verification.md#C035) — その動画の指示での手直しが待ちにある。 / 画面での手直しを保存する。 / STATE_CONFLICTを返し、ファイルと内容の版が変わらない。<br>[readyの動画があり、別の場面に同じナレーションの文が2回あり…](verification.md#C048) — readyの動画があり、別の場面に同じナレーションの文が2回あり、場面のsectionの中に<span>で分かれた見出しと&nbsp;を含むコードの行がある。 / 手直しの画面で見出しの後半の文字を「<全部> & 確かめる」に、ナレーションの1文を直して保存する。 / index.htmlは直した文字の範囲だけが&lt;・&gt;・&amp;で書かれ、ほかのバイトは変わらない。script.jsonは直した文の1行だけが変わり、もう一方の同じ文は変わらない。声の作り直しは直したシーンだけを作り直し、checkのエラーは0件になる。

<a id="F021"></a>
## PCアプリを起動し、終了する

### 目的と根拠

記録・子のプロセス・受け口・接続を決まった順番で用意し、止めるときに子のプロセスを残さない。
[requirement/requirement-document.md の910行目](evidence.md#S024) — - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 · 発言1）](#src-01)）<br>[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の910行目](evidence.md#S024)

> - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 · 発言1）](#src-01)）

出典: [docs/requirement/requirement-document.md 910行目](../../requirement/requirement-document.md#L910)

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

### 開始条件と入力

このPCに学習者がログインしている。
[中核から画面への知らせ](interfaces.md#IF019) — eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。 connection_changedを受けたら、作成のAIのモデルの一覧（op=agent_models）も読み直す（人が決めた（2026-12-07、PR #196））。 / 受け取りの確認は無い。 / 非該当（片方向）。関数の呼出しであり、終了値は非該当である。 / 入力: event: string 必須 NULL不可, queue_changed・map_changed・connection_changed・publication_changed・notice・device_paired・device_unpaired のどれか（6つ目のdevice_pairedは人が決めた（2026-12-09、PR #254 の質問で答えた）。7つ目のdevice_unpairedは人が決めた（2026-12-12、#261 の質問で答えた））。 / data: object 必須 NULL不可, project_id・request_id・video_id・agent・state・message・device_id・nameのうち、その知らせに要るものだけ。device_idとnameはdevice_pairedのときだけ入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。device_unpairedにはdevice_idだけを入れる（人が決めた（2026-12-12、#261 の質問で答えた））。agentはconnection_changedのときのclaude_codeかcodex。取り次ぎ役とのつながりの変化もconnection_changedで知らせ、agentを入れずにstateだけを入れる（人が決めた（2026-12-09、PR #244 の質問で答えた））。 / 応答: delivered: 画面へ送った。受け取りの確認は無い。 () / 最大サイズ: 1通は64KiB以下とし、dataには対象のIDだけを入れる。device_pairedだけは、開いている窓に名前を示すため、IDに加えてスマホの名前（name、1〜40文字）を入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。

### 処理の流れ

1. 二重起動はWailsのSingleInstanceOptionsで確かめ、2つ目は既にある窓を前に出して終わる（判断「処理役が同時に2本を実行しないことを、表queue_contro…」）。
2. アプリのデータのフォルダ（表app_data_folder）を作り、tmp/を空にし、logs/app.logを開く。
3. SQLiteのアプリの記録を開いて移行し（表app_settingsの移行の規則。声の表もこの版の並びに入れ、版の番号は本体の並びで続ける）、起動時の回復（回復「作成中の依頼の実行中に、PCアプリかOSが止まった」・回復「画面での手直しの保存で、ファイルを書いている途中に止まった」と、声の詳細設計の声の登録の回復）を、処理役と画面の受付より前に行う。移行に失敗したら処理役と受付を始めない。
4. 同梱のmotion-deckとlocal-ttsを版ごとに展開する（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。展開できなければ、手順2・3の失敗と同じく処理役と受付を始めず、起動の失敗の画面を出す。今の版を展開できた後に、runtime/<名前>/の直下の今の版でない版のフォルダを消す（local-ttsの古い版の.venvも一緒に消え、次にuvが作り直す）。消すのはアプリが作った版のフォルダだけで、リンクはたどらない。消せなくても起動は止めず、ログに残して次の起動でまた消す（人が決めた、2026-12-07、PR #205）。接続の部品がagents/に無ければnpm ciで取り込み、終わるまで作成のAIを使う依頼を取り出さない（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。
5. PCの性能を調べてエンジンを勧める（声の詳細設計。5秒で打ち切る）。既定の声が録音から作った声なら、その声があるかを道具の確かめに入れる。
6. 資格情報の保管（表os_credentials）を読む。中核は127.0.0.1の空いているポートで1つの受け口を開き、/tool/でアプリの道具（「作成のAIにアプリの道具を提供する」）を、/embed/でYouTubeの埋め込みのページ（判断「動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…」）を配る。local-ttsの音声のサーバーは、local-ttsが決めるポートで、声を作るときにだけ動く（「作成の処理役が依頼を1本ずつ処理する」）。
7. 画面を開き、relayがあれば取り次ぎ役につなぎ（「取り次ぎ役との常時の接続（PC）」）、処理役を起こす。処理役は道具を確かめてから依頼を取り出す（「作成の処理役が依頼を1本ずつ処理する」）。
8. 終了では、新しい依頼の取り出しを止め、実行中の依頼があればsession/cancelを送り、5秒待ってから子のプロセスをプロセスグループごと止め、その依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にする。次に音声のサーバーを止め、声の道具voice_speakが中核で続けている合成を止めて、子のプロセスと一時のフォルダの片付けが終わるまで5秒まで待つ（声の詳細設計（人が決めた、2026-12-07、PR #189））。その後に取り次ぎ役との接続を閉じ、記録を閉じる（追加の提案）。
[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[queue_control](data.md#T006) — 作成キューの運転の状態と実行枠を1行で持つ。 / 実行枠の確保と解放は、依頼の状態の更新と同じトランザクションで行う。 / 削除しない。<br>[app_settings](data.md#T014) — アプリ全体の設定を持つ。秘密の値はOSの資格情報の保管に置き、ここに置かない。 項目ごとの値は中核が「設定を保存する」で検査してから保存する。 / 1行ずつ更新する。 / 削除しない。<br>[os_credentials](data.md#T024) — このPCのOSの資格情報の保管（macOSはキーチェーン、Windowsは資格情報マネージャー）の項目である。サービスの名前はlearning-treeとし、アカウントの名前を列として示す。 / 1項目ずつ書き換える。 / YouTubeのアカウントを外したときにyoutubeを消す。<br>[app_data_folder](data.md#T025) — アプリのデータのフォルダ（判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」）の中身である。場所ごとに列として示す。 / 起動のときに無ければ作る。 / アプリを消すときに学習者がフォルダごと消す。
なし

#### PCアプリを起動し、終了する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: このPCに学習者がログインしている。"]
  n1["二重起動はWailsのSingleInstanceOptionsで確かめ、2つ目は既にある窓を前に出して終わる（判断「処理役が同時に2本を実行しないことを、表queue_contro…」）。"]
  n2["アプリのデータのフォルダ（表app_data_folder）を作り、tmp/を空にし、logs/app.logを開く。"]
  n3["SQLiteのアプリの記録を開いて移行し（表app_settingsの移行の規則。声の表もこの版の並びに入れ、版の番号は本体の並びで続ける）、起動時の回復（回復「作成中の依頼の実行中に、PCア…"]
  n4["同梱のmotion-deckとlocal-ttsを版ごとに展開する（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。展開できなければ、手順2・3の失敗と同じく処理…"]
  n5["PCの性能を調べてエンジンを勧める（声の詳細設計。5秒で打ち切る）。既定の声が録音から作った声なら、その声があるかを道具の確かめに入れる。"]
  n6["資格情報の保管（表os_credentials）を読む。中核は127.0.0.1の空いているポートで1つの受け口を開き、/tool/でアプリの道具（「作成のAIにアプリの道具を提供する」）を、…"]
  n7["画面を開き、relayがあれば取り次ぎ役につなぎ（「取り次ぎ役との常時の接続（PC）」）、処理役を起こす。処理役は道具を確かめてから依頼を取り出す（「作成の処理役が依頼を1本ずつ処理する」）。"]
  n8["終了では、新しい依頼の取り出しを止め、実行中の依頼があればsession/cancelを送り、5秒待ってから子のプロセスをプロセスグループごと止め、その依頼を遷移「running → fail…"]
  n9["結果: 画面が出て、処理役が待ちの依頼を取り出せる。終了の後に子のプロセスが残らない。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
  n8 --> n9
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

画面が出て、処理役が待ちの依頼を取り出せる。終了の後に子のプロセスが残らない。
[PCアプリの全体の枠と左のメニュー](ui.md#UI001) — 非該当。 / 接続の表示は状態「PCアプリから外へのつながりの状態」の状態をつながっている・つないでいる・つながっていないの文字で出し、つながっていないときは待っている本数も出す。<br>[設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）](ui.md#UI010) — 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 / コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。

### 異常・競合・中断

終了の途中で止まった場合は、次の起動で回復「作成中の依頼の実行中に、PCアプリかOSが止まった」が実行中の依頼を失敗にする。受け口のポートが開けなければ作成のAIを使う依頼を取り出さず、画面に理由を示す。同梱のmotion-deckとlocal-ttsを展開できなければ、起動の失敗の画面を出し、処理役と受付を始めない（人が決めた、2026-12-07、PR #205）。古い版のフォルダを消せなければ、起動は止めずにログに残し、次の起動でまた消す（人が決めた、2026-12-07、PR #205）。
[作成中の依頼の実行中に、PCアプリかOSが止まった](recovery.md#RC001) — 起動の回復処理で、処理役を始める前に、runningの依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にし、ログに「PCアプリが止まったため中断した」と書き、実行枠を空ける。 / 作成キューに失敗と理由を示す。スマホから頼んだ依頼は、取り次ぎ役とつながった後に失敗を知らせる。<br>[画面での手直しの保存で、ファイルを書いている途中に止まった](recovery.md#RC012) — 保存では、全てのファイルの一時ファイルを書き終えてから、置き換える組と新しい内容の版を記した記録のファイル（動画のフォルダの.fix-journal）を書き、置き換えて内容の版を増やし、記録のファイルを消す（追加の提案）。起動時に記録のファイルがあれば、残っている一時ファイルの置き換えを終え、内容の版が記録より小さければ記録の版にしてから、記録のファイルを消す。記録のファイルが無ければ一時ファイルを消す。 / 手直しの画面に、今のファイルの中身を示す。
[WindowsのPCで、Wails v3の画面、go-keyri…](evidence.md#U032) — 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、local-tts（NVIDIAのGPUとCUDAが要る）での声の作成、パスの区切りの違い、作成のAIの設定の分け方（CODEX_HOMEの中のauth.jsonのリンクは権限が要る場合がある）が動くか。 / Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。 / 検証: WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsで動くことは確かめないままとし、macOSで確かめた処理だけを動く処理として扱う。

### 確認方法

[待ちの依頼が1件あり、このPCのPATHからFFmpegを外して…](verification.md#C049) — 待ちの依頼が1件あり、このPCのPATHからFFmpegを外してある。 / PCアプリを起動し、FFmpegを入れ直してから依頼を追加する。 / FFmpegが無い間は依頼がwaitingのまま取り出されず、PCの画面にFFmpegが足りないことと入れ方が示される。入れ直した後の処理役の起動で、待ちの依頼が上から取り出される。

<a id="F022"></a>
## 取り次ぎ役と画面を配備し、PCの鍵を作り直す

### 目的と根拠

学習者のCloudflareのアカウントに取り次ぎ役と2つの画面を置き、取り次ぎ役がこのPCだけを受け付けるようにする。
[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。<br>[detailed-design/research.md の161行目](evidence.md#S062) — - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。<br>[detailed-design/research.md の163行目](evidence.md#S063) — - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。<br>[detailed-design/research.md の195〜197行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。<br>- 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。
[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

[detailed-design/research.md の161行目](evidence.md#S062)

> - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。

出典: [docs/detailed-design/research.md 161行目](research.md#L161)

[detailed-design/research.md の163行目](evidence.md#S063)

> - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。

出典: [docs/detailed-design/research.md 163行目](research.md#L163)

[detailed-design/research.md の195〜197行目](evidence.md#S072)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。
> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

出典: [docs/detailed-design/research.md 195行目](research.md#L195)

### 開始条件と入力

学習者のドメインのゾーンがCloudflareのアカウントにあり、ネームサーバーがCloudflareである（登録先はどこでもよい）。
学習者がwrangler loginを済ませている。
[取り次ぎ役と画面を配備する（配備の命令）](interfaces.md#IF042) — 公開の住所と、PCの鍵を作り直すかと、上げずに確かめるだけかを受ける。wranglerのログイン（wrangler login）は学習者が先に済ませる。 / 配備した版のID、スマホアプリと公開ページの住所、pc_idを表示し、終了値0で終わる。失敗は理由を表示し、0以外で終わる。 / wranglerにログインしていなければWRANGLER_LOGIN（終了値2）、住所のゾーンがアカウントに無ければDOMAIN_NOT_FOUND（終了値3。配備の前に確かめ、何も変えない。人が決めた（2026-12-09、#69 の質問で答えた））、配備が失敗すればDEPLOY_FAILED（終了値4）、配備の前に資格情報の保管を読み書きできなければKEYRING_FAILED（終了値5）を表示する。 / 入力: public_host: string 必須 NULL不可, 小文字の英数字・ハイフン・ドットの住所。Cloudflareのアカウントにあるゾーンの中で、まだ使っていないもの。公開ページ・PC・スマホアプリの窓口をこの1つで受ける。 / rekey: boolean 任意 NULL不可, 既定はfalse。trueならPCの鍵を作り直す。 / dry_run: boolean 任意 NULL不可, 既定はfalse。trueならwrangler deploy --dry-runで試し、資格情報の保管を書かない。 / 応答: deployed: 配備した。資格情報の保管には新しい値がrelay_nextとして残り、PCアプリが次につないだときにrelayへ移す。 (version_id: string 必須 NULL不可, Workersの版のID。; public_url: string 必須 NULL不可, https://公開の住所。; pc_id: string 必須 NULL不可, UUID。) / wrangler_login: wranglerにログインしていない。何も変えていない。 (code: string 必須 NULL不可, WRANGLER_LOGIN固定。) / domain_not_found: ドメインがアカウントに無い。何も変えていない。 (code: string 必須 NULL不可, DOMAIN_NOT_FOUND固定。) / deploy_failed: 配備が失敗した。Cloudflareの版は前のままで、資格情報の保管にはrelay_nextだけが残る。 (code: string 必須 NULL不可, DEPLOY_FAILED固定。; message: string 必須 NULL不可, wranglerの出力の最後の20行。) / keyring_failed: 配備の前に資格情報の保管を読めないか、relay_nextを書けなかった。Cloudflareは変えていない。 (code: string 必須 NULL不可, KEYRING_FAILED固定。) / 最大サイズ: 非該当。

### 処理の流れ

1. 住所の形、wranglerのログイン、住所のゾーンがアカウントにあるかを、この順に確かめる（「取り次ぎ役と画面を配備する（配備の命令）」）。
2. 資格情報の保管にrelayがあり、その住所が今回の公開の住所と同じなら、そのpc_idとPCの鍵を使う。無いか、住所が違う（手元の試しの取り次ぎ役など）なら初めての配備として、PCの鍵を32バイトの暗号の乱数で、pc_idをUUIDの版4で作る。--rekeyならPCの鍵だけを作り直す。初めての配備では取り次ぎ役の記録が空になるため、PCのdevicesを全てrevokedにし、スマホをつなぎ直すよう示す（PCのdevicesの表を作るスマホとつなぐ issue（#74〜#76）で配備の命令に足す。人が決めた（2026-12-09、#69 の質問で答えた））。#75 で配備の命令に足した。新しいpc_idを作ったときは、配備の前にrelay_nextと一緒に「まだ外していない」印（資格情報の保管のrelay_unpair）を置く。配備が成功し、dry-runでなく、配備したpc_idが印のpc_idと同じときにスマホを外し、外せたら印を消す。そのため、1回目の配備が（Cloudflareに届いたかによらず）失敗した後のやり直しでも、成功したときに1回だけ外し、外した後の配備し直し（relay_nextをrelayへ移す前を含む）と--rekeyとdry-runでは外さない（人が決めた（2026-12-09、PR #254 の質問で答えた））。ただし、新しい住所への配備が失敗して印が残ったまま--rekeyで配備し直したときは、そのpc_idのスマホをまだ外していないので外す。外せなかったときは印を残し、次の配備でもう一度外す。印を消せなかったときは注意を出す（人が決めた（2026-12-09、PR #254 の質問で答えた））。アプリの記録のファイルが無ければ開かず、作らない（人が決めた（2026-12-09、PR #254 の質問で答えた））。外せなかったときは、配備は済んでいるので終了値を0のままにして注意を出す（人が決めた（2026-12-09、PR #254 の質問で答えた））。PCの鍵は32バイトの乱数の小文字の16進（64文字）とし、PC_KEY_SHA256はその文字列のSHA-256の16進とする（人が決めた（2026-12-09、PR #241 の質問で答えた））。
3. 秘密の値を送るとき（初めての配備・--rekey・relay_nextが残っているとき）だけ、今回の値をrelay_nextとして資格情報の保管に書く（表os_credentials）。relayが同じ住所でrelay_nextが無ければ、送らず書かない（PR #241 の見直しの指摘で直した）。
4. 表relay_wrangler_configの雛形に公開の住所を入れて設定を作り、wrangler deploy --secrets-fileで、まとめた取り次ぎ役と公開ページと秘密の値（表relay_secrets）を1つの版として配備する。秘密の値は初めての配備と--rekeyのときだけ渡す（Cloudflareは秘密の値を版をまたいで残す）。
5. 配備が成功したら、版のIDと住所を表示する。relay_nextはrelayへ移さない。ただし今回の値がrelayと同じなら、relay_nextは要らないので配備の命令が消す（人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。PCアプリが次につなぐとき、relay_nextの住所がrelayと違うか、relayの鍵がUNAUTHORIZEDになれば、relay_nextでつなぎ、hello_okを受けたらrelay_nextをrelayへ移して消す（回復「配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…」。新しい鍵で通ったことを確かめてから移すため。本物の配備で確かめた）。
6. 無料の枠の見積もり：Workersの要求は1日10万件まで。公開ページの静的ファイルはWorkerを通さずに配るので数えない（「住所と経路で静的ファイルと窓口に振り分ける」）。Durable Objectsへの要求も1日10万件までで、PCの生存確認は取り次ぎ役が起こさずに答える。スマホの操作と公開の窓口の要求を合わせても枠に収まる（追加の提案）。
[relay_wrangler_config](data.md#T022) — 取り次ぎ役のWorkerの設定（wrangler.jsonc）である。配備の命令が雛形にドメインを入れて作る（「取り次ぎ役と画面を配備する（配備の命令）」）。項目ごとの値を列として示す。 / 配備の命令が配備のたびに作り直す。 / 削除しない。<br>[relay_secrets](data.md#T023) — 取り次ぎ役のWorkerの秘密の値である。配備の命令がwrangler deploy --secrets-fileで、コードと同じ版に入れる。 / PC_IDとPC_KEY_SHA256は初めての配備と--rekeyのときに配備の命令が入れる。FCM_SERVICE_ACCOUNTは学習者のFirebaseのプロジェクトを用意するときに入れる。入れない値は変わらない。 / 削除しない。<br>[os_credentials](data.md#T024) — このPCのOSの資格情報の保管（macOSはキーチェーン、Windowsは資格情報マネージャー）の項目である。サービスの名前はlearning-treeとし、アカウントの名前を列として示す。 / 1項目ずつ書き換える。 / YouTubeのアカウントを外したときにyoutubeを消す。<br>[app_data_folder](data.md#T025) — アプリのデータのフォルダ（判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」）の中身である。場所ごとに列として示す。 / 起動のときに無ければ作る。 / アプリを消すときに学習者がフォルダごと消す。
なし

#### 取り次ぎ役と画面を配備し、PCの鍵を作り直す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 学習者のドメインのゾーンがCloudflareのアカウントにあり、ネームサーバーがCloudflareである（登録先はどこでもよい）。 / 学習者がwrangler loginを済ませ…"]
  n1["住所の形、wranglerのログイン、住所のゾーンがアカウントにあるかを、この順に確かめる（「取り次ぎ役と画面を配備する（配備の命令）」）。"]
  n2["資格情報の保管にrelayがあり、その住所が今回の公開の住所と同じなら、そのpc_idとPCの鍵を使う。無いか、住所が違う（手元の試しの取り次ぎ役など）なら初めての配備として、PCの鍵を32バ…"]
  n3["秘密の値を送るとき（初めての配備・--rekey・relay_nextが残っているとき）だけ、今回の値をrelay_nextとして資格情報の保管に書く（表os_credentials）。relayが同じ住所でrelay_nextが無…"]
  n4["表relay_wrangler_configの雛形に公開の住所を入れて設定を作り、wrangler deploy --secrets-fileで、まとめた取り次ぎ役と公開ページと秘密の値（表r…"]
  n5["配備が成功したら、版のIDと住所を表示する。relay_nextはrelayへ移さない。PCアプリが次につなぐとき、relay_nextの住所がrelayと違うか、relayの鍵がUNAUTH…"]
  n6["無料の枠の見積もり：Workersの要求は1日10万件まで。公開ページの静的ファイルはWorkerを通さずに配るので数えない（「住所と経路で静的ファイルと窓口に振り分ける」）。Durable …"]
  n7["結果: 公開ページとスマホアプリの窓口が公開の住所で受け、PCは取り次ぎ役につながる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

公開ページとスマホアプリの窓口が公開の住所で受け、PCは取り次ぎ役につながる。
[設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）](ui.md#UI010) — 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 / コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。

### 異常・競合・中断

配備が失敗したら、Cloudflareは前の版のままで、relay_nextだけが残る。PCアプリはrelay_nextでつなげなければrelayのままつなぐ。前の版に戻すときはwrangler rollbackを使う（Durable Objectsの移行の前の版には戻せない）。
[配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…](recovery.md#RC014) — 中核は、relay_nextの住所がrelayと違えば先にrelay_nextで、同じ住所ならrelayの鍵がUNAUTHORIZEDになったときにrelay_nextでつなぎ直す。hello_okを受けたら、relay_nextをrelayへ移して消す。relay_nextがrelayと同じ値なら、次の配備の命令が配備の成功の後に消す（人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。 / PCの設定に取り次ぎ役との接続の状態を示す。どちらの鍵も通らなければ「取り次ぎ役の鍵が合いません。配備の命令を実行し直してください」と示す。
なし

### 確認方法

[取り次ぎ役を配備し、PCがつながっている](verification.md#C051) — 取り次ぎ役を配備し、PCがつながっている。 / 配備の命令を--rekeyで実行し、Cloudflareへの配備が終わった直後、relayへの入れ替えの前に命令を止める。 / 取り次ぎ役が30秒以内にalarmで古い鍵の接続を1008で閉じ、PCはそれを失敗として扱い、relayの鍵でUNAUTHORIZEDを受け、relay_nextの鍵でつなぎ直してrelayへ移す。スマホの鍵と知らせの届け先はそのまま使える。<br>[配備の命令で取り次ぎ役を配備し、PCが接続している](verification.md#C050) — 配備の命令で取り次ぎ役を配備し、PCが接続している。 / 別の鍵、鍵なし、正しい鍵で別のpc_idの3通りで/pc/connectにつなぎ、その後に配備の命令を--rekeyでもう一度実行する。 / 別の鍵と鍵なしはWebSocketにする前にHTTPの401とUNAUTHORIZEDで断り、正しい鍵で別のpc_idはUNAUTHORIZEDのrejectedを返して接続を閉じる（PR #249 で「取り次ぎ役との常時の接続（PC）」のエラーと終了値に合わせて直した）。どの場合も登録したPCの接続は続く。配備し直した後は古い鍵の接続が断たれ、PCは資格情報の保管の新しい鍵でつなぎ直す。

<a id="F023"></a>
## スマホアプリを作って入れ、公開ページを配る

### 目的と根拠

スマホアプリを学習者の端末に入れて知らせを受けられるようにし、公開ページを安全に配って新しい版に切り替える。
[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。<br>[detailed-design/research.md の163行目](evidence.md#S063) — - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。<br>[detailed-design-ops/research.md の27行目](evidence.md#S067) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design/research.md の178〜185行目](evidence.md#S070) — - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。<br>- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。<br>[detailed-design/research.md の186〜194行目](evidence.md#S071) — - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。<br>- 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。<br>- 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。<br>- 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。<br>- 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。<br>- 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。<br>- 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。<br>- 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。<br>- 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。
[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

[detailed-design/research.md の163行目](evidence.md#S063)

> - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。

出典: [docs/detailed-design/research.md 163行目](research.md#L163)

[detailed-design-ops/research.md の27行目](evidence.md#S067)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](../ops/research.md#L27)

[detailed-design/research.md の178〜185行目](evidence.md#S070)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

出典: [docs/detailed-design/research.md 178行目](research.md#L178)

[detailed-design/research.md の186〜194行目](evidence.md#S071)

> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。
> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。
> - 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。
> - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。
> - 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。
> - 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。
> - 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。
> - 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。
> - 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。

出典: [docs/detailed-design/research.md 186行目](research.md#L186)

### 開始条件と入力

取り次ぎ役と画面を配備してある（「取り次ぎ役と画面を配備し、PCの鍵を作り直す」）。
[住所と経路で静的ファイルと窓口に振り分ける](interfaces.md#IF041) — 住所（Host）、経路、方法を受ける。Workerが受けるのは窓口の経路（/api/・/pc/・/pub/）だけで、/api/（スマホアプリ）・/pc/（PC）・/pub/（公開ページ）を、それぞれの窓口（「取り次ぎ役との常時の接続（PC）」〜「知らせの受け取りを登録する」と公開の設計の窓口）に渡す。公開の住所でない住所の要求はWorkerに届かない（custom_domainは完全に一致した住所だけを受け、workers_devとpreview_urlsはfalseにする）ので、Workerは住所を確かめない。ほかの経路は、Cloudflareが公開ページの静的ファイルをWorkerを通さずに返し、ファイルが無ければindex.htmlを返す（not_found_handling=single-page-application。学習者が決めた。静的ファイルの要求は無料で、Workerの1日の枠を使わない）。 / 静的ファイルの見出しは公開ページのpublic/_headersで付ける：Strict-Transport-Security: max-age=31536000、X-Content-Type-Options: nosniff、Referrer-Policy: strict-origin-when-cross-origin（YouTubeの埋め込みはRefererが無いと再生できないため）、X-Robots-Tag: noindex, nofollow、Content-Security-Policy（default-src 'self'; script-src 'self' https://www.youtube.com; frame-src https://www.youtube.com; img-src 'self' https://i.ytimg.com data:; connect-src 'self'; style-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'）。Cache-Controlは付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せる（経路の配列では無いファイルにもindex.htmlが返るため、長く覚える指定を付けない）。窓口の答えにはWorkerが同じ見出しとCache-Control: no-storeを付ける。 / Workerに届いた経路が窓口の表に無いときは404とNOT_FOUNDのJSONを返す。静的ファイルが無い経路には、HTMLの要求でなくてもindex.htmlを200で返す（run_worker_firstが経路の配列のため、not_found_handlingがどの要求にも働く）。窓口の経路に許されない方法は405とMETHOD_NOT_ALLOWEDを返す。 / 入力: host: string 必須 NULL不可, 公開の住所。ほかはWorkerに届かない（custom_domainは完全に一致した住所だけを受ける）。workers_devとpreview_urlsはfalseにする。Workerは住所を確かめない。 / path: string 必須 NULL不可, /で始まる経路。 / method: string 必須 NULL不可, 静的ファイルはGETとHEAD。窓口は各窓口に従う。 / 応答: asset: 静的ファイルを返した。 (status: integer 必須 NULL不可, 200か304。; cache_control: string 必須 NULL不可, 上の種類ごとの値。) / app_shell: ファイルが無い経路の要求にindex.htmlを返した（HTMLの要求に限らない）。 (status: integer 必須 NULL不可, 200。) / api: 窓口に渡した。答えは窓口が決める。 () / not_found: 経路が窓口の表に無い。 (status: integer 必須 NULL不可, 404。; code: string 必須 NULL不可, NOT_FOUND固定。) / method_not_allowed: 窓口の経路に許されない方法である。 (status: integer 必須 NULL不可, 405。; code: string 必須 NULL不可, METHOD_NOT_ALLOWED固定。) / 最大サイズ: 静的ファイルは1つ25MiBまで（Workersの静的ファイルの上限）。窓口の上限は各窓口に従う。<br>[知らせの受け取りを登録する](interfaces.md#IF034) — FCMのトークンと、作成が終わったとき・失敗したときの知らせの有効・無効を送る。スマホアプリの中のGoが、つないだときとトークンが変わったときと、設定の「お知らせ」の区画のスイッチ「できたら知らせる」を切り替えたときに送る。知らせの有効・無効は、スイッチの値（phone_storageのnotify_enabled）で2つを同じにし、オフでもトークンは残して両方falseで送る（人が決めた（2026-12-12、#293 の質問で答えた））。 / 保存したことを返す。 / INVALID_INPUT、UNAUTHORIZED、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。 / 入力: fcm_token: string 必須 NULL可, FCMの登録トークン。英数字と:・.・-・_の20〜4096文字。nullなら届け先を消す（知らせをやめる）。 / notify_done: boolean 必須 NULL不可, 作成が終わったときに知らせる。 / notify_failed: boolean 必須 NULL不可, 失敗したときに知らせる。 / 応答: saved: 保存した。 () / unauthorized: 鍵が無効である。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 4KiB以下。

### 処理の流れ

1. 画面はTypeScriptとReactで書き、共通の部品（晴天の色の変数、再生の枠、マップ）をスマホアプリと公開ページで共有する。スマホアプリの画面はWailsのアプリに埋め込み、公開ページはViteで取り次ぎ役のassets/にまとめる（public/_headersも写る）。
2. スマホアプリはWails v3でAndroidのAPK（パッケージ名は学習者が決める。基盤ではtokyo.yukihi.learningtree、Android 7.0以上）とiPhoneのアプリに作る。AndroidはMacからAPKを直接入れ、iPhoneは無料のアカウントで入れる（ストアに出さない）。
3. スマホアプリが話しかける住所（公開の住所）は、APKを作るときに埋め込む（基盤ではgo build -ldflags "-X main.relayBase=https://公開の住所"）。住所を変えたらAPKを作り直して入れ、つなぎ直す。
4. スマホアプリは学習者のFirebaseのプロジェクトの設定（google-services.json）を持つ。起動するとAndroidの知らせのチャンネルcreation_highを作り（前の版のチャンネルcreationは重要度が既定で、Androidはアプリから重要度を上げさせないので消す。creationを切っていた人はcreation_highも切った状態で作る。#297）、Android 13以上では知らせの許可を求め、FCMのトークンを取ってアプリの中のGoに渡す。Goは、つないであれば「知らせの受け取りを登録する」でトークンを取り次ぎ役に置く。
5. 公開ページの静的ファイルはWorkerを通さずに配り、見出しは_headersで付ける。Workerは窓口だけを住所と経路で振り分ける（「住所と経路で静的ファイルと窓口に振り分ける」）。
6. 新しい版は回復「新しい版の取り次ぎ役と公開ページを配備した」に従って切り替える。
7. Androidの端末の戻る操作は、アプリの中で1つ前の画面に戻り、最初の画面ではアプリを閉じる（追加の提案）。
[phone_storage](data.md#T026) — スマホアプリが端末に持つ値である。スマホの鍵はアプリの中のGoが端末の暗号化した保管（WailsのMobile.SecureSet、名前learning-tree.device）に1つのJSONで置き、画面には渡さない。表示の明暗は端末に合わせるので保存しない（人が決めた（2026-12-07、PR #209））。公開ページは端末に何も保存しない。 / 1項目ずつ書き換える。 / 外したとき（「スマホの操作を取り次ぐ」のop=unpair_selfか、UNAUTHORIZEDを受けたとき）にdevice_idとdevice_tokenを消す。<br>[relay_wrangler_config](data.md#T022) — 取り次ぎ役のWorkerの設定（wrangler.jsonc）である。配備の命令が雛形にドメインを入れて作る（「取り次ぎ役と画面を配備する（配備の命令）」）。項目ごとの値を列として示す。 / 配備の命令が配備のたびに作り直す。 / 削除しない。
なし

#### スマホアプリを作って入れ、公開ページを配る

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 取り次ぎ役と画面を配備してある（「取り次ぎ役と画面を配備し、PCの鍵を作り直す」）。"]
  n1["画面はTypeScriptとReactで書き、共通の部品（晴天の色の変数、再生の枠、マップ）をスマホアプリと公開ページで共有する。スマホアプリの画面はWailsのアプリに埋め込み、公開ページは…"]
  n2["スマホアプリはWails v3でAndroidのAPK（パッケージ名は学習者が決める。基盤ではtokyo.yukihi.learningtree、Android 7.0以上）とiPhoneのア…"]
  n3["スマホアプリが話しかける住所（公開の住所）は、APKを作るときに埋め込む（基盤ではgo build -ldflags &quot;-X main.relayBase=https://公開の住所&quot;）。住所…"]
  n4["スマホアプリは学習者のFirebaseのプロジェクトの設定（google-services.json）を持つ。起動するとAndroidの知らせのチャンネルcreation_highを作り（前の版のチャンネルcreationは…"]
  n5["公開ページの静的ファイルはWorkerを通さずに配り、見出しは_headersで付ける。Workerは窓口だけを住所と経路で振り分ける（「住所と経路で静的ファイルと窓口に振り分ける」）。"]
  n6["新しい版は回復「新しい版の取り次ぎ役と公開ページを配備した」に従って切り替える。"]
  n7["Androidの端末の戻る操作は、アプリの中で1つ前の画面に戻り、最初の画面ではアプリを閉じる（追加の提案）。"]
  n8["結果: スマホアプリが学習者の端末で動き、作成の知らせを受ける。公開ページは公開の住所で開け、スマホの鍵は公開ページから読めない。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G006"></a>

#### PC・Cloudflare・スマホ・YouTubeの配置

どの部分がどこで動き、どの経路でつながるかを示す。住所と経路の規則は「住所と経路で静的ファイルと窓口に振り分ける」、起動の順番は「PCアプリを起動し、終了する」、配備は「取り次ぎ役と画面を配備し、PCの鍵を作り直す」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart LR
  subgraph PC[学習者のPC]
    UI[PCの画面] --> CORE[中核]
    CORE --> DB[(アプリの記録)]
    CORE --> AG[作成のAIの部品]
    AG --> TOOL[アプリの道具]
    TOOL --> LOOP[127.0.0.1の受け口]
    LOOP --> CORE
    CORE --> MD[motion-deckとlocal-tts]
    CORE --> KC[資格情報の保管]
  end
  subgraph CF[Cloudflare 公開の住所]
    AS[静的ファイル Workerを通さない]
    RT[Worker 窓口の経路の振り分け] --> DO[(Durable Object)]
  end
  PH[スマホアプリ Android・iPhone] -->|/api/ 公開の住所| RT
  PUB[公開ページを見る人] -->|ページ| AS
  PUB -->|/pub/| RT
  CORE -->|/pc/ WSS| RT
  CORE -->|アップロード| YT[YouTube]
  PH -. 埋め込み .-> YT
  PUB -. 埋め込み .-> YT
  DO -. FCM .-> FB[Firebase] -. 知らせ .-> PH
```

</details>


どの部分がどこで動き、どの経路でつながるかを示す。住所と経路の規則は「住所と経路で静的ファイルと窓口に振り分ける」、起動の順番は「PCアプリを起動し、終了する」、配備は「取り次ぎ役と画面を配備し、PCの鍵を作り直す」にある。

> 「スマホアプリを作って入れ、公開ページを配る」 — スマホアプリを学習者の端末に入れて知らせを受けられるようにし、公開ページを安全に配って新しい版に切り替える。

> 「住所と経路で静的ファイルと窓口に振り分ける」 — 住所（Host）、経路、方法を受ける。Workerが受けるのは窓口の経路（/api/・/pc/・/pub/）だけで、/api/（スマホアプリ）・/pc/（PC）・/pub/（公開ページ）を、それぞれの窓口（「取り次ぎ役との常時の接続（PC）」〜「知らせの受け取りを登録する」と公開の設計の窓口）に渡す。公開の住所でない住所の要求はWorkerに届かない（custom_domainは完全に一致した住所だけを受け、workers_devとpreview_urlsはfalseにする）ので、Workerは住所を確かめない。ほかの経路は、Cloudflareが公開ページの静的ファイルをWorkerを通さずに返し、ファイルが無ければindex.htmlを返す（not_found_handling=single-page-application。学習者が決めた。静的ファイルの要求は無料で、Workerの1日の枠を使わない）。 / 静的ファイルの見出しは公開ページのpublic/_headersで付ける：Strict-Transport-Security: max-age=31536000、X-Content-Type-Options: nosniff、Referrer-Policy: strict-origin-when-cross-origin（YouTubeの埋め込みはRefererが無いと再生できないため）、X-Robots-Tag: noindex, nofollow、Content-Security-Policy（default-src 'self'; script-src 'self' https://www.youtube.com; frame-src https://www.youtube.com; img-src 'self' https://i.ytimg.com data:; connect-src 'self'; style-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'）。Cache-Controlは付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せる（経路の配列では無いファイルにもindex.htmlが返るため、長く覚える指定を付けない）。窓口の答えにはWorkerが同じ見出しとCache-Control: no-storeを付ける。 / Workerに届いた経路が窓口の表に無いときは404とNOT_FOUNDのJSONを返す。静的ファイルが無い経路には、HTMLの要求でなくてもindex.htmlを200で返す（run_worker_firstが経路の配列のため、not_found_handlingがどの要求にも働く）。窓口の経路に許されない方法は405とMETHOD_NOT_ALLOWEDを返す。 / 入力: host: string 必須 NULL不可, 公開の住所。ほかはWorkerに届かない（custom_domainは完全に一致した住所だけを受ける）。workers_devとpreview_urlsはfalseにする。Workerは住所を確かめない。 / path: string 必須 NULL不可, /で始まる経路。 / method: string 必須 NULL不可, 静的ファイルはGETとHEAD。窓口は各窓口に従う。 / 応答: asset: 静的ファイルを返した。 (status: integer 必須 NULL不可, 200か304。; cache_control: string 必須 NULL不可, 上の種類ごとの値。) / app_shell: ファイルが無い経路の要求にindex.htmlを返した（HTMLの要求に限らない）。 (status: integer 必須 NULL不可, 200。) / api: 窓口に渡した。答えは窓口が決める。 () / not_found: 経路が窓口の表に無い。 (status: integer 必須 NULL不可, 404。; code: string 必須 NULL不可, NOT_FOUND固定。) / method_not_allowed: 窓口の経路に許されない方法である。 (status: integer 必須 NULL不可, 405。; code: string 必須 NULL不可, METHOD_NOT_ALLOWED固定。) / 最大サイズ: 静的ファイルは1つ25MiBまで（Workersの静的ファイルの上限）。窓口の上限は各窓口に従う。

> 「PCアプリを起動し、終了する」 — 記録・子のプロセス・受け口・接続を決まった順番で用意し、止めるときに子のプロセスを残さない。

### 結果

スマホアプリが学習者の端末で動き、作成の知らせを受ける。公開ページは公開の住所で開け、スマホの鍵は公開ページから読めない。
[スマホアプリ プロジェクトと動画](ui.md#UI011) — 非該当。 / 埋め込めない動画は「PCで公開すると見られます」と示す。PCとつながっていないときは送れないことと設定からつなぐ方法を示す。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。

### 異常・競合・中断

知らせの許可が断られたら、知らせは届かず、アプリの設定の画面に理由を示す。Google Playの開発者サービスが無い端末ではFCMを使えず、知らせは届かない。スマホの鍵が長く残るかは未決「Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…」で確かめる。
[新しい版の取り次ぎ役と公開ページを配備した](recovery.md#RC015) — PCは回復「PCアプリと取り次ぎ役の接続が切れた」でつなぎ直す。スマホのアプリは前の版のまま窓口を呼ぶ。公開ページは開き直すと新しい版になる。 / スマホの鍵と知らせの届け先は残り、前の版のアプリでも操作と知らせが使える。
[Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U030) — 【試作】Androidのアプリで、端末の暗号化した保管（WailsのMobile.SecureSet）に置いたスマホの鍵が、日を空けても、アプリを入れ直しても（同じ署名のAPKで上書きするとき）残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: Androidの実機でつないで、日を空けて開く。新しい版のAPKを上書きで入れて開く。iPhoneは試さない（根拠「detailed-design-ops/research.md の27行目」）。 2026-11-16に、同じ署名の新しい版のAPKを上書きで入れて開き、前の日の23:30につないだ鍵が残っていて、PCに確かめる操作が通ることを確かめた。日を空けて開く確認だけが残る。

### 確認方法

[取り次ぎ役と公開ページを配備し、スマホアプリを入れてつないである](verification.md#C052) — 取り次ぎ役と公開ページを配備し、スマホアプリを入れてつないである。 / 公開の住所の/api/op（鍵なし。見出しLT-Protocolに取り次ぎ役の今の版を付ける）と、別の住所の/api/opと、公開の住所の/に送り、答えの見出しを見る。次に新しい版を配備し、前の版のスマホアプリで操作する。 / 鍵の無い/api/opは401のUNAUTHORIZED、別の住所はNOT_FOUNDになる。公開の住所の/はWorkerを通さずにindex.htmlを返し、Content-Security-PolicyとX-Robots-Tagが付き、Cache-ControlはCloudflareの既定である。新しい版の後も前の版のアプリで操作でき、スマホの鍵は残る。
