<!-- generated-by: write-detailed-design-document; body-sha256: 19dd1fbcdef13069ce472e811123b480b8e69b2fcc2c09a072a3c4b6df30cd5b -->
# 境界の契約

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **JPEG**: 画像のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **URL**: Webの住所。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

境界の両側が同じ意味で実装できるよう、入力、出力、失敗、切断と再送を定義する。

## 境界

<a id="IF001"></a>
### 作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。 作成のAIのモデル（model）はPCの画面からだけ送り、スマホからの依頼では中核がPCの設定のそのAIの既定を入れる（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 |
| 出力 | 作った依頼と動画のIDを返す。依頼はwaitingで、動画はmakingで作る（指示での手直しは動画を作らない）。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND（プロジェクトが削除中のときも。削除中のプロジェクトは一覧に出ず、依頼が入ると公開の処理役が行を消せなくなるため。PCの画面からの依頼もスマホからと同じに断る。#259からの引き継ぎの2案のうち、NOT_FOUNDで断る方を選んだ（人が決めた（2026-12-10、PR #270 の質問で答えた）））、STATE_CONFLICT（指示での手直しの対象に進行中の依頼がある。派生の切り出し元がreadyでない（ui.md の UI004 に合わせる））、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、kind、kindごとの必須項目、文字数、テンプレートの有無と種類、作成のAIのモデルがそのAIの一覧にあるか、トランザクションの中での再確認、の順とする。kind=deriveでは、用語、切り出し元の有無と状態、切り出し点（0以上で切り出し元の長さ未満）、テンプレートの有無と種類の順に確かめる。cut_time_msやtemplate_idが無いときも、必須項目の検査では断らず、切り出し点・テンプレートの位置で断る（features.md と PR #210 の指摘1に合わせる）。 |
| 再送・重複 | PCの画面からの二重押しは画面のボタンの無効化で防ぐ。スマホからはdevice_idとclient_request_idの組が同じなら既存の依頼をduplicateで返す。 |
| 切断後の扱い | PCの画面の呼出しは途切れない。スマホからの切断は「スマホの操作を取り次ぐ」の扱いに従う。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: kind<br>型: string<br>必須: true<br>NULL可否: false<br>制約: root・derive・instruct_fixのどれか。<br>項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。存在するプロジェクト。<br>項目パス: template_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: UUID。kindがrootかderiveなら必須で、同じ種類の保存済みのテンプレート。instruct_fixでは送らない。<br>項目パス: title<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=rootでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。kind=deriveでは送らない（作成のAIが付ける。「用語と時刻から派生の作成を頼む」）。<br>項目パス: description<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=rootでは必須。解説する内容。4000文字以下（文字数の上限）。<br>項目パス: parent_video_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=deriveでは必須。readyの動画のUUID。<br>項目パス: cut_time_ms<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: kind=deriveでは必須。0以上で切り出し元のduration_ms未満。<br>項目パス: term<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=deriveでは必須。前後の空白を除いて1文字以上、100文字以下（文字数の上限）。<br>項目パス: video_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=instruct_fixでは必須。readyの動画のUUID。<br>項目パス: instruction<br>型: string<br>必須: false<br>NULL可否: false<br>制約: kind=instruct_fixでは必須。直したいこと。1文字以上、4000文字以下（文字数の上限）。<br>項目パス: agent<br>型: string<br>必須: false<br>NULL可否: true<br>制約: claude_codeかcodex。kindがroot・derive・instruct_fixで使う。無しかnullはapp_settings.default_agentにする（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。<br>項目パス: model<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 作成のAIのモデル。そのagentのAIがconfigOptionsのモデルの項目で示す選択肢のvalueをそのまま送る。無しかnullは「指定しない」（作成のAIの既定のモデル）とする。一覧に無い値はINVALID_INPUTで断る。一覧が空のとき（つながっていないか、一覧を読めなかった）は、nullとそのAIの設定の既定の値だけを受ける（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。スマホから（device_idがある）は送らず、送ればINVALID_INPUTとする。スマホからの依頼では、中核がapp_settingsのそのAIの既定（default_model_claude_codeかdefault_model_codex）を入れ（既定が無いか空の文字列ならNULL（指定しない）にして照らさない。人が決めた（2026-12-07、PR #196））、PCの画面から送った値と同じ決まりで照らして、受けられなければINVALID_INPUT（field=model）で断る（人が決めた（2026-12-07、issue #95）の「頼むときに一覧と照らし、無ければ受け付けない」がスマホの依頼にも当たる）。<br>項目パス: device_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: 「スマホの操作を取り次ぐ」が付ける。PCの画面からは送らない。<br>項目パス: client_request_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: 「スマホの操作を取り次ぐ」が付ける。スマホが作ったUUID。device_idがあるときは必須。 |
| 要求の欠落と未知項目 | kindに関係しない項目を送ったらINVALID_INPUTで拒否する。未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 依頼と動画の行を確定した。<br>項目: 項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。instruct_fixでは対象の動画のID。<br>名前: duplicate<br>意味と条件: 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。<br>項目: 項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 既にある依頼のUUID。<br>項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: その依頼の動画のUUID。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 開始時の状態の制約は、kind=deriveでは切り出し元がready、kind=instruct_fixでは対象の動画がreadyで、その動画を対象にするwaiting・running・cancelingの依頼が無いこととする。kind=instruct_fixでは、この動画の写しを作る依頼（画面での手直しの反映か指示での手直し）が失敗か取り消しで終わったのに写しで戻せず、写し（.lt-backup/<依頼のID>/）が残っているときも、STATE_CONFLICT（current_stateはその依頼の状態）で断る。写しが残ったまま直すと、次の起動の回復で写しに戻され、直したものが消えるため（人が決めた（2026-12-08、PR #227 の質問で答えた））。成功すると依頼をwaitingで作る。kind=rootとkind=deriveでは、動画もmakingの初めの状態で作る。kind=instruct_fixでは動画の行を作らず、対象のreadyの動画をそのまま残す。これは遷移ではないため、state_effectsは持たない。 |

#### 作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ
  participant B as PCの中核：作成キューと処理役
  A->>B: kindごとに必須の項目が変わる。PCの画面からはdevice_idとclient_request_idを送らず、「スマホの操作を取り次ぐ」が付ける。
  alt success 依頼と動画の行を確定した。
    B-->>A: success
  else duplicate 同じスマホの同じclient_request_idの依頼が既にあり、新しく作らなかった。
    B-->>A: duplicate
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

<a id="IF002"></a>
### 待ちの依頼を並べ替える・指示文を直す・AIを変える

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | op=moveでは隣の待ちの依頼と順番を入れ替え、op=edit_instructionでは指示文の写しを置き換える。 op=set_agentでは依頼のagentをClaude CodeかCodexに変える（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。 op=set_agentでは、同じ更新で依頼のmodelを新しいAIの設定の既定にする（保存していないか空の文字列ならNULL。空の文字列は依頼に入れない。人が決めた（2026-12-07、PR #196））。モデルだけを変えるopは作らない（人が決めた（2026-12-07、issue #95））。 |
| 出力 | 操作した依頼のrevisionと新しい順番を返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、op、項目、依頼の有無、状態がwaitingか、revisionの一致、の順とする。 |
| 再送・重複 | 同じ操作の再送はrevisionが進んでいるためREVISION_CONFLICTになり、二重に動かない。 |
| 切断後の扱い | 非該当。アプリの中の呼出しである。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: move・edit_instruction・set_agentのどれか。<br>項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: expected_revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 画面が持っているrevision。0以上。<br>項目パス: direction<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=moveでは必須。upかdown。<br>項目パス: instruction<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=edit_instructionでは必須。1文字以上、4000文字以下（文字数の上限）。<br>項目パス: agent<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=set_agentでは必須。claude_codeかcodex。作成のAIが要る依頼だけに使え、ほかの種類はINVALID_INPUT。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 順番か指示文を更新した。<br>項目: 項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 更新後のrevision。<br>項目パス: queue_position<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 更新後の順番。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: waiting<br>応答名: success<br>次状態: waiting<br>遷移: 非該当<br>理由: 待ちのまま中身だけを変える。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: waiting<br>応答名: conflict<br>次状態: waiting<br>遷移: 非該当<br>理由: revisionの違いか、隣に待ちの依頼が無い。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: conflict<br>次状態: running<br>遷移: 非該当<br>理由: 作成中は並べ替えと指示文の直しを許さない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: failed<br>応答名: conflict<br>次状態: failed<br>遷移: 非該当<br>理由: 失敗の指示文は、もう一度試すと待ちに戻してから直す。 |
| 許可状態と権利と副作用 | waitingの依頼だけを許可する。副作用はrequestsの1〜2行の更新だけである。 |

#### 待ちの依頼を並べ替える・指示文を直す・AIを変える

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：作成キューと処理役
  A->>B: op=moveでは隣の待ちの依頼と順番を入れ替え、op=edit_instructionでは指示文の写しを置き換える。 op=set_agentでは依頼のagentをClaude CodeかC…
  alt success 順番か指示文を更新した。
    B-->>A: success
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

