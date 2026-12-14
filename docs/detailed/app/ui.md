<!-- generated-by: write-detailed-design-document; body-sha256: 71e1783ccb7358e7a9d57faea7e7cbbc4351a9c7fddc4dcc7c715cb1daed30be -->
# 画面と操作

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **MP4**: 動画のファイルの形式。
- **JPEG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **HTML**: Webページを書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

利用者が保存状態と操作結果を判断できるよう、項目、操作、表示とフォーカスを定義する。

## 画面

<a id="UI001"></a>
### PCアプリの全体の枠と左のメニュー

| 項目 | 内容 |
| --- | --- |
| 項目 | 左のメニュー（プロジェクト・テンプレート・作成キュー・Web公開・設定）、メニューの下のClaude CodeとCodexのそれぞれの接続の表示、右の領域。 |
| 入力検査 | 入力は無い。 |
| 表示状態 | 接続の表示は状態「PCアプリから外へのつながりの状態」の状態をつながっている・つないでいる・つながっていないの文字で出し、つながっていないときは待っている本数も出す。 本数は、状態が待ちでそのAIを選んだ依頼の数（利用の上限で待つ依頼を含み、書き出しなどAIの無い依頼を含まない）とし、名前の下に「待っている依頼 2本」と添える。0本も出し、つないでいる途中とつながっているときは出さない（人が決めた（2026-12-12、#304 の質問で答えた））。 |
| 操作と可否 | メニューの項目を選ぶと右の領域を替える。 |
| 保存結果 | 非該当。 |
| フォーカスとキーボード操作 | Tabで左のメニューから右の領域へ移る。選んでいる項目に「今の画面」を読み上げる印を付ける。 |
| 更新通知 | connection_changedとqueue_changedで更新する。左のメニューは窓の高さに固定し、右の領域だけをスクロールする。ポインターを重ねても下線を引かない。 |
| 共通の状態 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 使う境界 | [中核から画面への知らせ](interfaces.md#IF019) — eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。 connection_changedを受けたら、作成のAIのモデルの一覧（op=agent_models）も読み直す（人が決めた（2026-12-07、PR #196））。 / 受け取りの確認は無い。 / 非該当（片方向）。関数の呼出しであり、終了値は非該当である。 / 入力: event: string 必須 NULL不可, queue_changed・map_changed・connection_changed・publication_changed・notice・device_paired・device_unpaired のどれか（6つ目のdevice_pairedは人が決めた（2026-12-09、PR #254 の質問で答えた）。7つ目のdevice_unpairedは人が決めた（2026-12-12、#261 の質問で答えた））。 / data: object 必須 NULL不可, project_id・request_id・video_id・agent・state・message・device_id・nameのうち、その知らせに要るものだけ。device_idとnameはdevice_pairedのときだけ入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。device_unpairedにはdevice_idだけを入れる（人が決めた（2026-12-12、#261 の質問で答えた））。agentはconnection_changedのときのclaude_codeかcodex。 / 応答: delivered: 画面へ送った。受け取りの確認は無い。 () / 最大サイズ: 1通は64KiB以下とし、dataには対象のIDだけを入れる。device_pairedだけは、開いている窓に名前を示すため、IDに加えてスマホの名前（name、1〜40文字）を入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。 |

#### PCアプリの全体の枠と左のメニュー

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリの全体の枠と左のメニュー"]
  n1["項目: 左のメニュー（プロジェクト・テンプレート・作成キュー・Web公開・設定）、メニューの下のClaude CodeとCodexのそれぞれの接続の表示、右の領域。"]
  n2["入力検査: 入力は無い。"]
  n3["操作と可否: メニューの項目を選ぶと右の領域を替える。"]
  n4["保存結果: 非該当。"]
  n5["フォーカスとキーボード操作: Tabで左のメニューから右の領域へ移る。選んでいる項目に「今の画面」を読み上げる印を付ける。"]
  n6["更新通知: connection_changedとqueue_changedで更新する。左のメニューは窓の高さに固定し、右の領域だけをスクロールする。ポインターを重ねても下線を引かない。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI002"></a>
### プロジェクト一覧・プロジェクトを作る

| 項目 | 内容 |
| --- | --- |
| 項目 | 名前の検索、並び順（最近開いた順・名前順・作った順）、プロジェクトの一覧、作る画面の名前・説明・既定のテンプレート2つ。 プロジェクトを作るでは声（初めは既定の声）を選ぶ。 並び順は、デザインのとおり名前を見せない選ぶ欄（Select）にして一覧の上の右に置く（選択肢が3つでも、ui-implement の rules 3.1 の SegmentedControl よりデザインを優先する。人が決めた（2026-12-08、PR #224 の質問で答えた））。 |
| 入力検査 | 名前は前後の空白を除いて1文字以上で100文字以下（文字数の上限）。中核でも同じ検査をする。 |
| 表示状態 | 一覧が0件なら作り方を示す。保存中は作るボタンを無効にする。 削除中のプロジェクト（公開中だったので、YouTubeの動画を非公開にし終えるまで行を残すもの）は一覧に出さない（人が決めた（2026-12-09、#259 の質問で答えた））。Web公開の管理の一覧にも出さない（人が決めた（2026-12-10、PR #264 の質問で答えた））。 |
| 操作と可否 | 作るとそのままマップを開く。削除の確認では元の動画と派生の本数、フォルダの中のファイルが消えること、元に戻せないことを示す。 直すはカードの「…」の「プロジェクトを直す」から、名前・説明・既定のテンプレート2つを直すモーダルを開き、「保存する」で保存する（デザインの「名前と説明を変える」は名前と説明だけなので、既定のテンプレートも直せるよう呼び名を変えずに残す。人が決めた（2026-12-08、PR #224 の質問で答えた））。 |
| 保存結果 | INVALID_INPUTは名前の欄の下に、REVISION_CONFLICTは「別の画面で変わりました」と示して読み直す。 STATE_CONFLICTの削除は「作成キューに待ちか作成中の依頼があるので削除できません。依頼が終わるか取り消してから、もう一度お試しください。」と示し、削除のボタンを押せなくして、フォーカスを「やめる」へ移す。 削除の答えが削除中（deleting=true）なら、「「<プロジェクト名>」を削除しています。YouTube の動画を非公開にし終えたら消えます」と知らせ、消したときは「「<プロジェクト名>」を削除しました」と知らせる（文は人が決めた（2026-12-10、PR #264 の質問で答えた））。 |
| フォーカスとキーボード操作 | 作る画面を開くと名前の欄へ移る。誤りは該当の欄へ戻す。 |
| 更新通知 | 保存の答えで一覧を読み直す。 |
| 共通の状態 | なし |
| 使う境界 | [プロジェクトを作る・直す](interfaces.md#IF013) — op=createかupdateで、名前・説明・既定のテンプレートを受ける。 / プロジェクトのIDとrevisionを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、FOLDER_FAILED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, createかupdate。 / project_id: string 任意 NULL不可, op=updateでは必須。UUID。 / name: string 必須 NULL不可, 1文字以上、100文字以下（文字数の上限）。 / description: string 任意 NULL可, 1000文字以下（文字数の上限）。nullは空とする。 / default_root_template_id: string 任意 NULL可, root種類の保存済みのテンプレート。nullは未選択。 / default_derive_template_id: string 任意 NULL可, derive種類の保存済みのテンプレート。nullは未選択。 / voice: string 任意 NULL可, 声の参照（voxcpm2:名前・omnivoice:名前・voicevox:話者のID。名前が空ならモデルの声）。op=createでnullか無しならapp_settings.default_voice。検査は、声の参照の形と、録音から作った声なら登録した声か、VOICEVOXの話者なら話者が有るか（local-ttsやVOICEVOX ENGINEが答えなければ形だけ）とする。声を作れるPCかは確かめず、VOICEVOX ENGINEの場所はapp_settings.voicevox_urlを使う。 / expected_revision: integer 任意 NULL不可, op=updateでは必須。 / 応答: success: 保存した。 (project_id: string 必須 NULL不可, UUID。; revision: integer 必須 NULL不可, 保存後のrevision。) / folder_failed: フォルダを作れず、行も作らなかった。 (code: string 必須 NULL不可, FOLDER_FAILED固定。; reason: string 必須 NULL不可, OSの返した理由。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[プロジェクトを削除する](interfaces.md#IF014) — confirm=falseで本数を返し、trueで削除する。 / 削除したか、削除中にしたか（deleting）を返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / confirm: boolean 必須 NULL不可, falseは数えるだけ。 / 応答: preview: 数えた。 (root_count: integer 必須 NULL不可, 元の動画の本数。; derived_count: integer 必須 NULL不可, 派生の本数。) / success: 記録を消し、フォルダの削除を始めたか、公開中だったので削除中にした。 (deleting: boolean 必須 NULL不可, trueは削除中にした。falseは消した。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。 |

#### プロジェクト一覧・プロジェクトを作る

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["プロジェクト一覧・プロジェクトを作る"]
  n1["項目: 名前の検索、並び順（最近開いた順・名前順・作った順）、プロジェクトの一覧、作る画面の名前・説明・既定のテンプレート2つ。 プロジェクトを作るでは声（初めは既定の声）を選ぶ。 並び順は、デザインのとおり名前を見せない選ぶ欄…"]
  n2["入力検査: 名前は前後の空白を除いて1文字以上で100文字以下（文字数の上限）。中核でも同じ検査をする。"]
  n3["操作と可否: 作るとそのままマップを開く。削除の確認では元の動画と派生の本数、フォルダの中のファイルが消えること、元に戻せないことを示す。 直すはカードの「…」の「プロジェクトを直す」から…"]
  n4["保存結果: INVALID_INPUTは名前の欄の下に、REVISION_CONFLICTは「別の画面で変わりました」と示して読み直す。 STATE_CONFLICTの削除は「作成キューに待ちか作成中の依頼があるので削除できません…"]
  n5["フォーカスとキーボード操作: 作る画面を開くと名前の欄へ移る。誤りは該当の欄へ戻す。"]
  n6["更新通知: 保存の答えで一覧を読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI003"></a>
### ツリー（帯のマップと再生の枠）

| 項目 | 内容 |
| --- | --- |
| 項目 | 帯、切り出し点、始まりと切り出し点の画面、折りたたみの印と隠れた本数、「すべて閉じる」、再生の枠、「動画を作る」、各帯の「…」。 「削除した動画」（30日の間に元に戻せる動画の一覧と「元に戻す」）。 「削除した動画」は帯のマップの下の区画に置き、削除のまとまりごとに1行（削除した動画の題、「派生n本も一緒に削除・<日時>まで元に戻せます」、「元に戻す」）を削除の新しい順に出す。無いときは「30日の間に削除した動画はありません。」と出す（人が決めた（2026-12-08、PR #216））。 |
| 入力検査 | 入力は無い。 |
| 表示状態 | 色は役割の名前で塗る（「帯のマップを示し、枝を折りたたむ」）。作成中の帯は灰色の点線に「作成中」の文字を付け、失敗した作成の帯には「失敗」を付ける。needs_cut_checkの帯に「切り出し点を確かめてください」を付ける。帯の上の行が狭いときは題だけを省略の印で切って全文を添え、切り出し元・状態・札は切らない（人が決めた（2026-12-07、PR #201））。 切り出し点の真下に枝の開き閉じの印を出す。開いていれば下向きの矢印、閉じていれば「+隠れた本数」とし、色は枝の線と同じmuted-foregroundにする。切り出し点が近くて印が重なるときは、同じ帯の印を時刻の順に置いて後の印を前の印の右に寄せ、右端を超えるときは左へ詰め、寄せた印には切り出し点から引き出し線を引く。入らない時刻の文は出さないので、印の名前とTooltipに時刻を入れる（「「EOF」（7:00）の枝を閉じる」）。帯のマップの上の行に「派生 N本 · 表示中 M本」と「すべて閉じる」を出す（人が決めた（2026-12-08、PR #213））。 選んでいる切り出し点は、再生の枠で開いている派生の切り出し元の切り出し点とし、輪の縁を濃い青・地をブランドの青に、切り出し点の画面の場所に出す用語の文をリンクの青にして、読み上げの印（aria-current）を付ける。公開ページの帯のマップも同じにする（人が決めた（2026-12-12、issue #307 の質問で答えた））。 帯の見た目の長さは画面の都合で決め、どの動画も、派生が無くても、ある程度の長さの帯を出す。再生の時刻と切り出し点の時刻は、その帯の上に秒の割合（時刻 ÷ 動画の長さ）で当てはめ、派生の帯は親の帯の上の切り出し点から始める。画面の画像は帯に重ねる飾りで、帯の長さ・押せる範囲・切り出し点の位置を変えない（人が決めた（2026-12-14、会話で答えた））。帯の長さは1秒2px（デザインのBandMapDの尺）とし、640pxを下限にする（値は#343のPRで選んだ。0:25の動画の0:10の切り出し点が、始まりの画像の右に出る長さ）。帯の長さと時刻の当てはめは、公開ページの帯のマップにも同じく当てる。 |
| 操作と可否 | 帯か切り出し点を選ぶとその時刻から再生する。帯は、押した位置の割合の時刻から再生し、始まりの画像に重なる所を押しても同じにする（人が決めた（2026-12-14、会話で答えた））。再生の枠の横の「ここから切り出す」（今の再生位置を時刻に入れて開く。人が決めた（2026-12-07、PR #210））、上から「動画を作る」、「…」から動画のメニューを開く。「削除した動画」の一覧から「元に戻す」で「削除した動画を元に戻す」を呼ぶ。帯のドラッグには何も結び付けない。 一覧から戻したら見出し「削除した動画」へフォーカスを移し、断られたら区画のBannerに出してそこへ移す。削除の後の通知の「元に戻す」から戻したときはフォーカスを動かさず、戻せたら「「<題>」を元に戻しました」と知らせる。画面を離れた後に通知から戻して断られたら、次にそのプロジェクトへ入ったときにBannerに1回だけ出す（人が決めた（2026-12-08、PR #216））。 切り出し点の下の印で1本の枝を閉じる・開き、上の行の「すべて閉じる」で元の動画から出る枝を全て閉じる。「すべて閉じる」は派生の派生の枝の開き閉じを残す（人が決めた（2026-12-08、PR #213））。 |
| 保存結果 | 枝の開き閉じを保存できなかったときは、帯のマップの上の行の下にBannerで誤りを出し、次に印か「すべて閉じる」を押したときに消す。答えの後は成否によらずマップを読み直す（人が決めた（2026-12-08、PR #213））。 |
| フォーカスとキーボード操作 | 帯と切り出し点はTabで順に移れ、Enterで再生、Shift+F10で動画のメニューを開く。 |
| 更新通知 | map_changedで読み直す。再生中は0.5秒ごとに位置を更新する。読み直したマップで、開いている動画の内容の版（content_revision）が上がっていたら、再生の枠を今の位置から読み直す。手直しで長さが今の位置より短くなったら新しい長さの終わりから読み、読み込めなかった枠も読み直す。手直しの保存の答えと、動画の中身を変える依頼（画面での手直しの反映など）が終わったときのmap_changedで効き、依頼の種類ごとには決めない（人が決めた（2026-12-08、PR #230 の質問で答えた））。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 使う境界 | [記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。<br>[表示の記録を保存する（再生した範囲・折りたたみ）](interfaces.md#IF018) — op=watchedは再生した範囲を、op=collapse・expand・collapse_allは折りたたみを保存する。 / 保存したことを返す。 / INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, watched・collapse・expand・collapse_allのどれか。 / project_id: string 必須 NULL不可, UUID。 / video_id: string 任意 NULL不可, op=collapse_all以外では必須。 / start_ms: integer 任意 NULL不可, op=watchedでは必須。0以上でend_ms未満。 / end_ms: integer 任意 NULL不可, op=watchedでは必須。duration_ms以下。 / 応答: success: 保存した。 () / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[中核から画面への知らせ](interfaces.md#IF019) — eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。 connection_changedを受けたら、作成のAIのモデルの一覧（op=agent_models）も読み直す（人が決めた（2026-12-07、PR #196））。 / 受け取りの確認は無い。 / 非該当（片方向）。関数の呼出しであり、終了値は非該当である。 / 入力: event: string 必須 NULL不可, queue_changed・map_changed・connection_changed・publication_changed・notice・device_paired・device_unpaired のどれか（6つ目のdevice_pairedは人が決めた（2026-12-09、PR #254 の質問で答えた）。7つ目のdevice_unpairedは人が決めた（2026-12-12、#261 の質問で答えた））。 / data: object 必須 NULL不可, project_id・request_id・video_id・agent・state・message・device_id・nameのうち、その知らせに要るものだけ。device_idとnameはdevice_pairedのときだけ入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。device_unpairedにはdevice_idだけを入れる（人が決めた（2026-12-12、#261 の質問で答えた））。agentはconnection_changedのときのclaude_codeかcodex。 / 応答: delivered: 画面へ送った。受け取りの確認は無い。 () / 最大サイズ: 1通は64KiB以下とし、dataには対象のIDだけを入れる。device_pairedだけは、開いている窓に名前を示すため、IDに加えてスマホの名前（name、1〜40文字）を入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。<br>[削除した動画を元に戻す](interfaces.md#IF010) — 削除のまとまりのIDを受ける。 / 元に戻した本数を返す。 / NOT_FOUND（まとまりが無い。元に戻すとdelete_group_idを空にするので、既に元に戻したまとまりもこれになる。人が決めた（2026-12-08、PR #216））、EXPIRED、PARENT_DELETED、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: delete_group_id: string 必須 NULL不可, UUID。 / 応答: success: まとまりの全てをreadyに戻した。 (restored_count: integer 必須 NULL不可, 1以上。) / expired: 30日を過ぎた。 (code: string 必須 NULL不可, EXPIRED固定。) / parent_deleted: 最上位の動画の親が削除済みである。 (code: string 必須 NULL不可, PARENT_DELETED固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |

#### ツリー（帯のマップと再生の枠）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["ツリー（帯のマップと再生の枠）"]
  n1["項目: 帯、切り出し点、始まりと切り出し点の画面、折りたたみの印と隠れた本数、「すべて閉じる」、再生の枠、「動画を作る」、各帯の「…」。 「削除した動画」（30日の間に元に戻せる動画の一覧と「…"]
  n2["入力検査: 入力は無い。"]
  n3["操作と可否: 帯か切り出し点を選ぶとその時刻から再生する。帯は、押した位置の割合の時刻から再生し、始まりの画像に重なる所を押しても同じにする（人が決めた（2026-12-14、会話で答えた））。再生の枠の横の「ここから切り出す」（今の再生位置を時刻に入れて開く。人が決めた（20…"]
  n4["保存結果: 枝の開き閉じを保存できなかったときは、帯のマップの上の行の下にBannerで誤りを出し、次に印か「すべて閉じる」を押したときに消す。答えの後は成否によらずマップを読み直す（人が決め…"]
  n5["フォーカスとキーボード操作: 帯と切り出し点はTabで順に移れ、Enterで再生、Shift+F10で動画のメニューを開く。"]
  n6["更新通知: map_changedで読み直す。再生中は0.5秒ごとに位置を更新する。読み直したマップで、開いている動画の内容の版（content_revision）が上がっていたら、再生の枠を今の位置から読み直す…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI004"></a>
### 動画を作る・ここから切り出す

| 項目 | 内容 |
| --- | --- |
| 項目 | 動画を作るは題・解説する内容・テンプレート。ここから切り出すは用語・時刻（再生位置から入る。人が決めた（2026-12-07、PR #210））・テンプレート。どちらも作成のAI（Claude Code・Codex）を選ぶ。送られる文の例。 どちらも作成のAIのモデルを選ぶ。選択肢は「指定しない（AIの既定）」と、選んだAIの今のモデルの一覧の表示名である（人が決めた（2026-12-07、issue #95））。 モデルの欄は作成のAIの欄の真下に置く（人が決めた（2026-12-07、PR #200））。 作成のAIの欄はボタンの並び（SegmentedControl）にする（人が決めた（2026-12-08、PR #232 の質問で答えた））。隣のテンプレートの欄にそろえて上に「作成のAI」と見せ、誤りは欄を誤りの枠で囲んで下に出し、選んでいるAIへフォーカスを戻す（人が決めた（2026-12-09、PR #234 の質問で答えた））。つながっていない（つないでいる途中を含む）AIの「つながっていません（待ちに入ります）」は、作成キューの「AIを変える」と同じくボタンの中の名前の下に添え、つながっているAIには何も添えない（人が決めた（2026-12-09、PR #234 の質問で答えた））。 |
| 入力検査 | 題か用語が空なら「題を入れてください」「用語を入れてください」と示し、送らない。時刻は分:秒で、0以上で動画の長さ未満。 |
| 表示状態 | テンプレートの初めの選択はプロジェクトの既定とする。保存済みのテンプレートが無い種類は「先にテンプレートを作ってください」と示す。 作成のAIの初めの選択は設定の既定とし、つながっていない（つないでいる途中を含む。人が決めた（2026-12-09、PR #234 の質問で答えた））AIには「つながっていません（待ちに入ります）」と示す。 モデルの初めの選択は、選んだAIの設定の既定のモデルとし、保存していないか空の文字列なら「指定しない（AIの既定）」とする（空の文字列の扱いは人が決めた（2026-12-07、PR #196））。AIを変えたら、モデルをそのAIの既定に戻す（人が決めた（2026-12-07、issue #95））。選んだAIの一覧が空のとき（つながっていない、または読めなかった）は、「指定しない（AIの既定）」と設定の既定のモデル（表示名が無いので値）だけを出す（人が決めた（2026-12-07、PR #196））。 設定の既定のモデルが選んだAIの今の一覧に無いときは、初めの選択を「指定しない（AIの既定）」にする（人が決めた（2026-12-07、PR #200））。 |
| 操作と可否 | 頼むと「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」を呼び、キューに入れたことを通知で示す。 |
| 保存結果 | STATE_CONFLICTとNOT_FOUNDは「切り出し元が変わりました」と示して閉じる。 INVALID_INPUTでfield=modelなら、モデルの欄に「選んだモデルが使えません」と示し、閉じない。 |
| フォーカスとキーボード操作 | 開くと題か用語の欄へ移る。 |
| 更新通知 | 送った後にマップへ点線の帯が出る。 |
| 共通の状態 | なし |
| 使う境界 | [作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）](interfaces.md#IF001) — kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 / 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: kind: string 必須 NULL不可, root・derive・instruct_fixのどれか。 / project_id: string 必須 NULL不可, UUID。存在するプロジェクト。 / template_id: string 任意 NULL不可, UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。 / title: string 任意 NULL不可, kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。 / description: string 任意 NULL不可, kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。 / parent_video_id: string 任意 NULL不可, kind=deriveでは必須。readyの動画のUUID。 / cut_time_ms: integer 任意 NULL不可, kind=deriveでは必須。0以上で切り出し元のduration_ms未満。 / term: string 任意 NULL不可, kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / video_id: string 任意 NULL不可, kind=instruct_fixでは必須。readyの動画のUUID。 / instruction: string 任意 NULL不可, kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL可, claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 / model: string 任意 NULL可, 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。 / device_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 / 応答: success: 依頼と動画の行を確定した。 (request_id: string 必須 NULL不可, UUID。; video_id: string 必須 NULL不可, UUID。instruct_fixでは対象の動画のID。) / duplicate: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。 (request_id: string 必須 NULL不可, 既にある依頼のUUID。; video_id: string 必須 NULL不可, その依頼の動画のUUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |

#### 動画を作る・ここから切り出す

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["動画を作る・ここから切り出す"]
  n1["項目: 動画を作るは題・解説する内容・テンプレート。ここから切り出すは用語・時刻（再生位置から入る。人が決めた（2026-12-07、PR #210））・テンプレート。どちらも作成のAI（Claude Code・Codex）を選ぶ。送られる文…"]
  n2["入力検査: 題か用語が空なら「題を入れてください」「用語を入れてください」と示し、送らない。時刻は分:秒で、0以上で動画の長さ未満。"]
  n3["操作と可否: 頼むと「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」を呼び、キューに入れたことを通知で示す。"]
  n4["保存結果: STATE_CONFLICTとNOT_FOUNDは「切り出し元が変わりました」と示して閉じる。 INVALID_INPUTでfield=modelなら、モデルの欄に「選んだモデルが使えませ…"]
  n5["フォーカスとキーボード操作: 開くと題か用語の欄へ移る。"]
  n6["更新通知: 送った後にマップへ点線の帯が出る。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI005"></a>
### 動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）

| 項目 | 内容 |
| --- | --- |
| 項目 | 名前を変えるは題。付け替えは切り出し元の動画の選択と時刻。書き出すはMP4とPowerPointの選択（初めは設定の既定の書き出し）。削除の確認は一緒に消える本数。削除の後の通知の「元に戻す」。 書き出すの項目の文は「MP4・PowerPointを書き出す」とする（人が決めた（2026-12-08、PR #214 の質問で、#217 で変わると示して答えた））。PowerPointを足す前（PR #214）の文は「MP4を書き出す」だった。初めに選んでおく形式は設定の既定の書き出し（app_settings.default_export）とし、保存していなければMP4だけを選んでおく（#303）。設定の既定の書き出しができる前は、MP4だけを初めから選んでいた（人が決めた（2026-12-08、PR #214・#217））。 |
| 入力検査 | 題は1文字以上。付け替え先の選択肢から自分自身と自分の子孫を除く。書き出しの形式は1つ以上。形式が0個のときは誤りを示し、書き出すのボタンは押せるままにする（押すと形式の欄へ移る。人が決めた（2026-12-08、PR #214））。 |
| 表示状態 | 付け替えの説明は「どの動画の、どの時刻から切り出したことにするかを選びます。」とし、ドラッグの文を出さない（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。付け替えても動画の冒頭の「どこから来たか」の場面は変わらないので、付け替えの枠に「冒頭の場面は変わりません。直すときは「手直しする」を使ってください。」と出す（人が決めた（2026-12-14、#299 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/299#issuecomment-7696423300 ））。文は時刻の欄とボタンの間に置く（作業役の案、#339）。削除の確認は「派生n本も一緒に消えます。30日の間は元に戻せます。」とする（変更「キャンバスの文（付け替えのダイアログ、削除の確認）」）。派生が無いときは「30日の間は元に戻せます。」だけとする。削除した後のフォーカスは確認のモーダルの既定の戻り先に任せ、再生中の動画を削除しても再生は止めない。削除を断られたとき（STATE_CONFLICT）は「やめる」へ、保存に失敗したときなど断られた以外の誤りでは誤りの文へフォーカスを移す（人が決めた（2026-12-07、PR #208））。 |
| 操作と可否 | 付け替えは「切り出し元を付け替える」、名前は「動画の題を変える」、書き出しは「書き出しを頼む」、削除は「動画を削除する」、元に戻すは「削除した動画を元に戻す」を呼ぶ。 |
| 保存結果 | CYCLEは「自分の派生には付け替えられません」と示す。EXPIREDは「30日を過ぎたため戻せません」と示す。 STATE_CONFLICTの削除は「先に依頼を取り消してください」と示す。 EXPIREDの説明は「削除から30日を過ぎた動画は、元に戻せずに消えます。」とする。元に戻すときのNOT_FOUNDは「元に戻す動画が見つかりませんでした。」「もう元に戻したか、30日を過ぎて消えたかもしれません。マップを確かめてください。」と示す（人が決めた（2026-12-08、PR #216））。 削除のSTATE_CONFLICTの文は、断られた理由ごとに分ける（上の「先に依頼を取り消してください」は、readyで依頼があるときの説明とし、作成中の動画には次の説明を出す）。中核が返すcurrent_stateがmakingで、作成の依頼が失敗した動画は「作成に失敗した動画は削除できません。」「作成キューでこの動画の依頼を取り消すと、動画も消えます。」、makingでそれ以外（依頼が待ちか作成中）は「作成中の動画は削除できません。」「作成キューでこの動画の依頼を取り消すと、動画も消えます。」、readyで動画か派生に待ち・作成中・取り消し中の依頼があるときは「この動画か派生に、待ち・作成中・取り消し中の依頼があるため削除できません。」「先に依頼を取り消してください。」と示す（人が決めた（2026-12-12、#312 の質問で答えた））。 |
| フォーカスとキーボード操作 | 各ダイアログの最初の入力へ移り、Escで閉じて「…」へ戻す。 |
| 更新通知 | 答えでマップを読み直す。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 使う境界 | [書き出しを頼む](interfaces.md#IF006) — 動画のIDと形式を受ける。 / 書き出しの依頼のIDを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / formats: array 必須 NULL不可, mp4・pptxの1〜2個。重複は拒否する。 / 応答: success: 待ちの依頼を作った。 (request_id: string 必須 NULL不可, UUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[切り出し元を付け替える](interfaces.md#IF007) — 派生の新しい切り出し元と時刻を受ける。 / 新しい親と時刻とrevisionを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、CYCLE、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。親を持つ動画。 / new_parent_video_id: string 必須 NULL不可, UUID。 / new_cut_time_ms: integer 必須 NULL不可, 0以上で新しい親のduration_ms未満。 / expected_revision: integer 必須 NULL不可, 0以上。 / 応答: success: 付け替えた。 (revision: integer 必須 NULL不可, 更新後のrevision。) / cycle: 新しい親が自分か自分の子孫である。 (code: string 必須 NULL不可, CYCLE固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[動画の題を変える](interfaces.md#IF008) — 動画のIDと新しい題を受ける。 / 新しい題とrevisionを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / title: string 必須 NULL不可, 前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / expected_revision: integer 必須 NULL不可, 0以上。 / 応答: success: 題を変えた。 (revision: integer 必須 NULL不可, 更新後のrevision。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[動画を削除する](interfaces.md#IF009) — confirm=falseで一緒に消える本数を返し、confirm=trueで削除する。 / 削除のまとまりのIDと本数を返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / confirm: boolean 必須 NULL不可, falseは数えるだけ、trueは削除する。 / 応答: preview: 数えた。記録は変えていない。 (descendant_count: integer 必須 NULL不可, 削除されていない子孫の本数。) / success: 削除の印を付けた。 (delete_group_id: string 必須 NULL不可, UUID。; deleted_count: integer 必須 NULL不可, 対象を含む本数。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[削除した動画を元に戻す](interfaces.md#IF010) — 削除のまとまりのIDを受ける。 / 元に戻した本数を返す。 / NOT_FOUND（まとまりが無い。元に戻すとdelete_group_idを空にするので、既に元に戻したまとまりもこれになる。人が決めた（2026-12-08、PR #216））、EXPIRED、PARENT_DELETED、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: delete_group_id: string 必須 NULL不可, UUID。 / 応答: success: まとまりの全てをreadyに戻した。 (restored_count: integer 必須 NULL不可, 1以上。) / expired: 30日を過ぎた。 (code: string 必須 NULL不可, EXPIRED固定。) / parent_deleted: 最上位の動画の親が削除済みである。 (code: string 必須 NULL不可, PARENT_DELETED固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |

#### 動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）"]
  n1["項目: 名前を変えるは題。付け替えは切り出し元の動画の選択と時刻。書き出すはMP4とPowerPointの選択（初めは設定の既定の書き出し）。削除の確認は一緒に消える本数。削除の後の通知の「元…"]
  n2["入力検査: 題は1文字以上。付け替え先の選択肢から自分自身と自分の子孫を除く。書き出しの形式は1つ以上。形式が0個のときは誤りを示し、書き出すのボタンは押せるままにする（押すと形式の欄へ移る。…"]
  n3["操作と可否: 付け替えは「切り出し元を付け替える」、名前は「動画の題を変える」、書き出しは「書き出しを頼む」、削除は「動画を削除する」、元に戻すは「削除した動画を元に戻す」を呼ぶ。"]
  n4["保存結果: CYCLEは「自分の派生には付け替えられません」と示す。EXPIREDは「30日を過ぎたため戻せません」と示す。 STATE_CONFLICTの削除は「先に依頼を取り消してください…"]
  n5["フォーカスとキーボード操作: 各ダイアログの最初の入力へ移り、Escで閉じて「…」へ戻す。"]
  n6["更新通知: 答えでマップを読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI006"></a>
### 手直し（PCアプリ）

| 項目 | 内容 |
| --- | --- |
| 項目 | 場面ごとの文字とナレーションの文の一覧、直したいことの入力、保存、頼む。 頼むの横に作成のAIのモデルの選択（人が決めた（2026-12-07、issue #95））。この画面にはAIを選ぶ欄が無く、依頼のagentは設定の既定のAI（default_agent）になるので、選択肢は「指定しない（AIの既定）」とdefault_agentのAIの今のモデルの一覧、初めの選択はそのAIの既定のモデルとする。直す動画を作ったモデルは引き継がない。 |
| 入力検査 | 直した文は空にできない。指示は1文字以上。 |
| 表示状態 | ナレーションを直した場面に「保存すると声を作り直します」と示す。保存中はボタンを無効にする。 |
| 操作と可否 | 保存は「手直しを保存する（画面で直す）」、頼むは「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」のkind=instruct_fixを呼ぶ。 場面の一覧の下に「直したいことを書いて頼む」の欄（直したいこと・モデル・「頼む」）を置き、その下に「やめる」「保存する」を置く。頼む欄は保存のformの中に置くが、「頼む」は送信のボタンにしない。保存している間と頼んでいる間は、閉じる・保存する・頼むを押せない。頼むと「「<題>」の手直しを作成キューに入れました」を「キューを見る」付きで示して閉じる。直したいことが空なら「直したいことを入れてください。」を欄の下に出して欄へ移る。STATE_CONFLICTの文は保存と同じで、説明の「もう一度保存してください」を「もう一度頼んでください」にする（欄の見出しの文「直したいことを書いて頼む」と、この「もう一度頼んでください」は人が決めた（2026-12-08、PR #227 の質問で答えた））。頼む欄の見出しの下には「<AIの名前>が動画を直します。作成キューに入り、終わると動画が変わります。」と示し、直したいことの欄の例は「例：2つ目の場面の図を大きくし、説明を短くしてください。」にする（人が決めた（2026-12-08、PR #227 の質問で答えた））。場面の欄で直した文を保存していない間は「頼む」を押せなくし（人が決めた（2026-12-08、PR #227 の質問で答えた））、「頼む」の下に「直した文を保存してから頼んでください。」と示す（人が決めた（2026-12-08、PR #227 の質問で答えた））。 |
| 保存結果 | REVISION_CONFLICTは「動画が変わりました」と示して読み直す。STATE_CONFLICTは「この動画の依頼が進んでいます」と示す。ただし、前の画面での手直しの反映か指示での手直し（指示での手直しを含めることは人が決めた（2026-12-08、PR #227 の質問で答えた））を写しで戻せずに写しが残って断られたとき（current_stateがfailedかcanceled）は、待っても抜けられないので「前の声の作り直しを戻せていません」と示し、PCアプリを開き直すと戻すこと（failedなら、キューの「もう一度試す」で作り直せること）を添える（人が決めた（2026-12-08、PR #220 の質問で答えた））。 頼むがINVALID_INPUTでfield=modelなら「選んだモデルが使えません」と示す。 |
| フォーカスとキーボード操作 | 開くと最初の場面の文字へ移る。 |
| 更新通知 | 保存の後に再生の枠のHTMLを読み直す。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 使う境界 | [記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。<br>[手直しを保存する（画面で直す）](interfaces.md#IF037) — 場面ごとの直した文字とナレーションの文を、内容の版と一緒に受ける。 / 保存後の内容の版と、声の作り直しの依頼のIDを返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: video_id: string 必須 NULL不可, UUID。 / expected_content_revision: integer 必須 NULL不可, 1以上。 / edits: array 必須 NULL不可, 1件以上。各要素はscene_id・target（textかnarration）・element_id・valueを持つ。scene_idはsection[data-scene]の値である。textのelement_idは、その場面の中の空白だけでない文字のトークン（scriptとstyleの中を除く）の0から始まる順番と、元のバイトのSHA-256の先頭12桁を「:」でつないだ文字列とする。narrationのelement_idは、その場面のlinesの0から始まる番号と、元の文のSHA-256の先頭12桁を「:」でつないだ文字列とする。ハッシュが今のファイルと違えばREVISION_CONFLICTを返す。textの書き戻しは&・<・>と改行しない空白だけを文字参照にし、書き戻した後の文字のトークンの数が変われば書き込まずINVALID_INPUTを返す。narrationは、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]の文（オブジェクトならそのtext）の値のバイトの範囲を求め、その範囲だけを<・>・&を文字参照にしないJSONの文字列で置き換える。置き換えた後に読み直し、その文のほかが変わっていなければ書き込む。同じ文が2回以上あっても指した文だけが変わる。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。 / 応答: saved: 書き込んだ。 (content_revision: integer 必須 NULL不可, 保存後の内容の版。; request_id: string 必須 NULL可, ナレーションを直したときの声の作り直しの依頼のUUID。文字だけならnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）](interfaces.md#IF001) — kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 / 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: kind: string 必須 NULL不可, root・derive・instruct_fixのどれか。 / project_id: string 必須 NULL不可, UUID。存在するプロジェクト。 / template_id: string 任意 NULL不可, UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。 / title: string 任意 NULL不可, kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。 / description: string 任意 NULL不可, kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。 / parent_video_id: string 任意 NULL不可, kind=deriveでは必須。readyの動画のUUID。 / cut_time_ms: integer 任意 NULL不可, kind=deriveでは必須。0以上で切り出し元のduration_ms未満。 / term: string 任意 NULL不可, kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。 / video_id: string 任意 NULL不可, kind=instruct_fixでは必須。readyの動画のUUID。 / instruction: string 任意 NULL不可, kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL可, claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 / model: string 任意 NULL可, 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。 / device_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。 / client_request_id: string 任意 NULL不可, 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 / 応答: success: 依頼と動画の行を確定した。 (request_id: string 必須 NULL不可, UUID。; video_id: string 必須 NULL不可, UUID。instruct_fixでは対象の動画のID。) / duplicate: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。 (request_id: string 必須 NULL不可, 既にある依頼のUUID。; video_id: string 必須 NULL不可, その依頼の動画のUUID。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |

#### 手直し（PCアプリ）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["手直し（PCアプリ）"]
  n1["項目: 場面ごとの文字とナレーションの文の一覧、直したいことの入力、保存、頼む。 頼むの横に作成のAIのモデルの選択（人が決めた（2026-12-07、issue #95））。この画面にはAIを選ぶ欄…"]
  n2["入力検査: 直した文は空にできない。指示は1文字以上。"]
  n3["操作と可否: 保存は「手直しを保存する（画面で直す）」、頼むは「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」のkind=instruct_fixを呼ぶ。"]
  n4["保存結果: REVISION_CONFLICTは「動画が変わりました」と示して読み直す。STATE_CONFLICTは「この動画の依頼が進んでいます」と示す。 頼むがINVALID_INPUTでfie…"]
  n5["フォーカスとキーボード操作: 開くと最初の場面の文字へ移る。"]
  n6["更新通知: 保存の後に再生の枠のHTMLを読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI007"></a>
### テンプレート・テンプレートを作る

| 項目 | 内容 |
| --- | --- |
| 項目 | 種類ごとの一覧（既定・使った回数・保存した日時）、名前・説明・長さ・指示文・差し込む項目の一覧と「差し込む」、送られる文の例。 |
| 入力検査 | 必ず入れる項目がそろうまで保存できない。差し込めない名前は名前を示す。 |
| 表示状態 | 下書きには「下書き」と示す。 種類の切り替えは派生用・元の動画用の順に並べ、種類を選んでいないときは派生用を出す（人が決めた（2026-12-08、PR #225 の質問で答えた））。 長さは文字で入れる欄にし、デザインの選択肢（3分・5分・8分前後）にはしない（人が決めた（2026-12-08、PR #225 の質問で答えた））。 説明の欄の名前は「説明（なくてもかまいません）」とし、デザインの「説明（選ぶときに出ます）」にはしない。作るときの選択肢に説明を出していないため（人が決めた（2026-12-08、PR #225 の質問で答えた））。 元の動画用の指示文の欄の入力例は「例：「{動画の題}」を解説してください。内容は {解説する内容} です。」とする（人が決めた（2026-12-08、PR #225 の質問で答えた））。 |
| 操作と可否 | 作る・保存・下書きの保存・複製は「テンプレートを作る・保存する・複製する」、削除は「テンプレートを削除する」を呼ぶ。「差し込む」は書いている位置に{名前}を入れる。「変更を取り消す」は保存していない変更を捨てて保存してある中身に戻す（中核は呼ばない）。保存していない変更があるまま別の画面へ移るときは、「捨てて移る」「このまま残る」で確かめる。同じ画面の中で選び直すとき・アプリを閉じるときは確かめない。 |
| 保存結果 | TEMPLATE_IS_DEFAULTは「既定のテンプレートは削除できません。先に別のテンプレートを既定にしてから、削除してください。」と示す。削除の確かめを開いている間に無くなっていた（TEMPLATE_NOT_FOUND）ときは、確かめの中に「このテンプレートはもうありません。閉じると、一覧から選び直します。」と示し、「やめる」だけにする。 |
| フォーカスとキーボード操作 | 「差し込む」の後は指示文の欄の入れた直後へ戻す。 |
| 更新通知 | 保存の答えで一覧を読み直す。 |
| 共通の状態 | [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る |
| 使う境界 | [テンプレートを作る・保存する・複製する](interfaces.md#IF011) — op=createは空の下書きを作る。op=save_draftは下書きの本文を検査なしで保存する。op=saveは検査して保存済みにする。op=duplicateは写しの下書きを作る。 / テンプレートのIDとrevision、または項目の誤りを返す。 / INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、STATE_CONFLICT、MISSING_PLACEHOLDER、UNKNOWN_PLACEHOLDER、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, create・save_draft・save・duplicateのどれか。 / template_id: string 任意 NULL不可, op=create以外では必須。UUID。 / kind: string 任意 NULL不可, op=createでは必須。rootかderive。 / name: string 任意 NULL不可, op=save_draftとsaveでは必須。1文字以上、100文字以下（文字数の上限）。 / description: string 任意 NULL可, 説明。nullは空とする。1000文字以下（文字数の上限）。 / length_label: string 任意 NULL可, {長さ}に入る文字。例「3分」。nullは空とする。100文字以下（文字数の上限）。 / body: string 任意 NULL不可, op=save_draftとsaveでは必須。指示文。4000文字以下（文字数の上限）。 / expected_revision: integer 任意 NULL不可, op=save_draftとsaveでは必須。0以上。 / 応答: success: 保存した。 (template_id: string 必須 NULL不可, UUID。; revision: integer 必須 NULL不可, 保存後のrevision。; state: string 必須 NULL不可, draftかsaved。) / placeholder_error: 差し込む項目に誤りがあり保存しなかった。 (code: string 必須 NULL不可, MISSING_PLACEHOLDERかUNKNOWN_PLACEHOLDER。; names: array 必須 NULL不可, 足りない名前か、差し込めない名前の一覧。1件以上。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[テンプレートを削除する](interfaces.md#IF012) — テンプレートのIDを受ける。 / 削除したことを返す。 / NOT_FOUND、TEMPLATE_IS_DEFAULT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: template_id: string 必須 NULL不可, UUID。 / 応答: success: 行を消した。requests.template_idはnullにした。 () / is_default: どれかのプロジェクトの既定である。 (code: string 必須 NULL不可, TEMPLATE_IS_DEFAULT固定。; project_names: array 必須 NULL不可, 既定にしているプロジェクトの名前の一覧。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。 |

#### テンプレート・テンプレートを作る

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["テンプレート・テンプレートを作る"]
  n1["項目: 種類ごとの一覧（既定・使った回数・保存した日時）、名前・説明・長さ・指示文・差し込む項目の一覧と「差し込む」、送られる文の例。"]
  n2["入力検査: 必ず入れる項目がそろうまで保存できない。差し込めない名前は名前を示す。"]
  n3["操作と可否: 作る・保存・下書きの保存・複製は「テンプレートを作る・保存する・複製する」、削除は「テンプレートを削除する」を呼ぶ。「差し込む」は書いている位置に{名前}を入れる。「変更を取り消…"]
  n4["保存結果: TEMPLATE_IS_DEFAULTは「既定のテンプレートは削除できません。先に別のテンプレートを既定にしてから、削除してください。」と示す。削除の確かめを開いている間に無くなっていた（…"]
  n5["フォーカスとキーボード操作: 「差し込む」の後は指示文の欄の入れた直後へ戻す。"]
  n6["更新通知: 保存の答えで一覧を読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI008"></a>
### 作成キュー

| 項目 | 内容 |
| --- | --- |
| 項目 | 絞り込み（すべて・作成中と待ち・失敗・完了）、依頼の一覧（状態・順番・依頼元・依頼した時刻）、止める・再開する、ログ。 作成のAIが要る依頼には、作成のAIのモデルを示す（今の一覧の表示名、無ければ値、NULLなら「AIの既定」。人が決めた（2026-12-07、PR #196））。 モデルは右の枠の「作成のAI」の次の行に示す（人が決めた（2026-12-07、PR #200））。 AIを変えるモーダルの欄はボタンの並び（SegmentedControl）にする（人が決めた（2026-12-08、PR #232 の質問で答えた））。欄の上に「作成のAI」と見せ、それぞれのつながりの状態は、ボタンの中の名前の下に小さく添える（人が決めた（2026-12-09、PR #234 の質問で答えた））。 |
| 入力検査 | 指示文の直しは1文字以上。 |
| 表示状態 | 作成中は、段階（台本・声・書き出し）と始まってからの時間と、作成のAIの最後の1行を示す（学習者が決めた）。段階は、アプリの道具の呼出しから中核が決める（声の道具なら声、書き出しの命令なら書き出し、ほかは台本）。失敗はerror_summaryを、依頼のAIとつながっていないときと上限のときはその旨と戻る時刻を示す。各依頼にClaude CodeかCodexかを示す。止めている間は見出しの下に注意の帯を出す。止める予約（stopping）は「キューを止めています」「作成中の1本が終わったら止まります。再開すると、待っている依頼を順に作ります。」、止まった後（stopped）は「キューを止めました」「待っている依頼は作りません。再開すると、待っている依頼を順に作ります。」と示す。止める・再開するのボタンと帯は、運転の状態を「作成キューの運転の状態を読む」で読んで出し分け、読めないうちは出さない（人が決めた（2026-12-07、PR #188））。 つながっていない（disconnected）AIがあれば、見出しの下にAIごとの注意の帯を出し、題を「Claude Codeとつながっていません」、説明を「待っている依頼が2本あります。つながると、順番どおりに作り始めます。」（0本なら「このAIで頼んだ依頼は、つながるまで待ちます。」）とする。帯は一覧が空のときも絞り込みで見えないときも出す（人が決めた（2026-12-12、#304 の質問で答えた））。 |
| 操作と可否 | 順番を変える・指示文を直す・AIを変える（待ちの作成の依頼だけ。AIを変えるとモデルは新しいAIの既定に戻る。モデルだけを変える操作は無い。人が決めた（2026-12-07、issue #95））は「待ちの依頼を並べ替える・指示文を直す・AIを変える」、取り消すは「依頼を取り消す」（作成中・待ち・失敗のどれも確認の後）、もう一度試すは「失敗した依頼をもう一度試す」、止める・再開するは「作成キューを止める・再開する」を呼ぶ。 |
| 保存結果 | STATE_CONFLICTは「状態が変わりました」と示して読み直す。取り消しがSTATE_CONFLICTかNOT_FOUNDで断られたときは、確認を閉じてこの知らせを作成キューの中身のいちばん上に出す。もう一度試すがSTATE_CONFLICT・REVISION_CONFLICT・NOT_FOUNDで断られたときも同じ置き場にこの知らせを、ほかの誤り（SAVE_FAILEDなど）はその誤りの文を出す（人が決めた（2026-12-07、PR #185））。知らせは、行を選んだとき、絞り込みを変えたとき、取り消しの確認を開き直したとき、知らせの「閉じる」を押したときに消える（学習者が決めた）。「もう一度試す」を押したときにも消える（人が決めた（2026-12-07、PR #185））。止めたら、止める予約になったときは「キューを止めました。作成中の1本が終わったら止まります」、すぐ止まったときは「キューを止めました」、再開したら「キューを再開しました」と知らせる。止める・再開するが失敗したときは、その誤りの文を見出しの下に誤りの帯で出し、次に押したときに消す（人が決めた（2026-12-07、PR #188））。 |
| フォーカスとキーボード操作 | 取り消しの確認は「取り消す」ボタンでなく「やめる」へ先に移る。取り消しが断られたときは知らせへ、知らせを「閉じる」で消したときは画面の見出しへ移る。もう一度試せたときは、押したボタンが無くなるので右の枠の題へ、絞り込みが「失敗」なら依頼が一覧から消えるので画面の見出しへ移る。もう一度試すが断られたときは知らせへ移る（人が決めた（2026-12-07、PR #185））。止める・再開するは、送っている間はボタンを押せなくし、答えが来たら（失敗でも）今出ているボタン（止める⇔再開する）へフォーカスを戻す。 |
| 更新通知 | queue_changedで読み直す。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 使う境界 | [待ちの依頼を並べ替える・指示文を直す・AIを変える](interfaces.md#IF002) — op=moveでは隣の待ちの依頼と順番を入れ替え、op=edit_instructionでは指示文の写しを置き換える。 op=set_agentでは依頼のagentをClaude CodeかCodexに変える（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 op=set_agentでは、同じ更新で依頼のmodelを新しいAIの設定の既定にする（保存していないか空の文字列ならNULL。空の文字列は依頼に入れない。人が決めた（2026-12-07、PR #196））。モデルだけを変えるopは作らない（人が決めた（2026-12-07、issue #95））。 / 操作した依頼のrevisionと新しい順番を返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, move・edit_instruction・set_agentのどれか。 / request_id: string 必須 NULL不可, UUID。 / expected_revision: integer 必須 NULL不可, 画面が持っているrevision。0以上。 / direction: string 任意 NULL不可, op=moveでは必須。upかdown。 / instruction: string 任意 NULL不可, op=edit_instructionでは必須。1文字以上、4000文字以下（文字数の上限）。 / agent: string 任意 NULL不可, op=set_agentでは必須。claude_codeかcodex。作成のAIが要る依頼だけに使え、ほかの種類はINVALID_INPUT。 / 応答: success: 順番か指示文を更新した。 (revision: integer 必須 NULL不可, 更新後のrevision。; queue_position: integer 必須 NULL不可, 更新後の順番。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[依頼を取り消す](interfaces.md#IF003) — 取り消す依頼のIDを受ける。作成中の依頼は画面で「作りかけの場面が消え、元に戻せない」ことを確かめてから呼ぶ。 / 待ちと失敗はすぐ取り消し済みにし、作成中は取り消し中にして停止を処理役へ伝える。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: request_id: string 必須 NULL不可, UUID。 / 応答: canceled_now: 取り消し済みにした。元の動画と派生の作成なら作成中の動画の行も消した。 (state: string 必須 NULL不可, canceled固定。) / cancel_started: 取り消し中にした。停止の後でcanceledになる。 (state: string 必須 NULL不可, canceling固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[失敗した依頼をもう一度試す](interfaces.md#IF004) — 失敗した依頼のIDを受ける。指示文を直してから試す場合は、先にこの呼出しで待ちに戻し、「待ちの依頼を並べ替える・指示文を直す・AIを変える」で直す。 / 待ちに戻し、順番を最後にする。 / NOT_FOUND、STATE_CONFLICT、PARENT_DELETED（切り出し元か対象の動画が削除済み）、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: request_id: string 必須 NULL不可, UUID。 / 応答: success: 待ちに戻した。 (queue_position: integer 必須 NULL不可, 今の最大+1。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[作成キューを止める・再開する](interfaces.md#IF005) — action=stopかresumeを受ける。 / キューの運転の状態を返す。 / INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: action: string 必須 NULL不可, stopかresume。 / 応答: stopping: 作成中の1本が終わったら止まる。 (run_state: string 必須 NULL不可, stopping固定。) / stopped: 止まった。 (run_state: string 必須 NULL不可, stopped固定。) / resumed: 動いている。 (run_state: string 必須 NULL不可, active固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[記録を読み取る（マップ・キュー・一覧・手直しの中身）](interfaces.md#IF017) — opごとに読み取る内容を変える。記録を変えない。 / opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 / INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 必須 NULL不可, map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。 / project_id: string 任意 NULL不可, op=mapとpublicationでは必須。 / video_id: string 任意 NULL不可, op=fix_contentでは必須。 / template_kind: string 任意 NULL不可, op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。 / image_kind: string 任意 NULL不可, op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。 / cursor: string 任意 NULL可, 続きを取るときの位置。nullか無しは始めから。 / 応答: success: 読み取った。 (payload: object 必須 NULL不可, op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision）、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。; next_cursor: string 必須 NULL可, 続きが無ければnull。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。 |

#### 作成キュー

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成キュー"]
  n1["項目: 絞り込み（すべて・作成中と待ち・失敗・完了）、依頼の一覧（状態・順番・依頼元・依頼した時刻）、止める・再開する、ログ。 作成のAIが要る依頼には、作成のAIのモデルを示す（今の一覧の表示名、無…"]
  n2["入力検査: 指示文の直しは1文字以上。"]
  n3["操作と可否: 順番を変える・指示文を直す・AIを変える（待ちの作成の依頼だけ。AIを変えるとモデルは新しいAIの既定に戻る。モデルだけを変える操作は無い。人が決めた（2026-12-07、issue #95））…"]
  n4["保存結果: STATE_CONFLICTは「状態が変わりました」と示して読み直す。取り消しがSTATE_CONFLICTかNOT_FOUNDで断られたときは、確認を閉じてこの知らせを作成キューの中身のいち…"]
  n5["フォーカスとキーボード操作: 取り消しの確認は「取り消す」ボタンでなく「やめる」へ先に移る。取り消しが断られたときは知らせへ、知らせを「閉じる」で消したときは画面の見出しへ移る。もう一度試せたときは、押したボタンが無くなる…"]
  n6["更新通知: queue_changedで読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI010"></a>
### 設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）

| 項目 | 内容 |
| --- | --- |
| 項目 | 表示（端末に合わせる・明・暗）、作業フォルダ（選ぶ）、Claude CodeとCodexのそれぞれの接続と「接続し直す」、既定のAI（Claude Code・Codex）、Claude CodeとCodexのそれぞれの既定のモデル（「指定しない（AIの既定）」とそのAIの今のモデルの一覧。人が決めた（2026-12-07、issue #95））、既定の声と「声を作る・選ぶ」（「設定 › 声」の画面へ移る。docs/detailed-design-voice）、既定の書き出し（MP4だけ・MP4とPowerPoint）、派生の最初に「どこから来たか」の場面を入れる、キューを自動で進める、スマホをつなぐ（コードと期限、作り直す）、つないだスマホの一覧と名前を変える・外す、YouTubeのアカウント、取り次ぎ役の接続。 |
| 入力検査 | 入力は選択だけである。 |
| 表示状態 | コードは期限までの残りを分で示す。取り次ぎ役とつながっていなければコードを作れないことを示す。 既定のモデルは、そのAIの一覧が空のとき（つながっていない、または読めなかった）は保存した値を示すだけで選べなくする（人が決めた（2026-12-07、PR #196））。 保存した既定のモデルが今の一覧に無いときは、その値をそのまま選択肢に足して示す（人が決めた（2026-12-07、PR #200））。 取り次ぎ役の接続は、デザインの並びで作成のAIの次の「スマホから頼む」の区画に、見出し「取り次ぎ役」と、作成のAIと同じ札（つながっている・つないでいる・つながっていない）と説明で示す。つなぎ直しは中核が自動で行うので「接続し直す」は置かない（人が決めた（2026-12-09、PR #244 の質問で答えた））。説明は、つながっていれば「取り次ぎ役とつながっています。つないだスマホから、このPCに依頼を送れます。」、not_deployedは配備の命令を、unauthorizedとversion_mismatchは配備の命令を実行し直すことを、replacedは同じ鍵の別のPCに接続を譲って1分後につなぎ直すことを、failedは自動でつなぎ直すことを示す。つなぎ直している間も前の理由の文を残す（説明の文は人が決めた（2026-12-09、PR #244 の質問で答えた））。 取り次ぎ役の札と説明の下に「端末を追加する」を置き、取り次ぎ役とつながっていなければ押せなくして「取り次ぎ役とつながると、つなぎ込みのコードを作れます。」と示す。押すとデザインの「スマホをつなぐ」の窓を開いてコードを作り、手順（「スマホで学習ツリーのアプリを開き、「設定」を開きます。」「「PC」に次のコードを入れ、「つなぐ」を押します。」。スマホの設定の画面のタブ「設定」・区画の題「PC」・ボタン「つなぐ」の名前と、入れてから押す順に合わせる。人が決めた（2026-12-12、#305 の質問で答えた））、3けたずつ空けたコード、「あと<分>分で切れます。」（期限までの残りをPCの時計で1秒ごとに数え直し、分に切り上げる）、「スマホからの入力を待っています。」と、「コードを作り直す」「やめる」を出す。期限が来たら期限切れを示す。RELAY_OFFLINE・DEVICE_LIMIT・RESULT_UNKNOWN・INVALID_INPUT（「このアプリの版では、取り次ぎ役がコードを作れません。」）の文は窓の中に示す。コードの文字は晴天の題の大きさにする。つながったことの知らせとスマホの一覧は#75・#76で足す（人が決めた（2026-12-09、PR #251 の質問で答えた））。 期限切れの文「コードの期限が切れました。」と、窓の状態の文を句点で終えること、作り直せたらデザインの「コードを作り直しました」を窓の外の通知ではなく窓の中の読み上げる範囲に「コードを作り直しました。」と示すこと（窓はshowModalで開くので、外の通知は覆いの下になり押せず読み上げられないため）（人が決めた（2026-12-09、PR #251 の質問で答えた））。 つないだスマホの一覧は「端末を追加する」の上に置き、行に名前、2行目（最後の依頼の日時。まだ無ければ「<日>につなぎました」。最後の依頼の日時は、そのスマホが作った作成の依頼のうちいちばん新しい、頼んだ時刻（requestsでdevice_idが合う行のcreated_atの最大）で、一覧やキューを読んだだけの時刻（devices.last_seen_at）は出さない（人が決めた（2026-12-14、#341 の質問で答えた）））、「つながっています」の札、「名前を変える」「外す」を並べる。名前を変えるはデザインに無いので、動画の「名前を変える」と同じ形のモーダルにする。外した結果はToastで示し、取り次ぎ役へ届かなかったときは「取り次ぎ役には、次につながったときに伝えます」を足す（人が決めた（2026-12-09、PR #258 の質問で答えた））。 |
| 操作と可否 | 設定の値は「設定を保存する」、コードを作るは「つなぎ込みのコードを作る」、外すと名前を変えるは「スマホを外す・名前を変える（PCから）」（外すは確認の後）、YouTubeは公開の設計の「YouTubeのアカウントをつなぐ」を呼ぶ。 YouTubeの区画はデザインに無いので、作成のAIの区画と同じ形で設定の画面の最後に置き、OAuthクライアント（「JSONを選ぶ」）とアカウント（「つなぐ」「つなぎ直す」「外す」。外すは確認の後）を示す。許可を待つ間は「ブラウザーで許可してください」の窓に「やめる」を出す（人が決めた（2026-12-09、PR #240 の質問で答えた））。 |
| 保存結果 | 外したことが取り次ぎ役へ届いていなければ「<名前>を外しました。取り次ぎ役には、次につながったときに伝えます」と示す（人が決めた（2026-12-09、PR #258 の質問で答えた））。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 既定のモデルの保存がAPP_SETTING_INVALID_VALUEで断られたら、keyがdefault_model_claude_codeかdefault_model_codexなので「このモデルは選べません。」と示す（人が決めた（2026-12-07、PR #196））。 既定のモデルを保存したら「<AIの名前>の既定のモデルを「<表示名>」にしました」と通知で示す（人が決めた（2026-12-07、PR #200））。 |
| フォーカスとキーボード操作 | 外す確認では「やめる」へ先に移る。 |
| 更新通知 | connection_changedで更新する。 |
| 共通の状態 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>[つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>[PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 使う境界 | [つなぎ込みのコードを作る](interfaces.md#IF027) — PCのIDだけを送る。コードと期限は取り次ぎ役が決める。 / 6けたのコードと期限を返す。 / PCがつながっていなければ送れない。 pairedのスマホが既に5台ならDEVICE_LIMITを返す（学習者が決めた）。 / 入力: type: string 必須 NULL不可, issue_code固定。 / id: string 必須 NULL不可, 対応付けのUUID。 / 応答: issued: 新しいコードを作った。 (code: string 必須 NULL不可, 000000〜999999の6けたの数字の文字列。; expires_at: integer 必須 NULL不可, 取り次ぎ役の時計のUTCミリ秒。作った時刻+600000。) / offline: PCが取り次ぎ役とつながっていない。 (code: string 必須 NULL不可, RELAY_OFFLINE固定。) / device_limit: pairedのスマホが5台あり、コードを作らなかった。 (code: string 必須 NULL不可, DEVICE_LIMIT固定。) / 最大サイズ: 「取り次ぎ役との常時の接続（PC）」の1通の上限に従う。<br>[スマホを外す・名前を変える（PCから）](interfaces.md#IF028) — スマホのIDを受け、op=unpairで外し、op=renameで名前を変える。 / 外したことを返す。取り次ぎ役へ届いたかを分けて返す。 / INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: op: string 任意 NULL不可, unpairかrename。無しはunpair。 / device_id: string 必須 NULL不可, UUID。 / name: string 任意 NULL不可, op=renameでは必須。前後の空白を除いて1〜40文字。PCのdevices.nameだけを変える。 / 応答: renamed: 名前を変えた。 (name: string 必須 NULL不可, 変えた後の名前。) / revoked: PCで外した。 (relay_synced: boolean 必須 NULL不可, 取り次ぎ役でも外したらtrue。) / already: 既に外してある。 () / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[設定を保存する](interfaces.md#IF038) — 設定の名前と値を1つずつ受ける。 / 保存した値を返す。 / INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: key: string 必須 NULL不可, app_settingsのkeyのうち、theme・projects_root・default_agent・default_model_claude_code・default_model_codex・default_export・add_origin_scene・auto_advance_queueのどれか。relay_urlとpc_idは中核だけが書く。default_voiceとvoicevox_urlは声の詳細設計の「使うエンジンと既定の声を保存する（VoiceService.Save）」だけが書く。 / value: string 必須 NULL不可, keyごとの値（表app_settings）。projects_rootは絶対パス。default_model_claude_codeとdefault_model_codexは、そのAIの今のモデルの一覧のvalueか、「指定しない」を表す空の文字列。 / 応答: success: 保存した。 (value: string 必須 NULL不可, 保存した値。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。値は1000文字以下とする。 |

#### 設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）"]
  n1["項目: 表示（端末に合わせる・明・暗）、作業フォルダ（選ぶ）、Claude CodeとCodexのそれぞれの接続と「接続し直す」、既定のAI（Claude Code・Codex）、Claude…"]
  n2["入力検査: 入力は選択だけである。"]
  n3["操作と可否: 設定の値は「設定を保存する」、コードを作るは「つなぎ込みのコードを作る」、外すと名前を変えるは「スマホを外す・名前を変える（PCから）」（外すは確認の後）、YouTubeは公開の…"]
  n4["保存結果: 外したことが取り次ぎ役へ届いていなければ「次につないだときに送ります」と示す。 DEVICE_LIMITは「つなげるスマホは5台までです」と示す。 既定のモデルの保存がAPP_SETTIN…"]
  n5["フォーカスとキーボード操作: 外す確認では「やめる」へ先に移る。"]
  n6["更新通知: connection_changedで更新する。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI011"></a>
### スマホアプリ プロジェクトと動画

| 項目 | 内容 |
| --- | --- |
| 項目 | プロジェクトの一覧、動画の一覧（深さと「どこから来たか」）、動画の画面（再生の枠、派生を頼む、手直し）。プロジェクトの行は「動画 N本」と、作成中の動画があれば「作成中」の札を出す。下のタブはプロジェクト・頼む・設定の3つにし、「キュー」は #79 で足す。アプリを開いたら、つないでいればプロジェクトの一覧、つないでいなければ設定を最初に出す（人が決めた（2026-12-09、PR #260 の質問で答えた））。#79 で「キュー」を「頼む」と「設定」の間に足した（置く所は人が決めた（2026-12-10、PR #270 の質問で答えた））。 |
| 入力検査 | 入力は無い。 |
| 表示状態 | 埋め込めない動画は「PCで公開すると見られます」と示す。ただし、公開中か反映中のプロジェクトで、次の反映で載る動画（list_videosのreflectがfixedかnew）は、反映まで再生できないので、題「PCで反映すると見られます」を示す。説明は、手直しした動画（fixed）は「手直しした内容は、PCでこのプロジェクトを反映すると、ここで再生できます。」、最後の反映の後にできた動画（new）は「PCでこのプロジェクトを反映すると、ここで再生できます。」とする。反映を押した後、上げる依頼が済むまでの間も同じ文を出す（人が決めた（2026-12-12、#306 の質問で答えた）。newの説明は作業役の案（人の確認待ち、#306））。PCとつながっていないときは送れないことと設定からつなぐ方法を示し、「もう一度読み込む」も出す。作成に失敗した動画は「失敗」の札で示す（人が決めた（2026-12-09、PR #260 の質問で答えた））。 取り次ぎ役がAPP_UPDATE_REQUIRED（426）で断ったら、題「スマホアプリを新しい版にしてください。」と説明「PCで作った新しい版のアプリを入れてから、もう一度お試しください。」を示し、「もう一度読み込む」も出す（人が決めた（2026-12-10、PR #266 の質問で答えた））。 |
| 操作と可否 | 動画を選ぶと動画の画面へ、派生を頼むと「スマホアプリ 頼む」の派生の入力へ移る。 |
| 保存結果 | 非該当。 |
| フォーカスとキーボード操作 | どの画面にも左上に戻る操作を置く。 |
| 更新通知 | 画面を開くたびに「スマホの操作を取り次ぐ」のlist_*で読み直す。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 使う境界 | [スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。 |

#### スマホアプリ プロジェクトと動画

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリ プロジェクトと動画"]
  n1["項目: プロジェクトの一覧、動画の一覧（深さと「どこから来たか」）、動画の画面（再生の枠、派生を頼む、手直し）。"]
  n2["入力検査: 入力は無い。"]
  n3["操作と可否: 動画を選ぶと動画の画面へ、派生を頼むと「スマホアプリ 頼む」の派生の入力へ移る。"]
  n4["保存結果: 非該当。"]
  n5["フォーカスとキーボード操作: どの画面にも左上に戻る操作を置く。"]
  n6["更新通知: 画面を開くたびに「スマホの操作を取り次ぐ」のlist_*で読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI012"></a>
### スマホアプリ 頼む

| 項目 | 内容 |
| --- | --- |
| 項目 | 元の動画（プロジェクト・題・解説する内容・テンプレート）と派生（プロジェクト・動画・用語・時刻・テンプレート）の切り替え。 作成のAIの選択（初めはPCの既定）。 作成のAIのモデルは選ばず、PCの設定のそのAIの既定で作る（人が決めた（2026-12-07、issue #95））。 住所は /request で、種類・プロジェクト・派生の動画を検索の値（kind・projectId・videoId）に持つ。派生の動画は「変える」か「動画を選ぶ」で /request/videos へ移って選び、選べるのは完了の動画だけにする。テンプレートは6個以上ならSelectで選び、作成のAIはSelectで「PCの既定・Claude Code・Codex」から選ぶ（人が決めた（2026-12-10、PR #270 の質問で答えた））。 テンプレートの初めの選択は、PCの頼むモーダルと同じく、プロジェクトの既定、無ければ先頭とする（人が決めた（2026-12-10、PR #270 の質問で答えた））。 |
| 入力検査 | 題か用語が空なら送らない。時刻は分:秒。 |
| 表示状態 | 送信中はボタンを無効にする。RESULT_UNKNOWNでは「送れたか分かりません。もう一度送ると確かめます」と示す。 答え（成功か断り）が来るまでは、中身を変えても同じclient_request_idで送り直す。断りで作り直すのは、PCが同じ組の前の依頼を探した後に返す断りだけで、PC_OFFLINE・RELAY_UNAVAILABLE・取り次ぎ役のINVALID_INPUTなど、PCに届いたかが分からないか届いていない誤りでは同じ値のまま送る。 PCが前の依頼を返した（duplicate）とき、その値で送った中身がどれも今と同じなら、ふつうに送れたと示して「続けて頼む」で欄を空ける。違う中身があれば、「前に送った依頼が入っていました」と「直した中身はまだ送っていません」を示し、前の依頼の題は示さず、入力に戻っても入れた値を残す。 入れた値・送りかけのclient_request_id・送った後の表示は、タブを移ったり動画を選び直したりして画面を離れても残し、動画の画面の「派生を頼む」から来たときは、送った後の表示があれば閉じて入力を示す。 書きかけを持つのはアプリを開いているあいだだけで、閉じた後の送り直しは別の依頼になりうる（どれも人が決めた（2026-12-10、PR #270 の質問で答えた））。 作り直す断りのコードの一覧と、ボタンの文「入力に戻る」も人が決めた（2026-12-10、PR #270 の質問で答えた）。 |
| 操作と可否 | 送ると「スマホの操作を取り次ぐ」のcreate_requestを呼び、送った後はキューへ進める。 ただしキューの画面（#79）ができるまでは進めず、頼む画面に「PCに送りました」を示す（人が決めた（2026-12-10、PR #270 の質問で答えた））。#79 でキューの画面ができた後も自動では進めず、「PCに送りました」に「キューを見る」を置いて進める。作成キューを読めたら、送るボタンの上に「PCにつながっています」「送ると作成キューのN番目に入ります。」（Nは待ちの数+1）の枠を出す。PCの名前は持たないので「自宅の」は付けない（人が決めた（2026-12-10、PR #276 の質問で答えた））。 |
| 保存結果 | PC_OFFLINEは送れないことと設定からつなぐ方法を示す。 AGENT_OFFLINEは「選んだAIがPCでつながっていません」と示す。 INVALID_INPUTでfield=modelなら、スマホではモデルを直せないので「PCの設定の既定のモデルが使えません。PCの設定で選び直してください」と示し、送った内容は残す（人が決めた（2026-12-07、PR #196））。 |
| フォーカスとキーボード操作 | 誤りの欄へ移る。field=modelのときはモデルの欄が無いので、画面の上の誤りの文へ移る（人が決めた（2026-12-07、PR #196））。 |
| 更新通知 | 送った後に「送りました」を示す。 キューの画面（#79）ができるまでは、「PCに送りました」と依頼の題（元の動画は題、派生は用語）と「続けて頼む」を示し、キューへは進めない（人が決めた（2026-12-10、PR #270 の質問で答えた））。#79 で「キューを見る」を足し、送った依頼が待ちなら「「題」は作成キューのN番目に入りました。」と示す。分からない（読めない・もう作成中）ときは前の文のまま（人が決めた（2026-12-10、PR #276 の質問で答えた））。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 使う境界 | [スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。 |

#### スマホアプリ 頼む

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリ 頼む"]
  n1["項目: 元の動画（プロジェクト・題・解説する内容・テンプレート）と派生（プロジェクト・動画・用語・時刻・テンプレート）の切り替え。 作成のAIの選択（初めはPCの既定）。 作成のAIのモデルは選ばず、…"]
  n2["入力検査: 題か用語が空なら送らない。時刻は分:秒。"]
  n3["操作と可否: 送ると「スマホの操作を取り次ぐ」のcreate_requestを呼び、送った後はキューへ進める。 ただしキューの画面（#79）ができるまでは進めず、頼む画面に「PCに送りました」を示す（…"]
  n4["保存結果: PC_OFFLINEは送れないことと設定からつなぐ方法を示す。 AGENT_OFFLINEは「選んだAIがPCでつながっていません」と示す。 INVALID_INPUTでfield=mod…"]
  n5["フォーカスとキーボード操作: 誤りの欄へ移る。field=modelのときはモデルの欄が無いので、画面の上の誤りの文へ移る（人が決めた（2026-12-07、PR #196））。"]
  n6["更新通知: 送った後に「送りました」を示す。 キューの画面（#79）ができるまでは、「PCに送りました」と依頼の題（元の動画は題、派生は用語）と「続けて頼む」を示し、キューへは進めない（人が決めた（2…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI013"></a>
### スマホアプリ キューと設定

| 項目 | 内容 |
| --- | --- |
| 項目 | キュー（作成中は段階と始まってからの時間、待ちと失敗、取り消す、もう一度試す）、設定（PCとつなぐのコード（6けた）、知らせの設定、このスマホを外す）。表示の明暗は端末に合わせ、設定に項目を置かない（人が決めた（2026-12-07、PR #209））。 |
| 入力検査 | コードは6けたの数字でなければ「6けたの数字を入れてください」と示し送らない。 作成中の依頼の取り消しは、PCと同じく確認してから送る。 |
| 表示状態 | 失敗した依頼があれば印を付ける。 #79 では、下のタブの「キュー」も自分で作成キューを読み、失敗が在れば点を付け、読み上げに「失敗した依頼あり」を添える（タブも読むことは人が決めた（2026-12-10、PR #276 の質問で答えた））。一覧は作成中と取り消し中・待ち（何番目か）・失敗の順に並べ、完了と取り消し済みは出さず、デザインの「すべて」の切り替えと「見る」は作らない。行の補足は依頼の種類の名前で、作成中は段階と始まってからの時間を添える。行を選ぶと下から出る枠（住所の検索の値 requestId）で「もう一度試す」（失敗）・「依頼を取り消す」（待ち・作成中・失敗。PCと同じく枠の中で確かめてから送る）・「閉じる」を出し、断られたら枠の中に帯で示す（人が決めた（2026-12-10、PR #276 の質問で答えた））。行を選ぶと履歴に積み、Androidの戻るでは枠だけを閉じる（人が決めた（2026-12-10、PR #276 の質問で答えた））。「閉じる」と、取り消せた・もう一度試せたときも戻るで閉じる。押した後の読み直しで行が消えても（PCで完了・取り消し済みになっていた、依頼が無かった）、枠を残して断られたことを帯で示す。取り消して行が消えたら、枠を閉じた後のフォーカスを画面の題「キュー」へ移す（この3つは人が決めた（2026-12-10、PR #276 の質問で答えた））。戻る先が無ければ（住所から直に開いた）検索の値を外して置き換え、送っている間に戻るで枠が閉じていたら戻らない。押す前に開いている依頼が一覧から無くなったとき（PCで完了したなど）も枠を残し、押した後に断られて無くなったときと同じく、帯（押す前は「この依頼は作成キューの一覧から無くなりました。」）と「閉じる」だけを出し、通らない操作のボタンは出さない（人が決めた（2026-12-10、寝る前に推奨どおりと答えた））。 コードでつなぐときに取り次ぎ役がAPP_UPDATE_REQUIRED（426）で断ったら、フォームの上の帯に題「スマホアプリを新しい版にしてください。」と説明「PCで作った新しい版のアプリを入れてから、もう一度お試しください。」を示す（人が決めた（2026-12-10、PR #266 の質問で答えた））。 取り次ぎ役にスマホの鍵を断られて（UNAUTHORIZED）「PC」の区画がつなぐフォームに替わったときは、区画の上に帯で題「このスマホはPCから外されています。」と説明「PCに出るコードを入れて、つなぎ直してください。」を示し、つなぎ直すかアプリを閉じるまで残す（人が決めた（2026-12-12、#318 の質問で答えた））。 |
| 操作と可否 | 取り消す・もう一度試すは「スマホの操作を取り次ぐ」、つなぐは「コードでスマホをつなぐ」、知らせは「知らせの受け取りを登録する」、外すは「スマホの操作を取り次ぐ」のunpair_selfを呼ぶ。知らせの許可はアプリの起動のときにAndroidが求め（Android 13以上）、設定の画面に知らせの状態（受け取る・準備中・受けない）を示す。#293 では、設定の「PC」の区画の下に「お知らせ」の区画（見出しは読み上げだけ）を置き、スイッチ「できたら知らせる」（補足「作成が終わったときと、失敗したとき」、既定はオン）の下に、状態を晴天のバッジ（受け取る＝完了の緑・準備中＝注意の黄・受けない＝通常の灰）で示し、受けない・準備中は理由を1行添える。状態は上から順に、スイッチがオフ・Androidの知らせの許可が無い（チャンネルcreation_highを切った場合も）・FCMのトークン（宛先）を取れない・PCとつないでいない、なら受けない、今のトークンと今のスイッチの値を取り次ぎ役に置けていなければ準備中、置けたら受け取るとする。スイッチを切り替えて取り次ぎ役に送れなかったら、値を残して準備中にし、次の起動で送り直す。許可が無いときは、理由の1行に加えて「Androidの設定を開く」を置き、このアプリの知らせの設定（ACTION_APP_NOTIFICATION_SETTINGS）を開き、戻ったら状態を読み直す（ここまで人が決めた（2026-12-12、#293 の質問で答えた））。オフに切り替えて取り次ぎ役に送れなかったときも、取り次ぎ役はまだ知らせるので準備中にすること（つないであり、この起動で受けたトークンがある場合）、理由の文、バッジの灰を晴天のBadgeの通常で示すことは作業役の案（人の確認待ち、#293）。 |
| 保存結果 | CODE_INVALIDは「コードが違うか期限が切れています」と示す。 #261 では、つないであるときに「PC」の区画に「このスマホを外す」を置き、確かめの窓（題「このスマホを外しますか」、本文「外すと、このスマホから依頼を送れなくなります。もう一度つなぐには、PCに出るコードが必要です。」、「やめる」と「外す」）の後にunpair_selfを送る。PCで外せなくても端末の鍵を消し、知らせ「このスマホを外しました」を出す。PCで外せなかったとき（PCとつながっていない・答えが分からない・断られた）は、区画の上に帯で題「PCの一覧からも外してください。」と説明「PCに外したことを伝えられませんでした。PCの設定の「つないでいる端末」から、このスマホを外してください。」を示し、つなぎ直すか設定の画面を離れるまで残す。UNAUTHORIZEDはPCで既に外してあるので帯を出さない。鍵を消せなかったときは帯で誤りを示す。窓を閉じたら区画の題「PC」へフォーカスを移し、PCから読んだ一覧とキューは全て空にして読み直す（文はデザインのPhoneRequest2.dc.htmlのまま。帯の文と、帯・フォーカス・読み直しは作業役の案（人の確認待ち、#261））。 |
| フォーカスとキーボード操作 | どの画面にも戻る操作を置く。 |
| 更新通知 | 画面を開くたびにlist_queueで読み直す。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>[つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 使う境界 | [スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。<br>[コードでスマホをつなぐ](interfaces.md#IF033) — 6けたのコードとスマホの名前を送る。 / スマホの鍵を1度だけ返す。 / INVALID_INPUT（400）、CODE_INVALID（409）、DEVICE_LIMIT（409）、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。間違えたコードの数え方は「スマホとPCをつなぐ・外す」のとおりで、5回でそのコードを無効にする。 / 入力: code: string 必須 NULL不可, ^[0-9]{6}$。 / device_name: string 必須 NULL不可, 1〜40文字。スマホアプリが端末の種類から作って送る（Androidでは「Android（アプリ）」）。PCで変えられる。 取り次ぎ役は前後の空白を除いてから数え、除いた名前を保存する（人が決めた（2026-12-09、PR #254 の質問で答えた））。 / 応答: paired: つないだ。 (device_id: string 必須 NULL不可, UUID。; device_token: string 必須 NULL不可, 256ビットの乱数のbase64url。この答えでだけ渡す。) / code_invalid: コードが無いか、期限切れか、使用済みである。 (code: string 必須 NULL不可, CODE_INVALID固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / device_limit: pairedのスマホが5台あり、つながなかった。コードは使用済みにしない。 (code: string 必須 NULL不可, DEVICE_LIMIT固定。) / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 1KiB以下。<br>[知らせの受け取りを登録する](interfaces.md#IF034) — FCMのトークンと、作成が終わったとき・失敗したときの知らせの有効・無効を送る。スマホアプリの中のGoが、つないだときとトークンが変わったときと、設定の「お知らせ」の区画のスイッチ「できたら知らせる」を切り替えたときに送る。知らせの有効・無効は、スイッチの値（phone_storageのnotify_enabled）で2つを同じにし、オフでもトークンは残して両方falseで送る（人が決めた（2026-12-12、#293 の質問で答えた））。 / 保存したことを返す。 / INVALID_INPUT、UNAUTHORIZED、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。 / 入力: fcm_token: string 必須 NULL可, FCMの登録トークン。英数字と:・.・-・_の20〜4096文字。nullなら届け先を消す（知らせをやめる）。 / notify_done: boolean 必須 NULL不可, 作成が終わったときに知らせる。 / notify_failed: boolean 必須 NULL不可, 失敗したときに知らせる。 / 応答: saved: 保存した。 () / unauthorized: 鍵が無効である。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 4KiB以下。 |

#### スマホアプリ キューと設定

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリ キューと設定"]
  n1["項目: キュー（作成中は段階と始まってからの時間、待ちと失敗、取り消す、もう一度試す）、設定（PCとつなぐのコード（6けた）、知らせの設定、このスマホを外す）。表示の明暗は端末に合わせ、設定に項目を置かない（人が決めた（2026-12-07、PR #209））。"]
  n2["入力検査: コードは6けたの数字でなければ「6けたの数字を入れてください」と示し送らない。 作成中の依頼の取り消しは、PCと同じく確認してから送る。"]
  n3["操作と可否: 取り消す・もう一度試すは「スマホの操作を取り次ぐ」、つなぐは「コードでスマホをつなぐ」、知らせは「知らせの受け取りを登録する」、外すは「スマホの操作を取り次ぐ」のunpair_s…"]
  n4["保存結果: CODE_INVALIDは「コードが違うか期限が切れています」と示す。"]
  n5["フォーカスとキーボード操作: どの画面にも戻る操作を置く。"]
  n6["更新通知: 画面を開くたびにlist_queueで読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI015"></a>
### スマホアプリ 手直し

| 項目 | 内容 |
| --- | --- |
| 項目 | 「手直し（PCアプリ）」と同じ項目。ただし作成のAIのモデルの選択は置かず、直しを頼むとPCの設定のそのAIの既定のモデルで直す（人が決めた（2026-12-07、issue #95））。 |
| 入力検査 | 「手直し（PCアプリ）」と同じ。 |
| 表示状態 | PCとつながっていないときは手直しを送れないことを示す。 |
| 操作と可否 | 「スマホの操作を取り次ぐ」のget_fix_content・save_fix・create_request（instruct_fix）を呼ぶ。 |
| 保存結果 | 「手直し（PCアプリ）」と同じ。ただし直しを頼んでINVALID_INPUTでfield=modelのときは、「PCの設定の既定のモデルが使えません。PCの設定で選び直してください」と示し、直したいことの入力は残して、画面の上の誤りの文へフォーカスを移す（人が決めた（2026-12-07、PR #196））。 |
| フォーカスとキーボード操作 | 戻る操作を置く。 動画の画面の完了の動画に「手直しする」を置き、住所/projects/<プロジェクト>/videos/<動画>/fixの画面へ移る。画面の上のHeaderの「動画に戻る」で動画の画面へ戻る。場面の欄・保存する・直したいことを書いて頼むを上から1列に並べ、ナレーションの欄も複数行にし、文の区切りを変えないよう改行は除く。保存と頼むの誤りは画面の上の1つの帯に出して帯へフォーカスを移し、PCとつながっていないときは「設定を開く」を添える。直したいことの形の誤りと空の欄は、その欄の下に出す。保存の送りかけのclient_request_idと書きかけの直したいことは、答えが来るまで画面の外に持ち、画面を離れて戻っても同じ値で送り直す。頼むと「キューを見る」付きで知らせて動画の画面へ戻る。送れたか分からなかった後に直したいことを変えて頼み、PCが前の依頼を返したとき（duplicate）は、頼む画面と同じく今の直したいことを残して画面に残り、前の依頼が入っていたことを知らせる。ナレーションを直して声の作り直しが作成キューに入ったら、キューと動画の一覧も読み直す（人が決めた（2026-12-11、PR #278 の質問で答えた））。場面の欄で直した文も画面の外に持ち、「設定を開く」や「動画に戻る」で画面を離れて戻っても残す（保存できたら空ける）。送り直すかは、頼むは頼む画面と同じコードの一覧にREQUEST_INVALID_INSTRUCTIONを足したもの、保存はPCの保存が返す断り（AGENT_OFFLINE・VIDEO_INVALID_VIDEO_ID・PROJECT_NOT_FOUND・VIDEO_NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・VIDEO_INVALID_EDITS・VIDEO_INVALID_EXPECTED_CONTENT_REVISION）のときだけ作り直し、ほかは同じ値で送り直す（人が決めた（2026-12-11、PR #278 の質問で答えた））。保存できたときに空けるのは送ったときのままの文だけにし、答えを待っている間に直した文は残す。 |
| 更新通知 | 保存の答えで読み直す。 保存できたときと、REVISION_CONFLICT・RESULT_UNKNOWNのときに中身を読み直し、画面に残る（人が決めた（2026-12-11、PR #278 の質問で答えた））。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 使う境界 | [スマホの操作を取り次ぐ](interfaces.md#IF031) — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。 |

#### スマホアプリ 手直し

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリ 手直し"]
  n1["項目: 「手直し（PCアプリ）」と同じ項目。ただし作成のAIのモデルの選択は置かず、直しを頼むとPCの設定のそのAIの既定のモデルで直す（人が決めた（2026-12-07、issue #95））。"]
  n2["入力検査: 「手直し（PCアプリ）」と同じ。"]
  n3["操作と可否: 「スマホの操作を取り次ぐ」のget_fix_content・save_fix・create_request（instruct_fix）を呼ぶ。"]
  n4["保存結果: 「手直し（PCアプリ）」と同じ。ただし直しを頼んでINVALID_INPUTでfield=modelのときは、「PCの設定の既定のモデルが使えません。PCの設定で選び直してください」と示し…"]
  n5["フォーカスとキーボード操作: 戻る操作を置く。"]
  n6["更新通知: 保存の答えで読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
