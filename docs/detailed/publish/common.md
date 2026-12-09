<!-- generated-by: write-detailed-design-document; body-sha256: 92ebe1b6d22cb190995b5f391a4d750a177fb896fd39f73a823e9a399820053c -->
# 共通仕様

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
- **PNG**: 画像のファイルの形式。
- **HTTPS**: 暗号化したHTTP。
- **IP**: 通信の相手を示す番号（IPアドレス）。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

責務、用語、状態、時間条件を先に定義し、機能ごとの判断を揃える。

## 用語と時刻

保存する日時はUTCのミリ秒の整数とし、PCの記録は中核の時計、取り次ぎ役の記録（合言葉を止める期限）は取り次ぎ役の時計で取る。期限は「今が期限より前なら有効、期限と等しいか後なら期限切れ」とする。合言葉を止める15分は900000ミリ秒である。YouTubeの1日の上限は太平洋時間の0時に戻る。

- **作成の依頼**: 作成キューに入る1件の仕事である。種類は元の動画の作成、派生の作成、書き出し、YouTubeに上げる、YouTubeの設定を変える、指示での手直し、画面での手直しの反映の7つである。表のrequestsの1行に当たる。
- **処理役**: 作成キューから依頼を取り出して実行する、PCアプリの中核の中の1つだけの実行の流れである。
- **実行枠**: 処理役が同時に1本しか実行しないことを守るための記録である。表queue_controlの1行の列running_request_idで表し、空のときだけ次の依頼を取り出せる。
- **作成のAIが要る依頼**: 元の動画の作成、派生の作成、指示での手直しの3種類である。依頼のagentで選んだClaude CodeかCodexで進む。ほかの4種類はmotion-deck・local-tts・YouTubeの命令だけで進む。
- **内容の版**: 動画のフォルダの中身を直すたびに1増える整数である（videos.content_revision）。YouTubeに上げた版と比べて、上げ直しが要るかを決める。
- **削除のまとまり**: 1回の削除の操作で一緒に印を付けた動画の集まりである（videos.delete_group_id）。元に戻すときはこの単位で戻す。
- **公開の処理**: 公開・反映・公開をやめるの1回分の処理である。publications.run_idで識別し、その処理で作った依頼はrequests.publish_run_idで結び付ける。
- **取り次ぎ役**: CloudflareのWorkersとDurable Objectsで動く、スマホとPCの間で操作と知らせを渡す部分である。動画を作らない。
- **スマホの鍵**: つなぎ込みのときに1台のスマホへ1度だけ渡す256ビットの乱数の文字列である。取り次ぎ役とPCはSHA-256のハッシュだけを持つ。
- **時刻**: 保存する日時はUTCの1970年からのミリ秒の整数である。動画の中の位置（切り出し点、長さ、再生した範囲）は動画の始まりからのミリ秒の整数である。
- **画面の表示名**: 状態の英字の名前は台帳の中だけで使い、画面には次の名前で出す。waiting=待ち、running=作成中、canceling=取り消し中、done=完了、failed=失敗、canceled=取り消し済み、making=作成中（帯は灰色の点線）、ready=完了、deleted=削除済み、unlisted=限定公開、private=非公開、draft=下書き、saved=保存済み。
- **文字数の上限**: 入力の文字数の上限で、学習者が決めた。題（プロジェクトの名前・動画の題・用語・テンプレートの名前）100文字、説明（プロジェクトとテンプレートの説明）1000文字、指示文（解説する内容・指示文・手直しの指示・テンプレートの本文）4000文字とする。前後の空白を除いた文字数をUnicodeのコードポイントで数える。
- **作成のAI**: 動画の作成と指示での手直しを行うAIである。Claude CodeとCodexの2つで、依頼ごとにrequests.agent（claude_codeかcodex）で選ぶ。画面ではそれぞれの名前を示す。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **MP4**: 動画のファイルの形式。
- **JPEG**: 画像のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **HTTPS**: 暗号化したHTTP。
- **IP**: 通信の相手を示す番号（IPアドレス）。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

## 責務

<a id="M001"></a>
### PCの画面