<a id="IF003"></a>
### 依頼を取り消す

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 取り消す依頼のIDを受ける。作成中の依頼は画面で「作りかけの場面が消え、元に戻せない」ことを確かめてから呼ぶ。 |
| 出力 | 待ちと失敗はすぐ取り消し済みにし、作成中は取り消し中にして停止を処理役へ伝える。 |
| エラーと終了値 | NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、依頼の有無、状態、の順とする。 |
| 再送・重複 | 取り消し中への再送はcancel_startedを返し、二重に止めない。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: canceled_now<br>意味と条件: 取り消し済みにした。元の動画と派生の作成なら作成中の動画の行も消した。<br>項目: 項目パス: state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: canceled固定。<br>名前: cancel_started<br>意味と条件: 取り消し中にした。停止の後でcanceledになる。<br>項目: 項目パス: state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: canceling固定。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: waiting<br>応答名: canceled_now<br>次状態: canceled<br>遷移: [waiting → canceled（待ちを取り消す）](common.md#TR004) — 状態がwaiting。 / 1つのトランザクションで状態を更新し、作成の依頼なら作成中の動画の行を消す。 / queue_changed・map_changed。<br>理由: 待ちは実行していないためすぐ取り消せる。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: failed<br>応答名: canceled_now<br>次状態: canceled<br>遷移: [failed → canceled（失敗をやめる）](common.md#TR008) — 状態がfailed。 / 1つのトランザクションで状態を更新し、作成の依頼なら作成中の動画の行とフォルダを消す。 / queue_changed・map_changed。<br>理由: 失敗をやめる。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: cancel_started<br>次状態: canceling<br>遷移: [running → canceling（作成中を取り消す）](common.md#TR005) — 学習者が確認した。 / 1つのトランザクションで状態を更新する。実行枠は持ったままにする。 / queue_changed。処理役へ停止を伝える。<br>理由: 実行の停止を待つ。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: cancel_started<br>次状態: canceling<br>遷移: 非該当<br>理由: 既に取り消し中である。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: done<br>応答名: conflict<br>次状態: done<br>遷移: 非該当<br>理由: 完了は取り消せない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceled<br>応答名: conflict<br>次状態: canceled<br>遷移: 非該当<br>理由: 既に取り消し済みである。 |
| 許可状態と権利と副作用 | waiting・running・failed・cancelingで許可する。副作用は依頼の状態の更新、作成中の動画の行の削除、処理役への停止の指示である。 |

#### 依頼を取り消す

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ
  participant B as PCの中核：作成キューと処理役
  A->>B: 取り消す依頼のIDを受ける。作成中の依頼は画面で「作りかけの場面が消え、元に戻せない」ことを確かめてから呼ぶ。
  alt canceled_now 取り消し済みにした。元の動画と派生の作成なら作成中の動画の行も消した。
    B-->>A: canceled_now
  else cancel_started 取り消し中にした。停止の後でcanceledになる。
    B-->>A: cancel_started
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

<a id="IF004"></a>
### 失敗した依頼をもう一度試す

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 失敗した依頼のIDを受ける。指示文を直してから試す場合は、先にこの呼出しで待ちに戻し、「待ちの依頼を並べ替える・指示文を直す・AIを変える」で直す。 |
| 出力 | 待ちに戻し、順番を最後にする。 |
| エラーと終了値 | NOT_FOUND、STATE_CONFLICT、PARENT_DELETED（切り出し元か対象の動画が削除済み）、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、依頼の有無、状態がfailedか、対象の動画が要る種類（動画を作る・書き出す・上げる・直す。youtube_updateは含まない）なら対象の動画が削除されていないか、派生の作成と手直しなら切り出し元の動画が削除されていないか、の順とする。削除済みの動画の依頼をもう一度試すで断ることは人が決めた（2026-12-08、#215）。対象の動画を確かめる種類の範囲と、PARENT_DELETEDで断ることは人が決めた（2026-12-08、PR #219 の質問で答えた）。 |
| 再送・重複 | 再送は2回目がSTATE_CONFLICT（既にwaiting）になり、二重に並ばない。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 待ちに戻した。<br>項目: 項目パス: queue_position<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 今の最大+1。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: failed<br>応答名: success<br>次状態: waiting<br>遷移: [failed → waiting（もう一度試す）](common.md#TR007) — 状態がfailed。 / 1つのトランザクションでqueue_positionを最大+1にし、error_summaryを空にする。 / queue_changed。<br>理由: 待ちの最後に戻す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: waiting<br>応答名: conflict<br>次状態: waiting<br>遷移: 非該当<br>理由: 既に待ちである。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: conflict<br>次状態: running<br>遷移: 非該当<br>理由: 失敗ではない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: done<br>応答名: conflict<br>次状態: done<br>遷移: 非該当<br>理由: 失敗ではない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceled<br>応答名: conflict<br>次状態: canceled<br>遷移: 非該当<br>理由: 取り消し済みは試せない。 |
| 許可状態と権利と副作用 | failedだけを許可する。副作用はrequestsの1行の更新である。 依頼のagentとmodelは変えない（人が決めた（2026-12-07、issue #95））。 |

#### 失敗した依頼をもう一度試す

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ
  participant B as PCの中核：作成キューと処理役
  A->>B: 失敗した依頼のIDを受ける。指示文を直してから試す場合は、先にこの呼出しで待ちに戻し、「待ちの依頼を並べ替える・指示文を直す・AIを変える」で直す。
  alt success 待ちに戻した。
    B-->>A: success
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

<a id="IF005"></a>
### 作成キューを止める・再開する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | action=stopかresumeを受ける。 |
| 出力 | キューの運転の状態を返す。 |
| エラーと終了値 | INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、action、の順とする。 |
| 再送・重複 | 同じ操作の再送は状態を保って同じ答えを返す。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: action<br>型: string<br>必須: true<br>NULL可否: false<br>制約: stopかresume。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: stopping<br>意味と条件: 作成中の1本が終わったら止まる。<br>項目: 項目パス: run_state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: stopping固定。<br>名前: stopped<br>意味と条件: 止まった。<br>項目: 項目パス: run_state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: stopped固定。<br>名前: resumed<br>意味と条件: 動いている。<br>項目: 項目パス: run_state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: active固定。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: active<br>応答名: stopping<br>次状態: stopping<br>遷移: [active → stopping（キューを止める）](common.md#TR009) — 実行枠に依頼がある。 / queue_controlを更新する。 / queue_changed。<br>理由: 実行枠に依頼がある。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: active<br>応答名: stopped<br>次状態: stopped<br>遷移: [active → stopped（キューを止める）](common.md#TR010) — 実行枠が空である。 / queue_controlを更新する。 / queue_changed。<br>理由: 実行枠が空である。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: stopping<br>応答名: resumed<br>次状態: active<br>遷移: [stopping → active（再開する）](common.md#TR012) — 止まる前である。 / queue_controlを更新する。 / queue_changed。<br>理由: 止まる前に再開した。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: stopped<br>応答名: resumed<br>次状態: active<br>遷移: [stopped → active（再開する）](common.md#TR013) — なし。 / queue_controlを更新し、処理役を起こす。 / queue_changed。<br>理由: 再開した。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: stopped<br>応答名: stopped<br>次状態: stopped<br>遷移: 非該当<br>理由: 既に止まっている。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: stopping<br>応答名: stopping<br>次状態: stopping<br>遷移: 非該当<br>理由: 既に止める予約がある。<br>状態定義: [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない<br>現在状態: active<br>応答名: resumed<br>次状態: active<br>遷移: 非該当<br>理由: 既に動いている。 |
| 許可状態と権利と副作用 | どの状態からも呼べる。副作用はqueue_controlの1行の更新と処理役を起こすことである。 |

#### 作成キューを止める・再開する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：作成キューと処理役
  A->>B: action=stopかresumeを受ける。
  alt stopping 作成中の1本が終わったら止まる。
    B-->>A: stopping
  else stopped 止まった。
    B-->>A: stopped
  else resumed 動いている。
    B-->>A: resumed
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

### 作成キューの運転の状態を読む

人が決めた（2026-12-07、PR #188）。PCの画面が「作成キューを止める・再開する」のボタン（止める・再開する）と止めている間の帯を出し分けるために、今の運転の状態を読む。

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。 |
| 入力と制約 | 入力は無い。 |
| 出力 | キューの運転の状態を返す。 |
| エラーと終了値 | 記録を読めなければINTERNAL。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。 |
| 再送・重複 | 読むだけで記録を変えないので、何度呼んでも同じ答えになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 要求の項目 | なし |
| 応答の種類と項目 | 名前: success<br>意味と条件: 読み取った。<br>項目: 項目パス: run_state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: active・stopping・stopped のどれか。 |
| 更新通知 | 運転の状態が変わると（止める・再開する、作成中の1本が終わって stopping から stopped になる）queue_changed が届くので、画面は読み直す。運転の状態の変化の queue_changed の data には request_id を入れない。 |
| 許可状態と権利と副作用 | どの状態からも呼べる。副作用は無い。 |

<a id="IF006"></a>
### 書き出しを頼む

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：作成キューと処理役 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 動画のIDと形式を受ける。 |
| 出力 | 書き出しの依頼のIDを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、形式の配列、動画の有無と状態、の順とする。 |
| 再送・重複 | 二重押しは画面のボタンの無効化で防ぐ。同じ形式の書き出しが待ちにあっても別の依頼として作る。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: formats<br>型: array<br>必須: true<br>NULL可否: false<br>制約: mp4・pptxの1〜2個。重複は拒否する。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 待ちの依頼を作った。<br>項目: 項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: success<br>次状態: ready<br>遷移: 非該当<br>理由: 動画の状態は変えない。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: making<br>応答名: conflict<br>次状態: making<br>遷移: 非該当<br>理由: 作成中は書き出せない。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: not_found<br>次状態: deleted<br>遷移: 非該当<br>理由: 削除済みは対象にしない。 |
| 許可状態と権利と副作用 | readyの動画だけを許可する。副作用はrequestsの1行の追加である。 |

#### 書き出しを頼む

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：作成キューと処理役
  A->>B: 動画のIDと形式を受ける。
  alt success 待ちの依頼を作った。
    B-->>A: success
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

<a id="IF007"></a>
### 切り出し元を付け替える

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 派生の新しい切り出し元と時刻を受ける。 |
| 出力 | 新しい親と時刻とrevisionを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、CYCLE、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、項目、トランザクション開始、対象が派生でready、新しい親が同じプロジェクトでready、自分自身でない、循環しない、時刻の範囲、revision、の順とする。 |
| 再送・重複 | 再送はrevisionが進んでいるためREVISION_CONFLICTになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。親を持つ動画。<br>項目パス: new_parent_video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: new_cut_time_ms<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 0以上で新しい親のduration_ms未満。<br>項目パス: expected_revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 0以上。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 付け替えた。<br>項目: 項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 更新後のrevision。<br>名前: cycle<br>意味と条件: 新しい親が自分か自分の子孫である。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: CYCLE固定。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: success<br>次状態: ready<br>遷移: 非該当<br>理由: 関係だけを変える。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: cycle<br>次状態: ready<br>遷移: 非該当<br>理由: 更新しない。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: conflict<br>次状態: ready<br>遷移: 非該当<br>理由: revisionが違う。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: making<br>応答名: conflict<br>次状態: making<br>遷移: 非該当<br>理由: 作成中は付け替えない。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: not_found<br>次状態: deleted<br>遷移: 非該当<br>理由: 削除済みは対象にしない。 |
| 許可状態と権利と副作用 | 対象と新しい親がreadyのときだけ許可する。副作用はvideosの1行の更新である。 |

#### 切り出し元を付け替える

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: 派生の新しい切り出し元と時刻を受ける。
  alt success 付け替えた。
    B-->>A: success
  else cycle 新しい親が自分か自分の子孫である。
    B-->>A: cycle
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

<a id="IF008"></a>
### 動画の題を変える

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 動画のIDと新しい題を受ける。 |
| 出力 | 新しい題とrevisionを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、題の文字数、動画の有無、revision、の順とする。 |
| 再送・重複 | 再送はREVISION_CONFLICTになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: title<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 前後の空白を除いて1文字以上、100文字以下（文字数の上限）。<br>項目パス: expected_revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 0以上。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 題を変えた。<br>項目: 項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 更新後のrevision。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: success<br>次状態: ready<br>遷移: 非該当<br>理由: 題だけを変える。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: making<br>応答名: success<br>次状態: making<br>遷移: 非該当<br>理由: 作成中の帯の題も変えられる。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: not_found<br>次状態: deleted<br>遷移: 非該当<br>理由: 削除済みは対象にしない。 |
| 許可状態と権利と副作用 | readyとmakingで許可する。副作用はvideosの1行の更新である。公開中のプロジェクトでも、公開ページとYouTubeの題は次の「反映する」まで変えない（公開の設計の判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 |

#### 動画の題を変える

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: 動画のIDと新しい題を受ける。
  alt success 題を変えた。
    B-->>A: success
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

<a id="IF009"></a>
### 動画を削除する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | confirm=falseで一緒に消える本数を返し、confirm=trueで削除する。 |
| 出力 | 削除のまとまりのIDと本数を返す。 |
| エラーと終了値 | NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、動画の有無と状態、子孫の進行中の依頼、の順とする。 |
| 再送・重複 | confirm=trueの再送はnot_found（既にdeleted）になり、二重に削除しない。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: confirm<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: falseは数えるだけ、trueは削除する。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: preview<br>意味と条件: 数えた。記録は変えていない。<br>項目: 項目パス: descendant_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 削除されていない子孫の本数。<br>名前: success<br>意味と条件: 削除の印を付けた。<br>項目: 項目パス: delete_group_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: deleted_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 対象を含む本数。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: preview<br>次状態: ready<br>遷移: 非該当<br>理由: 数えるだけである。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: success<br>次状態: deleted<br>遷移: [ready → deleted（削除する）](common.md#TR015) — 「動画を削除する」のconfirm=true。 / 1つのトランザクションでまとまりの全てにdeleted_atとdelete_group_idを付ける。 / map_changed。削除の後の通知に「元に戻す」を出す。<br>理由: まとまりの全てに印を付ける。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: making<br>応答名: conflict<br>次状態: making<br>遷移: 非該当<br>理由: 作成中の動画そのものは依頼の取り消しで消す。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: not_found<br>次状態: deleted<br>遷移: 非該当<br>理由: 既に削除済みである。 |
| 許可状態と権利と副作用 | readyの動画だけを許可する。副作用はまとまりのvideosの行の更新である。 動画か子孫に待ち・作成中・取り消し中の依頼があればSTATE_CONFLICTで断り、画面は「先に依頼を取り消してください」と示す（学習者が決めた）。 子孫に作成に失敗した動画（makingで依頼がfailed）があれば、同じトランザクションでその依頼を遷移「failed → canceled（失敗をやめる）」で取り消し済みにし（作成中の行とフォルダを消す）、readyの動画だけをまとまりにして削除する。 |

#### 動画を削除する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: confirm=falseで一緒に消える本数を返し、confirm=trueで削除する。
  alt preview 数えた。記録は変えていない。
    B-->>A: preview
  else success 削除の印を付けた。
    B-->>A: success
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

<a id="IF010"></a>
### 削除した動画を元に戻す

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 削除のまとまりのIDを受ける。 |
| 出力 | 元に戻した本数を返す。 |
| エラーと終了値 | NOT_FOUND（まとまりが無い。元に戻すとdelete_group_idを空にするので、既に元に戻したまとまりもこれになる。人が決めた（2026-12-08、PR #216））、EXPIRED、PARENT_DELETED、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、まとまりの有無、今がdeleted_at+2592000000ミリ秒より前か、最上位の親が削除されていないか、の順とする。 |
| 再送・重複 | 再送はnot_foundになる（元に戻すとdelete_group_idを空にするので、data.mdとTR016に合わせる。人が決めた（2026-12-08、PR #216））。二重に戻さない。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: delete_group_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: まとまりの全てをreadyに戻した。<br>項目: 項目パス: restored_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 1以上。<br>名前: expired<br>意味と条件: 30日を過ぎた。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: EXPIRED固定。<br>名前: parent_deleted<br>意味と条件: 最上位の動画の親が削除済みである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: PARENT_DELETED固定。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: success<br>次状態: ready<br>遷移: [deleted → ready（元に戻す）](common.md#TR016) — 今がdeleted_at+2592000000より前で、最上位の親が削除されていない。 / 1つのトランザクションでまとまりの全てのdeleted_atとdelete_group_idを空にする。 / map_changed。<br>理由: 関係も位置もそのまま戻る。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: expired<br>次状態: deleted<br>遷移: 非該当<br>理由: 期限と等しいときも期限切れとする。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: parent_deleted<br>次状態: deleted<br>遷移: 非該当<br>理由: 先に親を戻す。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: conflict<br>次状態: ready<br>遷移: 非該当<br>理由: 既に戻っている。 |
| 許可状態と権利と副作用 | deletedで期限の前だけを許可する。副作用はまとまりのvideosの行の更新である。 |

#### 削除した動画を元に戻す

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: 削除のまとまりのIDを受ける。
  alt success まとまりの全てをreadyに戻した。
    B-->>A: success
  else expired 30日を過ぎた。
    B-->>A: expired
  else parent_deleted 最上位の動画の親が削除済みである。
    B-->>A: parent_deleted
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

<a id="IF011"></a>
### テンプレートを作る・保存する・複製する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | op=createは空の下書きを作る。op=save_draftは下書きの本文を検査なしで保存する。op=saveは検査して保存済みにする。op=duplicateは写しの下書きを作る。 |
| 出力 | テンプレートのIDとrevision、または項目の誤りを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、STATE_CONFLICT、MISSING_PLACEHOLDER、UNKNOWN_PLACEHOLDER、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、op、項目の文字数、テンプレートの有無、revision、差し込む項目の検査（op=saveだけ）、の順とする。 |
| 再送・重複 | 再送はREVISION_CONFLICTになる。op=createとduplicateの再送は2つ目の下書きを作る。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: create・save_draft・save・duplicateのどれか。<br>項目パス: template_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=create以外では必須。UUID。<br>項目パス: kind<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=createでは必須。rootかderive。<br>項目パス: name<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=save_draftとsaveでは必須。1文字以上、100文字以下（文字数の上限）。<br>項目パス: description<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 説明。nullは空とする。1000文字以下（文字数の上限）。<br>項目パス: length_label<br>型: string<br>必須: false<br>NULL可否: true<br>制約: {長さ}に入る文字。例「3分」。nullは空とする。100文字以下（文字数の上限）。<br>項目パス: body<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=save_draftとsaveでは必須。指示文。4000文字以下（文字数の上限）。<br>項目パス: expected_revision<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: op=save_draftとsaveでは必須。0以上。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 保存した。<br>項目: 項目パス: template_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 保存後のrevision。<br>項目パス: state<br>型: string<br>必須: true<br>NULL可否: false<br>制約: draftかsaved。<br>名前: placeholder_error<br>意味と条件: 差し込む項目に誤りがあり保存しなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: MISSING_PLACEHOLDERかUNKNOWN_PLACEHOLDER。<br>項目パス: names<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 足りない名前か、差し込めない名前の一覧。1件以上。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る<br>現在状態: draft<br>応答名: success<br>次状態: saved<br>遷移: [draft → saved（保存する）](common.md#TR034) — 必ず入れる項目がそろい、差し込めない名前が無い。 / stateとrevisionを保存する。 / 作るときの選択肢に出る。<br>理由: op=saveの検査を通った。op=save_draftとduplicateとcreateはdraftのまま作るか保存する。<br>状態定義: [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る<br>現在状態: saved<br>応答名: success<br>次状態: saved<br>遷移: 非該当<br>理由: 保存済みを直した。<br>状態定義: [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る<br>現在状態: draft<br>応答名: placeholder_error<br>次状態: draft<br>遷移: 非該当<br>理由: 下書きのまま残す。<br>状態定義: [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る<br>現在状態: saved<br>応答名: placeholder_error<br>次状態: saved<br>遷移: 非該当<br>理由: 前の保存済みの本文のまま残す。<br>状態定義: [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る<br>現在状態: saved<br>応答名: conflict<br>次状態: saved<br>遷移: 非該当<br>理由: 保存済みにop=save_draftは許さない。 |
| 許可状態と権利と副作用 | op=save_draftはdraftだけ、op=saveはdraftとsavedで許可する。draftからのop=save_draftの成功はdraftのままで、遷移はしない。 |

#### テンプレートを作る・保存する・複製する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: op=createは空の下書きを作る。op=save_draftは下書きの本文を検査なしで保存する。op=saveは検査して保存済みにする。op=duplicateは写しの下書きを作る。
  alt success 保存した。
    B-->>A: success
  else placeholder_error 差し込む項目に誤りがあり保存しなかった。
    B-->>A: placeholder_error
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

<a id="IF012"></a>
### テンプレートを削除する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | テンプレートのIDを受ける。 |
| 出力 | 削除したことを返す。 |
| エラーと終了値 | NOT_FOUND、TEMPLATE_IS_DEFAULT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、有無、どれかのプロジェクトの既定か、の順とする。 |
| 再送・重複 | 再送はnot_foundになる。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: template_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 行を消した。requests.template_idはnullにした。<br>項目: なし<br>名前: is_default<br>意味と条件: どれかのプロジェクトの既定である。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: TEMPLATE_IS_DEFAULT固定。<br>項目パス: project_names<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 既定にしているプロジェクトの名前の一覧。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | draftとsavedのどちらも削除できる。行を消すため状態の遷移はない。 |

#### テンプレートを削除する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: テンプレートのIDを受ける。
  alt success 行を消した。requests.template_idはnullにした。
    B-->>A: success
  else is_default どれかのプロジェクトの既定である。
    B-->>A: is_default
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF013"></a>
### プロジェクトを作る・直す

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | op=createかupdateで、名前・説明・既定のテンプレートを受ける。 |
| 出力 | プロジェクトのIDとrevisionを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、REVISION_CONFLICT、FOLDER_FAILED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、文字数、既定のテンプレートが保存済みで種類が合うか、声の参照（形と、録音から作った声なら登録した声か、VOICEVOXの話者なら話者が有るか。声を作れるPCかは確かめない）、revision（update）、フォルダの作成（create）、の順とする。 |
| 再送・重複 | op=createの再送は2つ目のプロジェクトを作る。画面のボタンの無効化で防ぐ。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: createかupdate。<br>項目パス: project_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=updateでは必須。UUID。<br>項目パス: name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1文字以上、100文字以下（文字数の上限）。<br>項目パス: description<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 1000文字以下（文字数の上限）。nullは空とする。<br>項目パス: default_root_template_id<br>型: string<br>必須: false<br>NULL可否: true<br>制約: root種類の保存済みのテンプレート。nullは未選択。<br>項目パス: default_derive_template_id<br>型: string<br>必須: false<br>NULL可否: true<br>制約: derive種類の保存済みのテンプレート。nullは未選択。<br>項目パス: voice<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 声の参照（voxcpm2:名前・omnivoice:名前・voicevox:話者のID。名前が空ならモデルの声）。op=createでnullか無しならapp_settings.default_voice。検査は、声の参照の形と、録音から作った声なら登録した声か、VOICEVOXの話者なら話者が有るか（local-ttsやVOICEVOX ENGINEが答えなければ形だけ）とする。声を作れるPCかは確かめず、VOICEVOX ENGINEの場所はapp_settings.voicevox_urlを使う。<br>項目パス: expected_revision<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: op=updateでは必須。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 保存した。<br>項目: 項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 保存後のrevision。<br>名前: folder_failed<br>意味と条件: フォルダを作れず、行も作らなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: FOLDER_FAILED固定。<br>項目パス: reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: OSの返した理由。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | プロジェクトは状態を持たない。 |

#### プロジェクトを作る・直す

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: op=createかupdateで、名前・説明・既定のテンプレートを受ける。
  alt success 保存した。
    B-->>A: success
  else folder_failed フォルダを作れず、行も作らなかった。
    B-->>A: folder_failed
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

<a id="IF014"></a>
### プロジェクトを削除する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | confirm=falseで本数を返し、trueで削除する。 |
| 出力 | 削除したか、削除中にしたか（deleting）を返す（人が決めた（2026-12-10、PR #264 の質問で答えた））。 |
| エラーと終了値 | NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。取り次ぎ役を呼ばないので、RELAY_FAILEDは返さない（人が決めた（2026-12-10、PR #264 の質問で答えた））。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、有無、進行中の依頼、公開の状態、の順とする。 |
| 再送・重複 | 再送はnot_foundになる。削除中の再送は、公開の状態がstoppingなのでconflictになる（人が決めた（2026-12-10、PR #264 の質問で答えた））。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: confirm<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: falseは数えるだけ。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: preview<br>意味と条件: 数えた。<br>項目: 項目パス: root_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 元の動画の本数。<br>項目パス: derived_count<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 派生の本数。<br>名前: success<br>意味と条件: 記録を消し、フォルダの削除を始めたか、公開中だったので削除中にした。<br>項目: 項目パス: deleting<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: trueは削除中にした（動画を非公開にし終えたら公開の処理役が行を消す）。falseは消した（人が決めた（2026-12-10、PR #264 の質問で答えた））。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 待ち・作成中・取り消し中の依頼がある、または公開の状態がpreparing・updating・stoppingならSTATE_CONFLICTで断る。公開の状態がpublishedなら、限定公開のYouTubeの動画を非公開にする（動画は消さない）。動画を非公開にし終えてから行を消し、それまでは削除中（projects.deleting_at）として一覧から隠す。仕組みは公開の設計の「公開をやめる」をそのまま使い、失敗した非公開にする依頼は作成キューの「もう一度」でやり直す（人が決めた（2026-12-09、#259 の質問で答えた））。細目は次のとおりとする（人が決めた（2026-12-10、PR #264 の質問で答えた））。<br>・1つのトランザクションで、削除中の印を付け、遷移「published → stopping（公開をやめる）」で新しいrun_idを付け、プロジェクトの失敗の依頼を種類を問わず取り消し（削除中に「もう一度」されて、消える行の上で動かないように）、限定公開の全てのアップロードを非公開にする依頼を入れる。取り次ぎ役は呼ばず、公開の情報は公開の処理役がDELETEで消す。<br>・公開の処理役は、今のrun_idの依頼が全てdoneで公開の情報を消せたら、遷移「stopping → unpublished」の代わりに、同じトランザクションでプロジェクトの行を消してフォルダをfolder_deletionsに入れ、コミットの後にフォルダを消す。同じトランザクションの中でプロジェクトに待ち・作成中・取り消し中の依頼があれば、消える行やフォルダに書かれないよう、消さずに次に処理役が起こされるのを待つ。<br>・削除中で今のrun_idに取り消しの依頼があれば、公開の処理役が「公開をやめる」と同じ規則で新しいrun_idに作り直す（削除中は一覧に出ず「公開をやめる」を押せないため）。取り消しでは処理役が起こされないので、作り直すのは次に起こされたとき（ほかのYouTubeの依頼が終わったときか、ふつうは起動し直したとき）になる（人が決めた（2026-12-10、PR #264 の質問で答えた））。<br>・取り次ぎ役の資格情報が無いときと、鍵が合わない（UNAUTHORIZED）ときは、「公開をやめる」と同じく知らせて削除中のまま待つ。<br>・削除中のプロジェクトは開けない（「表示の記録を保存する」のop=openはNOT_FOUND）。アプリを起動し直したら、公開の処理役がstoppingを見て続ける。<br>・行の folder_path がこのプロジェクトのフォルダの形でなければ、公開中でも削除中にせず、何も変えずにSAVE_FAILEDで断る（後で処理役が消せずに削除中のまま残らないように）。<br>・削除中のプロジェクトも、行が消えるまではテンプレートの既定にしているプロジェクトに数える（projectsの既定のテンプレートの列はON DELETE RESTRICTのため）。そのテンプレートの削除は、一覧に無いプロジェクトの名前を挙げてTEMPLATE_IS_DEFAULTで断る。<br>・公開していないか、公開の設定が無ければ、今までどおりすぐ行を消す。 |

#### プロジェクトを削除する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: confirm=falseで本数を返し、trueで削除する。
  alt preview 数えた。
    B-->>A: preview
  else success 記録を消し、フォルダの削除を始めたか、公開中だったので削除中にした。
    B-->>A: success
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

<a id="IF017"></a>
### 記録を読み取る（マップ・キュー・一覧・手直しの中身）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | opごとに読み取る内容を変える。記録を変えない。 |
| 出力 | opの内容をpayloadで返す。 op=queueの各依頼には、作成中ならstage（script・voice・exportのどれか）とstarted_at、PCの画面にはさらに作成のAIの最後の1行を入れる（「作成キュー」）。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで上限はない。「スマホの操作を取り次ぐ」を通すときは1通を1MiB以下に保つよう、一覧は100件ずつに分けてcursorで続きを取る。 |
| 検査順 | JSONの形、op、対象の有無、の順とする。 |
| 再送・重複 | 読取りだけで、何度送っても記録は変わらない。 |
| 切断後の扱い | 読み直せばよい。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: map・queue・projects・templates・fix_content・devices・publication・deleted_videos・settings・image・agent_modelsのどれか。settingsはapp_settingsの全ての値、agent_modelsはPCの画面だけが使い、作成のAIごとの今のモデルの一覧を返す（人が決めた（2026-12-07、PR #196））。imageは動画の始まりか切り出し点の画面の幅480ピクセルのJPEG（204800バイト以下、Base64）を返す。deleted_videosは30日の間に元に戻せる削除した動画の一覧を返す。<br>項目パス: project_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=mapとpublicationでは必須。<br>項目パス: video_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=fix_contentでは必須。<br>項目パス: template_kind<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=templatesで送るとrootかderiveに絞る。スマホには保存済みだけを返す。<br>項目パス: image_kind<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=imageでは必須（video_idも必須）。startかcut。cutは派生の動画で、切り出し元の切り出し点の画面を返す。画像がまだ無いとき（作成中・撮る前・撮れなかった・元の動画のcut）はnot_foundを返し、画面は画像の場所に題を出す（人が決めた（2026-12-08、PR #221 の質問で答えた））。<br>項目パス: cursor<br>型: string<br>必須: false<br>NULL可否: true<br>制約: 続きを取るときの位置。nullか無しは始めから。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 読み取った。<br>項目: 項目パス: payload<br>型: object<br>必須: true<br>NULL可否: false<br>制約: op=mapは動画の配列（id・title・state・parent_video_id・cut_time_ms・term・duration_ms・depth・watched・collapsed・needs_cut_check・start_image・cut_image・playable・failed・revision・content_revision。content_revisionは内容の版（videos.content_revision）で、動画の中身を変えると上がり、PCの画面は開いている動画の版が上がったら再生の枠を今の位置から読み直す（人が決めた（2026-12-08、PR #230 の質問で答えた））。start_image・cut_imageは、持っている始まりと切り出し点の画面の画像の名前で、無ければnull。名前は画像に写る中身（始まりは内容の版、切り出し点は切り出し元のIDと内容の版と切り出し点の時刻）から決まり、中身が変わると変わるので、画面は名前が変わったときだけop=imageで読み直す。足りない画像があるときは、画面の画像を撮るよう後ろの処理役に頼んで、すぐ返す（アプリの記録の表は変えない）（人が決めた（2026-12-08、PR #221 の質問で答えた）。元の項目still_pathsは画像の場所を返す形だったが、画面とスマホはop=imageで画像を受けるので、有無と名前だけを返す形に置き換えた）。failedは作成中の動画の作成の依頼が失敗していればtrueで、帯に「失敗」を付ける（項目の名前は人が決めた（2026-12-07、PR #197））。revisionは動画の版で、画面が[切り出し元を付け替える](#IF007)と[動画の題を変える](#IF008)のexpected_revisionに送る、queueは依頼の配列（id・kind・state・title・queue_position・revision・origin・agent・model・instruction・device_name・created_at・error_summary。agent・model・instruction・error_summaryは無ければnull。modelがnullなら「指定しない」。取り消し済み（canceled）は含めず、queue_positionの昇順に並べる）、fix_contentは場面の配列と内容の版、agent_modelsは作成のAIごとの配列（agent・models。modelsはそのAIの今のモデルの一覧で、value・nameの配列。一覧が無ければ空の配列）、templatesはテンプレートの配列（id・kind・name・description・length_label・body・state・revision・updated_at・is_default・use_count。is_defaultはどれかのプロジェクトの既定（元の動画用か派生用）ならtrueで、一覧に「既定」を付ける（人が決めた（2026-12-08、PR #228 の質問で答えた））。use_countはそのテンプレートを使った作成の依頼のうち取り消し中（canceling）でも取り消し済み（canceled）でもないものの数で、もう一度試した依頼は1回と数え、プロジェクトの削除で消えた依頼は数えない（人が決めた（2026-12-08、PR #228 の質問で答えた）））、ほかは各表の表示に要る列とする。<br>項目パス: next_cursor<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 続きが無ければnull。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない読取りである。削除済みの動画はop=mapに含めず、op=deleted_videosだけで返す。 |

#### 記録を読み取る（マップ・キュー・一覧・手直しの中身）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ
  participant B as PCの中核：管理
  A->>B: opごとに読み取る内容を変える。記録を変えない。
  alt success 読み取った。
    B-->>A: success
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF018"></a>
### 表示の記録を保存する（再生した範囲・折りたたみ）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | op=watchedは再生した範囲を、op=collapse・expand・collapse_allは折りたたみを保存する。op=openはprojects.opened_atを中核の時計で更新する。PCの画面がプロジェクトを開いてマップを読むときだけ呼び、知らせで読み直すときとスマホから開いたときは呼ばない（人が決めた（2026-12-07、PR #197））。 |
| 出力 | 保存したことを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、op、範囲の値、動画の有無、の順とする。 |
| 再送・重複 | 同じ範囲の再送は重なりとしてまとめられ、結果は変わらない。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: watched・collapse・expand・collapse_all・openのどれか。<br>項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: video_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=collapse_allとopen以外では必須。<br>項目パス: start_ms<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: op=watchedでは必須。0以上でend_ms未満。<br>項目パス: end_ms<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: op=watchedでは必須。duration_ms以下。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 保存した。<br>項目: なし<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 動画とプロジェクトの状態を変えない。readyとmakingの動画を対象にする。op=openはprojects.opened_atだけを変え、revisionとupdated_atは変えない。 |

#### 表示の記録を保存する（再生した範囲・折りたたみ）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: op=watchedは再生した範囲を、op=collapse・expand・collapse_allは折りたたみを保存する。op=openはprojects.opened_atを更新する。
  alt success 保存した。
    B-->>A: success
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF019"></a>
### 中核から画面への知らせ

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核 |
| 呼出し先 | PCの画面 |
| 通信経路 | WailsのEventsEmit（中核から画面への片方向の知らせ）。 |
| 入力と制約 | eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。 connection_changedを受けたら、作成のAIのモデルの一覧（op=agent_models）も読み直す（人が決めた（2026-12-07、PR #196））。 |
| 出力 | 受け取りの確認は無い。 |
| エラーと終了値 | 非該当（片方向）。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | 1通は64KiB以下とし、dataには対象のIDだけを入れる。device_pairedだけは、開いている窓に名前を示すため、IDに加えてスマホの名前（name、1〜40文字）を入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。 |
| 検査順 | event名の確認だけを行う。 |
| 再送・重複 | 同じ知らせが2回届いても、画面は読み直すだけで結果は同じになる。 |
| 切断後の扱い | 画面を開き直したら全てを読み直す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: event<br>型: string<br>必須: true<br>NULL可否: false<br>制約: queue_changed・map_changed・connection_changed・publication_changed・notice・device_paired・device_unpaired のどれか（7つ）。 スマホをつないで、PCのdevicesに行を新しく加えたときはdevice_pairedを送り、dataにdevice_idとnameを入れる。画面は「スマホをつなぐ」の窓を開いていれば「<name>とつながりました」に変える。noticeは窓の覆いの下になり見えないため、6つ目として足した（人が決めた（2026-12-09、PR #254 の質問で答えた））。 スマホが自分を外し（「スマホの操作を取り次ぐ」のop=unpair_self）、PCのdevicesで外したときは、7つ目としてdevice_unpairedを送り、dataにdevice_idを入れる。画面は設定のつないだスマホの一覧を読み直す（遷移「paired → revoked（スマホを外す）」の通知。人が決めた（2026-12-12、#261 の質問で答えた））。<br>項目パス: data<br>型: object<br>必須: true<br>NULL可否: false<br>制約: project_id・request_id・video_id・agent・state・message・device_id・nameのうち、その知らせに要るものだけ。device_idとnameはdevice_pairedのときだけ入れる（人が決めた（2026-12-09、PR #254 の質問で答えた））。 device_unpairedにはdevice_idだけを入れる（人が決めた（2026-12-12、#261 の質問で答えた））。agentはconnection_changedのときのclaude_codeかcodex。取り次ぎ役とのつながりの変化もconnection_changedで知らせ、agentを入れずにstateだけを入れる（人が決めた（2026-12-09、PR #244 の質問で答えた））。 |
| 要求の欠落と未知項目 | 未知のeventは画面が無視して記録に残す。 |
| 応答の種類と項目 | 名前: delivered<br>意味と条件: 画面へ送った。受け取りの確認は無い。<br>項目: なし |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない知らせである。 |

#### 中核から画面への知らせ

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核
  participant B as PCの画面
  A->>B: eventとdataを送る。画面は受け取ったら該当する表示を「記録を読み取る（マップ・キュー・一覧・手直しの中身）」で読み直す。
  alt delivered 画面へ送った。受け取りの確認は無い。
    B-->>A: delivered
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF020"></a>
### 作成のAIのセッションで指示文を送る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：作成キューと処理役 |
| 呼出し先 | 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品（子のプロセス） |
| 通信経路 | Agent Client Protocol（JSON-RPC 2.0を子のプロセスの標準入出力で送る）。部品は、Claude Codeは@agentclientprotocol/claude-agent-acp 0.109.1（Node 22以上）、Codexは@agentclientprotocol/codex-acp 2.9.0とし、Goはcoder/acp-go-sdk v0.20.0を使う（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。依頼のagentで部品を選ぶ。 |
| 入力と制約 | 依頼ごとにsession/newで作業の場所と、Claude Codeでは_meta.claudeCode.options.settingSources=[]と、mcpServersにアプリの道具のstdioのサーバー（「作成のAIにアプリの道具を提供する」、名前はlearning-tree）を渡し、session/set_modeでモードを決めてから（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）、session/promptで指示文を送る。進み具合はsession/updateの知らせで受ける。Claude Codeの部品は環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで、Codexの部品は環境変数CODEX_HOME・HOME・CODEX_CONFIGで、学習者の設定から分けて起動する（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。項目の名前はACPのv1の仕様に従う（cwdは絶対パス、promptはtextの内容の配列）。 依頼のmodelがNULLでなければ、session/set_modeの後、session/promptの前に、session/newの答えのconfigOptionsからモデルの項目を探し（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）、session/set_config_option（configIdはその項目のid、valueは依頼のmodel）で変える。modelがNULLなら送らない。 |
| 出力 | session/promptの答えのstopReasonと、出力先のフォルダの確認の結果で完了か失敗かを決める。 |
| エラーと終了値 | 接続の切断、JSON-RPCのエラー、stopReasonがend_turn以外、出力先のフォルダの不足を失敗とする。-32000（Authentication required）が返ったら依頼を失敗にし、そのAIの接続をログインが要るとしてdisconnectedにする（「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）。許可の要求を断った後は、session/cancelを送って止め、stopReasonがcancelledで返っても取り消しではなく失敗とする（Codexは断った後のターンをcancelledで終える。#8の試し）。依頼のmodelがNULLでなく、モデルの項目が無いか、session/set_config_optionがエラーを返したか、答えのconfigOptionsのその項目のcurrentValueが依頼のmodelと違うときは、指示文を送らずに失敗とし、error_summaryを「選んだモデルが使えません」にする。黙って別のモデルで作らない（人が決めた（2026-12-07、issue #95））。終了値は子のプロセスの終了で、0以外は接続の切断として扱う。 |
| 最大サイズ | 1通の上限は仕様に無い。指示文は4000文字以下とする（文字数の上限）。 |
| 検査順 | 依頼のagentのAIとの接続がconnectedか、作業の場所が存在するか、指示文が空でないか、の順とする。モデルは、セッションを開いた後にsession/set_config_optionの答えで確かめる。 |
| 再送・重複 | 自動で送り直さない。失敗した依頼は学習者がもう一度試すと新しいセッションで最初から作る。 |
| 切断後の扱い | 切れたら作成中の依頼を失敗にする（回復「作成中に、依頼のagentのAIとの接続が切れた」）。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: cwd<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 作業の場所の絶対パス。作成はプロジェクトのフォルダ、指示での手直しは直す動画のフォルダ。<br>項目パス: prompt<br>型: array<br>必須: true<br>NULL可否: false<br>制約: text型の内容の1件。指示文の写しと、出力先のフォルダを書いた決まった文をつなげたもの。 |
| 要求の欠落と未知項目 | 部品へ渡す前に中核が組み立てるため、未知のキーは作らない。 |
| 応答の種類と項目 | 名前: completed<br>意味と条件: stopReasonがend_turnで、出力先のフォルダにmotion-deckの動画がそろった。<br>項目: 項目パス: stop_reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: end_turn固定。<br>項目パス: duration_ms<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 「motion-deck・local-ttsの命令を実行する」で読んだ長さ。1以上。<br>項目パス: title<br>型: string<br>必須: false<br>NULL可否: true<br>制約: デッキのscript.jsonのtitle。派生の作成で、学習者が題を変えていなければvideos.titleにする（「用語と時刻から派生の作成を頼む」）。無ければnull。<br>名前: failed<br>意味と条件: 失敗した。<br>項目: 項目パス: reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: disconnected・stop_reason（max_tokens・max_turn_requests・refusal）・missing_output・rpc_error・model_unavailableのどれか。model_unavailableは、選んだモデルに変えられなかった（人が決めた（2026-12-07、PR #196））。<br>項目パス: detail<br>型: string<br>必須: true<br>NULL可否: false<br>制約: ログに残す本文。<br>名前: cancelled<br>意味と条件: 取り消しによって止まった。<br>項目: 項目パス: stop_reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: cancelled固定。<br>名前: usage_limited<br>意味と条件: 作成のAIが利用の上限に当たった（答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。依頼は遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻す。U033 が決まるまでの暫定の見分け方：session/prompt がJSON-RPCのエラーを返したか、stopReasonがend_turn以外で返ったときだけ見る。JSON-RPCのエラーはmessage・data（JSONの文字列なら中身）・作成のAIの最後の行の、end_turn以外は最後の行の、どれかの行全体（前後の空白を除く）が「Claude AI usage limit reached\|<10けたのUNIX秒>」のときだけ上限とする。end_turnで返った答えは、最後の行にかかわらず上限としない。ほかはfailed（rpc_errorかstop_reason）。U033 は開いたままにする。<br>項目: 項目パス: reset_at<br>型: integer<br>必須: true<br>NULL可否: true<br>制約: 上限が戻るUTCミリ秒。暫定の見分け方では、行のUNIX秒に1000を掛けた値。答えから読めなければnullで、1時間後に試す。今より後でなければ、1時間後に試す。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: completed<br>次状態: done<br>遷移: [running → done（実行が終わる）](common.md#TR002) — 全ての段階が成功し、結果を保存できる。 / 1つのトランザクションで結果、動画の状態、実行枠の解放、finished_atを保存する。 / queue_changed・map_changed。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: 結果を保存してから完了にする。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: failed<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: ログを残す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: cancelled<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 作りかけを消す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: completed<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 取り消しが決まった後の完了は捨てる。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: failed<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 取り消しを優先する。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: usage_limited<br>次状態: waiting<br>遷移: [running → waiting（作成のAIが利用の上限に当たった）](common.md#TR035) — 取り消し中でない。「作成のAIのセッションで指示文を送る」の答えがusage_limited。 / 1つのトランザクションで状態とrevisionを更新し、実行枠を空ける。queue_positionは変えない（同じ順番で再開する）。作りかけのフォルダは作成の依頼なら消し、手直しなら写しから戻す（遷移「canceling → canceled（実行が止まった）」の後始末）。 / queue_changed。失敗の知らせは送らない。<br>理由: 上限が戻るまで待つ。 |
| 許可状態と権利と副作用 | runningの依頼だけが開始できる。cancelingの間に返った結果は全て取り消しとして扱う。 |

#### 作成のAIのセッションで指示文を送る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：作成キューと処理役
  participant B as 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品（子のプロセス）
  A->>B: 依頼ごとにsession/newで作業の場所と、Claude Codeでは_meta.claudeCode.options.settingSources=[]と、mcpServersにアプリの…
  alt completed stopReasonがend_turnで、出力先のフォルダにmotion-deckの動画がそろった。
    B-->>A: completed
  else failed 失敗した。
    B-->>A: failed
  else cancelled 取り消しによって止まった。
    B-->>A: cancelled
  else usage_limited 作成のAIが利用の上限に当たった（答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。依頼は遷移「running → …
    B-->>A: usage_limited
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF021"></a>
### 作成のAIの許可の要求に答える

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品 |
| 呼出し先 | PCの中核：外の命令とのつなぎ |
| 通信経路 | Agent Client Protocolのsession/request_permission（部品から中核への要求）。項目の名前はACPのv1の仕様に従う。実際に入る値は起動の試験で確かめた（Claude Codeはkind・locations・rawInput、Codexはkindと、命令ではrawInput、道具の呼出しではtoolCallIdだけ）。 |
| 入力と制約 | 要求された操作の種類・対象のパス・命令の文を読み、許す範囲（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）に入るかを判定する。 |
| 出力 | 許すときはkind=allow_onceの選択肢を、許さないときはkind=reject_onceの選択肢を、outcome=selectedとoptionIdで返す。取り消し中はoutcome=cancelledで返す。allow_alwaysは使わない。 |
| エラーと終了値 | 判定に要る情報が無いときは許さない。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | 仕様に無い。 |
| 検査順 | 依頼がrunningか、操作の種類、locationsが1件以上で全て出力先のフォルダ（作成ではvideos/<動画のID>、手直しでは直す動画のフォルダ）の中か（シンボリックリンクを解いた実体。まだ無いファイルは今ある一番深い親で比べる）、の順とする。cwd（プロジェクトのフォルダ）では比べない。 |
| 再送・重複 | 同じ要求が2回来ても同じ判定を返す。 |
| 切断後の扱い | 切れたら「作成のAIのセッションで指示文を送る」の扱いに従う。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: toolCall.kind<br>型: string<br>必須: false<br>NULL可否: true<br>制約: read・edit・delete・move・search・execute・think・fetch・switch_mode・otherのどれか。無ければ許さない。<br>項目パス: toolCall.locations<br>型: array<br>必須: false<br>NULL可否: true<br>制約: 対象の絶対パス（path）の一覧。無いか空なら、edit・read・searchは許さない。<br>項目パス: toolCall.rawInput<br>型: object<br>必須: false<br>NULL可否: true<br>制約: ツールへの生の引数。命令の実行では命令の文を含む（起動の試験で確かめた）。<br>項目パス: options<br>型: array<br>必須: true<br>NULL可否: false<br>制約: optionId・name・kind（allow_once・allow_always・reject_once・reject_always）の一覧。1件以上。 |
| 要求の欠落と未知項目 | 判定に使わない項目はログにだけ残す。 |
| 応答の種類と項目 | 名前: allowed<br>意味と条件: 一度だけ許した。<br>項目: 項目パス: option_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 一度だけ許す選択肢のID。<br>名前: rejected<br>意味と条件: 断り、依頼を失敗にした。<br>項目: 項目パス: option_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 断る選択肢のID。<br>項目パス: reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: ログに残す理由。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: allowed<br>次状態: running<br>遷移: 非該当<br>理由: 作成を続ける。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: rejected<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: 許さない操作を求めたため失敗にし、セッションを止める。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: rejected<br>次状態: canceling<br>遷移: 非該当<br>理由: 取り消し中は全て断る。 |
| 許可状態と権利と副作用 | runningとcancelingで受ける。Claude Codeでは、kindがotherで道具の名前がmcp__learning-tree__で始まるときと、kindがedit・read・searchでlocationsが全て出力先のフォルダの中（シンボリックリンクを解いた実体）のときに許す。Codexでは、許可の要求のtoolCallIdに対応する直前のtool_callの名前がmcp.learning-tree.で始まるときに許す。kindがexecuteの許可の要求（Codexでは権限を上げる実行）は、どちらのAIでも断る。ただし、rawInputの命令の文が、出力先のフォルダの中だけを書き換えるsed -i ''の決まった形（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）なら、命令の文から読んだ書き換える先とcdの先を、locationsと同じくシンボリックリンクを解いた実体で比べ、全て中なら許す（#310）（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）。Codexがサンドボックスの中で許可を聞かずに実行する命令は、この境界を通らない。 |

#### 作成のAIの許可の要求に答える

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品
  participant B as PCの中核：外の命令とのつなぎ
  A->>B: 要求された操作の種類・対象のパス・命令の文を読み、許す範囲（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）に入るかを判定する。
  alt allowed 一度だけ許した。
    B-->>A: allowed
  else rejected 断り、依頼を失敗にした。
    B-->>A: rejected
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF022"></a>
### 作成のAIに取り消しを送る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：作成キューと処理役 |
| 呼出し先 | 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品 |
| 通信経路 | Agent Client Protocolのsession/cancel（答えの無い知らせ）。 |
| 入力と制約 | 取り消す依頼のセッションのIDを送る。送ったら、待っている全ての許可の要求にoutcome=cancelledで答える（ACPのv1の仕様）。 |
| 出力 | 止まったか、待ち時間の後に部品を止めたかを返す。どちらでも部品を止めるので、つなぎ直しが終わるまでそのAIの接続はconnectingになる。 |
| エラーと終了値 | session/promptが返るのを待ち（取り消しでは10秒、PCアプリの終了の手順8では5秒）、返っても返らなくても部品を止めて接続をつなぎ直す。部品は自分のプロセスグループで起動し、止めるときは、部品が起こした子孫のプロセスのうち別のプロセスグループで動くもの（このアプリのグループを除く）のグループを先に止め、続けて部品のグループごと止める（#8の試し：Codexの命令は別のプロセスグループで動き、部品のグループを止めても残った。Claude Codeは試験で8〜10ミリ秒で返り、子のプロセスも1秒以内に消えた）。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | 非該当（短い知らせ）。 |
| 検査順 | 依頼がcancelingか、セッションがあるか、の順とする。 |
| 再送・重複 | 止まるまでに2回送っても結果は同じである。 |
| 切断後の扱い | 切れていれば止まったとみなす。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: session_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 「作成のAIのセッションで指示文を送る」で開いたセッションのID。 |
| 要求の欠落と未知項目 | 中核が組み立てる。 |
| 応答の種類と項目 | 名前: stopped<br>意味と条件: session/promptがcancelledで返った。<br>項目: なし<br>名前: killed<br>意味と条件: 待ち時間を過ぎたため部品のプロセスを止めた。<br>項目: なし |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: stopped<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 作りかけのフォルダを消す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: killed<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 部品を止めた後にフォルダを消し、接続をつなぎ直す。 |
| 許可状態と権利と副作用 | cancelingの依頼だけが送れる。 |

#### 作成のAIに取り消しを送る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：作成キューと処理役
  participant B as 作成のAI（Claude CodeかCodex）のAgent Client Protocolの接続の部品
  A->>B: 取り消す依頼のセッションのIDを送る。送ったら、待っている全ての許可の要求にoutcome=cancelledで答える（ACPのv1の仕様）。
  alt stopped session/promptがcancelledで返った。
    B-->>A: stopped
  else killed 待ち時間を過ぎたため部品のプロセスを止めた。
    B-->>A: killed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF023"></a>
### motion-deck・local-ttsの命令を実行する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：作成キューと処理役 |
| 呼出し先 | motion-deck・local-ttsの命令（子のプロセス） |
| 通信経路 | 子のプロセスの起動。node <motion-deck>/scripts/motion.mjs <命令> <動画のフォルダ> [引数]で呼ぶ（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。<motion-deck>は、アプリに同梱し、アプリのデータのフォルダに版ごとに展開したmotion-deckの場所である。 |
| 入力と制約 | 命令の種類と動画のフォルダを渡す。motion-deckは学習者のログインシェルで見つけたnode（22以上）で動かす。local-ttsはuv run --project <local-tts>/tools local-tts <命令>で呼び、子のプロセスの環境からPYTHONPATH・PYTHONHASHSEED・UV_PYTHON_DOWNLOADSを外し、UV_PYTHON_PREFERENCE=managedにする（#9の試し：開発の環境のuvの設定のままでは、local-ttsがPython 3.11を見つけられなかった）。作成の処理役は、作成のAIの作成が終わって待ちと作成中の依頼が無くなったときと、PCアプリの終了の手順8で、local-tts server stopで音声のサーバーを止める。 |
| 出力 | 終了値と出力のファイルの場所を返す。renderは既定でout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは--outの場所のPNGである。標準出力と標準エラーはrequest_logsに残す。 |
| エラーと終了値 | 終了値0を成功、0以外を失敗とする。起動できないときも失敗とする。 |
| 最大サイズ | 標準出力と標準エラーは1依頼あたり1MiBまでログに残し、超えた分は先頭と末尾を残す。 |
| 検査順 | 依頼がrunningか、フォルダが存在するか、命令の種類、の順とする。 |
| 再送・重複 | 自動で送り直さない。もう一度試すと最初から実行する。 |
| 切断後の扱い | 非該当。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 要求の項目 | 項目パス: command<br>型: string<br>必須: true<br>NULL可否: false<br>制約: render・pptx・still・timeline・check・ssml・initのどれか。synthは使わず、声は中核がssmlで作ったシーンごとのSSMLからlocal-ttsで作り、その後にtimelineを呼ぶ。<br>項目パス: folder<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 動画のフォルダの絶対パス。<br>項目パス: args<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 命令ごとの追加の引数。stillでは--frames（フレームの一覧）・--out・--no-contact、renderとpptxでは--out。 |
| 要求の欠落と未知項目 | 中核が組み立てる。 |
| 応答の種類と項目 | 名前: succeeded<br>意味と条件: 終了値0で終わった。<br>項目: 項目パス: outputs<br>型: array<br>必須: true<br>NULL可否: false<br>制約: できたファイルの絶対パスの一覧。<br>名前: exited_nonzero<br>意味と条件: 0以外で終わったか起動できなかった。<br>項目: 項目パス: exit_code<br>型: integer<br>必須: true<br>NULL可否: true<br>制約: 終了値。起動できないときはnull。<br>名前: killed<br>意味と条件: 取り消しで止めた。<br>項目: なし |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: succeeded<br>次状態: running<br>遷移: 非該当<br>理由: 依頼の完了は全ての段階が終わった後に決める。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: exited_nonzero<br>次状態: failed<br>遷移: [running → failed（作成できなかった、接続が切れた、許可しない操作を…）](common.md#TR003) — 取り消し中でない。 / 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 / queue_changed。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。<br>理由: ログを残す。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: canceling<br>応答名: killed<br>次状態: canceled<br>遷移: [canceling → canceled（実行が止まった）](common.md#TR006) — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。<br>理由: 書きかけの出力を消す。 |
| 許可状態と権利と副作用 | runningの依頼だけが開始できる。 |

#### motion-deck・local-ttsの命令を実行する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：作成キューと処理役
  participant B as motion-deck・local-ttsの命令（子のプロセス）
  A->>B: 命令の種類と動画のフォルダを渡す。
  alt succeeded 終了値0で終わった。
    B-->>A: succeeded
  else exited_nonzero 0以外で終わったか起動できなかった。
    B-->>A: exited_nonzero
  else killed 取り消しで止めた。
    B-->>A: killed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF027"></a>
### つなぎ込みのコードを作る

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：取り次ぎ役とのつなぎ |
| 呼出し先 | 取り次ぎ役（PCのDurable Object） |
| 通信経路 | 「取り次ぎ役との常時の接続（PC）」のWebSocketのtype=issue_code。 |
| 入力と制約 | PCのIDだけを送る。コードと期限は取り次ぎ役が決める。 |
| 出力 | 6けたのコードと期限を返す。 |
| エラーと終了値 | PCがつながっていなければ送れない。 pairedのスマホが既に5台ならDEVICE_LIMITを返す（学習者が決めた）。 形の違うissue_codeで、idが読めればINVALID_INPUTを返す（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 最大サイズ | 「取り次ぎ役との常時の接続（PC）」の1通の上限に従う。 |
| 検査順 | PCの認証済みの接続か、pairedのスマホが5台より少ないか、の順とする。 1つ目は、helloを受けた接続の1通だけを受けることで満たす。2つ目の台数の検査は、表relay_devicesを作る「コードでスマホをつなぐ」（#75）で足し、それまでは台数を見ない（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 再送・重複 | 再送は新しいコードを作り、前のコードを無効にする。 作るときに、期限から1日過ぎた行を状態によらず消し、残る全ての行（使用済みと無効を含む）と重ならない数字を、偏りの無い乱数で作る（主キーが(code, pc_id)で、使った行も1日残るため）。前の有効なコードの無効化と新しいコードの保存は1つのトランザクションで行う（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 切断後の扱い | 答えが届かなければ、画面は「作り直す」を示す。 PCはissue_codeを送ってから、同じidのissue_code_resultを15秒（「スマホの操作を取り次ぐ」のop_resultを待つ上限と同じ）まで待つ。待つ15秒には送る時間も含める。答えが無いか、送れないか、待つ間に接続が切れたら、画面にRESULT_UNKNOWN（「取り次ぎ役からコードが届きませんでした。」）を返す。PCがつながっていなければ送らずにRELAY_OFFLINEを返す。待つ上限を過ぎて来た答えと知らないidの答えは捨てる（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 共通の状態 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した |
| 担当する責務 | [PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 要求の項目 | 項目パス: type<br>型: string<br>必須: true<br>NULL可否: false<br>制約: issue_code固定。<br>項目パス: id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 対応付けのUUID。 |
| 要求の欠落と未知項目 | 未知のキーは取り次ぎ役が無視せず拒否する。 形の違うissue_code（未知のキーがある、idが無いか読めない）はコードを作らない。idが読めるときは{"type":"issue_code_result","id":<id>,"code":"INVALID_INPUT"}を返し、読めなければ答えない。どちらも接続は閉じない。PCはINVALID_INPUTを受けたら待たずに誤りを示す（人が決めた（2026-12-09、PR #251 の質問で答えた））。 「読める」はidがUUIDであることとし、ログにはtype=issue_codeとcode=INVALID_INPUTを残す（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 応答の種類と項目 | 名前: issued<br>意味と条件: 新しいコードを作った。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 000000〜999999の6けたの数字の文字列。<br>項目パス: expires_at<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 取り次ぎ役の時計のUTCミリ秒。作った時刻+600000。<br>名前: offline<br>意味と条件: PCが取り次ぎ役とつながっていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: RELAY_OFFLINE固定。<br>名前: device_limit<br>意味と条件: pairedのスマホが5台あり、コードを作らなかった。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: DEVICE_LIMIT固定。<br>名前: invalid_input<br>意味と条件: 形の違うissue_codeで、idが読めた。コードを作らなかった。返すことと応答の名前は人が決めた（2026-12-09、PR #251 の質問で答えた）。<br>項目: 項目パス: id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 要求のidと同じ。<br>項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。 |
| 応答と状態の対応 | 状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: active<br>応答名: issued<br>次状態: invalid<br>遷移: [active → invalid（期限が来た、作り直した、または間違いが5回になっ…）](common.md#TR028) — 今が期限以上、「つなぎ込みのコードを作る」で新しいコードを作った、またはfailed_attemptsが5になった。 / コードの状態を保存する。 / なし。<br>理由: 前の有効なコードを無効にする。新しいコードはactiveで作る。<br>状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: active<br>応答名: offline<br>次状態: active<br>遷移: 非該当<br>理由: 取り次ぎ役に届いていない。<br>状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: active<br>応答名: invalid_input<br>次状態: active<br>遷移: 非該当<br>理由: 形の違う1通ではコードを作らず、前の有効なコードもそのまま残す（人が決めた（2026-12-09、PR #251 の質問で答えた））。 |
| 許可状態と権利と副作用 | PCが認証済みでつながっているときだけ許可する。 |

#### つなぎ込みのコードを作る

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：取り次ぎ役とのつなぎ
  participant B as 取り次ぎ役（PCのDurable Object）
  A->>B: PCのIDだけを送る。コードと期限は取り次ぎ役が決める。
  alt issued 新しいコードを作った。
    B-->>A: issued
  else offline PCが取り次ぎ役とつながっていない。
    B-->>A: offline
  else device_limit pairedのスマホが5台あり、コードを作らなかった。
    B-->>A: device_limit
  else invalid_input 形の違うissue_codeで、idが読めた。
    B-->>A: invalid_input
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF028"></a>
### スマホを外す・名前を変える（PCから）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面（設定） |
| 呼出し先 | PCの中核：取り次ぎ役とのつなぎ |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。取り次ぎ役へは「取り次ぎ役との常時の接続（PC）」のtype=revoke_deviceで送る。 |
| 入力と制約 | スマホのIDを受け、op=unpairで外し、op=renameで名前を変える。 |
| 出力 | 外したことを返す。取り次ぎ役へ届いたかを分けて返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、有無、の順とする。 |
| 再送・重複 | 再送はalreadyを返す。 画面の関数はDeviceServiceのList（「記録を読み取る」のop=devices）・Unpair・Renameに分け、Unpairの答えは{already, relaySynced}にする。alreadyのrelaySyncedはその行のrelay_syncedとする（人が決めた（2026-12-09、PR #258 の質問で答えた））。外したスマホ（revoked）へのrenameはNOT_FOUNDとする。外した行は一覧に出さないため（人が決めた（2026-12-09、PR #258 の質問で答えた））。 |
| 切断後の扱い | 取り次ぎ役へ届かなければdevices.relay_syncedを0にし、次につないだときに送る（回復「PCアプリと取り次ぎ役の接続が切れた」）。 PCはrevokedを保存してからrevoke_device（id・device_id）を送り、同じidのdevice_revokedを15秒（issue_codeと同じ）まで待つ。届いたらその行を読み直してrelay_syncedを1にする。送り直しはpending_notificationsを使わず、devices.relay_syncedだけで持つ（人が決めた（2026-12-09、PR #258 の質問で答えた））。次のhello_okの後、読みを止めずに、relay_syncedが0のrevokedの行と、PCでrevokedなのに一覧でpairedの行へ送り直す（人が決めた（2026-12-09、PR #258 の質問で答えた））。 送り直しは、その接続が終わったら止め、止まるのを待ってから次の接続へ移る。止められて記録を読めなかったときは学習者へ知らせない（人が決めた（2026-12-09、PR #258 の質問で答えた））。取り次ぎ役は、知らないdevice_idと既にrevokedのdevice_idにも同じdevice_revokedを返し、この PC の行だけをrevokedにして届け先を消す。形の違うrevoke_device（未知のキー、idかdevice_idがUUIDでない）は記録して無視し、答えない（人が決めた（2026-12-09、PR #258 の質問で答えた））。新しいpc_idの配備で全て外すとき（UnpairAll）は、relay_syncedが0のrevokedの行も1にする。新しい取り次ぎ役はそのスマホを知らず、送る相手が無いため（人が決めた（2026-12-09、PR #258 の質問で答えた））。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: false<br>NULL可否: false<br>制約: unpairかrename。無しはunpair。<br>項目パス: device_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: name<br>型: string<br>必須: false<br>NULL可否: false<br>制約: op=renameでは必須。前後の空白を除いて1〜40文字。PCのdevices.nameだけを変える。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: renamed<br>意味と条件: 名前を変えた。<br>項目: 項目パス: name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 変えた後の名前。<br>名前: revoked<br>意味と条件: PCで外した。<br>項目: 項目パス: relay_synced<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: 取り次ぎ役でも外したらtrue。<br>名前: already<br>意味と条件: 既に外してある。<br>項目: なし<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: revoked<br>次状態: revoked<br>遷移: [paired → revoked（スマホを外す）](common.md#TR029) — PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_self。 / 外した側で状態を保存し（PCはdevices.revoked_at、取り次ぎ役はrelay_devices.state）、相手側へ知らせる。届かなければ送り直す。unpair_selfでは取り次ぎ役がPCの答えを見て自分でrevokedにする。 / PCの設定とスマホの設定の一覧を更新する。<br>理由: PCではすぐに外す。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: revoked<br>応答名: already<br>次状態: revoked<br>遷移: 非該当<br>理由: 変えない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: renamed<br>次状態: paired<br>遷移: 非該当<br>理由: 名前だけを変え、状態を保つ。 |
| 許可状態と権利と副作用 | pairedのスマホを外す。PCでの外す記録を先に確定し、取り次ぎ役が外す前に届いた操作もPCで断る。 |

#### スマホを外す・名前を変える（PCから）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面（設定）
  participant B as PCの中核：取り次ぎ役とのつなぎ
  A->>B: スマホのIDを受け、op=unpairで外し、op=renameで名前を変える。
  alt renamed 名前を変えた。
    B-->>A: renamed
  else revoked PCで外した。
    B-->>A: revoked
  else already 既に外してある。
    B-->>A: already
  else not_found 対象が無いか削除済みで、記録を変えていない。
    B-->>A: not_found
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF029"></a>
### 取り次ぎ役との常時の接続（PC）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：取り次ぎ役とのつなぎ |
| 呼出し先 | 取り次ぎ役（PCのDurable Object） |
| 通信経路 | WSS（https://<取り次ぎ役の住所>/pc/connect）。住所は学習者の独自のドメインの下に置き（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）、Durable Objectsの休止できるWebSocket（ctx.acceptWebSocket）で保つ。 取り次ぎ役の住所は公開の住所である（「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 接続のときにAuthorizationでPCの鍵（配備の命令が作り、OSの資格情報の保管に入れたもの。判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）を送り、最初の1通にtype=helloを送る。その後は双方向にtype付きのJSONを送る。 |
| 出力 | hello_okで、取り次ぎ役が知っているスマホの一覧を返す。PCはdevicesと突き合わせ、未送信の外す記録と知らせを送る。 スマホの表（relay_devices）を作る「コードでスマホをつなぐ」（#75）までは、取り次ぎ役は空の一覧を返し、PCは一覧を読まない（人が決めた（2026-12-09、PR #244 の質問で答えた））。 #75 から、取り次ぎ役はこのPCのrelay_devicesの全ての行を返し、PCはdevicesに無いpairedのスマホの行を加える。PCでrevokedの行は、一覧でpairedでも戻さない（revoke_deviceの送り直しは「スマホを外す・名前を変える（PCから）」の#76で作る）（人が決めた（2026-12-09、PR #254 の質問で答えた））。 #76で、hello_okの記録の後にrevoke_deviceを送り直す（「スマホを外す・名前を変える（PCから）」の切断後の扱い）。 |
| エラーと終了値 | 鍵の誤りはWebSocketにする前にHTTPの401とUNAUTHORIZEDで断る。pc_idの不一致はUNAUTHORIZED、版の違いはVERSION_MISMATCHをrejectedで返してから接続を閉じる。新しい接続のhelloが通ったら、前の接続を1012（replaced）で閉じる。鍵を作り直した後も古い鍵でつながったままの接続は、取り次ぎ役が閉じる。WorkerがWebSocketにする前に確かめた鍵のハッシュ（WorkerのPC_KEY_SHA256）を内部の見出しX-Relay-Verified-Key-HashでDurable Objectへ渡し、Durable Objectはそれを接続の添え書きに残す。見出しはWorkerが必ず上書きするので、PCが同じ名前で送っても効かない。Durable Objectのenvではなく、Workerが確かめた値を残すのは、配備の直後にWorkerとDurable Objectが違う版で動いても、古い鍵で通った接続を閉じるため。接続を受けたときにalarmが無ければ30秒後に置く。alarmでは、添え書きの鍵が今のPC_KEY_SHA256と違う接続と、添え書きに鍵の無い接続（この直しの前に受けたものと、見出しの無い要求で受けたもの）を1008で閉じ、helloの無いまま、受けてから30秒以上たった接続も1008で閉じ、ログのtypeをhello_timeoutにして鍵の理由（key_changed）と分ける。受けた時刻は接続の添え書きに残し、受けた時刻の無い接続（この直しの前に受けたもの）は、いつ受けたか分からないので30秒を過ぎたものとして閉じる。helloの無い接続に期限を置くのは、helloを送らない接続が残るとalarmが鳴り続けるため（PR #286 の見直し、issue #67 で人が承認して完了条件に足した）。期限は、PCがhelloの返事を待つ上限（10秒）より長くした。つながっている接続が残れば30秒後にalarmを置き直し、残らなければ置かない。配備でCloudflareが接続を切ることに頼らないのは、本物のCloudflareで、--rekeyの配備の後も古い鍵の接続が切れなかったため（issue #67 のコメント）。休止できるWebSocketは配備をまたいで残り、pingは自動の応答がDurable Objectを起こさずに答えるので、新しい版のコードが古い接続を見直す機会が無い。番号を1012にしないのは、PCが1012だけをreplacedとして60秒待つため。1008ならPCは失敗として1秒からつなぎ直し、古い鍵の401を受けてrelay_nextに移る。ログには1通のtype・id・codeだけを残し、鍵・トークン・本文を残さない。終了値は非該当である。 helloより前のほかの1通と形の違うhello（pc_idがUUIDでないものを含む）は1008で閉じ、rejectedを返した後も1008で閉じる。ただし空白のない{"type":"ping"}だけは、helloの前でも自動の応答がpongを返し、接続を閉じない（自動の応答はDurable Objectを起こさずに答えるので、helloを受けたかを見られないため）。1MiBを超える1通は1009で閉じ、1MiBちょうどは受ける。鍵が合ってもWebSocketを求めない要求は400のINVALID_INPUT（field=upgrade）で断る（人が決めた（2026-12-09、PR #244 の質問で答えた））。PCは、401とrejectedのUNAUTHORIZEDを理由unauthorized、VERSION_MISMATCHを理由version_mismatch、1012で閉じられたことを理由replacedとして分ける（人が決めた（2026-12-09、PR #244 の質問で答えた））。 |
| 最大サイズ | 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。 |
| 検査順 | PCの鍵（SHA-256をWorkersの秘密の値と定数時間で比べる。WebSocketにする前に見る）、helloの形、pc_idが秘密の値のpc_idと一致するか、protocol_versionの一致、の順とする。 |
| 再送・重複 | つなぎ直しは1秒から始めて2倍ずつ、最大60秒の間隔で繰り返す。鍵が合わないときと配備していないときは、最も長い60秒の間隔で試し直す。試すたびに資格情報の保管を読み直す（配備の命令がアプリの外で鍵を変えても移れる）。pingを送ってから10秒の間にpongが来なければ接続を閉じ、遷移「connected → disconnected（接続が切れた）」でつなぎ直す（根拠「detailed-design/research.md の186〜194行目」）。 1012（replaced）で閉じられたら、すぐにつなぎ直さず60秒空ける（同じ鍵のPC 2台が取り合い続けないため）。つなぐときの待ち時間とhello_okを待つ時間を合わせて10秒にする。pongが来ないときは、相手の返事を待たずにすぐ閉じる（coder/websocketのCloseNow）。つながったら、つなぎ直しの間隔を1秒に戻す。pingは空白のない{"type":"ping"}の文字列で送る（#11の試しで決まった。#73の本文）。版の違い（VERSION_MISMATCH）でも60秒の間隔にし、資格情報の保管を読めないときは届かないときと同じく1秒からの間隔にする。資格情報は、relay_nextの住所がrelayと違えばrelay_next、relayの順に、同じ住所ならrelayを先に試し、relayの鍵を断られたときだけrelay_nextを試す。relay_nextで先に試して断られたときは、理由によらずrelayを試す。relay_nextでつながったらrelayへ移し、relay_nextは読み直して同じときだけ消す（配備の命令の--rekeyがその間に書き換えた鍵を残すため）（人が決めた（2026-12-09、PR #244 の質問で答えた）。読み直して消すことはPR #244の見直しの指摘で直した）。 |
| 切断後の扱い | 切れたら遷移「connected → disconnected（接続が切れた）」でdisconnectedにし、つなぎ直す（回復「PCアプリと取り次ぎ役の接続が切れた」）。 |
| 共通の状態 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 担当する責務 | [PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 要求の項目 | 項目パス: type<br>型: string<br>必須: true<br>NULL可否: false<br>制約: hello固定。<br>項目パス: pc_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: PCのUUID。<br>項目パス: protocol_version<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 1固定。 |
| 要求の欠落と未知項目 | 未知のtypeの1通は記録して無視する。helloより前のほかの1通は接続を閉じる。 |
| 応答の種類と項目 | 名前: hello_ok<br>意味と条件: 受け入れた。<br>項目: 項目パス: devices<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 取り次ぎ役が知っているスマホの{device_id, name, state}の一覧。PCのdevicesに無いpairedのスマホは行を加え、PCでrevokedなのに取り次ぎ役でpairedのものはrevoke_deviceを送り直す。<br>名前: rejected<br>意味と条件: pc_idか版が違う。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UNAUTHORIZEDかVERSION_MISMATCH。<br>名前: closed<br>意味と条件: つながっていた接続が切れた。<br>項目: なし |
| 応答と状態の対応 | 状態定義: [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている<br>現在状態: connecting<br>応答名: hello_ok<br>次状態: connected<br>遷移: [connecting → connected（初めのやり取りが成功した）](common.md#TR031) — Claude CodeとCodexは認証まで、取り次ぎ役はhello_okまで。 / 中核のメモリだけを更新する。 / connection_changed。処理役を起こす。<br>理由: つながった。<br>状態定義: [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている<br>現在状態: connecting<br>応答名: rejected<br>次状態: disconnected<br>遷移: [connecting → disconnected（初めのやり取りが失敗した）](common.md#TR032) — なし。 / 中核のメモリだけを更新し、理由（not_deployed・unauthorized・failed）を残す。画面は回復「配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…」の文などで示す。 / connection_changed。<br>理由: 理由を設定の画面に示す。<br>状態定義: [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている<br>現在状態: connected<br>応答名: closed<br>次状態: disconnected<br>遷移: [connected → disconnected（接続が切れた）](common.md#TR033) — 子のプロセスの終了、WebSocketの切断、応答の途絶（取り次ぎ役ではpingの後10秒pongが来ない）。 / 中核のメモリだけを更新する。作成のAIでは、そのAIで作成中の依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にする。 / connection_changed。<br>理由: つなぎ直す。 |
| 許可状態と権利と副作用 | disconnectedから接続を始めると遷移「disconnected → connecting（つなぎ始める）」でconnectingになる。この接続の上で次の1通を送る。取り次ぎ役からPCへ：op（id・device_id・op・payload・client_request_id）、paired（device_id・name・paired_at）、issue_code_result（id・code・expires_at、または台数の上限ならcode=DEVICE_LIMIT）、device_revoked（id・device_id。revoke_deviceへの答え）、notify_result（id・outcome・reason・status。「知らせを送る（PCから取り次ぎ役へ）」）、pong。PCから取り次ぎ役へ：op_result（id・outcome・result・code・detail）、issue_code（id）、revoke_device（id・device_id）、notify（「知らせを送る（PCから取り次ぎ役へ）」）、ping（30秒ごと）。idは対応付けのUUIDで、答えは同じidを持つ。pingは取り次ぎ役がDurable Objectを起こさずにpongで答える（根拠「detailed-design/research.md の186〜194行目」）。 |

#### 取り次ぎ役との常時の接続（PC）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：取り次ぎ役とのつなぎ
  participant B as 取り次ぎ役（PCのDurable Object）
  A->>B: 接続のときにAuthorizationでPCの鍵（配備の命令が作り、OSの資格情報の保管に入れたもの。判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）を送り、最初の…
  alt hello_ok 受け入れた。
    B-->>A: hello_ok
  else rejected 鍵かpc_idか版が違う。
    B-->>A: rejected
  else closed つながっていた接続が切れた。
    B-->>A: closed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF031"></a>
### スマホの操作を取り次ぐ

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | スマホアプリ |
| 呼出し先 | 取り次ぎ役を通したPCの中核 |
| 通信経路 | HTTPS（POST /api/op）をスマホから取り次ぎ役へ、取り次ぎ役からPCへは「取り次ぎ役との常時の接続（PC）」のtype=opとop_result。Authorizationでスマホの鍵を送る。 公開の住所の/api/で受ける（「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | opと中身を送る。作成のopではclient_request_idが要る。 |
| 出力 | PCの答えをそのまま返す。 成功は200で{result}、断りは409で{code, detail}の本文にする。取り次ぎ役からPCへは{type:"op", id, device_id, op, payload, client_request_id}を送り、PCは{type:"op_result", id, outcome, …}で答える。outcomeはsuccess（result）・rejected（codeとdetail）・unauthorized（PCでrevokedにしたスマホ）の3つ。unauthorizedはPCの記録にrevokedの行があるときだけ返し、スマホは鍵を消す。行が無いスマホはrejectedのDEVICE_NOT_FOUNDで断り、鍵は消させない（unauthorizedの条件は人が決めた（2026-12-09、PR #260 の質問で答えた）。行が無いときの扱いは人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。rejectedのdetailには、PCの境界の誤りが持つcurrent_state・reason・names・project_names・secondsのうち在るものを入れる（人が決めた（2026-12-09、PR #260 の質問で答えた））。PCの境界の表に無い誤りはINTERNALで断る（人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。list_projectsの答えは{items:[{id, name, description, video_count, making}], next_cursor}で、最近開いた順。video_countはプロジェクトの動画の本数、makingは失敗していない作成中の動画が在るか（数を出すことは人が決めた（2026-12-09、PR #260 の1回目の質問で答えた）。数え方は人が決めた（2026-12-09、PR #260 の2回目の質問で答えた））。list_videosのpayloadは{project_id}で、答えは{items:[{id, title, state, parent_video_id, cut_time_ms, term, duration_ms, depth, failed, youtube_video_id, reflect}], next_cursor}で（reflectは、公開中か反映中のプロジェクトで、範囲に入る完了の動画の今の内容の版を埋め込めないとき、上げた行の版が今の版より古ければfixed、そうでなければnewとし、ほかはnull（公開をやめている間とやめた後もnull）。スマホはfixedとnewに「PCで反映すると見られます」と示す。項目の無い前の版のPCからはnullとして読む。手直しした動画と最後の反映の後にできた動画に反映の文を出すことと、反映を押した後も同じ文のままにすることは人が決めた（2026-12-12、#306 の質問で答えた）。項目と値の名前、範囲（Targets）と公開の状態（公開中か反映中）での見分け方は作業役の案（人の確認待ち、#306））（failedの動画もスマホは「失敗」として出す。人が決めた（2026-12-09、PR #260 の質問で答えた））、親の下に派生が作った順に続く順（depthは元の動画を0とする）。どちらも1回に100件までで、続きはpayloadのcursorにnext_cursorを入れて読む。スマホは100回まで続きを読み、同じidは1つにする（人が決めた（2026-12-09、PR #260 の質問で答えた））。list_projectsの各項目には、頼む画面のテンプレートの初めの選択に使うdefault_root_template_idとdefault_derive_template_id（未選択はnull）も入れる（人が決めた（2026-12-10、PR #270 の質問で答えた））。list_templatesのpayloadは{template_kind, cursor}で（template_kindはrootかderiveで、無ければ絞らない）、答えは{items:[{id, kind, name, description, length_label, is_default}], next_cursor}で、保存済みのテンプレートだけをPCの一覧と同じ順に返す（人が決めた（2026-12-10、PR #270 の質問で答えた））。create_requestのpayloadはPCの境界の要求の項目のうち、kind=rootは{kind, project_id, template_id, title, description, agent}、kind=deriveは{kind, project_id, template_id, parent_video_id, cut_time_ms, term, agent}で、modelは受けない（スマホはモデルを選ばない）。答えは{request_id, video_id, duplicate}で、PCの境界の応答のduplicateはsuccessのduplicate=trueとして返す（人が決めた（2026-12-10、PR #270 の質問で答えた））。削除中のプロジェクトへのcreate_requestはNOT_FOUNDで断る（#259からの引き継ぎ。人が決めた（2026-12-10、PR #270 の質問で答えた））。同じ組の依頼が既にあれば、作成のAIの接続より先にそれを返す（人が決めた（2026-12-10、PR #270 の質問で答えた））。PCがまだ受けないop（#79などで足す）は、PCがINVALID_INPUT（detailのfield=op）で断る。スマホはこの待ち（15秒）より長く20秒待つ（人が決めた（2026-12-09、PR #260 の質問で答えた））。#79 で足したopは次のとおり。list_queueのpayloadは{cursor}で、答えは{items:[{id, kind, state, title, queue_position, stage, started_at, error_summary}], next_cursor}で、PCの作成キューの一覧から完了を除いた依頼（作成中・取り消し中・待ち・失敗）を同じ順に返す（完了を除くことは人が決めた（2026-12-10、PR #276 の質問で答えた）。PCの画面の一覧は変えない）。stageとstarted_at（UTCのミリ秒までのRFC 3339）は作成中だけ、error_summaryは在るときだけ入れ、ほかはnull。始まってからの時間はスマホが自分の時計で数える。cancel_requestとretry_requestのpayloadは{request_id}で、答えはcancel_requestが{state}（canceledかcanceling）、retry_requestが{queue_position}。スマホからのretry_requestは、依頼が在るかを確かめた後、状態より先にその依頼の作成のAIとつながっているかを確かめ、つながっていなければAGENT_OFFLINEで断る（作成のAIを使わない依頼は確かめない）（人が決めた（2026-12-10、PR #276 の質問で答えた））。#80 で足したopは次のとおり。get_fix_contentのpayloadは{video_id}で、答えは{content_revision, scenes:[{scene_id, texts:[{element_id, kind, value}], narrations:[{element_id, kind, value}]}]}で、PCの手直しのモーダルが読むものと同じ中身を、続きに分けずに1回で返す。save_fixのpayloadは{video_id, expected_content_revision, edits:[{scene_id, target, element_id, value}]}で、答えは{content_revision, request_id}（ナレーションを直さなければrequest_idはnull）。editsの形が違えばINVALID_INPUT（detailのfield=edits）で断る。save_fixのclient_request_idは記録に残さず、内容の版で二重の保存を防ぐ。送れたか分からずに送り直したものは、前の保存で内容の版が進んでいればREVISION_CONFLICTで断られる。スマホは読み直して、直した文が残っていればもう一度保存する。create_requestのkind=instruct_fixのpayloadは{kind, project_id, video_id, instruction, agent}で、agentは送らずPCの設定の既定にする。スマホはSTATE_CONFLICTのdetailのcurrent_stateを画面へ渡し、前の声の作り直しの写しが残っているとき（failedかcanceled）の文を出す（人が決めた（2026-12-11、PR #278 の質問で答えた））。 #261 で足したopは次のとおり。unpair_selfのpayloadは空のオブジェクトで、PCはそのスマホのdevicesを遷移「paired → revoked（スマホを外す）」でrevokedにし（relay_syncedは0で残し、答えが取り次ぎ役へ届かなかったときは次につないだときに送り直す）、successの空のresult（{}）で答える。応答unpaired_selfは、この200の{result:{}}で表す。取り次ぎ役はsuccessを見たときだけrelay_devicesをrevokedにして届け先を消し、PCが断ったとき・答えが無かったときは外さない。PCは外したら画面へdevice_unpairedを知らせる（作業役の案（人の確認待ち、#261））。 |
| エラーと終了値 | HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 |
| 最大サイズ | 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。 |
| 検査順 | 見出しLT-Protocolの版（人が決めた（2026-12-10、PR #266 の質問で答えた））、スマホの鍵（取り次ぎ役）、PCがconnectedか、opの形、スマホの鍵（PC）、作成のAIの接続（create_request・retry_request・save_fix）、opごとのPCの境界の検査、の順とする。 |
| 再送・重複 | 作成のopはdevice_idとclient_request_idの組でPCが重複を防ぐ。読取りのopは何度送ってもよい。 |
| 切断後の扱い | 15秒（本物のCloudflareでの往復は中央値65〜79ミリ秒。判断「PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの…」）までにop_resultが無ければRESULT_UNKNOWNを返す（回復「スマホが操作を送った後、答えを受け取れなかった」）。 待ち時間を過ぎてから来たop_result（知らないid）は、記録して捨てる（#11の試しで決まった。#73の本文）。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>[PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 担当する責務 | [PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: op<br>型: string<br>必須: true<br>NULL可否: false<br>制約: list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。<br>項目パス: payload<br>型: object<br>必須: true<br>NULL可否: false<br>制約: opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。<br>項目パス: client_request_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: create_requestとsave_fixでは必須。スマホが作ったUUID。 |
| 要求の欠落と未知項目 | 未知のopと未知のキーは拒否する。 スマホアプリは全ての要求の見出しLT-Protocolに取り決めの版（今は1）を付ける。取り次ぎ役は、受けられる版（今の版と1つ前）でなければ426とAPP_UPDATE_REQUIREDで断り、スマホは「スマホアプリを新しい版にしてください」と示す（追加の提案。回復「新しい版の取り次ぎ役と公開ページを配備した」の1つ前の版まで受ける決まりを、版で見分けるため）。 版は/api/pair・/api/op・/api/pushの全てで、鍵と本文より先に見る。値は0か、0で始まらない10進の整数だけを受け、ほかの形は受けない版として断る。見出しの無い要求は、版を付ける前のアプリ（版0）として扱い、今の版が1の間は受ける。そのため、鍵の無い/api/opを見出し無しで送れば、確認方法C052のとおり401になる。スマホの取り決めの版は、PCのhelloのprotocol_versionと別に持つ。PCは同じ版だけを受け、スマホは1つ前まで受けるので、上げる時が違うためである（人が決めた（2026-12-10、PR #266 の質問で答えた））。 426の答えにUpgradeの見出しは付けない。RFC 9110の15.5.22は426にUpgradeを必ず付けるとするが、取り決めの版はHTTPのプロトコルの切り替えではなく、Upgradeには版を表す決まった書き方が無い。スマホは状態値とcodeで見分けるので、この決まりから外れる（人が決めた（2026-12-10、PR #266 の質問で答えた））。 版を上げる手順と順番（取り次ぎ役を先に配備してからAPKを配る）は、運用の設計書「CIで検査し、mainへのmergeで配備する」の処理の流れにある。確認方法C052は、版を上げた後も401を確かめられるよう、見出しに取り次ぎ役の今の版を付けて送る。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: PCが処理した。<br>項目: 項目パス: result<br>型: object<br>必須: true<br>NULL可否: false<br>制約: PCの境界の答え。<br>名前: rejected<br>意味と条件: PCの境界が断った。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。<br>項目パス: detail<br>型: object<br>必須: true<br>NULL可否: true<br>制約: fieldなどの補足。<br>名前: unauthorized<br>意味と条件: 鍵が無効か外してある。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UNAUTHORIZED固定。<br>名前: pc_offline<br>意味と条件: PCがつながっていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: PC_OFFLINE固定。<br>名前: unknown<br>意味と条件: 待ち時間を過ぎた。PCで処理されたかは分からない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: RESULT_UNKNOWN固定。<br>名前: unpaired_self<br>意味と条件: このスマホを外した。<br>項目: なし<br>名前: app_update_required<br>意味と条件: 見出しLT-Protocolの版を受けられない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: APP_UPDATE_REQUIRED固定。 |
| 応答と状態の対応 | 状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: success<br>次状態: paired<br>遷移: 非該当<br>理由: 変えない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: revoked<br>応答名: unauthorized<br>次状態: revoked<br>遷移: 非該当<br>理由: 外したスマホは操作できない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: unpaired_self<br>次状態: revoked<br>遷移: [paired → revoked（スマホを外す）](common.md#TR029) — PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_self。 / 外した側で状態を保存し（PCはdevices.revoked_at、取り次ぎ役はrelay_devices.state）、相手側へ知らせる。届かなければ送り直す。unpair_selfでは取り次ぎ役がPCの答えを見て自分でrevokedにする。 / PCの設定とスマホの設定の一覧を更新する。<br>理由: op=unpair_selfでスマホから外す。<br>状態定義: [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている<br>現在状態: disconnected<br>応答名: pc_offline<br>次状態: disconnected<br>遷移: 非該当<br>理由: PCへ渡さない。<br>状態定義: [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている<br>現在状態: connected<br>応答名: unknown<br>次状態: connected<br>遷移: 非該当<br>理由: 接続は保ったまま答えだけが来なかった。 |
| 許可状態と権利と副作用 | pairedのスマホからだけ受ける。PCへ渡すのはPCの取り次ぎ役との接続がconnectedのときだけである。 判定に使うAIとつながっていないときは、create_request・retry_request・save_fixをAGENT_OFFLINEで断り、cancel_requestと読取りは受け付ける（学習者が決めた）。判定に使うAIは、create_requestは要求のagent（無ければapp_settings.default_agent）、retry_requestはその依頼のagent、AIを使わないsave_fixはapp_settings.default_agentとする（追加の提案を学習者が採用した）。 |

#### スマホの操作を取り次ぐ

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as スマホアプリ
  participant B as 取り次ぎ役を通したPCの中核
  A->>B: opと中身を送る。作成のopではclient_request_idが要る。
  alt success PCが処理した。
    B-->>A: success
  else rejected PCの境界が断った。
    B-->>A: rejected
  else unauthorized 鍵が無効か外してある。
    B-->>A: unauthorized
  else pc_offline PCがつながっていない。
    B-->>A: pc_offline
  else unknown 待ち時間を過ぎた。PCで処理されたかは分からない。
    B-->>A: unknown
  else unpaired_self このスマホを外した。
    B-->>A: unpaired_self
  else app_update_required 見出しLT-Protocolの版を受けられない。
    B-->>A: app_update_required
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="G003"></a>

#### スマホの操作がPCへ届き答えが返る順序

取り次ぎ役とPCの両方で鍵を確かめる順を示す。待ち時間を過ぎた場合は回復「スマホが操作を送った後、答えを受け取れなかった」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as スマホアプリ
  participant R as 取り次ぎ役
  participant P as PCの中核
  A->>R: POST /api/op と鍵
  R->>R: 鍵の確認とPCの接続の確認
  alt PCがつながっていない
    R-->>A: PC_OFFLINE
  else つながっている
    R->>P: op（WebSocket）
    P->>P: 鍵の確認と境界の検査
    P-->>R: op_result
    R-->>A: 答え
  end
```

</details>


取り次ぎ役とPCの両方で鍵を確かめる順を示す。待ち時間を過ぎた場合は回復「スマホが操作を送った後、答えを受け取れなかった」にある。

> 「スマホの操作を取り次ぐ」 — opと中身を送る。作成のopではclient_request_idが要る。 / PCの答えをそのまま返す。 / HTTPの状態値とともに返す：成功は200、INVALID_INPUTは400（{code, field}）、UNAUTHORIZEDは401、PCの境界が断ったときは409（rejectedのcodeとdetail）、APP_UPDATE_REQUIREDは426（{code}だけ）（人が決めた（2026-12-10、PR #266 の質問で答えた））、PC_OFFLINEは503、RESULT_UNKNOWNは504。答えがJSONでないとき（Cloudflareの枠の切れなど）は、スマホは「取り次ぎ役が答えません。しばらくしてからもう一度試してください」と示す。 / 入力: op: string 必須 NULL不可, list_projects・list_videos・list_templates・list_queue・create_request・cancel_request・retry_request・get_fix_content・save_fix・unpair_selfのどれか（つながりの確かめのpingと、スマホが画面の画像を受け取るget_imageは、使う画面が無いので外した（人が決めた（2026-12-12、#308 の質問で答えた）））。 / payload: object 必須 NULL不可, opに対応するPCの境界（「記録を読み取る（マップ・キュー・一覧・手直しの中身）」・「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「依頼を取り消す」・「失敗した依頼をもう一度試す」・「手直しを保存する（画面で直す）」）の要求の項目。無いopは空のオブジェクト。 / client_request_id: string 任意 NULL不可, create_requestとsave_fixでは必須。スマホが作ったUUID。 / 応答: success: PCが処理した。 (result: object 必須 NULL不可, PCの境界の答え。) / rejected: PCの境界が断った。 (code: string 必須 NULL不可, INVALID_INPUT・NOT_FOUND・STATE_CONFLICT・REVISION_CONFLICT・PARENT_DELETEDなど。作成のAIとつながっていないときはAGENT_OFFLINE。; detail: object 必須 NULL可, fieldなどの補足。) / unauthorized: 鍵が無効か外してある。 (code: string 必須 NULL不可, UNAUTHORIZED固定。) / pc_offline: PCがつながっていない。 (code: string 必須 NULL不可, PC_OFFLINE固定。) / unknown: 待ち時間を過ぎた。PCで処理されたかは分からない。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / unpaired_self: このスマホを外した。 () / app_update_required: 見出しLT-Protocolの版を受けられない。 (code: string 必須 NULL不可, APP_UPDATE_REQUIRED固定。) / 最大サイズ: 受け取る1通の上限は32MiB（Durable Objectsの資料）だが、この設計では1通を1MiB以下にする。

> 回復「スマホが操作を送った後、答えを受け取れなかった」 — スマホは結果が分からないことを示し、同じclient_request_idで送り直せるようにする。 / スマホに「送れたか分かりません。もう一度送ると確かめます」と示す。

<a id="IF032"></a>
### 知らせを送る（PCから取り次ぎ役へ）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：取り次ぎ役とのつなぎ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | 「取り次ぎ役との常時の接続（PC）」のWebSocketのtype=notify。取り次ぎ役はFCMのHTTP v1（https://fcm.googleapis.com/v1/projects/<プロジェクト>/messages:send）へHTTPSで送る。アクセストークンはFCM_SERVICE_ACCOUNTの鍵で作るRS256のJWTをGoogleのOAuth 2.0で換えて作り、期限の5分前まで使い回す。 |
| 入力と制約 | 頼んだスマホのIDと、知らせの種類と、依頼の題を送る。 |
| 出力 | 送ったか、送らなかったかを返す。 |
| エラーと終了値 | 取り次ぎ役が送れなくてもPCの依頼の結果は変えない。 |
| 最大サイズ | 題は100文字で切る。 |
| 検査順 | スマホがpairedか、知らせの種類が有効か、届け先（FCMのトークン）があるか、の順とする。 |
| 再送・重複 | 同じidの再送は、取り次ぎ役がrelay_sent_notificationsで見つけて送らず、前の答えを返す（7日の間）。failedは記録しないので、送り直すと送る。 |
| 切断後の扱い | PCが送れないときとfailedを受けたときはpending_notificationsに残して送り直す（「完了と失敗をスマホに知らせる」）。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 担当する責務 | [PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 要求の項目 | 項目パス: id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 知らせのUUID。<br>項目パス: device_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: kind<br>型: string<br>必須: true<br>NULL可否: false<br>制約: doneかfailed。<br>項目パス: title<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 依頼の題。<br>項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。押すとキューのその依頼を開く。 |
| 要求の欠落と未知項目 | 未知のキーは拒否する。 |
| 応答の種類と項目 | 名前: sent<br>意味と条件: FCMで送った。<br>項目: なし<br>名前: skipped<br>意味と条件: 外してある、知らせが無効、届け先が無いのどれかで送らなかった。<br>項目: 項目パス: reason<br>型: string<br>必須: true<br>NULL可否: false<br>制約: revoked・disabled・no_subscriptionのどれか。<br>名前: failed<br>意味と条件: FCMへの送信かOAuthが失敗した。トークンが無効なら届け先を消した。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: true<br>制約: FCMのHTTPの状態値。OAuthが失敗したときと鍵が無いときは0。 |
| 応答と状態の対応 | 状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: sent<br>次状態: paired<br>遷移: 非該当<br>理由: 変えない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: revoked<br>応答名: skipped<br>次状態: revoked<br>遷移: 非該当<br>理由: 外したスマホには送らない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: failed<br>次状態: paired<br>遷移: 非該当<br>理由: 届け先だけを消す。 |
| 許可状態と権利と副作用 | 状態を変えない。 |

#### 知らせを送る（PCから取り次ぎ役へ）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：取り次ぎ役とのつなぎ
  participant B as 取り次ぎ役
  A->>B: 頼んだスマホのIDと、知らせの種類と、依頼の題を送る。
  alt sent FCMで送った。
    B-->>A: sent
  else skipped 外してある、知らせが無効、届け先が無いのどれかで送らなかった。
    B-->>A: skipped
  else failed FCMへの送信かOAuthが失敗した。トークンが無効なら届け先を消した。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF033"></a>
### コードでスマホをつなぐ

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | スマホアプリ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（POST /api/pair）。 公開の住所の/api/で受ける（「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | 6けたのコードとスマホの名前を送る。 |
| 出力 | スマホの鍵を1度だけ返す。 |
| エラーと終了値 | INVALID_INPUT（400）、CODE_INVALID（409）、DEVICE_LIMIT（409）、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。間違えたコードの数え方は「スマホとPCをつなぐ・外す」のとおりで、5回でそのコードを無効にする。 |
| 最大サイズ | 1KiB以下。 |
| 検査順 | 見出しLT-Protocolの版（人が決めた（2026-12-10、PR #266 の質問で答えた））、JSONの形、コードが6けたの数字か、コードの有無と状態、今が期限より前か、pairedのスマホが5台より少ないか、の順とする。間違えたらfailed_attemptsを1増やし、5回でコードを遷移「active → invalid（期限が来た、作り直した、または間違いが5回になっ…）」で無効にする（公開の設計の判断「合言葉はPCアプリが自動で作る」）。 主キーは(code, pc_id)なので、違う数字はどの行にも当たらない。そこで、送られたコードがこのPCのactiveで期限前のコードでない（無い・used・invalid）ときは、このPCのactiveで期限前の行のfailed_attemptsを1増やす。activeで期限切れのコードは、その行をinvalidにしてCODE_INVALIDを返し、間違いには数えない。INVALID_INPUTとDEVICE_LIMITは記録を変えない（人が決めた（2026-12-09、PR #254 の質問で答えた））。 この数え方では、公開の住所を知っていれば誰でも、違う6けたを5回送って、学習者が画面で見ているコードを無効にできる（作り直しても、送り続ければつなげない）。公開の住所は公開ページと同じなので、公開ページを見た人は誰でも知ることができる。それでも、当てられるのは1つのコードにつき5回まで（1回あたり5/1,000,000）なので乗っ取られはせず、害は学習者がPCでコードを作り直す手間だけである。そのため、この危うさは受け入れ、接続元ごとの数の制限は足さない（人が決めた（2026-12-09、PR #254 の質問で答えた））。 |
| 再送・重複 | 使用済みのコードの再送はCODE_INVALIDになる。 |
| 切断後の扱い | 鍵を受け取れなかったら回復「コードでつなぐ答えをスマホが受け取れなかった」に従う。 |
| 共通の状態 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: ^[0-9]{6}$。<br>項目パス: device_name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1〜40文字。スマホアプリが端末の種類から作って送る（Androidでは「Android（アプリ）」）。PCで変えられる。 取り次ぎ役は前後の空白を除いてから数え、除いた名前を保存してPCへ渡す。空白だけの名前はINVALID_INPUT（field device_name）とする（人が決めた（2026-12-09、PR #254 の質問で答えた））。 |
| 要求の欠落と未知項目 | 未知のキーは拒否する。 |
| 応答の種類と項目 | 名前: paired<br>意味と条件: つないだ。<br>項目: 項目パス: device_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: device_token<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 256ビットの乱数のbase64url。この答えでだけ渡す。<br>名前: code_invalid<br>意味と条件: コードが無いか、期限切れか、使用済みである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: CODE_INVALID固定。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: device_limit<br>意味と条件: pairedのスマホが5台あり、つながなかった。コードは使用済みにしない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: DEVICE_LIMIT固定。<br>名前: app_update_required<br>意味と条件: 見出しLT-Protocolの版を受けられない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: APP_UPDATE_REQUIRED固定。 |
| 応答と状態の対応 | 状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: active<br>応答名: paired<br>次状態: used<br>遷移: [active → used（正しいコードを受けた）](common.md#TR027) — 今が期限より前。 / コードの状態とスマホの行を同じDurable Objectの処理で保存する。 / PCへpaired。<br>理由: 1台だけがつなげる。<br>状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: active<br>応答名: code_invalid<br>次状態: invalid<br>遷移: [active → invalid（期限が来た、作り直した、または間違いが5回になっ…）](common.md#TR028) — 今が期限以上、「つなぎ込みのコードを作る」で新しいコードを作った、またはfailed_attemptsが5になった。 / コードの状態を保存する。 / なし。<br>理由: 期限と等しいか過ぎていたため、ここで無効にする。<br>状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: used<br>応答名: code_invalid<br>次状態: used<br>遷移: 非該当<br>理由: 変えない。<br>状態定義: [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した<br>現在状態: invalid<br>応答名: code_invalid<br>次状態: invalid<br>遷移: 非該当<br>理由: 変えない。 |
| 許可状態と権利と副作用 | activeで今が期限より前のコードだけを受ける。コードの判定は取り次ぎ役の時計で行う。 |

#### コードでスマホをつなぐ

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as スマホアプリ
  participant B as 取り次ぎ役
  A->>B: 6けたのコードとスマホの名前を送る。
  alt paired つないだ。
    B-->>A: paired
  else code_invalid コードが無いか、期限切れか、使用済みである。
    B-->>A: code_invalid
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else device_limit pairedのスマホが5台あり、つながなかった。コードは使用済みにしない。
    B-->>A: device_limit
  else app_update_required 見出しLT-Protocolの版を受けられない。
    B-->>A: app_update_required
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF034"></a>
### 知らせの受け取りを登録する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | スマホアプリ |
| 呼出し先 | 取り次ぎ役 |
| 通信経路 | HTTPS（PUT /api/push）。Authorizationでスマホの鍵を送る。 公開の住所の/api/で受ける（「住所と経路で静的ファイルと窓口に振り分ける」）。 |
| 入力と制約 | FCMのトークンと、作成が終わったとき・失敗したときの知らせの有効・無効を送る。スマホアプリの中のGoが、つないだときとトークンが変わったときと、設定の「お知らせ」の区画のスイッチ「できたら知らせる」を切り替えたときに送る。知らせの有効・無効は、スイッチの値（phone_storageのnotify_enabled）で2つを同じにし、オフでもトークンは残して両方falseで送る（人が決めた（2026-12-12、#293 の質問で答えた））。 |
| 出力 | 保存したことを返す。 |
| エラーと終了値 | INVALID_INPUT、UNAUTHORIZED、APP_UPDATE_REQUIRED（426。「スマホの操作を取り次ぐ」の要求の欠落と未知項目）（人が決めた（2026-12-10、PR #266 の質問で答えた））。 |
| 最大サイズ | 4KiB以下。 |
| 検査順 | 見出しLT-Protocolの版（人が決めた（2026-12-10、PR #266 の質問で答えた））、鍵、JSONの形、トークンの形、の順とする。 |
| 再送・重複 | 同じ内容の再送は同じ結果になる。 |
| 切断後の扱い | 答えが届かなければ、アプリの中のGoが次の起動かトークンの変化のときに送り直す。 |
| 共通の状態 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: fcm_token<br>型: string<br>必須: true<br>NULL可否: true<br>制約: FCMの登録トークン。英数字と:・.・-・_の20〜4096文字。nullなら届け先を消す（知らせをやめる）。<br>項目パス: notify_done<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: 作成が終わったときに知らせる。<br>項目パス: notify_failed<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: 失敗したときに知らせる。 |
| 要求の欠落と未知項目 | 未知のキーは拒否する。 |
| 応答の種類と項目 | 名前: saved<br>意味と条件: 保存した。<br>項目: なし<br>名前: unauthorized<br>意味と条件: 鍵が無効である。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UNAUTHORIZED固定。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: app_update_required<br>意味と条件: 見出しLT-Protocolの版を受けられない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: APP_UPDATE_REQUIRED固定。 |
| 応答と状態の対応 | 状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: paired<br>応答名: saved<br>次状態: paired<br>遷移: 非該当<br>理由: 変えない。<br>状態定義: [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない<br>現在状態: revoked<br>応答名: unauthorized<br>次状態: revoked<br>遷移: 非該当<br>理由: 外したスマホは登録できない。 |
| 許可状態と権利と副作用 | pairedのスマホだけが登録できる。 |

#### 知らせの受け取りを登録する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as スマホアプリ
  participant B as 取り次ぎ役
  A->>B: FCMのトークンと、作成が終わったとき・失敗したときの知らせの有効・無効を送る。スマホアプリの中のGoが、つないだときとトークンが変わったときと、設定の「お知らせ」の区画のスイッチ「できたら知らせる」を切り替えたときに送る。知らせの有効・無効は、スイッチの値（phone_storageのnotify_enabled）で2つを同じにし、オフでもトークンは残して両方falseで送る（人が決めた（2026-12-12、#293 の質問で答えた））。
  alt saved 保存した。
    B-->>A: saved
  else unauthorized 鍵が無効である。
    B-->>A: unauthorized
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else app_update_required 見出しLT-Protocolの版を受けられない。
    B-->>A: app_update_required
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF037"></a>
### 手直しを保存する（画面で直す）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsの結び付けた関数（画面のJavaScriptから中核のGoの関数を呼ぶ）。引数と戻り値はJSONに変換する。スマホからは「スマホの操作を取り次ぐ」のopで同じ関数を呼ぶ。 |
| 入力と制約 | 場面ごとの直した文字とナレーションの文を、内容の版と一緒に受ける。 |
| 出力 | 保存後の内容の版と、声の作り直しの依頼のIDを返す。 |
| エラーと終了値 | INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、REVISION_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。STATE_CONFLICTは、動画がreadyでないか進行中の依頼があるとき（current_stateは動画の状態）と、この動画の画面での手直しの反映か指示での手直し（指示での手直しを含めることは人が決めた（2026-12-08、PR #227 の質問で答えた））が失敗か取り消しで終わったのに写しで戻せず、写し（.lt-backup/<依頼のID>/）が残っているとき（current_stateはその依頼の状態でfailedかcanceled。写しは次の起動で動画のフォルダに戻すので、その前に保存すると直した文が消えるため）に返す。処理役は写しで戻せなかったとき、確定の後に「PCアプリを開き直してください」と知らせる（人が決めた（2026-12-08、PR #220 の質問で答えた））。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。 |
| 検査順 | JSONの形、項目、動画がreadyか、進行中の依頼が無いか、戻せていない写しが無いか（人が決めた（2026-12-08、PR #220 の質問で答えた））、内容の版、場面と要素のIDの有無と、要素のハッシュが今のファイルと一致するか、の順とする。 |
| 再送・重複 | 再送は内容の版が進んでいるためREVISION_CONFLICTになる。スマホからの送り直しも内容の版で二重の保存を防ぎ、client_request_idは記録しない（人が決めた（2026-12-11、PR #278 の質問で答えた））。 |
| 切断後の扱い | スマホからの切断は「スマホの操作を取り次ぐ」に従う。 |
| 共通の状態 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 要求の項目 | 項目パス: video_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>項目パス: expected_content_revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 1以上。<br>項目パス: edits<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 1件以上。各要素はscene_id・target（textかnarration）・element_id・valueを持つ。scene_idはsection[data-scene]の値である。textのelement_idは、その場面の中の空白だけでない文字のトークン（scriptとstyleの中を除く）の0から始まる順番と、元のバイトのSHA-256の先頭12桁を「:」でつないだ文字列とする。narrationのelement_idは、その場面のlinesの0から始まる番号と、元の文のSHA-256の先頭12桁を「:」でつないだ文字列とする。ハッシュが今のファイルと違えばREVISION_CONFLICTを返す。textの書き戻しは&・<・>と改行しない空白だけを文字参照にし、書き戻した後の文字のトークンの数が変われば書き込まずINVALID_INPUTを返す。narrationは、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]の文（オブジェクトならそのtext）の値のバイトの範囲を求め、その範囲だけを<・>・&を文字参照にしないJSONの文字列で置き換える。置き換えた後に読み直し、その文のほかが変わっていなければ書き込む。同じ文が2回以上あっても指した文だけが変わる。<br>項目パス: client_request_id<br>型: string<br>必須: false<br>NULL可否: false<br>制約: 「スマホの操作を取り次ぐ」が付ける。 |
| 要求の欠落と未知項目 | 未知のキーは無視せずINVALID_INPUT（field=そのキー）で拒否する。必須の欠落・null・型違いもINVALID_INPUTで拒否する。 |
| 応答の種類と項目 | 名前: saved<br>意味と条件: 書き込んだ。<br>項目: 項目パス: content_revision<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 保存後の内容の版。<br>項目パス: request_id<br>型: string<br>必須: true<br>NULL可否: true<br>制約: ナレーションを直したときの声の作り直しの依頼のUUID。文字だけならnull。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: not_found<br>意味と条件: 対象が無いか削除済みで、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: conflict<br>意味と条件: 今の状態かrevisionが操作を許さず、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: STATE_CONFLICTかREVISION_CONFLICT。<br>項目パス: current_state<br>型: string<br>必須: true<br>NULL可否: true<br>制約: 今の状態の名前。対象が状態を持たないときはnull。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | 状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: saved<br>次状態: ready<br>遷移: 非該当<br>理由: 動画は再生できる状態のままにする。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: ready<br>応答名: conflict<br>次状態: ready<br>遷移: 非該当<br>理由: 内容の版が違うか、進行中の依頼がある。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: making<br>応答名: conflict<br>次状態: making<br>遷移: 非該当<br>理由: 作成中は直せない。<br>状態定義: [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す<br>現在状態: deleted<br>応答名: not_found<br>次状態: deleted<br>遷移: 非該当<br>理由: 削除済みは対象にしない。 |
| 許可状態と権利と副作用 | readyで、その動画を対象にするwaiting・running・cancelingの依頼が無いときだけ許可する。 |

#### 手直しを保存する（画面で直す）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面、または「スマホの操作を取り次ぐ」を通したスマホ
  participant B as PCの中核：管理
  A->>B: 場面ごとの直した文字とナレーションの文を、内容の版と一緒に受ける。
  alt saved 書き込んだ。
    B-->>A: saved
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

<a id="IF038"></a>
### 設定を保存する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面 |
| 呼出し先 | PCの中核：管理 |
| 通信経路 | Wailsのv3の束ねた関数の呼出し。 |
| 入力と制約 | 設定の名前と値を1つずつ受ける。 |
| 出力 | 保存した値を返す。 |
| エラーと終了値 | INVALID_INPUT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 |
| 最大サイズ | アプリの中の呼出しで通信の上限はない。値は1000文字以下とする。 |
| 検査順 | JSONの形、keyが決まった名前か、keyごとの値の形、projects_rootなら書き込める既存のフォルダか、default_model_claude_codeとdefault_model_codexならそのAIの今のモデルの一覧にある値か空の文字列か、の順とする。既定のモデルが一覧に無くて断るときは、ほかのkeyの値の誤りと同じINVALID_INPUT（field=value）とし、誤りの名前はAPP_SETTING_INVALID_VALUEのままにする。画面はkeyを見て「このモデルは選べません。」と出す（人が決めた（2026-12-07、PR #196））。default_voiceとvoicevox_urlは、keyが決まった名前かの検査でINVALID_INPUTとして断る。声の値は、声の詳細設計の「使うエンジンと既定の声を保存する（VoiceService.Save）」の検査を通る道でだけ書く。 |
| 再送・重複 | 同じ値の再送は同じ結果になる。 |
| 切断後の扱い | 非該当（同じ処理の中の呼出し）。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。 |
| 要求の項目 | 項目パス: key<br>型: string<br>必須: true<br>NULL可否: false<br>制約: app_settingsのkeyのうち、theme・projects_root・default_agent・default_model_claude_code・default_model_codex・default_export・add_origin_scene・auto_advance_queueのどれか。relay_urlとpc_idは中核だけが書く。default_voiceとvoicevox_urlは声の詳細設計の「使うエンジンと既定の声を保存する（VoiceService.Save）」だけが書く。<br>項目パス: value<br>型: string<br>必須: true<br>NULL可否: false<br>制約: keyごとの値（表app_settings）。projects_rootは絶対パス。default_model_claude_codeとdefault_model_codexは、そのAIの今のモデルの一覧のvalueか、「指定しない」を表す空の文字列。 |
| 要求の欠落と未知項目 | 未知のキーと未知の設定の名前はINVALID_INPUTで断る。 |
| 応答の種類と項目 | 名前: success<br>意味と条件: 保存した。<br>項目: 項目パス: value<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 保存した値。<br>名前: invalid<br>意味と条件: 入力の検査に不合格で、記録を変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: INVALID_INPUT固定。<br>項目パス: field<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 不合格の項目のパス。<br>名前: failed<br>意味と条件: トランザクションのロールバックを確かめた。記録は呼出し前のままである。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: SAVE_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない設定の保存である。projects_rootを変えても既存のプロジェクトのフォルダは動かさず、新しく作るプロジェクトから新しい場所を使う（追加の提案を学習者が採用した）。auto_advance_queueを0にすると、処理役は次に取り出したときから「作成の処理役が依頼を1本ずつ処理する」の止め方で1本ずつ止まる。 |

#### 設定を保存する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面
  participant B as PCの中核：管理
  A->>B: 設定の名前と値を1つずつ受ける。
  alt success 保存した。
    B-->>A: success
  else invalid 入力の検査に不合格で、記録を変えていない。
    B-->>A: invalid
  else failed トランザクションのロールバックを確かめた。記録は呼出し前のままである。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF040"></a>
### 作成のAIにアプリの道具を提供する

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 作成のAI（接続の部品が起動したアプリの道具のサーバー） |
| 呼出し先 | PCの中核：外の命令とのつなぎ |
| 通信経路 | MCPのstdio。接続の部品が、session/newのmcpServersで渡された命令（アプリの実行ファイルを道具のサーバーとして起動する引数）で子のプロセスを起動する。道具のサーバーは、環境変数で受けた依頼のIDと、一度だけの鍵を書いたファイル（利用者だけが読める0700のフォルダの0600のファイル。セッションの後に消す）のパスで、実行中の中核とこのPCの中だけの接続で話す。中核は127.0.0.1の空いているポートでHTTPの受け口を開き、道具のサーバーは鍵をAuthorization: Bearerで、依頼のIDを本文で送る（試作で確かめた）。 |
| 入力と制約 | tools/listで道具の一覧を返し、tools/callで道具の名前と引数を受ける。道具はguide（作り方の説明の節を返す。節はworkflow・style・authoring・narrationの4つ）、deck_init（雛形を作る）、deck_check（検査する）、deck_still（各文の終わりの静止画を返す）、deck_voice（依頼の声の参照で、中核がシーンごとにlocal-ttsで声を作り、時間軸を作る）の5つと、声の道具voice_list・voice_plan・voice_speakの3つである。声の道具の契約はdocs/detailed-design-voiceの詳細設計にあり、作成のAIにはlocal-ttsのスキルを読ませない。声の登録は道具にしない。どの道具も40秒までに答える（Codexの道具の呼出しの既定の待ち時間は60秒である）。deck_voiceは作業を中核で続け、40秒で終わらなければ「作成中」を返し、作成のAIに同じ引数で呼び直させる。説明の節は、motion-deckの見た目の決まり・シーンの書き方・原稿とナレーションの文書と、道具向けに書いた作り方を、実行ファイルに組み込む。 |
| 出力 | MCPのtools/callの結果として、文字か画像の内容と、失敗かどうか（isError）を返す。deck_stillは、各文の終わりの静止画を1枚に6枚（2列×3段、各800×450）並べたJPEGにして、1回24枚までを返し、続きはpageで取らせる。命令の出力はrequest_logsに残す。 |
| エラーと終了値 | 出力先のフォルダの外を指すとOUTSIDE_FOLDER、依頼がrunningでないとNOT_RUNNING、鍵が合わないとUNAUTHORIZED、引数が足りないか形が違うか、呼出しの本文が132KiBを超えるとINVALID_ARGUMENT（本文の無い答えにしない）、その動画の声を作成中にほかのdeck_の道具を呼ぶとBUSY、命令が0以外で終わるとSTEP_FAILEDを、local-ttsを使えないとTTS_NOT_READYを、isError=trueの内容で返す。中核の答えがJSONでなければ、MCPのサーバーがSTEP_FAILEDの内容に変える（根拠「detailed-design/research.md の186〜194行目」）。 |
| 最大サイズ | 中核の受け口が受ける呼出しの本文は132KiBまでとする。voice_planのssmlを64KiBまで通すため、引数の文字列がJSONで書き換わる分（"・\・改行・タブは2バイトになる）としてssmlの上限の2倍に、包み（依頼のID・道具の名前・キー）の分の4KiBを足した。道具ごとの引数の大きさ（ssmlの64KiBなど）は、中核の道具の検査が引数そのもののバイト数で数える。作成のAIがJSONにしたときssmlが2倍以内に収まる送り方である前提で、それを超える送り方（XMLで使えない制御文字を\u00XXにする、非ASCIIを\uに書き換えるなど）では、ssmlが64KiB以下でも本文の上限で断られることがある。道具のサーバーは、作成のAIから受けた引数を、<・>・&を書き換えずにそのまま包んで中核に送る（人が決めた、2026-12-07、PR #186）。返す文字は1回64KiBまで、画像は1枚2MiBまで、deck_stillは1回24枚（画像4枚）までとする（追加の提案）。 |
| 検査順 | 鍵、依頼がrunningか、道具の名前、引数の形、フォルダが出力先の中か（シンボリックリンクを解いた実体）、その動画で声を作成中でないか（deck_voice以外）、の順とする。 |
| 再送・重複 | guide・deck_check・deck_stillは何度呼んでも同じ結果になる。deck_initは既にあれば作らずに知らせる。deck_voiceは、作成中なら同じ作業を待ち、終わった結果を一度返す。返した後に呼ぶと、原稿が変わったシーンだけ作り直す。変わったかは、narration/scenes/<シーンのID>.jsonのmotion.hashで見分ける（詳細設計（声）の判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」）。 |
| 切断後の扱い | 接続の部品が終わると道具のサーバーも終わる。道具のサーバーとの接続が切れても、中核で続けている合成は終わるまで続けて結果を捨てる。依頼の取り消し（「作成のAIに取り消しを送る」）のときは止める。 |
| 共通の状態 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 担当する責務 | [PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 要求の項目 | 項目パス: tool<br>型: string<br>必須: true<br>NULL可否: false<br>制約: guide・deck_init・deck_check・deck_still・deck_voice・voice_list・voice_plan・voice_speakのどれか。<br>項目パス: arguments.section<br>型: string<br>必須: false<br>NULL可否: false<br>制約: guideで必須。workflow・style・authoring・narrationのどれか。<br>項目パス: arguments.deck<br>型: string<br>必須: false<br>NULL可否: false<br>制約: deck_で始まる道具で必須。出力先のフォルダからの相対パス。空文字は出力先のフォルダそのもの。<br>項目パス: arguments.title<br>型: string<br>必須: false<br>NULL可否: false<br>制約: deck_initで必須。100文字まで。<br>項目パス: arguments.scenes<br>型: string<br>必須: false<br>NULL可否: false<br>制約: deck_stillで任意。カンマ区切りのシーンのID。<br>項目パス: arguments.page<br>型: integer<br>必須: false<br>NULL可否: false<br>制約: deck_stillで任意。1以上。既定は1。<br>項目パス: arguments.ssml<br>型: string<br>必須: false<br>NULL可否: false<br>制約: voice_planで必須。64KiBまで。<br>項目パス: arguments.text<br>型: string<br>必須: false<br>NULL可否: false<br>制約: voice_speakで必須。1〜300文字。<br>項目パス: arguments.out<br>型: string<br>必須: false<br>NULL可否: false<br>制約: voice_speakで必須。出力先のフォルダからの相対パス。.wavで終える。 |
| 要求の欠落と未知項目 | 未知の道具と、必須の引数の欠落・型違いはINVALID_ARGUMENTで返す。引数の未知のキーは無視する。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 道具が終わった。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: textかimageの内容の配列。<br>名前: tool_error<br>意味と条件: 検査に通らなかったか命令が失敗した。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: OUTSIDE_FOLDER・NOT_RUNNING・UNAUTHORIZED・INVALID_ARGUMENT・BUSY・STEP_FAILED・TTS_NOT_READYのどれか。<br>項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由と、命令の出力の末尾。<br>名前: voice_running<br>意味と条件: deck_voiceかvoice_speakの作業が40秒で終わらず、中核で続いている。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 経過の秒数と、同じ引数で呼び直すことを書いたtextの内容1つ。isErrorはfalse。 |
| 応答と状態の対応 | 状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: ok<br>次状態: running<br>遷移: 非該当<br>理由: 依頼の完了はセッションの答えと出力の確認で決める（「作成のAIのセッションで指示文を送る」）。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: tool_error<br>次状態: running<br>遷移: 非該当<br>理由: 作成のAIが直して呼び直せるため、依頼の状態は変えない。<br>状態定義: [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>現在状態: running<br>応答名: voice_running<br>次状態: running<br>遷移: 非該当<br>理由: 声の作成は道具の作業で、依頼の状態は変えない。 |
| 許可状態と権利と副作用 | runningの依頼の出力先のフォルダだけを扱う。cancelingとほかの状態ではNOT_RUNNINGを返す。作業の命令は「motion-deck・local-ttsの命令を実行する」と同じ実行の仕組みで、同梱して展開したmotion-deckとlocal-ttsを使う（判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」）。 |

#### 作成のAIにアプリの道具を提供する

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 作成のAI（接続の部品が起動したアプリの道具のサーバー）
  participant B as PCの中核：外の命令とのつなぎ
  A->>B: tools/listで道具の一覧を返し、tools/callで道具の名前と引数を受ける。道具はguide（作り方の説明の節を返す。節はworkflow・style・authoring・narr…
  alt ok 道具が終わった。
    B-->>A: ok
  else tool_error 検査に通らなかったか命令が失敗した。
    B-->>A: tool_error
  else voice_running deck_voiceかvoice_speakの作業が40秒で終わらず、中核で続いている。
    B-->>A: voice_running
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF041"></a>
### 住所と経路で静的ファイルと窓口に振り分ける

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | スマホアプリ・公開ページ・PCアプリ（HTTPの送り手かブラウザー） |
| 呼出し先 | 取り次ぎ役（Worker） |
| 通信経路 | HTTPS。Workerのroutesに公開の住所を1つだけcustom_domainで割り当てる。窓口の経路（/api/・/pc/・/pub/）だけをWorkerに通し、ほかは静的ファイルとしてCloudflareが返す（表relay_wrangler_config）。 |
| 入力と制約 | 住所（Host）、経路、方法を受ける。Workerが受けるのは窓口の経路（/api/・/pc/・/pub/）だけで、/api/（スマホアプリ）・/pc/（PC）・/pub/（公開ページ）を、それぞれの窓口（「取り次ぎ役との常時の接続（PC）」〜「知らせの受け取りを登録する」と公開の設計の窓口）に渡す。公開の住所でない住所の要求はWorkerに届かない（custom_domainは完全に一致した住所だけを受け、workers_devとpreview_urlsはfalseにする）ので、Workerは住所を確かめない。ほかの経路は、Cloudflareが公開ページの静的ファイルをWorkerを通さずに返し、ファイルが無ければindex.htmlを返す（not_found_handling=single-page-application。学習者が決めた。静的ファイルの要求は無料で、Workerの1日の枠を使わない）。 |
| 出力 | 静的ファイルの見出しは公開ページのpublic/_headersで付ける：Strict-Transport-Security: max-age=31536000、X-Content-Type-Options: nosniff、Referrer-Policy: strict-origin-when-cross-origin（YouTubeの埋め込みはRefererが無いと再生できないため）、X-Robots-Tag: noindex, nofollow、Content-Security-Policy（default-src 'self'; script-src 'self' https://www.youtube.com; frame-src https://www.youtube.com; img-src 'self' https://i.ytimg.com data:; connect-src 'self'; style-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'）。Cache-Controlは付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せる（経路の配列では無いファイルにもindex.htmlが返るため、長く覚える指定を付けない）。窓口の答えにはWorkerが同じ見出しとCache-Control: no-storeを付ける。 |
| エラーと終了値 | Workerに届いた経路が窓口の表に無いときは404とNOT_FOUNDのJSONを返す。静的ファイルが無い経路には、HTMLの要求でなくてもindex.htmlを200で返す（run_worker_firstが経路の配列のため、not_found_handlingがどの要求にも働く）。窓口の経路に許されない方法は405とMETHOD_NOT_ALLOWEDを返す。 |
| 最大サイズ | 静的ファイルは1つ25MiBまで（Workersの静的ファイルの上限）。窓口の上限は各窓口に従う。 |
| 検査順 | 経路の始まり、方法、の順とする。住所はcustom_domainが確かめる。 |
| 再送・重複 | 静的ファイルの取得は何度でも同じ結果になる。 |
| 切断後の扱い | 非該当。答えの途中で切れたら、ブラウザーが取り直す。 |
| 共通の状態 | なし |
| 担当する責務 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 要求の項目 | 項目パス: host<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 公開の住所。ほかはWorkerに届かない（custom_domainは完全に一致した住所だけを受ける）。workers_devとpreview_urlsはfalseにする。Workerは住所を確かめない。<br>項目パス: path<br>型: string<br>必須: true<br>NULL可否: false<br>制約: /で始まる経路。<br>項目パス: method<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 静的ファイルはGETとHEAD。窓口は各窓口に従う。 |
| 要求の欠落と未知項目 | 本文は振り分けに使わない。未知の経路は静的ファイルとして探し、無ければ上の規則に従う。 |
| 応答の種類と項目 | 名前: asset<br>意味と条件: 静的ファイルを返した。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 200か304。<br>項目パス: cache_control<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 上の種類ごとの値。<br>名前: app_shell<br>意味と条件: ファイルが無い経路の要求にindex.htmlを返した（HTMLの要求に限らない）。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 200。<br>名前: api<br>意味と条件: 窓口に渡した。答えは窓口が決める。<br>項目: なし<br>名前: not_found<br>意味と条件: 経路が窓口の表に無い。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 404。<br>項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_FOUND固定。<br>名前: method_not_allowed<br>意味と条件: 窓口の経路に許されない方法である。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 405。<br>項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: METHOD_NOT_ALLOWED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 振り分けは状態を持たず、状態は渡した先の窓口が扱うため、状態の変化は無い。 |

#### 住所と経路で静的ファイルと窓口に振り分ける

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as スマホアプリ・公開ページ・PCアプリ（HTTPの送り手かブラウザー）
  participant B as 取り次ぎ役（Worker）
  A->>B: 住所（Host）、経路、方法を受ける。Workerが受けるのは窓口の経路（/api/・/pc/・/pub/）だけで、/api/（スマホアプリ）・/pc/（PC）・/pub/（公開ページ）を、そ…
  alt asset 静的ファイルを返した。
    B-->>A: asset
  else app_shell ファイルが無い経路の要求にindex.htmlを返した（HTMLの要求に限らない）。
    B-->>A: app_shell
  else api 窓口に渡した。答えは窓口が決める。
    B-->>A: api
  else not_found 経路が窓口の表に無い。
    B-->>A: not_found
  else method_not_allowed 窓口の経路に許されない方法である。
    B-->>A: method_not_allowed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF042"></a>
### 取り次ぎ役と画面を配備する（配備の命令）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 学習者（ターミナル） |
| 呼出し先 | PCアプリの実行ファイル |
| 通信経路 | 命令の行。<アプリの実行ファイル> deploy --public-host 公開の住所 [--rekey] [--dry-run]。中で、版を固定して取り込んだwranglerを呼ぶ（表app_data_folder）。PCアプリの実行ファイルの命令とし、relay/ には置かない（人が決めた（2026-12-09、#69 の質問で答えた））。ログインは wrangler whoami --json で確かめ、0以外で終わって {"loggedIn":false} を出したときだけ WRANGLER_LOGIN にする（通信の失敗や鍵が通らないときも終了値1になるため。ほかは DEPLOY_FAILED。「ログインしていなければ」の条件に合わせた）。ログインの鍵の期限が切れて新しくできないときと、新しくする先に届かないときは、wrangler が「Not logged in.」で始まる文を出すが、今のまま DEPLOY_FAILED にする（人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。DEPLOY_FAILED では、wrangler の出力から色の符号を外し、[ERROR] の行（無ければログのファイルの場所の行を除いた最後の行）を理由として出す（PR #241 の2回目の見直しの指摘で直した）。住所のゾーンは wrangler auth token --json の鍵で Cloudflare の API の GET /zones?name= を、公開の住所とその上の住所（トップレベルドメインだけは除く）について引いて確かめる。配備は WRANGLER_OUTPUT_FILE_PATH に書かれた deploy の行から版のIDを読む（人が決めた（2026-12-09、PR #241 の質問で答えた））。Cloudflare の API の転送は追わない（鍵を転送先へ送らないため）。Ctrl-C と SIGTERM では wrangler を止め、秘密の値の一時のファイルを消してから終わり、次の配備の前にも残ったものを消す（PR #241 の見直しの指摘で直した）。止めたときは DEPLOY_FAILED で終わり、止めた時点によっては Cloudflare が新しい版になっていることがあると示す（PR #241 の2回目の見直しの指摘で直した）。 |
| 入力と制約 | 公開の住所と、PCの鍵を作り直すかと、上げずに確かめるだけかを受ける。wranglerのログイン（wrangler login）は学習者が先に済ませる。 |
| 出力 | 配備した版のID、スマホアプリと公開ページの住所、pc_idを表示し、終了値0で終わる。失敗は理由を表示し、0以外で終わる。運用の設計書の「配備の命令（初めてと鍵の作り直し）」に合わせ、入れた秘密の値の名前（値は出さない）も表示する。--dry-runのときは版のIDが無いので、上げずに確かめたことと住所・pc_id・秘密の値の名前を表示する（人が決めた（2026-12-09、PR #241 の質問で答えた））。初めての配備の dry-run の pc_id は保管に書かず本番では新しく作るので、仮の値と分かるように添える（PR #241 の見直しの指摘で直した）。配備の後に relay と同じ relay_next を消せなかったときは、配備は成功として終了値0で終わり、「relay_next を消せませんでした。次の配備は秘密の値を送り直します」と注意を表示する（人が決めた（2026-12-09、PR #241 の質問で答えた））。 |
| エラーと終了値 | wranglerにログインしていなければWRANGLER_LOGIN（終了値2）、住所のゾーンがアカウントに無ければDOMAIN_NOT_FOUND（終了値3。配備の前に確かめ、何も変えない。人が決めた（2026-12-09、#69 の質問で答えた））。住所のゾーンを調べられないとき（Cloudflare の API に届かない・権限が無い）と、node が PATH に無いときは DEPLOY_FAILED（終了値4）にし、DOMAIN_NOT_FOUND にしない（人が決めた（2026-12-09、PR #241 の質問で答えた））、配備が失敗すればDEPLOY_FAILED（終了値4）、配備の前に資格情報の保管を読み書きできなければKEYRING_FAILED（終了値5）を表示する。配備の後に relay_next を消せないときは KEYRING_FAILED にせず、成功のまま注意を表示する（出力の行。人が決めた（2026-12-09、PR #241 の質問で答えた））。 |
| 最大サイズ | 非該当。 |
| 検査順 | 住所の形、wranglerのログイン（wrangler whoami）、住所のゾーンがアカウントにあるか、の順とする。 |
| 再送・重複 | もう一度実行すると同じ内容で配備し直す。pc_idは資格情報の保管と秘密の値にあるものを使い続け、--rekeyのときだけPCの鍵を作り直す。秘密の値（PC_IDとPC_KEY_SHA256）は、relayが同じ住所でrelay_nextが無いときだけ送らず、そのときはrelay_nextも書かない（書くと次の配備が送り直すことになり、運用の設計書の「2回目からは空」にならないため）。relay_nextがあれば（同じ住所ならそれを使い続けて）送り直す。前の配備が秘密の値を上げたか分からず、Workerは1つなので別の住所のrelay_nextの値を持つことがあるため（運用の設計書の「2回目からは空」と本体の処理の流れの4に合わせた。PR #241 の見直しで直した）。配備が成功し、今回の資格情報がrelayと同じ（住所・pc_id・PCの鍵が同じ）なら、配備の命令がrelay_nextを消す（前の別の住所への配備の失敗で残ったrelay_nextが、毎回の送り直しを起こさないため。配備の前には消さない。人が決めた（2026-12-09、PR #241 の2回目の見直しの質問で答えた））。 |
| 切断後の扱い | 途中で止まったときは回復「配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…」に従う。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 要求の項目 | 項目パス: public_host<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 小文字の英数字・ハイフン・ドットの住所。Cloudflareのアカウントにあるゾーンの中で、まだ使っていないもの。公開ページ・PC・スマホアプリの窓口をこの1つで受ける。<br>項目パス: rekey<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: 既定はfalse。trueならPCの鍵を作り直す。<br>項目パス: dry_run<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: 既定はfalse。trueならwrangler deploy --dry-runで試し、資格情報の保管を書かない。 |
| 要求の欠落と未知項目 | 未知の引数は使い方を表示して終了値1で終わる。public_hostが無いか形が違うときも同じく終了値1で終わる。 |
| 応答の種類と項目 | 名前: deployed<br>意味と条件: 配備した。資格情報の保管には新しい値がrelay_nextとして残り、PCアプリが次につないだときにrelayへ移す。<br>項目: 項目パス: version_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: Workersの版のID。<br>項目パス: public_url<br>型: string<br>必須: true<br>NULL可否: false<br>制約: https://公開の住所。<br>項目パス: pc_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: UUID。<br>名前: wrangler_login<br>意味と条件: wranglerにログインしていない。何も変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: WRANGLER_LOGIN固定。<br>名前: domain_not_found<br>意味と条件: ドメインがアカウントに無い。何も変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: DOMAIN_NOT_FOUND固定。<br>名前: deploy_failed<br>意味と条件: 配備が失敗した。Cloudflareの版は前のままで、資格情報の保管にはrelay_nextだけが残る。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: DEPLOY_FAILED固定。<br>項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: wranglerの出力の最後の20行。<br>名前: keyring_failed<br>意味と条件: 配備の前に資格情報の保管を読めないか、relay_nextを書けなかった。Cloudflareは変えていない。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: KEYRING_FAILED固定。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 配備は記録の状態を持たない。PCとの接続の状態は、接続が切れたときに「取り次ぎ役との常時の接続（PC）」と回復「PCアプリと取り次ぎ役の接続が切れた」が変える。--rekeyの後に古い鍵でつながったままの接続は、配備では切れないので、取り次ぎ役が30秒ごとのalarmで1008で閉じる（「取り次ぎ役との常時の接続（PC）」のエラーと終了値。本物のCloudflareで、配備の後も古い鍵の接続が切れなかった。issue #67 のコメント）。 |

#### 取り次ぎ役と画面を配備する（配備の命令）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 学習者（ターミナル）
  participant B as PCアプリの実行ファイル
  A->>B: 公開の住所と、PCの鍵を作り直すかと、上げずに確かめるだけかを受ける。wranglerのログイン（wrangler login）は学習者が先に済ませる。
  alt deployed 配備した。資格情報の保管には新しい値がrelay_nextとして残り、PCアプリが次につないだときにrelayへ移す。
    B-->>A: deployed
  else wrangler_login wranglerにログインしていない。何も変えていない。
    B-->>A: wrangler_login
  else domain_not_found ドメインがアカウントに無い。何も変えていない。
    B-->>A: domain_not_found
  else deploy_failed 配備が失敗した。Cloudflareの版は前のままで、資格情報の保管にはrelay_nextだけが残る。
    B-->>A: deploy_failed
  else keyring_failed 配備の前に資格情報の保管を読めないか、relay_nextを書けなかった。Cloudflareは変えていない。
    B-->>A: keyring_failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。
