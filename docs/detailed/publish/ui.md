<!-- generated-by: write-detailed-design-document; body-sha256: 7c0648ec912b997841f9a3ea367bf6b868a6b7e4fdd8ea2dbf3d837cf7747dd9 -->
# 画面と操作

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

利用者が保存状態と操作結果を判断できるよう、項目、操作、表示とフォーカスを定義する。

## 画面

<a id="UI009"></a>
### Web公開の管理

| 項目 | 内容 |
| --- | --- |
| 項目 | プロジェクトごとの状態、載せる範囲、見られる人、合言葉（自動で作り、作ったときに1度だけ示してコピーできる。「作り直す」）、公開リンク、最後に反映した日時、まだ載っていない本数。 |
| 入力検査 | 範囲が選んだ元の動画なら1つ以上選ぶ。合言葉は入力しない（判断「合言葉はPCアプリが自動で作る」）。 |
| 表示状態 | 状態「プロジェクトの公開の状態」の状態を、公開していない・公開の準備中・公開中・反映中・公開をやめているの文字で示す。 |
| 操作と可否 | 公開する・反映するは「公開する・反映する」、公開をやめるは「公開をやめる」（確認の後）を呼ぶ。リンクをコピーする。「公開をやめる」はpublished・preparing・updatingで示す（準備中・反映中で進めなくなった公開から抜けるため）。stoppingでは札で示し、今のrun_idに取り消しか失敗の依頼があるときだけ示す（押して作り直すため。features.md の11）。押した後の知らせは「「<プロジェクト名>」の公開をやめる処理を始めました」とする（やめ終える前に出すため。人が決めた（2026-12-09、PR #257 の質問で答えた））。 |
| 保存結果 | YOUTUBE_NOT_CONNECTEDは設定のYouTubeへの移り方を示す。 |
| フォーカスとキーボード操作 | 公開の確認では「やめる」へ先に移る。 |
| 更新通知 | publication_changedで読み直す。 |
| 共通の状態 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 使う境界 | [公開する・反映する](interfaces.md#IF015) — 範囲と見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、公開の処理を始める。 / run_idと作った依頼の本数を返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、YOUTUBE_NOT_CONNECTED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / scope: string 必須 NULL不可, allかselected。 / root_video_ids: array 任意 NULL不可, scope=selectedでは必須で1件以上。元の動画のUUID。 / viewer: string 必須 NULL不可, linkかpassphrase。 / new_passphrase: boolean 任意 NULL不可, trueなら合言葉を新しく作る。viewer=passphraseで合言葉がまだ無いときは、無しでもtrueとして扱う。 / 応答: started: 公開の処理を始めた。 (run_id: string 必須 NULL不可, UUID。; request_count: integer 必須 NULL不可, 作成キューに入れた本数。0なら直ちに公開の情報を置く。; passphrase: string 必須 NULL可, 新しく作った合言葉（31種の文字の12文字）。作らなかったときはnull。PCも保存しないため、画面で1度だけ示す（判断「合言葉はPCアプリが自動で作る」）。) / youtube_not_connected: YouTubeのアカウントの許可が無い。 (code: string 必須 NULL不可, YOUTUBE_NOT_CONNECTED固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[公開をやめる](interfaces.md#IF016) — プロジェクトのIDを受ける。画面で確認してから呼ぶ。 / 公開をやめる処理を始めたことを返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / 応答: started: 公開をやめる処理を始めた。待ちの公開の依頼は取り消した。 (run_id: string 必須 NULL不可, UUID。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |

#### Web公開の管理

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Web公開の管理"]
  n1["項目: プロジェクトごとの状態、載せる範囲、見られる人、合言葉（自動で作り、作ったときに1度だけ示してコピーできる。「作り直す」）、公開リンク、最後に反映した日時、まだ載っていない本数。"]
  n2["入力検査: 範囲が選んだ元の動画なら1つ以上選ぶ。合言葉は入力しない（判断「合言葉はPCアプリが自動で作る」）。"]
  n3["操作と可否: 公開する・反映するは「公開する・反映する」、公開をやめるは「公開をやめる」（確認の後）を呼ぶ。リンクをコピーする。"]
  n4["保存結果: YOUTUBE_NOT_CONNECTEDは設定のYouTubeへの移り方を示す。"]
  n5["フォーカスとキーボード操作: 公開の確認では「やめる」へ先に移る。"]
  n6["更新通知: publication_changedで読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="UI014"></a>
### 公開ページ（トップ・合言葉・動画とマップ）

| 項目 | 内容 |
| --- | --- |
| 項目 | 公開中のプロジェクト、合言葉の入力、再生の枠、マップ、スマホでは派生と、同じ親から切り出したほかの派生（切り出し点の時刻の順）の一覧。 |
| 入力検査 | 合言葉は空なら送らない。 |
| 表示状態 | 「このページは見るだけです。動画の作成と編集は、持ち主のPCアプリで行います。」と示す。切り出し・作成・名前の変更・削除・付け替えの操作を置かない。明暗は端末に合わせ、切り替えのボタンを置かない（人が決めた（2026-12-07、PR #209））。 |
| 操作と可否 | 切り出し点を選ぶとその時刻から再生する。 |
| 保存結果 | WRONG_PASSPHRASEは「合言葉が違います」と示す。 |
| フォーカスとキーボード操作 | スマホではどの画面にも戻る操作を置く。 |
| 更新通知 | 開くたびに「公開中のプロジェクトの一覧を取る」・「マップの情報を取る」で読む。 |
| 共通の状態 | なし |
| 使う境界 | [公開中のプロジェクトの一覧を取る](interfaces.md#IF035) — 入力は無い。 / 一覧に載せるプロジェクトの名前・slug・動画の本数を返す。見る人がlink（誰でも見られる）のプロジェクトだけを載せ、合言葉の要るプロジェクトは載せない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 / FAILED。 / 入力:  / 応答: success: 一覧を返した。X-Robots-Tag: noindex, nofollowを付ける。 (projects: array 必須 NULL不可, name・slug・video_countの配列。合言葉の要るプロジェクトは載せないため、合言葉の有無は持たない。) / failed: 取れなかった。 (code: string 必須 NULL不可, FAILED固定。) / 最大サイズ: 応答は1MiB以下。<br>[マップの情報を取る](interfaces.md#IF036) — 合言葉の要るプロジェクトは合言葉を送る。 / マップの情報とYouTubeの動画のIDと画像のハッシュを返す。画像は「公開ページの画像を取る」で取る。 / NOT_FOUND、PASSPHRASE_REQUIRED、WRONG_PASSPHRASE、RATE_LIMITED。 / 入力: passphrase: string 任意 NULL可, 合言葉の要るプロジェクトでは必須。linkのプロジェクトでは無視する。 / 応答: success: マップの情報を返した。 (map: object 必須 NULL不可, 「公開の情報を置く・消す」で置いたmapと同じ形。) / passphrase_required: 合言葉が要る。 (code: string 必須 NULL不可, PASSPHRASE_REQUIRED固定。) / wrong_passphrase: 合言葉が違う。 (code: string 必須 NULL不可, WRONG_PASSPHRASE固定。) / rate_limited: 試行が多すぎる。 (code: string 必須 NULL不可, RATE_LIMITED固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: 応答は1MiB以下である。 |

#### 公開ページ（トップ・合言葉・動画とマップ）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["公開ページ（トップ・合言葉・動画とマップ）"]
  n1["項目: 公開中のプロジェクト、合言葉の入力、再生の枠、マップ、スマホでは派生と、同じ親から切り出したほかの派生（切り出し点の時刻の順）の一覧。"]
  n2["入力検査: 合言葉は空なら送らない。"]
  n3["操作と可否: 切り出し点を選ぶとその時刻から再生する。"]
  n4["保存結果: WRONG_PASSPHRASEは「合言葉が違います」と示す。"]
  n5["フォーカスとキーボード操作: スマホではどの画面にも戻る操作を置く。"]
  n6["更新通知: 開くたびに「公開中のプロジェクトの一覧を取る」・「マップの情報を取る」で読む。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
