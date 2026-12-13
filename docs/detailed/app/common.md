<!-- generated-by: write-detailed-design-document; body-sha256: 603d114383f8c1a117da3151a4af9df6a07b6a5d98167616b4225dc64ff84415 -->
# 共通仕様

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
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **URL**: Webの住所。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **ER**: 表と表の関係を表す図（実体関連図）。
- **WAL**: SQLiteの書き込みの方式。先に書き込みの記録を残し、読み書きを同時にできるようにする。
- **CSP**: Content-Security-Policy。ページが読み込める先を制限する見出し。
- **HSTS**: いつもHTTPSで開くようブラウザーに指示する見出し（Strict-Transport-Security）。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

責務、用語、状態、時間条件を先に定義し、機能ごとの判断を揃える。

## 用語と時刻

保存する日時はUTCのミリ秒の整数とし、PCの記録は中核の時計、取り次ぎ役の記録（コードの期限など）は取り次ぎ役の時計で取る。画面の時計は判定に使わない。期限は「今が期限より前なら有効、期限と等しいか後なら期限切れ」とする。削除の30日は2592000000ミリ秒、コードの10分は600000ミリ秒である。動画の中の位置は動画の始まりからのミリ秒の整数で、切り出し点は0以上で長さ未満とする。待ち時間の上限は、スマホの操作の答えが15秒（判断「PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの…」）、作成のAIの取り消しが10秒（「作成のAIに取り消しを送る」）、終了のときの取り消しが5秒（「PCアプリを起動し、終了する」）、取り次ぎ役の生存確認の答えが10秒（「取り次ぎ役との常時の接続（PC）」）、つなぎ込みのコードの答えが10秒（「つなぎ込みのコードを作る」）で、通信の待ち時間の切れを保存の不成立とみなさない。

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
- **作成のAIのモデル**: 作成のAIが動画を作るときに使うAIのモデルである。作成のAIがセッションのconfigOptionsのモデルの項目で示す選択肢から、作成のAIが要る依頼ごとにrequests.modelで選ぶ。NULLは「指定しない」で、作成のAIの既定のモデルで作る。人が決めた（2026-12-07、issue #95）。画面には選択肢の表示名（name）を示し、今の一覧に無ければ値（value）をそのまま示す（人が決めた（2026-12-07、PR #196））。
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
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **URL**: Webの住所。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **ER**: 表と表の関係を表す図（実体関連図）。
- **WAL**: SQLiteの書き込みの方式。先に書き込みの記録を残し、読み書きを同時にできるようにする。
- **CSP**: Content-Security-Policy。ページが読み込める先を制限する見出し。
- **HSTS**: いつもHTTPSで開くようブラウザーに指示する見出し（Strict-Transport-Security）。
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
| 責務 | スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。 |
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
| 対象 | 作成の依頼の状態（requests.state）。アプリの記録に保存する業務状態である。 |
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
  s0 --> s1: 処理役が取り出す
  s1 --> s3: 実行が終わる
  s1 --> s4: 作成できなかった、接続が切れた、許可しない操作を…
  s0 --> s5: 待ちを取り消す
  s1 --> s2: 作成中を取り消す
  s2 --> s5: 実行が止まった（再起動で取り消し中が残っていた場…
  s4 --> s0: もう一度試す
  s4 --> s5: 失敗をやめる
  s1 --> s0: 作成のAIが利用の上限に当たった
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> waiting → running / 処理役が取り出す / キューがactive、実行枠が空、依頼がqueue_positionの最小（作成のAIが要る依頼は、その依頼のagentのAIとつながっているとき）。

> running → done / 実行が終わる / 全ての段階が成功し、結果を保存できる。

> running → failed / 作成できなかった、接続が切れた、許可しない操作を求められた、または再起動で作成中が残っていた / 取り消し中でない。

> waiting → canceled / 待ちを取り消す / 状態がwaiting。

> running → canceling / 作成中を取り消す / 学習者が確認した。

> canceling → canceled / 実行が止まった（再起動で取り消し中が残っていた場合を含む） / 部品・命令・送信が止まったか、止めた。

> failed → waiting / もう一度試す / 状態がfailed。

> failed → canceled / 失敗をやめる / 状態がfailed。

> running → waiting / 作成のAIが利用の上限に当たった / 取り消し中でない。「作成のAIのセッションで指示文を送る」の答えがusage_limited。

<a id="ST002"></a>
### 作成キューの運転の状態

| 項目 | 内容 |
| --- | --- |
| 対象 | 作成キューの運転の状態（queue_control.run_state）。 |
| 状態と意味 | 名前: active<br>意味: 動いている。実行枠が空けば次の依頼を取り出す<br>名前: stopping<br>意味: 止める予約。作成中の1本が終わったら止まる<br>名前: stopped<br>意味: 止まっている。依頼を取り出さない |

#### 作成キューの運転の状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "stopping" as s1
  state "stopped" as s2
  s0 --> s1: キューを止める
  s0 --> s2: キューを止める
  s1 --> s2: 作成中の1本が終わる
  s1 --> s0: 再開する
  s2 --> s0: 再開する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → stopping / キューを止める / 実行枠に依頼がある。

> active → stopped / キューを止める / 実行枠が空である。

> stopping → stopped / 作成中の1本が終わる / 遷移「running → done（実行が終わる）」・遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」・遷移「canceling → canceled（実行が止まった）」のどれかで実行枠が空いた。

> stopping → active / 再開する / 止まる前である。

> stopped → active / 再開する / なし。

<a id="ST003"></a>
### 動画の状態

| 項目 | 内容 |
| --- | --- |
| 対象 | 動画の状態（videos.state）。 |
| 状態と意味 | 名前: making<br>意味: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す<br>名前: ready<br>意味: 完了。再生・切り出し・書き出し・公開ができる<br>名前: deleted<br>意味: 削除済み。30日の間はマップから隠して残す |

#### 動画の状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "making" as s0
  state "ready" as s1
  state "deleted" as s2
  s0 --> s1: 作成の依頼が完了する
  s1 --> s2: 削除する
  s2 --> s1: 元に戻す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> making → ready / 作成の依頼が完了する / 出力先のフォルダに動画がそろい、長さを読めた。

> ready → deleted / 削除する / 「動画を削除する」のconfirm=true。

> deleted → ready / 元に戻す / 今がdeleted_at+2592000000より前で、最上位の親が削除されていない。

<a id="ST006"></a>
### つなぎ込みのコードの状態

| 項目 | 内容 |
| --- | --- |
| 対象 | つなぎ込みのコードの状態（取り次ぎ役のrelay_pairing_codes.state）。 |
| 状態と意味 | 名前: active<br>意味: 有効。期限の前で、まだ使われていない<br>名前: used<br>意味: 使用済み。1台のスマホがつないだ<br>名前: invalid<br>意味: 無効。期限が来たか、作り直した |

#### つなぎ込みのコードの状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "used" as s1
  state "invalid" as s2
  s0 --> s1: 正しいコードを受けた
  s0 --> s2: 期限が来た、作り直した、または間違いが5回になっ…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → used / 正しいコードを受けた / 今が期限より前。

> active → invalid / 期限が来た、作り直した、または間違いが5回になった / 今が期限以上、「つなぎ込みのコードを作る」で新しいコードを作った、またはfailed_attemptsが5になった。

<a id="ST007"></a>
### つないだスマホの状態

| 項目 | 内容 |
| --- | --- |
| 対象 | つないだスマホの状態（devices.stateとrelay_devices.state）。 |
| 状態と意味 | 名前: paired<br>意味: つないでいる。操作を送れる<br>名前: revoked<br>意味: 外した。鍵を使えない |

#### つないだスマホの状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "paired" as s0
  state "revoked" as s1
  s0 --> s1: スマホを外す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> paired → revoked / スマホを外す / PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_self。

<a id="ST008"></a>
### PCアプリから外へのつながりの状態

| 項目 | 内容 |
| --- | --- |
| 対象 | PCアプリから外へのつながりの状態。Claude Codeとの接続、Codexとの接続、取り次ぎ役との接続でそれぞれ1つ持つ。中核のメモリの状態で、保存しない。 Claude CodeとCodexの接続は、つないだときに読んだ作成のAIのモデルの一覧も一緒に持つ。connectedでないときと、一覧を読めなかったときは、一覧は空である（判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。 |
| 状態と意味 | 名前: disconnected<br>意味: つながっていない<br>名前: connecting<br>意味: つなぎ始めた。初めのやり取りの答えを待っている<br>名前: connected<br>意味: つながっている |

#### PCアプリから外へのつながりの状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "disconnected" as s0
  state "connecting" as s1
  state "connected" as s2
  s0 --> s1: つなぎ始める
  s1 --> s2: 初めのやり取りが成功した
  s1 --> s0: 初めのやり取りが失敗した
  s2 --> s0: 接続が切れた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> disconnected → connecting / つなぎ始める / 起動、つなぎ直しの間隔の経過、または「接続し直す」。

> connecting → connected / 初めのやり取りが成功した / Claude CodeとCodexは認証まで、取り次ぎ役はhello_okまで。

> connecting → disconnected / 初めのやり取りが失敗した / なし。

> connected → disconnected / 接続が切れた / 子のプロセスの終了、WebSocketの切断、応答の途絶（取り次ぎ役ではpingの後10秒pongが来ない）。

<a id="ST009"></a>
### テンプレートの状態

| 項目 | 内容 |
| --- | --- |
| 対象 | テンプレートの状態（templates.state）。 |
| 状態と意味 | 名前: draft<br>意味: 下書き。作るときの選択肢に出ない<br>名前: saved<br>意味: 保存済み。作るときの選択肢に出る |

#### テンプレートの状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "draft" as s0
  state "saved" as s1
  s0 --> s1: 保存する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> draft → saved / 保存する / 必ず入れる項目がそろい、差し込めない名前が無い。

## 判断

