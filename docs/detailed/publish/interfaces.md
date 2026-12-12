<!-- generated-by: write-detailed-design-document; body-sha256: e01dcafe9c5d741da021ef677739cf443530eb390f2d83e167cdab8cd7d9893f -->
# 境界の契約

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **MP4**: 動画のファイルの形式。
- **JPEG**: 画像のファイルの形式。
- **HTTPS**: 暗号化したHTTP。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

境界の両側が同じ意味で実装できるよう、入力、出力、失敗、切断と再送を定義する。

## 境界

<a id="IF015"></a>
### 公開する・反映する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは本体の「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 範囲と見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、公開の処理を始める。 |
| 出力 | run_idと作った依頼の本数を返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、YOUTUBE_NOT_CONNECTED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、範囲と見る人、YouTubeのアカウントの許可、公開の状態、の順とする。 |
| 再送・重複 | 公開の処理が進んでいる間の再送はSTATE_CONFLICTになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: scope<br>型: string<br>必須: true<br>NULL可否: false<br>制約: allかselected。<br>項目パス: root_video_ids<br>型: array<br>必須: false<br>NULL可否: false<br>制約: scope=selectedでは必須で1件以上。元の動画のUUID。<br>項目パス: viewer<br>型: string<br>必須: true<br>NULL可否: false<br>制約: linkかpassphrase。<br>項目パス: new_passphrase<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: trueなら合言葉を新しく作る。viewer=passphraseで合言葉がまだ無いときは、無しでもtrueとして扱う。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: started<br>意味と条件: 公開の処理を始めた。<br>項目: 項目パス: run_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: request_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 作成キューに入れた本数。0なら直ちに公開の情報を置く。<br>項目パス: passphrase<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 新しく作った合言葉（31種の文字の12文字）。作らなかったときはnull。PCも保存しないため、画面で1度だけ示す（判断「合言葉はPCアプリが自動で作る」）。<br>名前: youtube_not_connected<br>意味と条件: YouTubeのアカウントの許可が無い。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: YOUTUBE_NOT_CONNECTED固定。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: unpublished<br>応答名: started<br>次状態: preparing<br>遷移: [unpublished → preparing（公開する）](common.md#TR019) — 「公開する・反映する」の検査を通った。 / 1つのトランザクションで設定・run_id・状態を保存し、公開の依頼を入れる。 / publication_changed・queue_changed。<br>理由: 初めて公開する。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: published<br>応答名: started<br>次状態: updating<br>遷移: [published → updating（反映する）](common.md#TR021) — 「公開する・反映する」の検査を通った。 / 1つのトランザクションでrun_idと状態を保存し、反映の依頼を入れる。 / publication_changed・queue_changed。<br>理由: 反映する。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: conflict<br>次状態: preparing<br>遷移: 非該当<br>理由: 公開の処理が進んでいる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: conflict<br>次状態: updating<br>遷移: 非該当<br>理由: 公開の処理が進んでいる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: stopping<br>応答名: conflict<br>次状態: stopping<br>遷移: 非該当<br>理由: 公開をやめている。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: unpublished<br>応答名: youtube_not_connected<br>次状態: unpublished<br>遷移: 非該当<br>理由: 許可を先に与える。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: published<br>応答名: invalid<br>次状態: published<br>遷移: 非該当<br>理由: 設定は変えない。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: started<br>次状態: preparing<br>遷移: 非該当<br>理由: 取り消された依頼がある公開をやり直す。全部が上がるまで公開ページを更新しない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: started<br>次状態: updating<br>遷移: 非該当<br>理由: 取り消された依頼がある反映をやり直す。公開ページは前の内容のままである。 |
| 許可状態と権利と副作用 | unpublishedとpublishedを許可する。preparingとupdatingでは、今のrun_idの依頼に取り消されたものがあるときだけ許可し、新しいrun_idで足りない依頼を作り直す（状態は変えない）。副作用はpublicationsの更新と作成キューへの依頼の追加である。 |

#### 公開する・反映する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: 範囲と見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、公開の処理を始める。
  alt started 公開の処理を始めた。
    B-->>A: started
  else youtube_not_connected YouTubeのアカウントの許可が無い。
    B-->>A: youtube_not_connected
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  else conflict 今の状態かrevisionが操作を許さず、記録を変えていない。
    B-->>A: conflict
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF016"></a>
### 公開をやめる

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは本体の「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | プロジェクトのIDを受ける。画面で確認してから呼ぶ。 |
| 出力 | 公開をやめる処理を始めたことを返す。 |
| エラーと終了値 | NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、有無、公開の状態、の順とする。 |
| 再送・重複 | 再送はconflictになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: started<br>意味と条件: 公開をやめる処理を始めた。待ちの公開の依頼は取り消した。<br>項目: 項目パス: run_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: published<br>応答名: started<br>次状態: stopping<br>遷移: [published → stopping（公開をやめる）](common.md#TR023) — 学習者が確認した。 / 1つのトランザクションで状態とrun_idを保存する。 / publication_changed。<br>理由: 公開中からやめる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: started<br>次状態: stopping<br>遷移: [preparing → stopping（公開をやめる）](common.md#TR024) — 学習者が確認した。 / 1つのトランザクションで前のrun_idの待ちの依頼を取り消し、状態を保存する。 / publication_changed・queue_changed。<br>理由: 準備中からやめる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: started<br>次状態: stopping<br>遷移: [updating → stopping（公開をやめる）](common.md#TR025) — 学習者が確認した。 / 1つのトランザクションで前のrun_idの待ちの依頼を取り消し、状態を保存する。 / publication_changed・queue_changed。<br>理由: 反映中からやめる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: unpublished<br>応答名: conflict<br>次状態: unpublished<br>遷移: 非該当<br>理由: 公開していない。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: stopping<br>応答名: started<br>次状態: stopping<br>遷移: 非該当<br>理由: 公開をやめる処理をやり直す（止まった依頼を作り直す）。 |
| 許可状態と権利と副作用 | preparing・published・updating・stoppingで許可する。stoppingでは、失敗か取り消しになった非公開にする依頼を新しいrun_idで作り直し、公開の情報の削除（「公開の情報を置く・消す」のDELETE）を送り直す。副作用は前のrun_idの待ちの依頼の取り消しと新しい依頼の追加である。失敗の依頼も取り消し、待ちの非公開にする依頼と作成中の依頼は新しいrun_idに移す（features.md の11。人が決めた（2026-12-09、PR #257 の質問で答えた））。 |

#### 公開をやめる

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: プロジェクトのIDを受ける。画面で確認してから呼ぶ。
  alt started 公開をやめる処理を始めた。待ちの公開の依頼は取り消した。
    B-->>A: started
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  else conflict 今の状態かrevisionが操作を許さず、記録を変えていない。
    B-->>A: conflict
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF024"></a>
### YouTubeに動画を上げる

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：作成キューと処理役 |
| 呼出し先 | YouTube Data APIのvideos.insert（再開できる送信） |
| 通信経路 | HTTPS。許可の範囲はyoutube.uploadとyoutube、送信は再開できる送信の手順を使う（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 |
| 入力と制約 | MP4のファイル、題、説明文、限定公開の設定を送る（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 |
| 出力 | YouTubeの動画のIDを返す。 |
| エラーと終了値 | 認証の失効、1日の上限、送信の失敗、結果の不明、直さないと通らない中身を区別する。201は完了、308は途中、404は送信先の場所の失効、403のquotaExceededと400のuploadLimitExceededは上限（QUOTA_EXCEEDED）、401は認証の失効、400のinvalidTitleとinvalidDescriptionは中身の誤り（INVALID_METADATA。もう一度試しても同じなので、題を直すよう示す）として扱う。 |
| 最大サイズ | MP4は256GBまでである。 |
| 検査順 | 許可の有無、MP4の有無と内容の版、の順とする。 |
| 再送・重複 | 送信先の場所を保存し、もう一度試すと続きから送る（回復「YouTubeへの送信の途中で、接続が切れたかPCアプリが止まっ…」）。 |
| 切断後の扱い | 結果が不明なら失敗にし、送信先の場所で終わっていたかを確かめる。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: file<br>型: string<br>必須: true<br>NULL可否: false<br>制約: MP4の絶対パス。<br>項目パス: snippet.title<br>型: string<br>必須: true<br>NULL可否: false<br>制約: videos.titleの<と>を全角の＜と＞に置き換えたもの。100文字以下。YouTubeは<と>を受けない。<br>項目パス: snippet.description<br>型: string<br>必須: true<br>NULL可否: false<br>制約: プロジェクトの名前と改行と公開ページの住所（https://公開の住所/p/<slug>）。公開していないときは名前だけ。動画の声（本体のvideos.voice）がVOICEVOXの話者なら、最後に話者の表記の行を足す（表記は声の詳細設計の表記の表から作る）。<と>は全角にし、5000バイトを超えるなら、表記の行を残したまま、その前の本文を文字の境で切る。<br>項目パス: status.privacyStatus<br>型: string<br>必須: true<br>NULL可否: false<br>制約: unlisted固定。<br>項目パス: status.selfDeclaredMadeForKids<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: false固定（子ども向けではない）。 |
| 要求の欠落と未知項目 | 中核が組み立てる。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 上げ終えた。<br>項目: 項目パス: youtube_video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: YouTubeが返したID。<br>名前: quota_exceeded<br>意味と条件: 1日の上限に当たった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: QUOTA_EXCEEDED固定。<br>名前: auth_error<br>意味と条件: 許可が失効した。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: AUTH_REQUIRED固定。<br>名前: failed<br>意味と条件: 送れなかった。<br>項目: 項目パス: detail<br>型: string<br>必須: true<br>NULL可否: false<br>制約: ログに残す本文。<br>名前: unknown<br>意味と条件: 送った後に答えが届かなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: RESULT_UNKNOWN固定。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: success<br>次状態: done<br>遷移: [running → done（実行が終わる）](common.md#TR002) — 全ての段階が成功し、結果を保存できる。 / 1つのトランザクションで結果、動画の状態、実行枠の解放、finished_atを保存する。 / queue_changed・map_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: youtube_uploadsを保存してから完了にする。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: quota_exceeded<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: 1日100回の上限である。太平洋時間の0時を過ぎてからもう一度試す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: auth_error<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: 設定で許可を与え直す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: failed<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: もう一度試せる。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: unknown<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: 成功と断定しない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: success<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて作りかけのフォルダを消し、作成中の動画の行を消す。 / queue_changed・map_changed。<br>理由: 取り消しを優先し、上がった動画は記録して非公開にする依頼を入れる。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: failed<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて作りかけのフォルダを消し、作成中の動画の行を消す。 / queue_changed・map_changed。<br>理由: 送信を止めた。YouTube側に動画はできていない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: unknown<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて作りかけのフォルダを消し、作成中の動画の行を消す。 / queue_changed・map_changed。<br>理由: 取り消しを優先する。送信先の場所の問い合わせで動画ができていたら記録して非公開にする。 |
| 許可状態と権利と副作用 | runningの依頼だけが開始できる。 |

#### YouTubeに動画を上げる

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：作成キューと処理役
  participant B as YouTube Data APIのvideos.insert（再開できる送信）
  A->>B: MP4のファイル、題、説明文、限定公開の設定を送る（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。
  alt success 上げ終えた。
    B-->>A: success
  else quota_exceeded 1日の上限に当たった。
    B-->>A: quota_exceeded
  else auth_error 許可が失効した。
    B-->>A: auth_error
  else failed 送れなかった。
    B-->>A: failed
  else unknown 送った後に答えが届かなかった。
    B-->>A: unknown
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF025"></a>
### YouTubeの設定を変える

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：作成キューと処理役 |
| 呼出し先 | YouTube Data APIのvideos.update |
| 通信経路 | HTTPS。 |
| 入力と制約 | YouTubeの動画のIDと、公開の設定か題を送る。 |
| 出力 | 変えた後の値を返す。 |
| エラーと終了値 | 認証の失効、上限、失敗、不明を区別する。 |
| 最大サイズ | 小さいJSONである。 |
| 検査順 | 許可の有無、動画のIDの記録、の順とする。 |
| 再送・重複 | 同じ値を送り直しても結果は同じため、もう一度試すと同じ値を送る（回復「YouTubeの設定を変える依頼で、答えが届かなかった」）。 |
| 切断後の扱い | 結果が不明なら失敗にし、もう一度試すと送り直す。 |
| 共通の状態 | [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない |
| 担当する責務 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: youtube_video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: youtube_uploadsにあるID。<br>項目パス: status.privacyStatus<br>型: string<br>必須: false<br>NULL可否: false<br>制約: unlistedかprivate。公開の設定を変えるときに送る。<br>項目パス: status.selfDeclaredMadeForKids<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: statusを送るときは必ずfalseを送る。<br>項目パス: snippet.title<br>型: string<br>必須: false<br>NULL可否: false<br>制約: 題を変えるときに送る。<と>は全角にし、100文字以下。<br>項目パス: snippet.description<br>型: string<br>必須: false<br>NULL可否: false<br>制約: snippetを送るときは、先に読んだ今の説明文を必ず送る。<br>項目パス: snippet.categoryId<br>型: string<br>必須: false<br>NULL可否: false<br>制約: snippetを送るときは、先に読んだ今の分類を必ず送る（YouTubeの必須）。 |
| 要求の欠落と未知項目 | statusとsnippetの少なくとも一方が要る。送る部分は、先にvideos.listで読んだ今の値で全ての項目をそろえる。part=snippet,statusで両方を一度に送ってよい。両方を送ったときの答えはprivacy_changedとする。 |
| 応答の種類と項目 | 名前: privacy_changed<br>意味と条件: 公開の設定を変えた。<br>項目: 項目パス: privacy<br>型: string<br>必須: true<br>NULL可否: false<br>制約: unlistedかprivate。<br>名前: title_changed<br>意味と条件: 題だけを変えた。<br>項目: なし<br>名前: failed<br>意味と条件: 変えられなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: AUTH_REQUIRED・QUOTA_EXCEEDED・NOT_FOUND・INVALID_METADATA・FAILED・RESULT_UNKNOWNのどれか。非公開にする依頼でNOT_FOUNDなら、その依頼はdoneとする（遷移「stopping → unpublished（公開をやめ終えた）」）。 |
| 応答と状態の対応 | 状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: unlisted<br>応答名: privacy_changed<br>次状態: private<br>遷移: [unlisted → private（非公開にする）](common.md#TR017) — 「YouTubeの設定を変える」が成功した。 / privacyとprivacy_changed_atを保存する。 / publication_changed。<br>理由: 非公開にした。<br>状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: private<br>応答名: privacy_changed<br>次状態: unlisted<br>遷移: [private → unlisted（限定公開に戻す）](common.md#TR018) — 「YouTubeの設定を変える」が成功した。 / privacyとprivacy_changed_atを保存する。 / publication_changed。<br>理由: 限定公開に戻した。<br>状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: unlisted<br>応答名: title_changed<br>次状態: unlisted<br>遷移: 非該当<br>理由: 題だけを変えた。<br>状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: private<br>応答名: title_changed<br>次状態: private<br>遷移: 非該当<br>理由: 題だけを変えた。<br>状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: unlisted<br>応答名: failed<br>次状態: unlisted<br>遷移: 非該当<br>理由: 記録を変えない。<br>状態定義: [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない<br>現在状態: private<br>応答名: failed<br>次状態: private<br>遷移: 非該当<br>理由: 記録を変えない。 |
| 許可状態と権利と副作用 | 依頼がrunningのときに呼ぶ。依頼の状態は成功で遷移「running → done（実行が終わる）」、失敗で遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」に進む。 |

#### YouTubeの設定を変える

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：作成キューと処理役
  participant B as YouTube Data APIのvideos.update
  A->>B: YouTubeの動画のIDと、公開の設定か題を送る。
  alt privacy_changed 公開の設定を変えた。
    B-->>A: privacy_changed
  else title_changed 題だけを変えた。
    B-->>A: title_changed
  else failed 変えられなかった。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF026"></a>
### YouTubeのアカウントをつなぐ

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面（設定） |
| 呼出し先 | GoogleのOAuth 2.0（PCのブラウザーとPCの中のループバックの受け口） |
| 通信経路 | HTTPS。インストールするアプリの許可の手順で、範囲はyoutube.uploadとyoutube。更新用の鍵が切れる条件は未決「Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…」の試作で確かめる。 受け口は127.0.0.1の空いた番号で開き、stateとPKCE（S256）を使う。受け口はブラウザーへ文を書き切ってから答えを中核に渡す。つなぎ直しでも更新用の鍵を受けるためprompt=consentを付ける。外の部品を使わず標準ライブラリで書く（人が決めた（2026-12-09、PR #240 の質問で答えた））。 |
| 入力と制約 | 学習者は先に自分のGoogle Cloudのプロジェクトで、YouTube Data APIを有効にし（gcloudで行える）、同意の画面とデスクトップアプリの種類のOAuthクライアントを管理画面で作り、クライアントのJSONを設定の画面で選ぶ。中核はクライアントのIDと秘密の値をOSの資格情報の保管のyoutube_clientに置く。その後、学習者がブラウザーで許可する。 JSONを選ぶ（中核が読んでyoutube_clientに置く）のは「つなぐ」とは別の操作にし、つなぐはyoutube_clientを読んで始める（人が決めた（2026-12-09、PR #240 の質問で答えた））。 |
| 出力 | つないだチャンネルの名前を返す。 |
| エラーと終了値 | クライアントのJSONが無いか形が違えばCLIENT_MISSINGとし、ブラウザーを開かない。取りやめ、拒否、失敗を区別する。関数の呼出しであり、終了値は非該当である。 画面に返すコードは、取りやめをYOUTUBE_CANCELED、拒否をYOUTUBE_DENIED、許可の範囲が足りないときをYOUTUBE_SCOPE_MISSING、アカウントにチャンネルが無いときをYOUTUBE_NO_CHANNEL、ほかの失敗をYOUTUBE_FAILED（reasonに理由。鍵と答えの本文は入れない）とする（人が決めた（2026-12-09、PR #240 の質問で答えた））。 |
| 最大サイズ | 非該当。 |
| 検査順 | 受け口のstateの一致、許可の範囲、の順とする。 |
| 再送・重複 | 途中でやめたら初めからやり直す。 |
| 切断後の扱い | ブラウザーを閉じたらcanceledとする。 ブラウザーを閉じても受け口には何も届かないので、画面の「やめる」で呼出しを取り消したときと、10分待っても答えが無いときをcanceledとする（人が決めた（2026-12-09、PR #240 の質問で答えた））。アカウントを外すときは、Googleの取り消しの窓口（https://oauth2.googleapis.com/revoke）に更新用の鍵を送ってから、資格情報の保管のyoutubeを消す。送れなくても手元の鍵は消し、「Googleのアカウントの『サードパーティのアクセス』からも外してください」と示す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | なし |
| 要求の欠落と未知項目 | 画面からの入力は無い。 |
| 応答の種類と項目 | 名前: connected<br>意味と条件: 許可を得て、更新用の鍵をOSの資格情報の保管に置いた。<br>項目: 項目パス: channel_title<br>型: string<br>必須: true<br>NULL可否: false<br>制約: チャンネルの名前。<br>名前: canceled<br>意味と条件: 学習者がやめた。<br>項目: なし<br>名前: failed<br>意味と条件: 許可を得られなかったか、クライアントのJSONが無い。<br>項目: 項目パス: detail<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない。許可があるかは資格情報の保管に鍵があるかで判断する。 検査順のとおり許可の範囲はチャンネルを読む前に確かめ、足りなければYOUTUBE_SCOPE_MISSINGを返す（PR #240 の見直しで直した）。許可を得た後で、範囲が足りない・チャンネルを読めない・保存に失敗したときは、前につないだアカウントがあれば新しい鍵を取り消さずに捨てて前を残し、前が無いときだけ新しい鍵をGoogleに取り消す。同じアカウントかもしれず、取り消すと許可ごと消えて前の鍵も使えなくなるため（人が決めた（2026-12-09、PR #240 の質問で答えた））。 つなぎ直しで、新しい鍵で読んだチャンネルが前と違うときだけ、前の更新用の鍵をGoogleに取り消し、取り消せなければ設定の画面に注意の帯で知らせる。同じアカウントの前の鍵を取り消すと許可ごと消えて新しい鍵も使えなくなるため（人が決めた（2026-12-09、PR #240 の質問で答えた））。チャンネルが違うかは、学習者が変えられる名前ではなくチャンネルのIDで比べ、前のIDが分からなければ取り消さない（人が決めた（2026-12-09、PR #240 の質問で答えた））。新しい鍵を置いた後は、画面が呼出しを取り消していても取り消しを送り切る（PR #240 の2回目の見直しで直した）。 設定の画面は、youtube_clientとyoutubeがあるかと、youtubeに置いたチャンネルの名前を読んで示す。つなぐか拒否されるかで終わるまで、前につないだアカウントは残す（人が決めた（2026-12-09、PR #240 の質問で答えた））。 |

#### YouTubeのアカウントをつなぐ

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面（設定）
  participant B as GoogleのOAuth 2.0（PCのブラウザーとPCの中のループバックの受け口）
  A->>B: 学習者は先に自分のGoogle Cloudのプロジェクトで、YouTube Data APIを有効にし（gcloudで行える）、同意の画面とデスクトップアプリの種類のOAuthクライアントを管…
  alt connected 許可を得て、更新用の鍵をOSの資格情報の保管に置いた。
    B-->>A: connected
  else canceled 学習者がやめた。
    B-->>A: canceled
  else failed 許可を得られなかったか、クライアントのJSONが無い。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF030"></a>
### 公開の情報を置く・消す

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：取り次ぎ役とのつなぎ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（PUTとDELETE /pc/maps/{slug}、PUT /pc/images/{slug}/{image_hash}）。AuthorizationでPCの鍵を送る。 取り次ぎ役の住所は公開の住所である（本体の「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 公開の情報の全体を置き換えるか、消す。画像は公開の情報を置く前に1枚ずつ置く。 |
| 出力 | 置いたrevisionを返す。 |
| エラーと終了値 | UNAUTHORIZED、STALE（より新しいrevisionがある。答えに取り次ぎ役の今のrevisionを入れる。features.md の11）、FAILED、RESULT_UNKNOWN。 |
| 最大サイズ | 1回の公開の情報は1MiB以下、画像は1枚204800バイト以下のJPEGとする（Durable ObjectsのSQLiteの1つの値の上限は8MB）。 mapが置いていない画像のハッシュを指すとFAILED（field=map）で断り、PUTが成功したら新しいmapが指さない同じslugの画像を消す（根拠「detailed-design/research.md の192行目」）。 |
| 検査順 | PCの鍵、slugの形、revisionの大小、項目、の順とする。 |
| 再送・重複 | 同じrevisionの再送は同じ結果になる。古いrevisionはstaleで無視する。PUT_IMAGEは同じハッシュの再送を成功とする。 |
| 切断後の扱い | 結果が不明なら状態を保ち、同じrevisionで送り直す（回復「公開の情報を置く答えが届かなかった」）。 |
| 共通の状態 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 担当する責務 | [PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 要求の項目 | 項目パス: method<br>型: string<br>必須: true<br>NULL可否: false<br>制約: PUT・DELETE・PUT_IMAGEのどれか。<br>項目パス: slug<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 公開ページの住所の一部。英小文字と数字の12文字の乱数。<br>項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 公開の処理ごとに1増える。<br>項目パス: viewer<br>型: string<br>必須: false<br>NULL可否: false<br>制約: PUTでは必須。linkかpassphrase。<br>項目パス: passphrase<br>型: object<br>必須: false<br>NULL可否: true<br>制約: viewer=passphraseでは必須（salt・iterations・hash）。linkではnull。<br>項目パス: map<br>型: object<br>必須: false<br>NULL可否: false<br>制約: PUTでは必須。プロジェクトの名前と、動画の配列（id・title・parent_video_id・cut_time_ms・term・duration_ms・youtube_video_id・start_image_hash・cut_image_hash）。画像のハッシュは先にPUT_IMAGEで置いたものに限る。<br>項目パス: image_hash<br>型: string<br>必須: false<br>NULL可否: false<br>制約: PUT_IMAGEでは必須。本体のSHA-256の16進数64文字。本体と合わなければFAILED。<br>項目パス: image<br>型: string<br>必須: false<br>NULL可否: false<br>制約: PUT_IMAGEでは必須。JPEGの本体（Content-Type: image/jpeg、204800バイト以下）。 |
| 要求の欠落と未知項目 | 未知のキーは拒否する。 |
| 応答の種類と項目 | 名前: stored<br>意味と条件: 置いた。<br>項目: 項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 置いたrevision。<br>名前: image_stored<br>意味と条件: 画像を置いた。既に同じ画像があっても成功とする。<br>項目: 項目パス: image_hash<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 置いた画像のSHA-256。<br>名前: deleted<br>意味と条件: 消した。無くても成功とする。<br>項目: なし<br>名前: stale<br>意味と条件: より新しいrevisionがあり無視した。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STALE固定。<br>名前: failed<br>意味と条件: 置けなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UNAUTHORIZEDかFAILED。<br>名前: unknown<br>意味と条件: 答えが届かなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: RESULT_UNKNOWN固定。 |
| 応答と状態の対応 | 状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: stored<br>次状態: published<br>遷移: [preparing → published（公開の情報を置けた）](common.md#TR020) — run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 / 1つのトランザクションでpublished_videosを置き換え、状態とmap_revisionを保存する。 / publication_changed。<br>理由: published_videosを置き換える。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: stored<br>次状態: published<br>遷移: [updating → published（公開の情報を置けた）](common.md#TR022) — run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 / 1つのトランザクションでpublished_videosを置き換え、範囲から外れた動画と前のアップロードを非公開にする依頼を入れる。 / publication_changed。<br>理由: 範囲から外れた動画の非公開は置いた後に入れる。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: stopping<br>応答名: deleted<br>次状態: stopping<br>遷移: 非該当<br>理由: 非公開の依頼が全て終わってから遷移「stopping → unpublished（公開をやめ終えた）」に進む。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: failed<br>次状態: preparing<br>遷移: 非該当<br>理由: 送り直す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: failed<br>次状態: updating<br>遷移: 非該当<br>理由: 送り直す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: stopping<br>応答名: failed<br>次状態: stopping<br>遷移: 非該当<br>理由: 送り直す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: unknown<br>次状態: preparing<br>遷移: 非該当<br>理由: 同じrevisionで送り直す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: unknown<br>次状態: updating<br>遷移: 非該当<br>理由: 同じrevisionで送り直す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: stale<br>次状態: updating<br>遷移: 非該当<br>理由: より新しいものがあるため次へ進めない。原因をログに残す。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: preparing<br>応答名: image_stored<br>次状態: preparing<br>遷移: 非該当<br>理由: 全ての画像を置いてから公開の情報を置く。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: updating<br>応答名: image_stored<br>次状態: updating<br>遷移: 非該当<br>理由: 全ての画像を置いてから公開の情報を置く。<br>状態定義: [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>現在状態: published<br>応答名: deleted<br>次状態: published<br>遷移: 非該当<br>理由: 本体の「プロジェクトを削除する」のプロジェクトの削除で呼ぶ。消せたらpublicationsの行をプロジェクトとともに消す。 |
| 許可状態と権利と副作用 | PUTとPUT_IMAGEはpreparingとupdating、DELETEはstopping（本体の「プロジェクトを削除する」で削除中にしたものを含む）で呼ぶ。プロジェクトの削除は取り次ぎ役を呼ばず、公開の処理役がDELETEを送る（人が決めた（2026-12-10、PR #264 の質問で答えた））。 |

#### 公開の情報を置く・消す

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：取り次ぎ役とのつなぎ
  participant B as 取り次ぎ役
  A->>B: 公開の情報の全体を置き換えるか、消す。画像は公開の情報を置く前に1枚ずつ置く。
  alt stored 置いた。
    B-->>A: stored
  else image_stored 画像を置いた。既に同じ画像があっても成功とする。
    B-->>A: image_stored
  else deleted 消した。無くても成功とする。
    B-->>A: deleted
  else stale より新しいrevisionがあり無視した。
    B-->>A: stale
  else failed 置けなかった。
    B-->>A: failed
  else unknown 答えが届かなかった。
    B-->>A: unknown
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF035"></a>
### 公開中のプロジェクトの一覧を取る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 公開ページ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（GET /pub/projects）。 公開ページの住所公開の住所で受ける（本体の「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 入力は無い。 |
| 出力 | 一覧に載せるプロジェクトの名前・slug・動画の本数を返す。見る人がlink（誰でも見られる）のプロジェクトだけを載せ、合言葉の要るプロジェクトは載せない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。名前の順（同じ名前はslugの順）に並べる（人が決めた（2026-12-10、PR #263 の質問で答えた））。 |
| エラーと終了値 | FAILED。置いた公開の情報を読めないとき・Durable Objectに届かないとき・応答が1MiBを超えるときに返し、状態の番号は「公開の情報を置く・消す」のFAILEDと同じ400にする（人が決めた（2026-12-10、PR #263 の質問で答えた））。 |
| 最大サイズ | 応答は1MiB以下。 |
| 検査順 | 非該当。 |
| 再送・重複 | 読取りだけである。 |
| 切断後の扱い | 読み直せばよい。 |
| 共通の状態 | なし |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（本体の変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | なし |
| 要求の欠落と未知項目 | クエリの文字列は無視する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 一覧を返した。X-Robots-Tag: noindex, nofollowを付ける。<br>項目: 項目パス: projects<br>型: array<br>必須: true<br>NULL可否: false<br>制約: name・slug・video_countの配列。合言葉の要るプロジェクトは載せないため、合言葉の有無は持たない。<br>名前: failed<br>意味と条件: 取れなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。 |

#### 公開中のプロジェクトの一覧を取る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 公開ページ
  participant B as 取り次ぎ役
  A->>B: 入力は無い。
  alt success 一覧を返した。X-Robots-Tag: noindex, nofollowを付ける。
    B-->>A: success
  else failed 取れなかった。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF036"></a>
### マップの情報を取る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 公開ページ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（POST /pub/maps/{slug}）。合言葉を本文で送るためPOSTにする。 公開ページの住所公開の住所で受ける（本体の「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 合言葉の要るプロジェクトは合言葉を送る。 |
| 出力 | マップの情報とYouTubeの動画のIDと画像のハッシュを返す。画像は「公開ページの画像を取る」で取る。 |
| エラーと終了値 | NOT_FOUND、PASSPHRASE_REQUIRED、WRONG_PASSPHRASE、RATE_LIMITED。次は人が決めた（2026-12-10、PR #267 の質問で答えた）。状態の番号はPASSPHRASE_REQUIRED 401、WRONG_PASSPHRASE 403、RATE_LIMITED 429、NOT_FOUND 404にする。5回目の間違いの答えは、確認条件「合言葉の要る公開ページがある」の「5回目から15分の間は正しくてもRATE_LIMITED」に合わせてRATE_LIMITEDにする。slugの形が違えばNOT_FOUNDにする。要求の本文が1KiBを超える・JSONでない・未知のキーがある・合言葉が64文字を超えるときは、slugの有無の後に400のINVALID_INPUT（fieldは不合格の項目のパス）を返し、間違いに数えない。Content-Typeがapplication/json（引数のcharsetと大文字小文字は問わない）でないときも、slugの有無の後に400のINVALID_INPUT（fieldはcontent_type）を返し、間違いに数えない。よそのページが前の問い合わせ（CORS）なしで送らせるtext/plainなどのPOSTで、見る人の住所を止めさせないため（人が決めた（2026-12-10、PR #267 の見直しの指摘3で答えた））。置いた公開の情報を読めないとき・Durable Objectに届かないとき・応答が1MiBを超えるときは400のFAILEDを返す（「公開ページの画像を取る」も、読めないとき・届かないときは同じFAILEDにする）。見る人の住所はCF-Connecting-IPから取り、無いとき（手元で動かすとき）は空の文字列のハッシュを1つの住所として数える。 |
| 最大サイズ | 応答は1MiB以下である。 |
| 検査順 | slugの有無、合言葉の要否、見る人の住所の止める期限（表relay_passphrase_attemptsのlocked_until）、合言葉の照合、の順とする。照合の結果は、同じトランザクションで公開の情報と止める期限を読み直してから書く。照合の間に公開をやめていればNOT_FOUNDで何も書かず、見る人をlinkに変えていれば何も書かずに今のマップを返し、合言葉を作り直していれば古い合言葉では通さず数えもせずにWRONG_PASSPHRASEを返し、通すときは読み直したマップを返す（人が決めた（2026-12-10、PR #267 の質問で答えた）。PR #267 の見直しの指摘2で直した）。5回目の間違いで今+900000ミリ秒まで止める（判断「合言葉はPCアプリが自動で作る」）。 |
| 再送・重複 | 読取りだけである。 |
| 切断後の扱い | 読み直せばよい。 |
| 共通の状態 | なし |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（本体の変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: passphrase<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 合言葉の要るプロジェクトでは必須。linkのプロジェクトでは無視する。 |
| 要求の欠落と未知項目 | 未知のキーは拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: マップの情報を返した。<br>項目: 項目パス: map<br>型: object<br>必須: true<br>NULL可否: false<br>制約: 「公開の情報を置く・消す」で置いたmapと同じ形。<br>名前: passphrase_required<br>意味と条件: 合言葉が要る。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: PASSPHRASE_REQUIRED固定。<br>名前: wrong_passphrase<br>意味と条件: 合言葉が違う。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: WRONG_PASSPHRASE固定。<br>名前: rate_limited<br>意味と条件: 試行が多すぎる。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: RATE_LIMITED固定。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。全ての応答にX-Robots-Tag: noindex, nofollowを付ける。 |

#### マップの情報を取る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 公開ページ
  participant B as 取り次ぎ役
  A->>B: 合言葉の要るプロジェクトは合言葉を送る。
  alt success マップの情報を返した。
    B-->>A: success
  else passphrase_required 合言葉が要る。
    B-->>A: passphrase_required
  else wrong_passphrase 合言葉が違う。
    B-->>A: wrong_passphrase
  else rate_limited 試行が多すぎる。
    B-->>A: rate_limited
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF039"></a>
### 公開ページの画像を取る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 公開ページ（スマホアプリには画像を出さないので呼ばない。人が決めた（2026-12-12、#308 の質問で答えた）） |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（GET /pub/images/{slug}/{image_hash}）。 公開ページの住所公開の住所で受ける（本体の「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 「マップの情報を取る」で受けたマップの画像のハッシュを住所に入れる。 |
| 出力 | JPEGの本体を返す。中身が変わらないため長く覚えてよい（Cache-Control: public, max-age=31536000, immutable）。 |
| エラーと終了値 | NOT_FOUND。 |
| 最大サイズ | 応答は204800バイト以下である。 |
| 検査順 | slugとハッシュの形、公開の情報の有無と今のマップがそのハッシュを指すか（start_image_hashかcut_image_hash）、行の有無、の順とする。公開の情報が無いか、今のマップが指さないハッシュはNOT_FOUNDにする（人が決めた（2026-12-10、PR #267 の質問で答えた）。確認条件C042。画像は公開の情報より先に置くため、マップを置く前の画像や次の反映のための画像を返さない。PR #267 の見直しの指摘1で直した）。 |
| 再送・重複 | 読取りだけである。 |
| 切断後の扱い | 読み直せばよい。 |
| 共通の状態 | なし |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（本体の変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: slug<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 英小文字と数字の12文字。<br>項目パス: image_hash<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 16進数64文字。 |
| 要求の欠落と未知項目 | 問い合わせの文字列は無視する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 画像を返した。<br>項目: 項目パス: body<br>型: binary<br>必須: true<br>NULL可否: false<br>制約: image/jpeg。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。ハッシュはマップを受け取った人だけが知るため、合言葉の照合を繰り返さない。全ての応答にX-Robots-Tag: noindex, nofollowを付ける。 |

#### 公開ページの画像を取る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 公開ページ
  participant B as 取り次ぎ役
  A->>B: 「マップの情報を取る」で受けたマップの画像のハッシュを住所に入れる。
  alt success 画像を返した。
    B-->>A: success
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。