| 項目 | 内容 |
| --- | --- |
| 責務 | WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。 |
| 依存先 | [PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |

#### PCの画面

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの画面"]
  n1["責務: WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない…"]
  n2["依存先: 「PCの中核：管理」 プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 /…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M002"></a>
### PCの中核：管理

| 項目 | 内容 |
| --- | --- |
| 責務 | プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 |
| 依存先 | [PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。 |

#### PCの中核：管理

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：管理"]
  n1["責務: プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。"]
  n2["依存先: 「PCの中核：作成キューと処理役」 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 / 「PCの中核：外の命令…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M003"></a>
### PCの中核：作成キューと処理役

| 項目 | 内容 |
| --- | --- |
| 責務 | 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。 |
| 依存先 | [PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。 |

#### PCの中核：作成キューと処理役

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：作成キューと処理役"]
  n1["責務: 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。"]
  n2["依存先: 「PCの中核：外の命令とのつなぎ」 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、moti…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M004"></a>
### PCの中核：外の命令とのつなぎ

| 項目 | 内容 |
| --- | --- |
| 責務 | 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。 |
| 依存先 | [アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。 |

#### PCの中核：外の命令とのつなぎ

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：外の命令とのつなぎ"]
  n1["責務: 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命…"]
  n2["依存先: 「アプリの記録」 SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M005"></a>
### PCの中核：取り次ぎ役とのつなぎ

| 項目 | 内容 |
| --- | --- |
| 責務 | 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。 |
| 依存先 | [PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |

#### PCの中核：取り次ぎ役とのつなぎ

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：取り次ぎ役とのつなぎ"]
  n1["責務: 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。"]
  n2["依存先: 「PCの中核：管理」 プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。 /…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M006"></a>
### アプリの記録

| 項目 | 内容 |
| --- | --- |
| 責務 | SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。 |
| 依存先 | なし |

#### アプリの記録

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["アプリの記録"]
  n1["責務: SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。"]
  n2["依存先: なし"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M007"></a>
### 取り次ぎ役

| 項目 | 内容 |
| --- | --- |
| 責務 | Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |
| 依存先 | なし |

#### 取り次ぎ役

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["取り次ぎ役"]
  n1["責務: Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報…"]
  n2["依存先: なし"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M008"></a>
### スマホアプリと公開ページ

| 項目 | 内容 |
| --- | --- |
| 責務 | スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（本体の変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
| 依存先 | [取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。 |

#### スマホアプリと公開ページ

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリと公開ページ"]
  n1["責務: スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じ…"]
  n2["依存先: 「取り次ぎ役」 Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（F…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 状態

<a id="ST001"></a>
### 作成の依頼の状態

| 項目 | 内容 |
| --- | --- |
| 対象 | 作成の依頼の状態（requests.state）。アプリの記録に保存する業務状態である。（本体の詳細設計の写し。本体が正） |
| 状態と意味 | 名前: waiting<br>意味: 待ち。作成キューで順番を待っている<br>名前: running<br>意味: 作成中。実行枠を持ち、処理役が実行している<br>名前: canceling<br>意味: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている<br>名前: done<br>意味: 完了。結果を保存した<br>名前: failed<br>意味: 失敗。ログを見て、もう一度試すか取り消せる<br>名前: canceled<br>意味: 取り消し済み。キューから外れ、元に戻せない |

#### 作成の依頼の状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "waiting" as s0
  state "running" as s1
  state "canceling" as s2
  state "done" as s3
  state "failed" as s4
  state "canceled" as s5
  s1 --> s3: 実行が終わる
  s1 --> s4: 作成できなかった、接続が切れた、許可しない操作を…
  s2 --> s5: 実行が止まった（再起動で取り消し中が残っていた場…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> running → done / 実行が終わる / 全ての段階が成功し、結果を保存できる。

> running → failed / 作成できなかった、接続が切れた、許可しない操作を求められた、または再起動で作成中が残っていた / 取り消し中でない。

> canceling → canceled / 実行が止まった（再起動で取り消し中が残っていた場合を含む） / 部品・命令・送信が止まったか、止めた。

<a id="ST004"></a>
### YouTubeに上げた動画1本の公開の設定

| 項目 | 内容 |
| --- | --- |
| 対象 | YouTubeに上げた動画1本の公開の設定（youtube_uploads.privacy）。上げていない動画は行を持たない。 |
| 状態と意味 | 名前: unlisted<br>意味: 限定公開。リンクを知っている人が見られる<br>名前: private<br>意味: 非公開。持ち主のほかは見られない |

#### YouTubeに上げた動画1本の公開の設定

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unlisted" as s0
  state "private" as s1
  s0 --> s1: 非公開にする
  s1 --> s0: 限定公開に戻す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> unlisted → private / 非公開にする / 「YouTubeの設定を変える」が成功した。

> private → unlisted / 限定公開に戻す / 「YouTubeの設定を変える」が成功した。

<a id="ST005"></a>
### プロジェクトの公開の状態

| 項目 | 内容 |
| --- | --- |
| 対象 | プロジェクトの公開の状態（publications.state）。 |
| 状態と意味 | 名前: unpublished<br>意味: 公開していない<br>名前: preparing<br>意味: 公開の準備中。動画をYouTubeに上げている<br>名前: published<br>意味: 公開中。公開ページで見られる<br>名前: updating<br>意味: 反映中。追加と変更を上げ、公開の情報を置き直している<br>名前: stopping<br>意味: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 行ごと消える出口 | 本体の「プロジェクトを削除する」で削除中にした（projects.deleting_at）stoppingは、unpublishedに進めずに、このrun_idの非公開にする依頼が全てdoneで公開の情報を消せ、プロジェクトに待ち・作成中・取り消し中の依頼が無ければ、プロジェクトの行ごと消える（公開の行も参照の制約で一緒に消える）。非公開にし終えてから行を消すことは人が決めた（2026-12-09、#259 の質問で答えた）。stoppingから行ごと消すこと、公開の処理役が消すこと、進行中の依頼を待つことは人が決めた（2026-12-10、PR #264 の質問で答えた）。 |

#### プロジェクトの公開の状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unpublished" as s0
  state "preparing" as s1
  state "published" as s2
  state "updating" as s3
  state "stopping" as s4
  s0 --> s1: 公開する
  s1 --> s2: 公開の情報を置けた
  s2 --> s3: 反映する
  s3 --> s2: 公開の情報を置けた
  s2 --> s4: 公開をやめる
  s1 --> s4: 公開をやめる
  s3 --> s4: 公開をやめる
  s4 --> s0: 公開をやめ終えた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> unpublished → preparing / 公開する / 「公開する・反映する」の検査を通った。

> preparing → published / 公開の情報を置けた / run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。

> published → updating / 反映する / 「公開する・反映する」の検査を通った。

> updating → published / 公開の情報を置けた / run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。

> published → stopping / 公開をやめる / 学習者が確認した。

> preparing → stopping / 公開をやめる / 学習者が確認した。

> updating → stopping / 公開をやめる / 学習者が確認した。

> stopping → unpublished / 公開をやめ終えた / 「公開の情報を置く・消す」のDELETEが成功し、このrun_idの非公開にする依頼が全てdone。非公開にする依頼は、YouTubeで動画が見つからない（NOT_FOUND）ときもdoneとする（隠す動画が無い）。

## 判断

<a id="D004"></a>
### 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開で自動で上げる。公開をやめたときと公開の範囲から外れたときは非公開にし、もう一度公開すると上げ直さずに限定公開へ戻す。削除から30日が過ぎても消さず非公開のまま残す。アップロードは学習者が実際に試して問題がなかった。 公式の資料では、videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位であり、未審査のプロジェクトからの動画はもう非公開に固定されない。 YouTubeの題は動画の題、説明文はプロジェクトの名前と公開ページの住所とし、子ども向けではないと申告する。公開中のプロジェクトでの題の変更・削除・付け替え・手直しは、次の「反映する」まで公開ページとYouTubeに出さない。公開・反映の途中の依頼が失敗または取り消されたときは、全てがdoneになるまで公開ページを更新しない。公開ページのトップには、誰でも見られる（link）プロジェクトだけを載せる（学習者が決めた）。 |
| 根拠 | [requirement/requirement-document.md の1283行目](evidence.md#S026) — > アップロード=PCアプリが自動で行う、埋め込む画面=公開ページ(PC)・公開ページ(スマホ)・PCアプリ・スマホアプリ、YouTubeでの公開の設定=限定公開、アップロードの時期=公開・反映のとき<br>[requirement/requirement-document.md の1307行目](evidence.md#S027) — > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする<br>[basic-design/basic-design-document.md の834行目](evidence.md#S047) — 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。<br>[detailed-design/research.md の8行目](evidence.md#S050) — - 要約2（YouTube・Cloudflare）：videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位、未審査のプロジェクトからの動画はもう非公開に固定されず、updateにはyoutubeかyoutube.force-sslの範囲が要り、再開できる送信はContent-Range: bytes */大きさの問い合わせで308なら続き・201なら完了・404なら最初からである。埋め込みはRefererで名乗る必要があり、seekToとgetCurrentTimeで操作する。Durable ObjectsはSQLiteの保管なら無料の枠でも使え、休止できるWebSocketの受け取る1通は32MiBまで、WorkersのCPU時間は無料の枠で1回10ミリ秒・有料で既定30秒、Web CryptoはPBKDF2・ECDSA・ECDH・AES-GCM・HKDFに対応し、PagesはX-Robots-Tagを_headersで付けられ、iPhoneのWebプッシュは16.4以上のホーム画面のWebアプリで学習者の操作から許可を求める。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。 |
| 採用判断 | accepted |
| 判断の証拠 | [requirement/requirement-document.md の1283行目](evidence.md#S026) — > アップロード=PCアプリが自動で行う、埋め込む画面=公開ページ(PC)・公開ページ(スマホ)・PCアプリ・スマホアプリ、YouTubeでの公開の設定=限定公開、アップロードの時期=公開・反映のとき<br>[requirement/requirement-document.md の1307行目](evidence.md#S027) — > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…](evidence.md#U025) — 【試作】Googleの許可の更新用の鍵が切れる条件（アプリの公開の状態による期限など）と、学習者のアカウントで再開できる送信と設定の変更が資料のとおり動くか。 / 更新用の鍵の扱いと、「YouTubeに動画を上げる」・「YouTubeの設定を変える」・「YouTubeのアカウントをつなぐ」の手順が確定する。 / 検証: 公式の資料を読み、学習者のアカウントで送信を途中で切って再開する。 |

[requirement/requirement-document.md の1283行目](evidence.md#S026)

> > アップロード=PCアプリが自動で行う、埋め込む画面=公開ページ(PC)・公開ページ(スマホ)・PCアプリ・スマホアプリ、YouTubeでの公開の設定=限定公開、アップロードの時期=公開・反映のとき

出典: [docs/requirement/requirement-document.md 1283行目](../../requirement/requirement-document.md#L1283)

[requirement/requirement-document.md の1307行目](evidence.md#S027)

> > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする

出典: [docs/requirement/requirement-document.md 1307行目](../../requirement/requirement-document.md#L1307)

[basic-design/basic-design-document.md の834行目](evidence.md#S047)

> 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。

出典: [docs/basic-design/basic-design-document.md 834行目](../../basic-design/basic-design-document.md#L834)

[detailed-design/research.md の8行目](evidence.md#S050)

> - 要約2（YouTube・Cloudflare）：videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位、未審査のプロジェクトからの動画はもう非公開に固定されず、updateにはyoutubeかyoutube.force-sslの範囲が要り、再開できる送信はContent-Range: bytes */大きさの問い合わせで308なら続き・201なら完了・404なら最初からである。埋め込みはRefererで名乗る必要があり、seekToとgetCurrentTimeで操作する。Durable ObjectsはSQLiteの保管なら無料の枠でも使え、休止できるWebSocketの受け取る1通は32MiBまで、WorkersのCPU時間は無料の枠で1回10ミリ秒・有料で既定30秒、Web CryptoはPBKDF2・ECDSA・ECDH・AES-GCM・HKDFに対応し、PagesはX-Robots-Tagを_headersで付けられ、iPhoneのWebプッシュは16.4以上のホーム画面のWebアプリで学習者の操作から許可を求める。

出典: [docs/detailed-design/research.md 8行目](../app/research.md#L8)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](../app/research.md#L18)

#### 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…"]
  n1["内容: 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開で自動で上げる。公開をやめたときと公開の範囲から外れたときは非公開にし、もう一度公開すると上げ直さずに限定公開へ戻す…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D012"></a>
### 合言葉はPCアプリが自動で作る

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 合言葉はPCアプリが自動で作る（学習者が決めた）。紛らわしい文字（0・o・1・l・i）を除いた英小文字と数字の31種から12文字を暗号の乱数で選ぶ（約59ビット）。合言葉は、PCアプリがPBKDF2（SHA-256）で塩付きのハッシュにして取り次ぎ役へ送り、取り次ぎ役は同じ計算で照合する。合言葉そのものはPCにも取り次ぎ役にも保存しない。反復回数は100,000回とする。WorkersのWeb CryptoはPBKDF2の反復を100,000回までしか受けず、100,000回の照合のCPU時間は本物のCloudflareで2ミリ秒で、無料の枠（1回10ミリ秒）に収まった（根拠「detailed-design-ops/research.md の23行目」）。取り次ぎ役は100,000回を超える公開の情報を置く時点で断る。 合言葉は5回間違えると15分の間、6けたのコードは5回間違えるとそのコードを無効にする（学習者が決めた）。 |
| 根拠 | [basic-design/basic-design-document.md の696行目](evidence.md#S042) — プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTubeの動画の識別の一覧を持つ。<br>[basic-design/basic-design-document.md の815行目](evidence.md#S046) — 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検索エンジンに載せない印を付けて返し、YouTubeの再生の枠を埋め込んで動画を見せる。<br>[detailed-design/research.md の20行目](evidence.md#S054) — - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。<br>[detailed-design-ops/research.md の23行目](evidence.md#S069) — - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の23行目](evidence.md#S069) — - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[basic-design/basic-design-document.md の696行目](evidence.md#S042)

> プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTubeの動画の識別の一覧を持つ。

出典: [docs/basic-design/basic-design-document.md 696行目](../../basic-design/basic-design-document.md#L696)

[basic-design/basic-design-document.md の815行目](evidence.md#S046)

> 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検索エンジンに載せない印を付けて返し、YouTubeの再生の枠を埋め込んで動画を見せる。

出典: [docs/basic-design/basic-design-document.md 815行目](../../basic-design/basic-design-document.md#L815)

[detailed-design/research.md の20行目](evidence.md#S054)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。

出典: [docs/detailed-design/research.md 20行目](../app/research.md#L20)

[detailed-design-ops/research.md の23行目](evidence.md#S069)

> - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。

出典: [docs/detailed-design-ops/research.md 23行目](../ops/research.md#L23)

#### 合言葉はPCアプリが自動で作る

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["合言葉はPCアプリが自動で作る"]
  n1["内容: 合言葉はPCアプリが自動で作る（学習者が決めた）。紛らわしい文字（0・o・1・l・i）を除いた英小文字と数字の31種から12文字を暗号の乱数で選ぶ（約59ビット）。合言葉は、PCアプリ…"]
  n2["区分: proposed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D013"></a>
### PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、この文書の項目と応答を、次の4つの決まりで実装の形にする。（1）名前：この文書の項目のパスはsnake_caseで、取り次ぎ役との1通とスマホアプリの操作ではこの名前のまま使う。Wailsで画面との間に渡すときは、同じ項目をcamelCaseの名前にする（project_idはprojectId、expected_revisionはexpectedRevision）。PCの中核が取り次ぎ役との1通に載せるときは、snake_caseに戻す。（2）切り方：opの値で操作を分ける境界は、opの値ごとに1つの関数にする（op=createとop=updateなら、作る関数と直す関数の2つ）。opの項目は関数の名前に入るので、引数から除く。（3）エラーのコード：INVALID_INPUTは、不合格の項目（field）ごとに「集約の名前_INVALID_項目の名前」を大文字にしたコードにし、応答のfieldは付けない（プロジェクトのnameならPROJECT_INVALID_NAME）。NOT_FOUNDは「集約の名前_NOT_FOUND」にする（PROJECT_NOT_FOUND）。集約の名前は、その記録の表の名前の単数形とする（projectsならproject）。SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTと、ほかの共通のコードは、そのまま使う。スマホアプリにも同じコードを返す。（4）revisionによる同時の直しの検査は、この文書のとおりに残す。 |
| 根拠 | [detailed-design/research.md の197行目](evidence.md#S075) — - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の197行目](evidence.md#S075) — - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design/research.md の197行目](evidence.md#S075)

> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

出典: [docs/detailed-design/research.md 197行目](../app/research.md#L197)

#### PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…"]
  n1["内容: PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、この文書の項目と応答を、次の4つの決まりで実装の形にする。（1）名前：この文書の項目のパスはsnake_case…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 遷移

<a id="TR002"></a>
### running → done（実行が終わる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | running |
| イベント | 実行が終わる |
| 遷移条件 | 全ての段階が成功し、結果を保存できる。 |
| 次状態 | done |
| 保存の内容と原子性 | 1つのトランザクションで結果、動画の状態、実行枠の解放、finished_atを保存する。 |
| 通知 | queue_changed・map_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。 |
| 確認条件 | [readyの動画2本と作成中の動画1本があるプロジェクトが公開し…](verification.md#C020) — readyの動画2本と作成中の動画1本があるプロジェクトが公開していない。 / 範囲をすべてにして公開する。 / YouTubeに上げる依頼が2件入り、2件がdoneになった後に公開の情報が置かれ、publishedになる。公開ページには2本だけが出る。 |

#### running → done（実行が終わる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "running" as s0
  state "done" as s1
  s0 --> s1: 実行が終わる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> running → done / 実行が終わる / 全ての段階が成功し、結果を保存できる。

<a id="TR003"></a>
### running → failed（作成できなかった、接続が切れた、許可しない操作を…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | running |
| イベント | 作成できなかった、接続が切れた、許可しない操作を求められた、または再起動で作成中が残っていた |
| 遷移条件 | 取り消し中でない。 |
| 次状態 | failed |
| 保存の内容と原子性 | 1つのトランザクションでerror_summary、ログの最後の行、実行枠の解放、finished_atを保存する。 |
| 通知 | queue_changed。スマホから頼んだ依頼は本体の「知らせを送る（PCから取り次ぎ役へ）」。 |
| 確認条件 | なし |

#### running → failed（作成できなかった、接続が切れた、許可しない操作を…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "running" as s0
  state "failed" as s1
  s0 --> s1: 作成できなかった、接続が切れた、許可しない操作を…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> running → failed / 作成できなかった、接続が切れた、許可しない操作を求められた、または再起動で作成中が残っていた / 取り消し中でない。

<a id="TR006"></a>
### canceling → canceled（実行が止まった）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | canceling |
| イベント | 実行が止まった（再起動で取り消し中が残っていた場合を含む） |
| 遷移条件 | 部品・命令・送信が止まったか、止めた。 |
| 次状態 | canceled |
| 保存の内容と原子性 | 1つのトランザクションで状態と実行枠の解放を保存する。続けて作りかけのフォルダを消し、作成中の動画の行を消す。 |
| 通知 | queue_changed・map_changed。 |
| 確認条件 | なし |

#### canceling → canceled（実行が止まった）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "canceling" as s0
  state "canceled" as s1
  s0 --> s1: 実行が止まった（再起動で取り消し中が残っていた場…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> canceling → canceled / 実行が止まった（再起動で取り消し中が残っていた場合を含む） / 部品・命令・送信が止まったか、止めた。

<a id="TR017"></a>
### unlisted → private（非公開にする）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない |
| 現在状態 | unlisted |
| イベント | 非公開にする |
| 遷移条件 | 「YouTubeの設定を変える」が成功した。 |
| 次状態 | private |
| 保存の内容と原子性 | privacyとprivacy_changed_atを保存する。 |
| 通知 | publication_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### unlisted → private（非公開にする）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unlisted" as s0
  state "private" as s1
  s0 --> s1: 非公開にする
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> unlisted → private / 非公開にする / 「YouTubeの設定を変える」が成功した。

<a id="TR018"></a>
### private → unlisted（限定公開に戻す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない |
| 現在状態 | private |
| イベント | 限定公開に戻す |
| 遷移条件 | 「YouTubeの設定を変える」が成功した。 |
| 次状態 | unlisted |
| 保存の内容と原子性 | privacyとprivacy_changed_atを保存する。 |
| 通知 | publication_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### private → unlisted（限定公開に戻す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unlisted" as s0
  state "private" as s1
  s1 --> s0: 限定公開に戻す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> private → unlisted / 限定公開に戻す / 「YouTubeの設定を変える」が成功した。

<a id="TR019"></a>
### unpublished → preparing（公開する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | unpublished |
| イベント | 公開する |
| 遷移条件 | 「公開する・反映する」の検査を通った。 |
| 次状態 | preparing |
| 保存の内容と原子性 | 1つのトランザクションで設定・run_id・状態を保存し、公開の依頼を入れる。 |
| 通知 | publication_changed・queue_changed。 |
| 確認条件 | [readyの動画2本と作成中の動画1本があるプロジェクトが公開し…](verification.md#C020) — readyの動画2本と作成中の動画1本があるプロジェクトが公開していない。 / 範囲をすべてにして公開する。 / YouTubeに上げる依頼が2件入り、2件がdoneになった後に公開の情報が置かれ、publishedになる。公開ページには2本だけが出る。 |

#### unpublished → preparing（公開する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unpublished" as s0
  state "preparing" as s1
  s0 --> s1: 公開する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> unpublished → preparing / 公開する / 「公開する・反映する」の検査を通った。

<a id="TR020"></a>
### preparing → published（公開の情報を置けた）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | preparing |
| イベント | 公開の情報を置けた |
| 遷移条件 | run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 |
| 次状態 | published |
| 保存の内容と原子性 | 1つのトランザクションでpublished_videosを置き換え、状態とmap_revisionを保存する。 |
| 通知 | publication_changed。 |
| 確認条件 | [readyの動画2本と作成中の動画1本があるプロジェクトが公開し…](verification.md#C020) — readyの動画2本と作成中の動画1本があるプロジェクトが公開していない。 / 範囲をすべてにして公開する。 / YouTubeに上げる依頼が2件入り、2件がdoneになった後に公開の情報が置かれ、publishedになる。公開ページには2本だけが出る。 |

#### preparing → published（公開の情報を置けた）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "preparing" as s0
  state "published" as s1
  s0 --> s1: 公開の情報を置けた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> preparing → published / 公開の情報を置けた / run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。

<a id="TR021"></a>
### published → updating（反映する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | published |
| イベント | 反映する |
| 遷移条件 | 「公開する・反映する」の検査を通った。 |
| 次状態 | updating |
| 保存の内容と原子性 | 1つのトランザクションでrun_idと状態を保存し、反映の依頼を入れる。 |
| 通知 | publication_changed・queue_changed。 |
| 確認条件 | [公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外…](verification.md#C021) — 公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外れ、1本を手直しした。 / 反映する。 / 新しい1本と手直しの1本を上げ、公開の情報を置いた後に、外れた1本と手直し前のアップロードを非公開にする。公開ページに外れた1本は出ない。 |

#### published → updating（反映する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "published" as s0
  state "updating" as s1
  s0 --> s1: 反映する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> published → updating / 反映する / 「公開する・反映する」の検査を通った。

<a id="TR022"></a>
### updating → published（公開の情報を置けた）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | updating |
| イベント | 公開の情報を置けた |
| 遷移条件 | run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 |
| 次状態 | published |
| 保存の内容と原子性 | 1つのトランザクションでpublished_videosを置き換え、範囲から外れた動画と前のアップロードを非公開にする依頼を入れる。 |
| 通知 | publication_changed。 |
| 確認条件 | [公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外…](verification.md#C021) — 公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外れ、1本を手直しした。 / 反映する。 / 新しい1本と手直しの1本を上げ、公開の情報を置いた後に、外れた1本と手直し前のアップロードを非公開にする。公開ページに外れた1本は出ない。 |

#### updating → published（公開の情報を置けた）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "published" as s0
  state "updating" as s1
  s1 --> s0: 公開の情報を置けた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> updating → published / 公開の情報を置けた / run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。

<a id="TR023"></a>
### published → stopping（公開をやめる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | published |
| イベント | 公開をやめる |
| 遷移条件 | 学習者が確認した。 |
| 次状態 | stopping |
| 保存の内容と原子性 | 1つのトランザクションで状態とrun_idを保存する。 |
| 通知 | publication_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### published → stopping（公開をやめる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "published" as s0
  state "stopping" as s1
  s0 --> s1: 公開をやめる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> published → stopping / 公開をやめる / 学習者が確認した。

<a id="TR024"></a>
### preparing → stopping（公開をやめる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | preparing |
| イベント | 公開をやめる |
| 遷移条件 | 学習者が確認した。 |
| 次状態 | stopping |
| 保存の内容と原子性 | 1つのトランザクションで前のrun_idの待ちの依頼を取り消し、状態を保存する。 |
| 通知 | publication_changed・queue_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### preparing → stopping（公開をやめる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "preparing" as s0
  state "stopping" as s1
  s0 --> s1: 公開をやめる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> preparing → stopping / 公開をやめる / 学習者が確認した。

<a id="TR025"></a>
### updating → stopping（公開をやめる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | updating |
| イベント | 公開をやめる |
| 遷移条件 | 学習者が確認した。 |
| 次状態 | stopping |
| 保存の内容と原子性 | 1つのトランザクションで前のrun_idの待ちの依頼を取り消し、状態を保存する。 |
| 通知 | publication_changed・queue_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### updating → stopping（公開をやめる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "updating" as s0
  state "stopping" as s1
  s0 --> s1: 公開をやめる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> updating → stopping / 公開をやめる / 学習者が確認した。

<a id="TR026"></a>
### stopping → unpublished（公開をやめ終えた）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている |
| 現在状態 | stopping |
| イベント | 公開をやめ終えた |
| 遷移条件 | 「公開の情報を置く・消す」のDELETEが成功し、このrun_idの非公開にする依頼が全てdone。非公開にする依頼は、YouTubeで動画が見つからない（NOT_FOUND）ときもdoneとする（隠す動画が無い）。 |
| 次状態 | unpublished |
| 保存の内容と原子性 | 1つのトランザクションで状態を保存し、published_videosを消す。 |
| 通知 | publication_changed。 |
| 確認条件 | [公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### stopping → unpublished（公開をやめ終えた）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "unpublished" as s0
  state "stopping" as s1
  s1 --> s0: 公開をやめ終えた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> stopping → unpublished / 公開をやめ終えた / 「公開の情報を置く・消す」のDELETEが成功し、このrun_idの非公開にする依頼が全てdone。非公開にする依頼は、YouTubeで動画が見つからない（NOT_FOUND）ときもdoneとする（隠す動画が無い）。

## 並行制御

<a id="P004"></a>
### publicationsの状態とrun_id、published…

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | publicationsの状態とrun_id、published_videos。 |
| 排他の範囲 | 状態の一致を条件にした更新を使う。公開の処理の各段階は、run_idが今のrun_idと等しいときだけ進める。 |
| 取得順序 | publications、requests、published_videosの順に更新する。 |
| 確保する時点 | 「公開する・反映する」・「公開をやめる」のトランザクションで確保する。 |
| 解放する時点 | 遷移「preparing → published（公開の情報を置けた）」・遷移「updating → published（公開の情報を置けた）」・遷移「stopping → unpublished（公開をやめ終えた）」で次の状態へ進めたときに解放する。 |
| 上限の更新 | 上限は無い。 |
| 時刻と等号 | 時刻は勝敗に使わない。 |
| 競合の勝敗 | 公開の処理が進んでいる間の「公開する・反映する」はSTATE_CONFLICTになる。公開をやめるはrun_idを替えるため、古いrun_idの依頼が後で完了しても次の段階へ進まない。stoppingの間に古いrun_idのアップロードが完了したら、非公開にする依頼を今のrun_idで足す。 |
| 確認条件 | [公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外…](verification.md#C021) — 公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外れ、1本を手直しした。 / 反映する。 / 新しい1本と手直しの1本を上げ、公開の情報を置いた後に、外れた1本と手直し前のアップロードを非公開にする。公開ページに外れた1本は出ない。<br>[公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。 |

#### publicationsの状態とrun_id、published…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["publicationsの状態とrun_id、published…"]
  n1["保護するデータ: publicationsの状態とrun_id、published_videos。"]
  n2["排他の範囲: 状態の一致を条件にした更新を使う。公開の処理の各段階は、run_idが今のrun_idと等しいときだけ進める。"]
  n3["取得順序: publications、requests、published_videosの順に更新する。"]
  n4["確保する時点: 「公開する・反映する」・「公開をやめる」のトランザクションで確保する。"]
  n5["競合の勝敗: 公開の処理が進んでいる間の「公開する・反映する」はSTATE_CONFLICTになる。公開をやめるはrun_idを替えるため、古いrun_idの依頼が後で完了しても次の段階へ進ま…"]
  n6["解放する時点: 遷移「preparing → published（公開の情報を置けた）」・遷移「updating → published（公開の情報を置けた）」・遷移「stopping → u…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