<a id="D001"></a>
### スマホからの依頼は、Claude Remote Controlを…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | スマホからの依頼は、Claude Remote Controlを使わず、取り次ぎ役を通してPCアプリが受け付ける。学習者がこの案で確定した。 |
| 根拠 | [requirement/requirement-document.md の1307行目](evidence.md#S027) — > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする |
| 採用判断 | accepted |
| 判断の証拠 | [requirement/requirement-document.md の1307行目](evidence.md#S027) — > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の1307行目](evidence.md#S027)

> > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする

出典: [docs/requirement/requirement-document.md 1307行目](../../requirement/requirement-document.md#L1307)

#### スマホからの依頼は、Claude Remote Controlを…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホからの依頼は、Claude Remote Controlを…"]
  n1["内容: スマホからの依頼は、Claude Remote Controlを使わず、取り次ぎ役を通してPCアプリが受け付ける。学習者がこの案で確定した。"]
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

<a id="D002"></a>
### 取り次ぎ役と公開ページは学習者のCloudflareのアカウント…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 取り次ぎ役と公開ページは学習者のCloudflareのアカウントに無料の枠で置き、スマホアプリはWails v3で作るAndroidとiPhoneのアプリとする（学習者が選んだ。初めはホーム画面に置くWebアプリだった）。スマホアプリはApp StoreとGoogle Playに出さず、AndroidはMacで作ったAPKを直接入れ、iPhoneは無料のアカウントで入れる。実機で確かめるのはAndroidだけとする。 取り次ぎ役と合言葉の確かめをWorkers、PCの常時の接続をDurable Objects、公開ページを同じWorkerの静的ファイル（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）、スマホへの知らせをFirebase Cloud Messaging（FCM）のHTTP v1とする。FCMは、学習者のFirebaseのプロジェクトのサービスアカウントの鍵で送る。 住所は公開の住所の1つとし、公開ページ・PCとの接続・公開の窓口・スマホアプリの操作の窓口を、経路で分けて1つのWorkerで受ける（学習者が決めた。初めはスマホアプリの窓口をアプリの住所に分けていたが、スマホアプリがWebアプリだった頃の理由で、ネイティブのアプリにしてから要らなくなった）。住所はCloudflareのアカウントにあるゾーンの中で配備の命令の引数で決め、ゾーンのネームサーバーはCloudflareにする（基盤ではstudy.yukihi.tokyo）。 |
| 根拠 | [detailed-design/research.md の17行目](evidence.md#S051) — - 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cloudflareは学習者のアカウントに無料の枠で配備する。<br>[detailed-design-ops/research.md の27行目](evidence.md#S067) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design/research.md の195〜197行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。<br>- 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の17行目](evidence.md#S051) — - 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cloudflareは学習者のアカウントに無料の枠で配備する。<br>[detailed-design-ops/research.md の27行目](evidence.md#S067) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [Windowsの画面とAndroidのアプリの画面とiPhone…](evidence.md#U026) — 【試作】Windowsの画面（wails.localhost、WebView2）とAndroidのアプリの画面（https://wails.localhost、WebView）とiPhoneのアプリで、YouTubeの限定公開の動画を埋め込んで再生し、seekToとgetCurrentTimeで操作できるか。macOSで確かめた方法（中核が127.0.0.1で配る埋め込みのページを画面のiframeで開き、位置をpostMessageで送る）が使えない端末では、別の方法を確かめる。 / AndroidとWindowsの埋め込みの方法が決まる。iPhoneは確かめていないと記録に残る。 / 検証: AndroidとWindowsのPCで試作の画面を作り、限定公開の動画で試す。macOSは試作で確かめた。iPhoneは試さない（学習者の決定。根拠「detailed-design-ops/research.md の27行目」）。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsは確かめないまま、Androidだけを確かめる。<br>[Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U030) — 【試作】Androidのアプリで、端末の暗号化した保管（WailsのMobile.SecureSet）に置いたスマホの鍵が、日を空けても、アプリを入れ直しても（同じ署名のAPKで上書きするとき）残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: Androidの実機でつないで、日を空けて開く。新しい版のAPKを上書きで入れて開く。iPhoneは試さない（根拠「detailed-design-ops/research.md の27行目」）。 2026-11-16に、同じ署名の新しい版のAPKを上書きで入れて開き、前の日の23:30につないだ鍵が残っていて、PCに確かめる操作が通ることを確かめた。日を空けて開く確認だけが残る。 |

[detailed-design/research.md の17行目](evidence.md#S051)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cloudflareは学習者のアカウントに無料の枠で配備する。

出典: [docs/detailed-design/research.md 17行目](research.md#L17)

[detailed-design-ops/research.md の27行目](evidence.md#S067)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](../ops/research.md#L27)

[detailed-design/research.md の195〜197行目](evidence.md#S072)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。
> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

出典: [docs/detailed-design/research.md 195行目](research.md#L195)

#### 取り次ぎ役と公開ページは学習者のCloudflareのアカウント…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["取り次ぎ役と公開ページは学習者のCloudflareのアカウント…"]
  n1["内容: 取り次ぎ役と公開ページは学習者のCloudflareのアカウントに無料の枠で置き、スマホアプリはWails v3で作るAndroidとiPhoneのアプリとする（学習者が選んだ。初めは…"]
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

<a id="D003"></a>
### 作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 作成のAI（Claude CodeとCodex）の許可の要求には、出力先のフォルダの中の読み取り・検索・書き込みと、アプリに組み込んだ道具の呼出しだけを自動で許し、命令の実行を含むほかは断ってその依頼を失敗にする。motion-deckとlocal-ttsの作業はアプリの道具が行うため、AIに命令を実行させない。ただし、作成のAIがファイルを命令で書き換えることは、作業フォルダの中に限って許す（人が決めた（2026-12-12、#310。派生の作成で、作成のAIがindex.htmlをsedで書き換えようとして断られ、失敗した））。作業フォルダは動画ごとの出力先のフォルダ（videos/<動画のID>）とする（人が決めた（2026-12-13、#310の質問で答えた））。許す形は作業役の案で、出力先のフォルダの中のファイルだけを書き換えるsed -i ''の命令とする。式はsの置き換えだけ（wとeの印、ほかの命令と番地は含めず、sedが[...]の中の区切りで型を閉じないため型に[を含めない）、パスは絶対パスか同じ命令の先頭のcd <絶対パス>からの相対パスで、..を含まず、書き換える先とcdの先は、シンボリックリンクを解いた実体で全て出力先のフォルダの中とする。&&でつないだsedとcdと、読むだけの命令（grep・head・tail・wc・cat・ls）を|でつないだものは同じ命令に入れてよい。変数・命令の置換・ワイルドカード・リダイレクト・ほかのつなぎ・引用符の外の=（zshは語の先頭の=名前を命令のパスに置き換える）があれば断る。作成のAIのシェルの今のフォルダは、許可を聞かないcdで変わりうるため、cdの無い相対パスは断る。python3などの言語の処理系は、中身から書く先を決められないため断る（人が決めた（2026-12-13、#310の質問で答えた））。パスはシンボリックリンクを解いた実体で判定する。セッションを開いた直後にsession/set_modeで、Claude Codeはdefault、Codexはworkspace-writeにし、始まりのモード（autoとagent）のまま指示文を送らない。Codexは、サンドボックスの中の命令を許可を聞かずに実行する。そこでは書ける場所が作業の場所と/tmpに限られ、通信もできないため、範囲はサンドボックスが守る。許可の要求になるのは権限を上げる実行と道具の呼出しで、権限を上げる実行は断る。Codexの道具の呼出しの許可の要求には道具の名前が入らないため、直前のtool_callの知らせの名前と対応させる。Codexのサンドボックスでは/tmpにも書ける。これは一時の場所であるため許す。ユーザーの設定から読み込まれる道具は許可の要求を経ずに動く場合があるため、読み込ませない（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。起動の試験で、2つのAIとも外への書き込みと道具の呼出しが許可の要求になり、判定に要る情報が入ることを確かめた。 |
| 根拠 | [requirement/requirement-document.md の1299行目](evidence.md#S025) — > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい<br>[detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。 |
| 採用判断 | accepted |
| 判断の証拠 | [requirement/requirement-document.md の1299行目](evidence.md#S025) — > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[requirement/requirement-document.md の1299行目](evidence.md#S025)

> > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい

出典: [docs/requirement/requirement-document.md 1299行目](../../requirement/requirement-document.md#L1299)

[detailed-design/research.md の11行目](evidence.md#S059)

> - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。

出典: [docs/detailed-design/research.md 11行目](research.md#L11)

#### 作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…"]
  n1["内容: 作成のAI（Claude CodeとCodex）の許可の要求には、出力先のフォルダの中の読み取り・検索・書き込みと、アプリに組み込んだ道具の呼出しだけを自動で許し、命令の実行を含むほか…"]
  n2["区分: inherited"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D005"></a>
### PCアプリはWailsのv3で画面と中核に分け、macOSとWi…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | PCアプリはWailsのv3（安定版v3.1.0）で画面と中核に分け、macOSとWindowsの両方で動かす（学習者が決めた）。v3を使うことは学習者が決めた。関係と状態はSQLiteのアプリの記録に、動画のファイルはプロジェクトのフォルダに置く。部品は、二重起動の防止にWailsのSingleInstanceOptions、資格情報の保管にgo-keyring、SQLiteにcgoの要らないmodernc.org/sqliteを使う案とする。 プロジェクトのフォルダを置く場所は、初めて起動したときに学習者が選び、設定で変えられる。 このPCに要る道具（Node.js 22以上・FFmpeg・Chrome系のブラウザー・local-ttsのエンジンと声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは入れない（学習者が決めた）。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。新しい版は手元でビルドして置き換え、アプリの記録は起動時に移行する（学習者が決めた）。PCアプリ・スマホアプリ・公開ページの画面はTypeScriptとReactで書いてViteでまとめ、部品を共有する（学習者が決めた）。アプリのデータのフォルダは、macOSでは~/Library/Application Support/<アプリ名>、Windowsでは%APPDATA%\<アプリ名>とし、SQLiteの記録・展開したmotion-deckとlocal-tts・接続の部品・Codexの設定のフォルダ・依頼ごとのログ（logs/requests/<依頼のID>.log）を置く（追加の提案）。 起動と終了の順番、子のプロセス、このPCの中だけの受け口、データのフォルダの中身は「PCアプリを起動し、終了する」と表app_data_folderに従う。 |
| 根拠 | [requirement/requirement-document.md の910行目](evidence.md#S024) — - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 · 発言1）](#src-01)）<br>[basic-design/basic-design-document.md の609行目](evidence.md#S037) — 動画のHTML・音声・書き出したMP4とPowerPointは、プロジェクトごとのフォルダに置く。プロジェクト、動画の親子の関係、テンプレート、作成の依頼、公開の設定、つないだスマホ、YouTubeに上げた動画の識別は、1つのファイルで動く組み込みのデータベースのSQLiteを使ったアプリの記録に置く案とする。<br>[detailed-design/research.md の16行目](evidence.md#S048) — - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。<br>[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [WindowsのPCで、Wails v3の画面、go-keyri…](evidence.md#U032) — 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、local-tts（NVIDIAのGPUとCUDAが要る）での声の作成、パスの区切りの違い、作成のAIの設定の分け方（CODEX_HOMEの中のauth.jsonのリンクは権限が要る場合がある）が動くか。 / Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。 / 検証: WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsで動くことは確かめないままとし、macOSで確かめた処理だけを動く処理として扱う。 |

[requirement/requirement-document.md の910行目](evidence.md#S024)

> - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 · 発言1）](#src-01)）

出典: [docs/requirement/requirement-document.md 910行目](../../requirement/requirement-document.md#L910)

[basic-design/basic-design-document.md の609行目](evidence.md#S037)

> 動画のHTML・音声・書き出したMP4とPowerPointは、プロジェクトごとのフォルダに置く。プロジェクト、動画の親子の関係、テンプレート、作成の依頼、公開の設定、つないだスマホ、YouTubeに上げた動画の識別は、1つのファイルで動く組み込みのデータベースのSQLiteを使ったアプリの記録に置く案とする。

出典: [docs/basic-design/basic-design-document.md 609行目](../../basic-design/basic-design-document.md#L609)

[detailed-design/research.md の16行目](evidence.md#S048)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

出典: [docs/detailed-design/research.md 16行目](research.md#L16)

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

#### PCアプリはWailsのv3で画面と中核に分け、macOSとWi…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリはWailsのv3で画面と中核に分け、macOSとWi…"]
  n1["内容: PCアプリはWailsのv3（安定版v3.1.0）で画面と中核に分け、macOSとWindowsの両方で動かす（学習者が決めた）。v3を使うことは学習者が決めた。関係と状態はSQLit…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D006"></a>
### 処理役は1つだけ置き、待ちの依頼を上から1本ずつ取り出す

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 処理役は1つだけ置き、待ちの依頼を上から1本ずつ取り出す。失敗した依頼をもう一度試すと待ちの最後に戻す。 |
| 根拠 | [requirement/requirement-document.md の645行目](evidence.md#S011) — PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の275行目](evidence.md#S028) — 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の645行目](evidence.md#S011)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 645行目](../../requirement/requirement-document.md#L645)

[basic-design/basic-design-document.md の275行目](evidence.md#S028)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

出典: [docs/basic-design/basic-design-document.md 275行目](../../basic-design/basic-design-document.md#L275)

#### 処理役は1つだけ置き、待ちの依頼を上から1本ずつ取り出す

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["処理役は1つだけ置き、待ちの依頼を上から1本ずつ取り出す"]
  n1["内容: 処理役は1つだけ置き、待ちの依頼を上から1本ずつ取り出す。失敗した依頼をもう一度試すと待ちの最後に戻す。"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D007"></a>
### 作成のAIは、Claude CodeとCodexの2つとし、依頼…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 作成のAIは、Claude CodeとCodexの2つとし、依頼ごとに学習者が選ぶ（既定は設定のdefault_agent）。選んだAIに依頼ごとにAgent Client Protocolの新しいセッションを開き、作業の場所をプロジェクトのフォルダ（指示での手直しは直す動画のフォルダ）にする。接続の部品は、Claude Codeは@agentclientprotocol/claude-agent-acp 0.109.1（Node 22以上）、Codexは@agentclientprotocol/codex-acp 2.9.0を、それぞれ子のプロセスとして起動し、Goはcoder/acp-go-sdk v0.20.0で話す（#8の試しで、公開から7日以上たった最新の版で4つのやり取りを確かめ、#27で学習者が決めた）。部品は、学習者のログインシェルで見つけたnodeの絶対パスで起動する（「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）。セッション・完了・取り消しの形はACPのv1の仕様で確かめた。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない（学習者が決めた）。作り方の説明と作業の道具は、アプリに組み込んだMCPのサーバーとしてsession/newのmcpServersで渡し、スキルのファイルはプロジェクトのフォルダにもユーザーの場所にも置かない（学習者が決めた。スキルのプロンプトを書き換えられる場所に置かないため）。どちらもログインで動き、その道具だけでデッキの検査・声・書き出しを終えられ、進み具合がsession/updateのtool_callとagent_message_chunkで届くことを起動の試験で確かめた。学習者のユーザーの設定（MCPのサーバー・プラグイン・フック・スキル・CLAUDE.md）は作成のAIに読み込ませない。Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空の配列にし、部品を環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動してclaude.aiのコネクターも読み込ませず、Codexの部品は、CODEX_HOMEをアプリのデータのフォルダの中（auth.jsonだけを学習者の~/.codex/auth.jsonへのリンクにする）、HOMEを空のフォルダにし、CODEX_CONFIGでplugins・apps・browser_use・browser_use_external・computer_use・in_app_browser・hooks・image_generation・remote_plugin・skill_mcp_dependency_install・goalsをfalseにして起動する。Codexのログインは、このauth.jsonのリンクで学習者のログインを共有する（学習者が決めた）。Claude Codeは、学習者のログインを共有するため設定のフォルダを分けないので、設定を分けても学習者の~/.claudeに自分の状態（~/.claude.jsonとそのbackups、sessions、shell-snapshots、作業の場所の名前のprojectsのフォルダ）を書く。settings.jsonとCLAUDE.mdは変えず、会話の記録はpersistSession=falseで残らない（#8の試し、2026-11-29。#27で学習者が受け入れた）。接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonをアプリに入れ、初めて使うときにnpm ciでアプリのデータのフォルダに取り込み、以後はそこから起動する。npxで毎回取りに行かない。取り込みは約800MBで、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い。試作で、取り込んだ部品から2つのAIが起動し、ログインが通ることを確かめた。試作で、ユーザーの設定のnode_repl（サンドボックスの外で動く）が許可の要求なしに使われ、分けると読み込まれなくなることを確かめた。 作成は2つのAIを合わせて1本ずつ進め（判断「処理役が同時に2本を実行しないことを、表queue_contro…」の実行枠を共有する）、選んだAIとつながらないときは依頼を待ちのまま残し、自動でもう一方のAIへ移さない（学習者が決めた）。 |
| 根拠 | [detailed-design/research.md の21行目](evidence.md#S055) — - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。<br>[detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。<br>[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の11行目](evidence.md#S059) — - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。 |
| 外部検証への依存 | true |
| 関連する未決 | [WindowsのPCで、Wails v3の画面、go-keyri…](evidence.md#U032) — 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、local-tts（NVIDIAのGPUとCUDAが要る）での声の作成、パスの区切りの違い、作成のAIの設定の分け方（CODEX_HOMEの中のauth.jsonのリンクは権限が要る場合がある）が動くか。 / Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。 / 検証: WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsで動くことは確かめないままとし、macOSで確かめた処理だけを動く処理として扱う。 |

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

#### 作成のAIは、Claude CodeとCodexの2つとし、依頼…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAIは、Claude CodeとCodexの2つとし、依頼…"]
  n1["内容: 作成のAIは、Claude CodeとCodexの2つとし、依頼ごとに学習者が選ぶ（既定は設定のdefault_agent）。選んだAIに依頼ごとにAgent Client Proto…"]
  n2["区分: inherited"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D008"></a>
### 書き出しと声の作り直しは、作成のAIを通さず、motion-de…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 書き出しと声の作り直しは、作成のAIを通さず、motion-deck・local-ttsの命令を処理役が直接実行する。命令はnode <motion-deck>/scripts/motion.mjs <命令> <動画のフォルダ>で呼び、終了値0を成功とする。motion-deckとlocal-ttsの本体は、アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開して使う。展開した中身のハッシュが同梱のものと違えば展開し直す（追加の提案）。資料とこのPCでの実行で確かめた。 声の道具・声の登録・エンジンの勧め・VOICEVOXは、docs/detailed-design-voiceの詳細設計で決める（学習者が決めた）。 |
| 根拠 | [basic-design/basic-design-document.md の366行目](evidence.md#S031) — MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を動画のフォルダに対して直接実行する案とする。<br>[basic-design/basic-design-document.md の555行目](evidence.md#S036) — 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。<br>[detailed-design/research.md の7行目](evidence.md#S049) — - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [WindowsのPCで、Wails v3の画面、go-keyri…](evidence.md#U032) — 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、local-tts（NVIDIAのGPUとCUDAが要る）での声の作成、パスの区切りの違い、作成のAIの設定の分け方（CODEX_HOMEの中のauth.jsonのリンクは権限が要る場合がある）が動くか。 / Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。 / 検証: WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsで動くことは確かめないままとし、macOSで確かめた処理だけを動く処理として扱う。 |

[basic-design/basic-design-document.md の366行目](evidence.md#S031)

> MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を動画のフォルダに対して直接実行する案とする。

出典: [docs/basic-design/basic-design-document.md 366行目](../../basic-design/basic-design-document.md#L366)

[basic-design/basic-design-document.md の555行目](evidence.md#S036)

> 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。

出典: [docs/basic-design/basic-design-document.md 555行目](../../basic-design/basic-design-document.md#L555)

[detailed-design/research.md の7行目](evidence.md#S049)

> - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。

出典: [docs/detailed-design/research.md 7行目](research.md#L7)

#### 書き出しと声の作り直しは、作成のAIを通さず、motion-de…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["書き出しと声の作り直しは、作成のAIを通さず、motion-de…"]
  n1["内容: 書き出しと声の作り直しは、作成のAIを通さず、motion-deck・local-ttsの命令を処理役が直接実行する。命令はnode &lt;motion-deck&gt;/scripts/mot…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D009"></a>
### 処理役が同時に2本を実行しないことを、表queue_contro…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 処理役が同時に2本を実行しないことを、表queue_controlの1行に対する条件付き更新（running_request_idが空の行だけを依頼のIDで埋める）で守る。画面のボタンの無効化やGoの排他だけに頼らない。PCアプリの二重起動はWails v3のSingleInstanceOptionsで防ぐ。 |
| 根拠 | [requirement/requirement-document.md の645行目](evidence.md#S011) — PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。<br>[basic-design/basic-design-document.md の275行目](evidence.md#S028) — 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。<br>[detailed-design/research.md の7行目](evidence.md#S049) — - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の645行目](evidence.md#S011)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 645行目](../../requirement/requirement-document.md#L645)

[basic-design/basic-design-document.md の275行目](evidence.md#S028)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

出典: [docs/basic-design/basic-design-document.md 275行目](../../basic-design/basic-design-document.md#L275)

[detailed-design/research.md の7行目](evidence.md#S049)

> - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。

出典: [docs/detailed-design/research.md 7行目](research.md#L7)

#### 処理役が同時に2本を実行しないことを、表queue_contro…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["処理役が同時に2本を実行しないことを、表queue_contro…"]
  n1["内容: 処理役が同時に2本を実行しないことを、表queue_controlの1行に対する条件付き更新（running_request_idが空の行だけを依頼のIDで埋める）で守る。画面のボタン…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D010"></a>
### 記録の識別子は128ビットの乱数のUUIDの文字列とし、日時はU…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 記録の識別子は128ビットの乱数のUUID（版4）の文字列とし、日時はUTCのミリ秒の整数、動画の中の位置はミリ秒の整数とする。期限の判定は、期限を決めた側の時計で行い、現在時刻が期限と等しいときは期限切れとする。 |
| 根拠 | [requirement/requirement-document.md の725行目](evidence.md#S015) — 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。<br>[basic-design/basic-design-document.md の644行目](evidence.md#S039) — 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの中のファイルを消す。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の725行目](evidence.md#S015)

> 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。

出典: [docs/requirement/requirement-document.md 725行目](../../requirement/requirement-document.md#L725)

[basic-design/basic-design-document.md の644行目](evidence.md#S039)

> 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの中のファイルを消す。

出典: [docs/basic-design/basic-design-document.md 644行目](../../basic-design/basic-design-document.md#L644)

#### 記録の識別子は128ビットの乱数のUUIDの文字列とし、日時はU…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["記録の識別子は128ビットの乱数のUUIDの文字列とし、日時はU…"]
  n1["内容: 記録の識別子は128ビットの乱数のUUID（版4）の文字列とし、日時はUTCのミリ秒の整数、動画の中の位置はミリ秒の整数とする。期限の判定は、期限を決めた側の時計で行い、現在時刻が期限…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D011"></a>
### PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの1通に種類typeと対応付けのidを持たせる。スマホと取り次ぎ役の間、公開ページと取り次ぎ役の間、公開の情報の送信はHTTPSのJSONとする。スマホの操作の答えの待ち時間の上限は15秒とする（本物のCloudflareで、スマホ→取り次ぎ役→PC→スマホの往復は中央値65〜79ミリ秒、最大184ミリ秒で、PCとの間は最大45ミリ秒だった。根拠「detailed-design-ops/research.md の23行目」）。1通の上限は各窓口の最大サイズに従う。 |
| 根拠 | [basic-design/basic-design-document.md の330行目](evidence.md#S030) — 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。<br>[basic-design/basic-design-document.md の797行目](evidence.md#S045) — PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の23行目](evidence.md#S069) — - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[basic-design/basic-design-document.md の330行目](evidence.md#S030)

> 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。

出典: [docs/basic-design/basic-design-document.md 330行目](../../basic-design/basic-design-document.md#L330)

[basic-design/basic-design-document.md の797行目](evidence.md#S045)

> PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。

出典: [docs/basic-design/basic-design-document.md 797行目](../../basic-design/basic-design-document.md#L797)

[detailed-design-ops/research.md の23行目](evidence.md#S069)

> - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。

出典: [docs/detailed-design-ops/research.md 23行目](../ops/research.md#L23)

#### PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの…"]
  n1["内容: PCと取り次ぎ役の間はWebSocketで常時つなぎ、JSONの1通に種類typeと対応付けのidを持たせる。スマホと取り次ぎ役の間、公開ページと取り次ぎ役の間、公開の情報の送信はHT…"]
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
### 差し込む項目は、キャンバスと同じく波かっこで名前を囲んで書く

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 差し込む項目は、キャンバスと同じく波かっこで名前を囲んで書く（例：{用語}）。波かっこそのものを文に書くときは{{と}}と書く。項目の名前の一覧は「テンプレートを作る・直す・複製する・削除する」の処理に従う。 |
| 根拠 | [requirement/requirement-document.md の605行目](evidence.md#S009) — 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には差し込む項目を、書いている位置へ入れられる。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の605行目](evidence.md#S009)

> 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には差し込む項目を、書いている位置へ入れられる。

出典: [docs/requirement/requirement-document.md 605行目](../../requirement/requirement-document.md#L605)

#### 差し込む項目は、キャンバスと同じく波かっこで名前を囲んで書く

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["差し込む項目は、キャンバスと同じく波かっこで名前を囲んで書く"]
  n1["内容: 差し込む項目は、キャンバスと同じく波かっこで名前を囲んで書く（例：{用語}）。波かっこそのものを文に書くときは{{と}}と書く。項目の名前の一覧は「テンプレートを作る・直す・複製する・…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D014"></a>
### 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で上がっていれば埋め込みの再生の枠で、そうでなければ動画のHTMLで行う。スマホアプリと公開ページは埋め込みだけを使う。PCアプリでは、作成のAIが書いた動画のHTMLから中核を呼べないように、動画のHTMLをsandbox="allow-scripts"のiframeで別のオリジンにして開き、中核が差し込む台本（motion-bridge.js）にpostMessageで頼んで、window.__motionPlayerのseekで時刻を移し、frameで位置を読む。ファイルは中核がAssetOptions.Middlewareでos.Rootとhttp.ServeContentで配り（範囲の要求に答える。GoのFileServerはindex.htmlへの転送がwails://の中でたどられないため使わない）、答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける。中核は、Wailsの受け口の/wails/runtimeへの要求のうち、POSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOST）と、Origin: nullかSec-Fetch-Site: cross-siteのものを断る（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みは、wails://localhostのページではRefererが無くエラー153になるため、中核がこのPCの中だけ（127.0.0.1の空いているポート）で配る埋め込みだけのページを画面のiframeで開き、位置はpostMessageで画面に送る（追加の提案）。同じオリジンのiframeで__motionPlayerを直に操作する形と、YouTubeの埋め込みは、macOSで試作して確かめた。sandboxとpostMessageの作りでは、macOSのWKWebViewで受け口の守り（見出しの無いGETとPOSTを断り、画面の呼び出しとイベントは通る）と、CSPを付けた本物の動画の読み込みと音声の再生を小さな確かめ用のアプリで確かめ、アプリの画面ではまだ確かめていない。Windowsでの同じ方法と限定公開の動画は未決「Windowsの画面とAndroidのアプリの画面とiPhone…」で確かめる。 |
| 根拠 | [basic-design/basic-design-document.md の383行目](evidence.md#S032) — 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、上げた動画をYouTubeの再生の枠として画面に埋め込んで再生する。<br>[basic-design/basic-design-document.md の482行目](evidence.md#S033) — PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちらも、帯や切り出し点を選んだ時刻へ移し、再生している位置を読み取って、帯の再生した部分の色とマップの再生位置の印を更新する案とする。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [Windowsの画面とAndroidのアプリの画面とiPhone…](evidence.md#U026) — 【試作】Windowsの画面（wails.localhost、WebView2）とAndroidのアプリの画面（https://wails.localhost、WebView）とiPhoneのアプリで、YouTubeの限定公開の動画を埋め込んで再生し、seekToとgetCurrentTimeで操作できるか。macOSで確かめた方法（中核が127.0.0.1で配る埋め込みのページを画面のiframeで開き、位置をpostMessageで送る）が使えない端末では、別の方法を確かめる。 / AndroidとWindowsの埋め込みの方法が決まる。iPhoneは確かめていないと記録に残る。 / 検証: AndroidとWindowsのPCで試作の画面を作り、限定公開の動画で試す。macOSは試作で確かめた。iPhoneは試さない（学習者の決定。根拠「detailed-design-ops/research.md の27行目」）。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsは確かめないまま、Androidだけを確かめる。 |

[basic-design/basic-design-document.md の383行目](evidence.md#S032)

> 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、上げた動画をYouTubeの再生の枠として画面に埋め込んで再生する。

出典: [docs/basic-design/basic-design-document.md 383行目](../../basic-design/basic-design-document.md#L383)

[basic-design/basic-design-document.md の482行目](evidence.md#S033)

> PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちらも、帯や切り出し点を選んだ時刻へ移し、再生している位置を読み取って、帯の再生した部分の色とマップの再生位置の印を更新する案とする。

出典: [docs/basic-design/basic-design-document.md 482行目](../../basic-design/basic-design-document.md#L482)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

#### 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…"]
  n1["内容: 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で上がっていれば埋め込みの再生の枠で、そうでなければ動画のHTMLで行う。スマホアプリと公開ページは埋め込みだけを使う。P…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D015"></a>
### 手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 手直しは、場面の文字とナレーションの文を画面で直接直すことと、指示で作成のAIに直しを頼むことの両方をPCアプリとスマホアプリでできるようにする。文字だけの直しはすぐ反映し、ナレーションの直しは声の作り直しを作成キューに入れる。 ナレーションの文はscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中のHTMLにあり、声の作り直しは、中核がシーンごとにlocal-ttsで声と時刻の印を作り、timelineの命令で時間軸を作って行う（motion-deckのsynthは使わない）。 場面の文字は、section[data-scene]の中の空白だけでない文字のトークン（scriptとstyleの中を除く）を、場面の中の順番と元のバイトのSHA-256の先頭12桁で指し、その範囲のバイトだけを置き換えて書き戻す。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]の文（オブジェクトならそのtext）の値のバイトの範囲を求め、その範囲だけを置き換える。同じ文が2回以上あっても、指した文だけが変わる。試作で、ほかのバイトが変わらないことと、変わったシーンだけ声を作り直してcheckが通ることを確かめた。 |
| 根拠 | [requirement/requirement-document.md の846行目](evidence.md#S021) — 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Codeに直しを頼むことの両方ができる。<br>[requirement/requirement-document.md の1307行目](evidence.md#S027) — > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする<br>[basic-design/basic-design-document.md の555行目](evidence.md#S036) — 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。<br>[detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の12行目](evidence.md#S060) — - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[requirement/requirement-document.md の846行目](evidence.md#S021)

> 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Codeに直しを頼むことの両方ができる。

出典: [docs/requirement/requirement-document.md 846行目](../../requirement/requirement-document.md#L846)

[requirement/requirement-document.md の1307行目](evidence.md#S027)

> > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする

出典: [docs/requirement/requirement-document.md 1307行目](../../requirement/requirement-document.md#L1307)

[basic-design/basic-design-document.md の555行目](evidence.md#S036)

> 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。

出典: [docs/basic-design/basic-design-document.md 555行目](../../basic-design/basic-design-document.md#L555)

[detailed-design/research.md の12行目](evidence.md#S060)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

出典: [docs/detailed-design/research.md 12行目](research.md#L12)

#### 手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…"]
  n1["内容: 手直しは、場面の文字とナレーションの文を画面で直接直すことと、指示で作成のAIに直しを頼むことの両方をPCアプリとスマホアプリでできるようにする。文字だけの直しはすぐ反映し、ナレーショ…"]
  n2["区分: inherited"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D016"></a>
### PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、この文書の項目と応答を、次の4つの決まりで実装の形にする。（1）名前：この文書の項目のパスはsnake_caseで、取り次ぎ役との1通とスマホアプリの操作ではこの名前のまま使う。Wailsで画面との間に渡すときは、同じ項目をcamelCaseの名前にする（project_idはprojectId、expected_revisionはexpectedRevision）。PCの中核が取り次ぎ役との1通に載せるときは、snake_caseに戻す。（2）切り方：opの値で操作を分ける境界は、opの値ごとに1つの関数にする（op=createとop=updateなら、作る関数と直す関数の2つ）。opの項目は関数の名前に入るので、引数から除く。（3）エラーのコード：INVALID_INPUTは、不合格の項目（field）ごとに「集約の名前_INVALID_項目の名前」を大文字にしたコードにし、応答のfieldは付けない（プロジェクトのnameならPROJECT_INVALID_NAME）。NOT_FOUNDは「集約の名前_NOT_FOUND」にする（PROJECT_NOT_FOUND）。集約の名前は、その記録の表の名前の単数形とする（projectsならproject）。SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTと、ほかの共通のコードは、そのまま使う。スマホアプリにも同じコードを返す。（4）revisionによる同時の直しの検査は、この文書のとおりに残す。 |
| 根拠 | [detailed-design/research.md の195〜197行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。<br>- 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の195〜197行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。<br>- 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design/research.md の195〜197行目](evidence.md#S072)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。
> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

出典: [docs/detailed-design/research.md 195行目](research.md#L195)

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

<a id="D017"></a>
### 作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 作成のAIのモデルは、作成のAIが要る依頼（元の動画の作成・派生の作成・指示での手直し）ごとに、PCの画面の依頼の画面（動画を作る・ここから切り出す・手直し）で選ぶ。初めの選択は、設定に作成のAIごとに保存した既定（app_settings.default_model_claude_code・default_model_codex）とし、保存していなければ「指定しない」（作成のAIの既定のモデル）とする。依頼の画面で作成のAIを変えたら、モデルはそのAIの既定に戻す。依頼はrequests.modelに選んだ値をそのまま持ち、NULLは「指定しない」とする。スマホからの依頼ではモデルを選ばず、中核がPCの設定のそのAIの既定を入れる。派生と指示での手直しは、元の動画を作ったモデルを引き継がない。もう一度試すはモデルをそのまま残す。待ちの依頼でAIを変えたら（op=set_agent）、モデルは新しいAIの既定に戻す。待ちの依頼のモデルだけを変える操作は作らず、変えたいときは取り消して頼み直す（人が決めた（2026-12-07、issue #95））。設定の既定が無いか空の文字列のとき、既定を依頼へ写す所（スマホからの依頼・op=set_agent・依頼の画面の初めの選択）はNULL（指定しない）にし、requests.modelに空の文字列を入れない（人が決めた（2026-12-07、PR #196））。 ACPのv1にはsession/set_modelが無く、モデルはsession/set_config_optionでconfigOptionsのモデルの項目を選ぶ。#8の試し（2026-11-29）で、Claude Code（claude-agent-acp 0.109.1）もCodex（codex-acp 2.9.0）も、session/newの答えのconfigOptionsにcategoryがmodelの項目があり、session/set_config_optionで変えると答えの今の値が変わった（Claude Codeはopusからhaiku、Codexはgpt-6.2-solからgpt-6.2-astra）。その後の指示文もend_turnで返った。 選べるモデルの一覧は、作成のAIにつないだときに一度、使い捨てのセッションを開き（session/new）、答えのconfigOptionsのモデルの項目を読んで、接続の状態と一緒に中核のメモリに持ち、画面には今の一覧として返す（人が決めた（2026-12-07、issue #95））。使い捨てのセッションには、作業の場所としてアプリのデータのフォルダを、mcpServersに空の配列を渡し、Claude Codeでは_meta.claudeCode.options.settingSources=[]を渡す。指示文は送らない（人が決めた（2026-12-07、PR #196））。 モデルの項目は、typeがselectでcategoryがmodelの項目とする。ACPの型の注記ではcategoryは画面の表示のためだけの任意の値で、無くても動くように作ることになっている。そのためcategoryがmodelの項目が無ければidがmodelのselectの項目を使い、どちらも無ければ一覧は空とする。選択肢がgroupに分かれていれば、全てのgroupの選択肢を順に並べる（人が決めた（2026-12-07、PR #196））。一覧は、値（value）と表示名（name）の組の並びである。 頼むときは一覧と照らし、一覧に無いモデルはINVALID_INPUT（field=model）で受け付けない。作り始めてから使えないと分かったら（session/set_config_optionがエラーを返したか、答えのその項目の今の値が選んだ値と違う）、依頼を失敗にして「選んだモデルが使えません」と示す。黙って別のモデルに替えない（人が決めた（2026-12-07、issue #95））。 一覧が空のとき（つながっていない、または一覧を読めなかった）は、「指定しない」とそのAIの設定の既定の値だけを受け付け、作り始めてから確かめる。一覧を読めなかったときも接続はconnectedのままにし、ログに理由を残す（人が決めた（2026-12-07、PR #196））。 |
| 根拠 | issue #95の本文（#8の試し、2026-11-29）。人が決めた（2026-12-07、issue #95）。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [作成のAIのモデルの選択と一覧の読み方が、実物でどう…](evidence.md#U034) — 【試作】使い捨てのセッションが会話の記録を残すか・利用の量を使うか、一覧に無い値をsession/set_config_optionに送ったときの答え、選んだモデルが本当に答えを作るか、「指定しない」のときの作成のAIの既定のモデルが何か。 |

#### 作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…"]
  n1["内容: 作成のAIのモデルは、作成のAIが要る依頼（元の動画の作成・派生の作成・指示での手直し）ごとに、PCの画面の依頼の画面（動画を作る・ここから切り出す・手直し）で選ぶ。初めの選択は…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 遷移

<a id="TR001"></a>
### waiting → running（処理役が取り出す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | waiting |
| イベント | 処理役が取り出す |
| 遷移条件 | キューがactive、実行枠が空、依頼がqueue_positionの最小（作成のAIが要る依頼は、その依頼のagentのAIとつながっているとき）。 |
| 次状態 | running |
| 保存の内容と原子性 | 1つのトランザクションで実行枠を埋め、state・started_at・revisionを更新する。更新が0件なら取り出さない。 |
| 通知 | queue_changed。 |
| 確認条件 | [waitingの依頼が2件あり、実行枠が空である](verification.md#C005) — waitingの依頼が2件あり、実行枠が空である。 / 処理役を起こす処理を同時に2回走らせる。 / queue_controlの更新が1件の取り出しだけが成功し、runningの依頼は常に1件以下である。<br>[Claude Codeとつながっていない](verification.md#C006) — Claude Codeとつながっていない。待ちの先頭が元の動画の作成、2番目が書き出しである。 / 処理役を起こす。 / 書き出しがrunningになり、元の動画の作成はwaitingのまま残る。つながると遷移「connecting → connected（初めのやり取りが成功した）」の後に元の動画の作成を取り出す。 |

#### waiting → running（処理役が取り出す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "waiting" as s0
  state "running" as s1
  s0 --> s1: 処理役が取り出す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> waiting → running / 処理役が取り出す / キューがactive、実行枠が空、依頼がqueue_positionの最小（作成のAIが要る依頼は、その依頼のagentのAIとつながっているとき）。

<a id="G005"></a>

#### 作成の依頼の状態

依頼の状態と遷移の全体を示す。各遷移の条件と保存の原子性は遷移の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  [*] --> waiting
  waiting --> running: 取り出す
  running --> done: 完了
  running --> failed: 失敗
  waiting --> canceled: 取り消す
  running --> canceling: 取り消す
  canceling --> canceled: 止まった
  failed --> waiting: もう一度
  failed --> canceled: やめる
```

</details>


依頼の状態と遷移の全体を示す。各遷移の条件と保存の原子性は遷移の表にある。

> 遷移「waiting → running（処理役が取り出す）」 — キューがactive、実行枠が空、依頼がqueue_positionの最小（作成のAIが要る依頼は、その依頼のagentのAIとつながっているとき）。 / 1つのトランザクションで実行枠を埋め、state・started_at・revisionを更新する。更新が0件なら取り出さない。 / queue_changed。

> 遷移「running → canceling（作成中を取り消す）」 — 学習者が確認した。 / 1つのトランザクションで状態を更新する。実行枠は持ったままにする。 / queue_changed。処理役へ停止を伝える。

> 遷移「canceling → canceled（実行が止まった）」 — 部品・命令・送信が止まったか、止めた。 / 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 / queue_changed・map_changed。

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
| 通知 | queue_changed・map_changed。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。 |
| 確認条件 | [Claude Codeとつながり、キューがactiveで、元の動…](verification.md#C001) — Claude Codeとつながり、キューがactiveで、元の動画用の保存済みのテンプレートがある。 / PCの画面で題と解説する内容を入れて頼み、作成を終わらせる。 / 依頼が1件waitingで加わり、点線の帯が1本出る。完了後に依頼はdone、動画はreadyで長さを持ち、帯が実線になる。<br>[readyの動画がある](verification.md#C014) — readyの動画がある。 / 形式を選ばずに書き出し、次にMP4とPowerPointを選んで書き出す。 / 1回目はINVALID_INPUT。2回目は依頼がdoneになり、result_jsonに2つのファイルの場所があり、mp4_revisionが今の内容の版になる。 |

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
| 通知 | queue_changedとmap_changed。map_changedは、マップを開いている画面が帯に「失敗」を付けるために出す（「作成の処理役が依頼を1本ずつ処理する」の結果と、マップの画面の「失敗した作成の帯には『失敗』を付ける」による）。スマホから頼んだ依頼は「知らせを送る（PCから取り次ぎ役へ）」。 |
| 確認条件 | [Claude Codeが作成中で、出力先のフォルダに途中のファイ…](verification.md#C007) — Claude Codeが作成中で、出力先のフォルダに途中のファイルがある。 / PCアプリを強制終了し、起動する。 / 依頼はfailedで、ログに中断の理由があり、実行枠は空である。自動で作り直さず、もう一度試すとフォルダを空にしてから作る。<br>[作成中の依頼で、Claude Codeがプロジェクトのフォルダの…](verification.md#C037) — 作成中の依頼で、Claude Codeがプロジェクトのフォルダの外への書き込みの許可を求める。 / 許可の要求を受ける。 / 断り、依頼はfailedで、ログに求められた操作と断った理由が残る。出力先のフォルダの中への書き込みとアプリの道具の呼出しは許され、motion-deckの命令の実行は断られる。 |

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

<a id="TR004"></a>
### waiting → canceled（待ちを取り消す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | waiting |
| イベント | 待ちを取り消す |
| 遷移条件 | 状態がwaiting。 |
| 次状態 | canceled |
| 保存の内容と原子性 | 1つのトランザクションで状態を更新し、作成の依頼なら作成中の動画の行を消す。 |
| 通知 | queue_changed・map_changed。 |
| 確認条件 | [作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。 |

#### waiting → canceled（待ちを取り消す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "waiting" as s0
  state "canceled" as s1
  s0 --> s1: 待ちを取り消す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> waiting → canceled / 待ちを取り消す / 状態がwaiting。

<a id="TR005"></a>
### running → canceling（作成中を取り消す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | running |
| イベント | 作成中を取り消す |
| 遷移条件 | 学習者が確認した。 |
| 次状態 | canceling |
| 保存の内容と原子性 | 1つのトランザクションで状態を更新する。実行枠は持ったままにする。 |
| 通知 | queue_changed。処理役へ停止を伝える。 |
| 確認条件 | [作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。 |

#### running → canceling（作成中を取り消す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "running" as s0
  state "canceling" as s1
  s0 --> s1: 作成中を取り消す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> running → canceling / 作成中を取り消す / 学習者が確認した。

<a id="TR006"></a>
### canceling → canceled（実行が止まった）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | canceling |
| イベント | 実行が止まった（再起動で取り消し中が残っていた場合を含む） |
| 遷移条件 | 部品・命令・送信が止まったか、止めた。 |
| 次状態 | canceled |
| 保存の内容と原子性 | 1つのトランザクションで状態と実行枠の解放を保存する。続けて種類ごとに後始末をする。作成の依頼（元の動画・派生）は作りかけのフォルダと作成中の動画の行を消す。指示での手直しと声の作り直しと画面での手直しの反映は、始める前に作った写しから動画のフォルダを戻す（「動画の中身を手直しする」）。ただし画面での手直しの反映は、状態を確定する前に、同じトランザクションの中で写しから戻す。確定した後だと、戻すまでの間に画面の保存が通り、直した文を写しで消すため。戻せなければ写しを残して確定し、確定の後に知らせ、次の起動の回復で戻す（人が決めた（2026-12-08、PR #220 の質問で答えた））。指示での手直しも、失敗・取り消し・作成のAIの上限で待ちに戻すときに、状態を確定する前に同じトランザクションの中で写しから戻し、戻せなければ「手直しの前の動画に戻せませんでした」と知らせる（人が決めた（2026-12-08、PR #227 の質問で答えた））。写しで戻すか作りかけのフォルダを消す前に、作成のAIがアプリの道具で始めた作業（deck_initなどの同期の呼出しと、voice_speak・deck_voiceが答えた後も続ける合成）を止め、止まりきるまで待つ。止める前の作業が、戻した動画のフォルダや消したフォルダへ書き続けないため（人が決めた（2026-12-08、PR #227 の質問で答えた））。書き出しは作りかけの出力のファイルだけを消す。YouTubeの2種類は公開の設計に従う。readyの動画の行とフォルダは消さない。 |
| 通知 | queue_changed・map_changed。 |
| 確認条件 | [作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。 |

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

<a id="TR007"></a>
### failed → waiting（もう一度試す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | failed |
| イベント | もう一度試す |
| 遷移条件 | 状態がfailed。 |
| 次状態 | waiting |
| 保存の内容と原子性 | 1つのトランザクションでqueue_positionを最大+1にし、error_summaryを空にする。 |
| 通知 | queue_changedとmap_changed。map_changedは、マップを開いている画面が帯の「失敗」を外すために出す。 |
| 確認条件 | [失敗した依頼と待ちの依頼が3件ある](verification.md#C011) — 失敗した依頼と待ちの依頼が3件ある。 / 失敗した依頼をもう一度試す。別の失敗した依頼をやめる。 / 試した依頼はwaitingで順番が4番目になる。やめた依頼はcanceledになり、作成の依頼なら点線の帯が消える。 |

#### failed → waiting（もう一度試す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "waiting" as s0
  state "failed" as s1
  s1 --> s0: もう一度試す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> failed → waiting / もう一度試す / 状態がfailed。

<a id="TR008"></a>
### failed → canceled（失敗をやめる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | failed |
| イベント | 失敗をやめる |
| 遷移条件 | 状態がfailed。 |
| 次状態 | canceled |
| 保存の内容と原子性 | 1つのトランザクションで状態を更新し、作成の依頼なら作成中の動画の行とフォルダを消す。 |
| 通知 | queue_changed・map_changed。 |
| 確認条件 | [失敗した依頼と待ちの依頼が3件ある](verification.md#C011) — 失敗した依頼と待ちの依頼が3件ある。 / 失敗した依頼をもう一度試す。別の失敗した依頼をやめる。 / 試した依頼はwaitingで順番が4番目になる。やめた依頼はcanceledになり、作成の依頼なら点線の帯が消える。 |

#### failed → canceled（失敗をやめる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "failed" as s0
  state "canceled" as s1
  s0 --> s1: 失敗をやめる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> failed → canceled / 失敗をやめる / 状態がfailed。

<a id="TR009"></a>
### active → stopping（キューを止める）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 現在状態 | active |
| イベント | キューを止める |
| 遷移条件 | 実行枠に依頼がある。 |
| 次状態 | stopping |
| 保存の内容と原子性 | queue_controlを更新する。 |
| 通知 | queue_changed。 |
| 確認条件 | [作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。 |

#### active → stopping（キューを止める）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "stopping" as s1
  s0 --> s1: キューを止める
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → stopping / キューを止める / 実行枠に依頼がある。

<a id="TR010"></a>
### active → stopped（キューを止める）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 現在状態 | active |
| イベント | キューを止める |
| 遷移条件 | 実行枠が空である。 |
| 次状態 | stopped |
| 保存の内容と原子性 | queue_controlを更新する。 |
| 通知 | queue_changed。 |
| 確認条件 | [作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。 |

#### active → stopped（キューを止める）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "stopped" as s1
  s0 --> s1: キューを止める
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → stopped / キューを止める / 実行枠が空である。

<a id="TR011"></a>
### stopping → stopped（作成中の1本が終わる）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 現在状態 | stopping |
| イベント | 作成中の1本が終わる |
| 遷移条件 | 遷移「running → done（実行が終わる）」・遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」・遷移「canceling → canceled（実行が止まった）」のどれかで実行枠が空いた。 |
| 次状態 | stopped |
| 保存の内容と原子性 | 実行枠の解放と同じトランザクションで更新する。 |
| 通知 | queue_changed。 |
| 確認条件 | [作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。 |

#### stopping → stopped（作成中の1本が終わる）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "stopping" as s0
  state "stopped" as s1
  s0 --> s1: 作成中の1本が終わる
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> stopping → stopped / 作成中の1本が終わる / 遷移「running → done（実行が終わる）」・遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」・遷移「canceling → canceled（実行が止まった）」のどれかで実行枠が空いた。

<a id="TR012"></a>
### stopping → active（再開する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 現在状態 | stopping |
| イベント | 再開する |
| 遷移条件 | 止まる前である。 |
| 次状態 | active |
| 保存の内容と原子性 | queue_controlを更新する。 |
| 通知 | queue_changed。 |
| 確認条件 | [作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。 |

#### stopping → active（再開する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "stopping" as s1
  s1 --> s0: 再開する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> stopping → active / 再開する / 止まる前である。

<a id="TR013"></a>
### stopped → active（再開する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成キューの運転の状態](common.md#ST002) — active: 動いている。実行枠が空けば次の依頼を取り出す / stopping: 止める予約。作成中の1本が終わったら止まる / stopped: 止まっている。依頼を取り出さない |
| 現在状態 | stopped |
| イベント | 再開する |
| 遷移条件 | なし。 |
| 次状態 | active |
| 保存の内容と原子性 | queue_controlを更新し、処理役を起こす。 |
| 通知 | queue_changed。 |
| 確認条件 | [作成中の依頼が1件、待ちが1件ある](verification.md#C009) — 作成中の依頼が1件、待ちが1件ある。 / キューを止め、作成中を終わらせ、再開する。 / 止めた直後はstopping、作成中が終わるとstoppedになり待ちを取り出さない。再開するとactiveになり待ちを取り出す。 |

#### stopped → active（再開する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "stopped" as s1
  s1 --> s0: 再開する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> stopped → active / 再開する / なし。

<a id="TR014"></a>
### making → ready（作成の依頼が完了する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 現在状態 | making |
| イベント | 作成の依頼が完了する |
| 遷移条件 | 出力先のフォルダに動画がそろい、長さを読めた。 |
| 次状態 | ready |
| 保存の内容と原子性 | 遷移「running → done（実行が終わる）」と同じトランザクションでduration_ms・content_revision=1・作った声（videos.voice）と、派生ではAIが付けた題（「用語と時刻から派生の作成を頼む」）を保存する。 |
| 通知 | map_changed。 |
| 確認条件 | [Claude Codeとつながり、キューがactiveで、元の動…](verification.md#C001) — Claude Codeとつながり、キューがactiveで、元の動画用の保存済みのテンプレートがある。 / PCの画面で題と解説する内容を入れて頼み、作成を終わらせる。 / 依頼が1件waitingで加わり、点線の帯が1本出る。完了後に依頼はdone、動画はreadyで長さを持ち、帯が実線になる。 |

#### making → ready（作成の依頼が完了する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "making" as s0
  state "ready" as s1
  s0 --> s1: 作成の依頼が完了する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> making → ready / 作成の依頼が完了する / 出力先のフォルダに動画がそろい、長さを読めた。

<a id="TR015"></a>
### ready → deleted（削除する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 現在状態 | ready |
| イベント | 削除する |
| 遷移条件 | 「動画を削除する」のconfirm=true。 |
| 次状態 | deleted |
| 保存の内容と原子性 | 1つのトランザクションでまとまりの全てにdeleted_atとdelete_group_idを付ける。 |
| 通知 | map_changed。削除の後の通知に「元に戻す」を出す。 |
| 確認条件 | [派生を2本持つ動画がある](verification.md#C017) — 派生を2本持つ動画がある。 / 削除の確認を開き、削除し、通知から元に戻す。 / 確認に2本と示し、削除で3本が同じdelete_group_idでdeletedになりマップから消える。元に戻すと3本が元の親と時刻で戻る。 |

#### ready → deleted（削除する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "ready" as s0
  state "deleted" as s1
  s0 --> s1: 削除する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> ready → deleted / 削除する / 「動画を削除する」のconfirm=true。

<a id="TR016"></a>
### deleted → ready（元に戻す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [動画の状態](common.md#ST003) — making: 作成中。元の動画か派生の作成の依頼が待ちか作成中か失敗で、帯を灰色の点線で示す / ready: 完了。再生・切り出し・書き出し・公開ができる / deleted: 削除済み。30日の間はマップから隠して残す |
| 現在状態 | deleted |
| イベント | 元に戻す |
| 遷移条件 | 今がdeleted_at+2592000000より前で、最上位の親が削除されていない。 |
| 次状態 | ready |
| 保存の内容と原子性 | 1つのトランザクションでまとまりの全てのdeleted_atとdelete_group_idを空にする。 |
| 通知 | map_changed。 |
| 確認条件 | [派生を2本持つ動画がある](verification.md#C017) — 派生を2本持つ動画がある。 / 削除の確認を開き、削除し、通知から元に戻す。 / 確認に2本と示し、削除で3本が同じdelete_group_idでdeletedになりマップから消える。元に戻すと3本が元の親と時刻で戻る。<br>[deleted_atがTの動画がある](verification.md#C018) — deleted_atがTの動画がある。 / 今をT+2592000000-1、T+2592000000、T+2592000001にして元に戻すと掃除を行う。 / T+2592000000-1では元に戻せて掃除の対象にならない。T+2592000000とその後はEXPIREDになり、掃除で消える。 |

#### deleted → ready（元に戻す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "ready" as s0
  state "deleted" as s1
  s1 --> s0: 元に戻す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> deleted → ready / 元に戻す / 今がdeleted_at+2592000000より前で、最上位の親が削除されていない。

<a id="TR027"></a>
### active → used（正しいコードを受けた）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した |
| 現在状態 | active |
| イベント | 正しいコードを受けた |
| 遷移条件 | 今が期限より前。 |
| 次状態 | used |
| 保存の内容と原子性 | コードの状態とスマホの行を同じDurable Objectの処理で保存する。 |
| 通知 | PCへpaired。 |
| 確認条件 | [期限がEのコードがある](verification.md#C025) — 期限がEのコードがある。 / 取り次ぎ役の今をE-1、E、E+1にしてつなぐ。同じコードを2台から同時に送る。 / E-1だけがつなげ、EとE+1はCODE_INVALIDになる。同時の2台は1台だけがpairedになる。 |

#### active → used（正しいコードを受けた）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "used" as s1
  s0 --> s1: 正しいコードを受けた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → used / 正しいコードを受けた / 今が期限より前。

<a id="TR028"></a>
### active → invalid（期限が来た、作り直した、または間違いが5回になっ…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [つなぎ込みのコードの状態](common.md#ST006) — active: 有効。期限の前で、まだ使われていない / used: 使用済み。1台のスマホがつないだ / invalid: 無効。期限が来たか、作り直した |
| 現在状態 | active |
| イベント | 期限が来た、作り直した、または間違いが5回になった |
| 遷移条件 | 今が期限以上、「つなぎ込みのコードを作る」で新しいコードを作った、またはfailed_attemptsが5になった。 |
| 次状態 | invalid |
| 保存の内容と原子性 | コードの状態を保存する。 |
| 通知 | なし。 |
| 確認条件 | [期限がEのコードがある](verification.md#C025) — 期限がEのコードがある。 / 取り次ぎ役の今をE-1、E、E+1にしてつなぐ。同じコードを2台から同時に送る。 / E-1だけがつなげ、EとE+1はCODE_INVALIDになる。同時の2台は1台だけがpairedになる。 |

#### active → invalid（期限が来た、作り直した、または間違いが5回になっ…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "active" as s0
  state "invalid" as s1
  s0 --> s1: 期限が来た、作り直した、または間違いが5回になっ…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> active → invalid / 期限が来た、作り直した、または間違いが5回になった / 今が期限以上、「つなぎ込みのコードを作る」で新しいコードを作った、またはfailed_attemptsが5になった。

<a id="TR029"></a>
### paired → revoked（スマホを外す）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [つないだスマホの状態](common.md#ST007) — paired: つないでいる。操作を送れる / revoked: 外した。鍵を使えない |
| 現在状態 | paired |
| イベント | スマホを外す |
| 遷移条件 | PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_self。 |
| 次状態 | revoked |
| 保存の内容と原子性 | 外した側で状態を保存し（PCはdevices.revoked_at、取り次ぎ役はrelay_devices.state）、相手側へ知らせる。届かなければ送り直す。unpair_selfでは取り次ぎ役がPCの答えを見て自分でrevokedにする。 |
| 通知 | PCの設定とスマホの設定の一覧を更新する。 |
| 確認条件 | [つないだスマホがある](verification.md#C027) — つないだスマホがある。 / PCの設定から外し、そのスマホから操作を送る。別のスマホでは、スマホの設定から外す。 / 1台目の操作はUNAUTHORIZEDになる。2台目はPCの一覧からも外れる。取り次ぎ役が届く前に送られた操作もPCが断る。 |

#### paired → revoked（スマホを外す）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "paired" as s0
  state "revoked" as s1
  s0 --> s1: スマホを外す
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> paired → revoked / スマホを外す / PCからは「スマホを外す・名前を変える（PCから）」、スマホからは「スマホの操作を取り次ぐ」のop=unpair_self。

<a id="TR030"></a>
### disconnected → connecting（つなぎ始める）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 現在状態 | disconnected |
| イベント | つなぎ始める |
| 遷移条件 | 起動、つなぎ直しの間隔の経過、または「接続し直す」。 |
| 次状態 | connecting |
| 保存の内容と原子性 | 中核のメモリだけを更新する。 |
| 通知 | connection_changed。 |
| 確認条件 | [PCアプリを起動する](verification.md#C036) — PCアプリを起動する。 / Claude CodeとCodexの接続の部品をそれぞれ止め、「接続し直す」を押す。 / 表示がつないでいる、つながっている、つながっていない、つないでいる、つながっているの順に変わり、止めたときの作成中は失敗になる。 |

#### disconnected → connecting（つなぎ始める）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "disconnected" as s0
  state "connecting" as s1
  s0 --> s1: つなぎ始める
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> disconnected → connecting / つなぎ始める / 起動、つなぎ直しの間隔の経過、または「接続し直す」。

<a id="TR031"></a>
### connecting → connected（初めのやり取りが成功した）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 現在状態 | connecting |
| イベント | 初めのやり取りが成功した |
| 遷移条件 | Claude CodeとCodexは認証まで、取り次ぎ役はhello_okまで。 |
| 次状態 | connected |
| 保存の内容と原子性 | 中核のメモリだけを更新する。 |
| 通知 | connection_changed。処理役を起こす。 |
| 確認条件 | [PCアプリを起動する](verification.md#C036) — PCアプリを起動する。 / Claude CodeとCodexの接続の部品をそれぞれ止め、「接続し直す」を押す。 / 表示がつないでいる、つながっている、つながっていない、つないでいる、つながっているの順に変わり、止めたときの作成中は失敗になる。 |

#### connecting → connected（初めのやり取りが成功した）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "connecting" as s0
  state "connected" as s1
  s0 --> s1: 初めのやり取りが成功した
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> connecting → connected / 初めのやり取りが成功した / Claude CodeとCodexは認証まで、取り次ぎ役はhello_okまで。

<a id="TR032"></a>
### connecting → disconnected（初めのやり取りが失敗した）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 現在状態 | connecting |
| イベント | 初めのやり取りが失敗した |
| 遷移条件 | なし。 |
| 次状態 | disconnected |
| 保存の内容と原子性 | 中核のメモリだけを更新し、理由（not_deployed・unauthorized・failed）を残す。画面は回復「配備の命令が、Cloudflareへの配備の後に終わり、PCアプ…」の文などで示す。 取り次ぎ役では、版の違いをversion_mismatch、1012で前の接続として閉じられたことをreplacedとして分け、つなぎ直している間（connecting）も前の理由を残して示す。資格情報の保管にrelayもrelay_nextも無いときをnot_deployedとする（人が決めた（2026-12-09、PR #244 の質問で答えた））。 |
| 通知 | connection_changed。 |
| 確認条件 | [PCアプリを起動する](verification.md#C036) — PCアプリを起動する。 / Claude CodeとCodexの接続の部品をそれぞれ止め、「接続し直す」を押す。 / 表示がつないでいる、つながっている、つながっていない、つないでいる、つながっているの順に変わり、止めたときの作成中は失敗になる。 |

#### connecting → disconnected（初めのやり取りが失敗した）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "disconnected" as s0
  state "connecting" as s1
  s1 --> s0: 初めのやり取りが失敗した
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> connecting → disconnected / 初めのやり取りが失敗した / なし。

<a id="TR033"></a>
### connected → disconnected（接続が切れた）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [PCアプリから外へのつながりの状態](common.md#ST008) — disconnected: つながっていない / connecting: つなぎ始めた。初めのやり取りの答えを待っている / connected: つながっている |
| 現在状態 | connected |
| イベント | 接続が切れた |
| 遷移条件 | 子のプロセスの終了、WebSocketの切断、応答の途絶（取り次ぎ役ではpingの後10秒pongが来ない）。 |
| 次状態 | disconnected |
| 保存の内容と原子性 | 中核のメモリだけを更新する。作成のAIでは、そのAIで作成中の依頼を遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」で失敗にする。 |
| 通知 | connection_changed。 |
| 確認条件 | [PCアプリを起動する](verification.md#C036) — PCアプリを起動する。 / Claude CodeとCodexの接続の部品をそれぞれ止め、「接続し直す」を押す。 / 表示がつないでいる、つながっている、つながっていない、つないでいる、つながっているの順に変わり、止めたときの作成中は失敗になる。 |

#### connected → disconnected（接続が切れた）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "disconnected" as s0
  state "connected" as s1
  s1 --> s0: 接続が切れた
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> connected → disconnected / 接続が切れた / 子のプロセスの終了、WebSocketの切断、応答の途絶（取り次ぎ役ではpingの後10秒pongが来ない）。

<a id="TR034"></a>
### draft → saved（保存する）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [テンプレートの状態](common.md#ST009) — draft: 下書き。作るときの選択肢に出ない / saved: 保存済み。作るときの選択肢に出る |
| 現在状態 | draft |
| イベント | 保存する |
| 遷移条件 | 必ず入れる項目がそろい、差し込めない名前が無い。 |
| 次状態 | saved |
| 保存の内容と原子性 | stateとrevisionを保存する。 |
| 通知 | 作るときの選択肢に出る。 |
| 確認条件 | [派生用の下書きがある](verification.md#C012) — 派生用の下書きがある。 / {用語}を消して保存し、次に{用語x}を加えて保存し、最後に全てそろえて保存する。 / 1回目はMISSING_PLACEHOLDER（用語）、2回目はUNKNOWN_PLACEHOLDER（用語x）で保存されず、3回目でsavedになり作るときの選択肢に出る。 |

#### draft → saved（保存する）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "draft" as s0
  state "saved" as s1
  s0 --> s1: 保存する
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> draft → saved / 保存する / 必ず入れる項目がそろい、差し込めない名前が無い。

<a id="TR035"></a>
### running → waiting（作成のAIが利用の上限に当たった）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない |
| 現在状態 | running |
| イベント | 作成のAIが利用の上限に当たった |
| 遷移条件 | 取り消し中でない。「作成のAIのセッションで指示文を送る」の答えがusage_limited。 |
| 次状態 | waiting |
| 保存の内容と原子性 | 1つのトランザクションで状態とrevisionを更新し、実行枠を空ける。queue_positionは変えない（同じ順番で再開する）。作りかけのフォルダは作成の依頼なら消し、手直しなら写しから戻す（遷移「canceling → canceled（実行が止まった）」の後始末）。消すか戻す前に、作成のAIがアプリの道具で始めた作業を止めて止まりきるまで待つ（人が決めた（2026-12-08、PR #227 の質問で答えた））。 |
| 通知 | queue_changed。失敗の知らせは送らない。 |
| 確認条件 | [Claude Codeの依頼が2件とCodexの依頼が1件待ちで…](verification.md#C053) — Claude Codeの依頼が2件とCodexの依頼が1件待ちで、Claude Codeの1件目の作成中にClaude Codeが利用の上限に当たり、戻る時刻を答えた。 / 処理役が答えを受ける。 / 1件目は失敗にならずwaitingに戻り、順番は変わらない。戻る時刻まではClaude Codeの依頼を取り出さず、Codexの依頼は取り出す。キューに「上限です」と戻る時刻が出て、スマホへの失敗の知らせは無い。時刻を過ぎると1件目から再開する。 |

#### running → waiting（作成のAIが利用の上限に当たった）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "waiting" as s0
  state "running" as s1
  s1 --> s0: 作成のAIが利用の上限に当たった
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> running → waiting / 作成のAIが利用の上限に当たった / 取り消し中でない。「作成のAIのセッションで指示文を送る」の答えがusage_limited。

## 並行制御

<a id="P001"></a>
### queue_controlの実行枠と、requestsのrunn…

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | queue_controlの実行枠と、requestsのrunning・cancelingの行。 |
| 排他の範囲 | SQLiteの書込みトランザクション（BEGIN IMMEDIATE）の中で、running_request_idが空の行だけを更新する条件付き更新を使う。Goの排他だけに頼らない。 |
| 取得順序 | queue_control、requestsの順に更新する。 |
| 確保する時点 | 遷移「waiting → running（処理役が取り出す）」の取り出しのトランザクションで確保する。 |
| 解放する時点 | 遷移「running → done（実行が終わる）」・遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」・遷移「canceling → canceled（実行が止まった）」の確定と同じトランザクションで解放する。 |
| 上限の更新 | 実行枠は1つだけで、上限を変える操作は無い。 |
| 時刻と等号 | 時刻は勝敗に使わない。取り出しの順はqueue_positionで決める。 |
| 競合の勝敗 | 同時に起きた取り出しは1つだけが更新1件となり、ほかは0件で取り出しをやめる。 |
| 確認条件 | [waitingの依頼が2件あり、実行枠が空である](verification.md#C005) — waitingの依頼が2件あり、実行枠が空である。 / 処理役を起こす処理を同時に2回走らせる。 / queue_controlの更新が1件の取り出しだけが成功し、runningの依頼は常に1件以下である。 |

#### queue_controlの実行枠と、requestsのrunn…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["queue_controlの実行枠と、requestsのrunn…"]
  n1["保護するデータ: queue_controlの実行枠と、requestsのrunning・cancelingの行。"]
  n2["排他の範囲: SQLiteの書込みトランザクション（BEGIN IMMEDIATE）の中で、running_request_idが空の行だけを更新する条件付き更新を使う。Goの排他だけに頼らな…"]
  n3["取得順序: queue_control、requestsの順に更新する。"]
  n4["確保する時点: 遷移「waiting → running（処理役が取り出す）」の取り出しのトランザクションで確保する。"]
  n5["競合の勝敗: 同時に起きた取り出しは1つだけが更新1件となり、ほかは0件で取り出しをやめる。"]
  n6["解放する時点: 遷移「running → done（実行が終わる）」・遷移「running → failed（作成できなかった、接続が切れた、許可しない操作を…）」・遷移「canceling …"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P002"></a>
### 待ちの依頼の順番・指示文・状態

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | 待ちの依頼の順番・指示文・状態。 |
| 排他の範囲 | 依頼ごとのrevisionの一致を条件にした更新を使う。PCの画面とスマホの操作は同じ中核の関数を通る。 |
| 取得順序 | 並べ替えでは2行を同じトランザクションで更新し、IDの小さい行から先に更新する。 |
| 確保する時点 | 更新のトランザクションの開始で確保する。 |
| 解放する時点 | コミットかロールバックで解放する。 |
| 上限の更新 | 上限は無い。 |
| 時刻と等号 | 時刻は勝敗に使わない。 |
| 競合の勝敗 | 同じrevisionからの同時の操作は先にコミットした方が勝ち、ほかはREVISION_CONFLICTかSTATE_CONFLICTになる。取り消しと取り出しが同時なら、先にコミットした方の状態から次が判定される。 |
| 確認条件 | [作成中の依頼がある](verification.md#C008) — 作成中の依頼がある。 / 取り消しの確定と、Claude Codeの完了の答えを、ほぼ同時に起こす。 / 取り消しが先にコミットされた場合、依頼はcanceled、動画の行とフォルダが消え、帯は出ない。完了が先なら依頼はdoneで、取り消しはSTATE_CONFLICTになる。<br>[待ちの依頼をPCの画面とスマホで同じrevisionで開いている](verification.md#C010) — 待ちの依頼をPCの画面とスマホで同じrevisionで開いている。 / 両方から同時に指示文を直すか取り消す。 / 先にコミットした操作だけが反映し、もう一方はREVISION_CONFLICTかSTATE_CONFLICTになる。 |

#### 待ちの依頼の順番・指示文・状態

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["待ちの依頼の順番・指示文・状態"]
  n1["保護するデータ: 待ちの依頼の順番・指示文・状態。"]
  n2["排他の範囲: 依頼ごとのrevisionの一致を条件にした更新を使う。PCの画面とスマホの操作は同じ中核の関数を通る。"]
  n3["取得順序: 並べ替えでは2行を同じトランザクションで更新し、IDの小さい行から先に更新する。"]
  n4["確保する時点: 更新のトランザクションの開始で確保する。"]
  n5["競合の勝敗: 同じrevisionからの同時の操作は先にコミットした方が勝ち、ほかはREVISION_CONFLICTかSTATE_CONFLICTになる。取り消しと取り出しが同時なら、先にコ…"]
  n6["解放する時点: コミットかロールバックで解放する。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P003"></a>
### videosの親子・削除の印・状態

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | videosの親子・削除の印・状態。 |
| 排他の範囲 | 付け替え・削除・元に戻す・掃除・作成の依頼の追加を、全てSQLiteの書込みトランザクションの中で検査してから更新する。 |
| 取得順序 | 1つのトランザクションでは対象の動画と親と子孫の行だけを読み書きする。 |
| 確保する時点 | トランザクションの開始で確保する。 |
| 解放する時点 | コミットかロールバックで解放する。 |
| 上限の更新 | 上限は無い。 |
| 時刻と等号 | 元に戻すと掃除は中核の時計で判定し、deleted_at+2592000000が今以下なら掃除の対象、今より大きければ元に戻せる。 |
| 競合の勝敗 | 2つの付け替えで循環ができる場合も、後のトランザクションが前の結果を読んで循環を見つけ、CYCLEで断る。 |
| 確認条件 | [XとYが同じ元の動画の派生である](verification.md#C016) — XとYが同じ元の動画の派生である。 / XをYの下へ、YをXの下へ付け替える操作を同時に送る。 / 1つだけが成功し、もう一方はCYCLEで断られ、循環が保存されない。<br>[deleted_atがTの動画がある](verification.md#C018) — deleted_atがTの動画がある。 / 今をT+2592000000-1、T+2592000000、T+2592000001にして元に戻すと掃除を行う。 / T+2592000000-1では元に戻せて掃除の対象にならない。T+2592000000とその後はEXPIREDになり、掃除で消える。 |

#### videosの親子・削除の印・状態

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["videosの親子・削除の印・状態"]
  n1["保護するデータ: videosの親子・削除の印・状態。"]
  n2["排他の範囲: 付け替え・削除・元に戻す・掃除・作成の依頼の追加を、全てSQLiteの書込みトランザクションの中で検査してから更新する。"]
  n3["取得順序: 1つのトランザクションでは対象の動画と親と子孫の行だけを読み書きする。"]
  n4["確保する時点: トランザクションの開始で確保する。"]
  n5["競合の勝敗: 2つの付け替えで循環ができる場合も、後のトランザクションが前の結果を読んで循環を見つけ、CYCLEで断る。"]
  n6["解放する時点: コミットかロールバックで解放する。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P005"></a>
### 取り次ぎ役のコードとスマホの記録

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | 取り次ぎ役のコードとスマホの記録。 |
| 排他の範囲 | PCごとのDurable Objectが1つずつ処理するため、同じPCのコードとスマホの更新は順に行う。 |
| 取得順序 | コードの確認、コードの使用済み、スマホの行の追加を1つの処理の中で行う。 |
| 確保する時点 | 要求を受けたときに確保する。 |
| 解放する時点 | 答えを返す前に保存してから解放する。 |
| 上限の更新 | コードは5回間違えると遷移「active → invalid（期限が来た、作り直した、または間違いが5回になっ…）」で無効にする。 |
| 時刻と等号 | コードの期限は取り次ぎ役の時計で判定し、今がexpires_at以上なら期限切れとする。 |
| 競合の勝敗 | 同じコードで同時につないでも、先に処理した1台だけがpairedになり、ほかはCODE_INVALIDになる。 |
| 確認条件 | [期限がEのコードがある](verification.md#C025) — 期限がEのコードがある。 / 取り次ぎ役の今をE-1、E、E+1にしてつなぐ。同じコードを2台から同時に送る。 / E-1だけがつなげ、EとE+1はCODE_INVALIDになる。同時の2台は1台だけがpairedになる。 |

#### 取り次ぎ役のコードとスマホの記録

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["取り次ぎ役のコードとスマホの記録"]
  n1["保護するデータ: 取り次ぎ役のコードとスマホの記録。"]
  n2["排他の範囲: PCごとのDurable Objectが1つずつ処理するため、同じPCのコードとスマホの更新は順に行う。"]
  n3["取得順序: コードの確認、コードの使用済み、スマホの行の追加を1つの処理の中で行う。"]
  n4["確保する時点: 要求を受けたときに確保する。"]
  n5["競合の勝敗: 同じコードで同時につないでも、先に処理した1台だけがpairedになり、ほかはCODE_INVALIDになる。"]
  n6["解放する時点: 答えを返す前に保存してから解放する。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
