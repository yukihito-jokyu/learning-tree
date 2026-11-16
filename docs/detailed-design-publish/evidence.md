<!-- generated-by: write-detailed-design-document; body-sha256: 94c303ec900af7eb64b7499e4a4fb3e8db8229a1b50d4e94ceba24613a69f635 -->
# 根拠と未決事項と変更

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **MP4**: 動画のファイルの形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

引き継いだ記述と追加提案を分け、未決の影響と要件変更の判断を辿れるようにする。

## 根拠

<a id="S013"></a>
### requirement/requirement-document.md の684行目

[requirement-document.md 684行目](../requirement/requirement-document.md#L684)

> 学習者は、プロジェクトごとに、見るだけの公開ページを公開し、公開をやめられる。公開する範囲は、プロジェクトのすべての動画か、選んだ元の動画とその派生だけかを選ぶ。見る人は、リンクを知っている人か、合言葉を知っている人かをプロジェクトごとに選ぶ。作成中の動画は載せず、公開後に増えた動画は反映の操作で載せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の684行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の684行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、プロジェクトごとに、見るだけの公開ページを公開し、公開をやめられる。公開する範囲は、プロジェクトのすべての動画か、選んだ元の動画とその派生だけかを選ぶ。見る人は、リンクを知っ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の684行目](diagrams/local-S013.png)

図の原本: [Mermaid](diagrams/local-S013.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S014"></a>
### requirement/requirement-document.md の706行目

[requirement-document.md 706行目](../requirement/requirement-document.md#L706)

> 公開ページを見る人は、公開中のプロジェクトの一覧から選び、動画の再生と帯のマップを見られる。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を見られる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の706行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の706行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 公開ページを見る人は、公開中のプロジェクトの一覧から選び、動画の再生と帯のマップを見られる。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を見られる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の706行目](diagrams/local-S014.png)

図の原本: [Mermaid](diagrams/local-S014.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S020"></a>
### requirement/requirement-document.md の822行目

[requirement-document.md 822行目](../requirement/requirement-document.md#L822)

> 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、YouTubeに上げた動画を画面に埋め込んで再生する。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の822行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の822行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない設定）で自動で上げる。公開ページ（PCとスマホ）、P…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の822行目](diagrams/local-S020.png)

図の原本: [Mermaid](diagrams/local-S020.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S026"></a>
### requirement/requirement-document.md の1283行目

[requirement-document.md 1283行目](../requirement/requirement-document.md#L1283)

> > アップロード=PCアプリが自動で行う、埋め込む画面=公開ページ(PC)・公開ページ(スマホ)・PCアプリ・スマホアプリ、YouTubeでの公開の設定=限定公開、アップロードの時期=公開・反映のとき

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / decision

#### requirement/requirement-document.md の1283行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の1283行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: decision"]
  n3["引用: &gt; アップロード=PCアプリが自動で行う、埋め込む画面=公開ページ(PC)・公開ページ(スマホ)・PCアプリ・スマホアプリ、YouTubeでの公開の設定=限定公開、アップロードの時期=…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の1283行目](diagrams/local-S026.png)

図の原本: [Mermaid](diagrams/local-S026.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S027"></a>
### requirement/requirement-document.md の1307行目

[requirement-document.md 1307行目](../requirement/requirement-document.md#L1307)

> > スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ、削除から30日後のYouTubeの動画=非公開のまま残す、公開をやめたときのYouTubeの動画=非公開にする

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / decision

#### requirement/requirement-document.md の1307行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の1307行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: decision"]
  n3["引用: &gt; スマホからPCへの経路=Claude Remote Controlを使わず取り次ぎ役を通してPCアプリが受け付ける案で確定、動画の中身の手直し=画面と指示で直すことが可能PCと同じ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の1307行目](diagrams/local-S027.png)

図の原本: [Mermaid](diagrams/local-S027.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S032"></a>
### basic-design/basic-design-document.md の383行目

[basic-design-document.md 383行目](../basic-design/basic-design-document.md#L383)

> 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、上げた動画をYouTubeの再生の枠として画面に埋め込んで再生する。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の383行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の383行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の383行目](diagrams/local-S032.png)

図の原本: [Mermaid](diagrams/local-S032.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S035"></a>
### basic-design/basic-design-document.md の537行目

[basic-design-document.md 537行目](../basic-design/basic-design-document.md#L537)

> 公開ページは、公開中のプロジェクトの一覧と、YouTubeの動画を埋め込んだ再生の枠とマップの画面だけを持つ。合言葉を知っている人に限ったプロジェクトは、開く前に合言葉を聞く。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を示す。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の537行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の537行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 公開ページは、公開中のプロジェクトの一覧と、YouTubeの動画を埋め込んだ再生の枠とマップの画面だけを持つ。合言葉を知っている人に限ったプロジェクトは、開く前に合言葉を聞く。スマホで…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の537行目](diagrams/local-S035.png)

図の原本: [Mermaid](diagrams/local-S035.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S042"></a>
### basic-design/basic-design-document.md の696行目

[basic-design-document.md 696行目](../basic-design/basic-design-document.md#L696)

> プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTubeの動画の識別の一覧を持つ。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の696行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の696行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTu…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の696行目](diagrams/local-S042.png)

図の原本: [Mermaid](diagrams/local-S042.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S046"></a>
### basic-design/basic-design-document.md の815行目

[basic-design-document.md 815行目](../basic-design/basic-design-document.md#L815)

> 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検索エンジンに載せない印を付けて返し、YouTubeの再生の枠を埋め込んで動画を見せる。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の815行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の815行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の815行目](diagrams/local-S046.png)

図の原本: [Mermaid](diagrams/local-S046.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S047"></a>
### basic-design/basic-design-document.md の834行目

[basic-design-document.md 834行目](../basic-design/basic-design-document.md#L834)

> 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の834行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の834行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の834行目](diagrams/local-S047.png)

図の原本: [Mermaid](diagrams/local-S047.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S050"></a>
### detailed-design/research.md の8行目

[research.md 8行目](../detailed-design/research.md#L8)

> - 要約2（YouTube・Cloudflare）：videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位、未審査のプロジェクトからの動画はもう非公開に固定されず、updateにはyoutubeかyoutube.force-sslの範囲が要り、再開できる送信はContent-Range: bytes */大きさの問い合わせで308なら続き・201なら完了・404なら最初からである。埋め込みはRefererで名乗る必要があり、seekToとgetCurrentTimeで操作する。Durable ObjectsはSQLiteの保管なら無料の枠でも使え、休止できるWebSocketの受け取る1通は32MiBまで、WorkersのCPU時間は無料の枠で1回10ミリ秒・有料で既定30秒、Web CryptoはPBKDF2・ECDSA・ECDH・AES-GCM・HKDFに対応し、PagesはX-Robots-Tagを_headersで付けられ、iPhoneのWebプッシュは16.4以上のホーム画面のWebアプリで学習者の操作から許可を求める。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の8行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の8行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約2（YouTube・Cloudflare）：videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位、未審査のプロジェ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の8行目](diagrams/local-S050.png)

図の原本: [Mermaid](diagrams/local-S050.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S052"></a>
### detailed-design/research.md の18行目

[research.md 18行目](../detailed-design/research.md#L18)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の18行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の18行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の18行目](diagrams/local-S052.png)

図の原本: [Mermaid](diagrams/local-S052.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S054"></a>
### detailed-design/research.md の20行目

[research.md 20行目](../detailed-design/research.md#L20)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の20行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の20行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の20行目](diagrams/local-S054.png)

図の原本: [Mermaid](diagrams/local-S054.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S069"></a>
### detailed-design-ops/research.md の23行目

[research.md 23行目](../detailed-design-ops/research.md#L23)

> - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の23行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の23行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Wo…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の23行目](diagrams/local-S069.png)

図の原本: [Mermaid](diagrams/local-S069.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S071"></a>
### detailed-design/research.md の180行目

[research.md 180行目](../detailed-design/research.md#L180)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の180行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の180行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除の…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の180行目](diagrams/local-S071.png)

図の原本: [Mermaid](diagrams/local-S071.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S072"></a>
### detailed-design/research.md の184行目

[research.md 184行目](../detailed-design/research.md#L184)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の184行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の184行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の184行目](diagrams/local-S072.png)

図の原本: [Mermaid](diagrams/local-S072.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S073"></a>
### detailed-design/research.md の189行目

[research.md 189行目](../detailed-design/research.md#L189)

> - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の189行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の189行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.t…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の189行目](diagrams/local-S073.png)

図の原本: [Mermaid](diagrams/local-S073.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S074"></a>
### detailed-design/research.md の192行目

[research.md 192行目](../detailed-design/research.md#L192)

> - 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の192行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の192行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPC…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の192行目](diagrams/local-S074.png)

図の原本: [Mermaid](diagrams/local-S074.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 未決事項

<a id="U025"></a>
### Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】Googleの許可の更新用の鍵が切れる条件（アプリの公開の状態による期限など）と、学習者のアカウントで再開できる送信と設定の変更が資料のとおり動くか。 |
| 検証内容・状態 | 公式の資料を読み、学習者のアカウントで送信を途中で切って再開する。 |
| 採用できる結果 | 更新用の鍵の扱いと、「YouTubeに動画を上げる」・「YouTubeの設定を変える」・「YouTubeのアカウントをつなぐ」の手順が確定する。 |
| 独立して進める範囲 | 公開の処理の状態と順序は進められる。 |
| 確認する担当 | 開発者（試作。調査の結果は調査記録にある） |
| 影響する設計 | [公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…](common.md#D004) — 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開で自動で上げる。公開をやめたときと公開の範囲から外れたときは非公開にし、もう一度公開すると上げ直さずに限定公開へ戻す。削除から30日が過ぎても消さず非公開のまま残す。アップロードは学習者が実際に試して問題がなかった。 公式の資料では、videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位であり、未審査のプロジェクトからの動画はもう非公開に固定されない。 YouTubeの題は動画の題、説明文はプロジェクトの名前と公開ページの住所とし、子ども向けではないと申告する。公開中のプロジェクトでの題の変更・削除・付け替え・手直しは、次の「反映する」まで公開ページとYouTubeに出さない。公開・反映の途中の依頼が失敗または取り消されたときは、全てがdoneになるまで公開ページを更新しない。公開ページのトップには、誰でも見られる（link）プロジェクトだけを載せる（学習者が決めた）。 / 採用: accepted / 検証: unverified<br>[YouTubeに動画を上げる](interfaces.md#IF024) — MP4のファイル、題、説明文、限定公開の設定を送る（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 / YouTubeの動画のIDを返す。 / 認証の失効、1日の上限、送信の失敗、結果の不明、直さないと通らない中身を区別する。201は完了、308は途中、404は送信先の場所の失効、403のquotaExceededと400のuploadLimitExceededは上限（QUOTA_EXCEEDED）、401は認証の失効、400のinvalidTitleとinvalidDescriptionは中身の誤り（INVALID_METADATA。もう一度試しても同じなので、題を直すよう示す）として扱う。 / 入力: file: string 必須 NULL不可, MP4の絶対パス。 / snippet.title: string 必須 NULL不可, videos.titleの<と>を全角の＜と＞に置き換えたもの。100文字以下。YouTubeは<と>を受けない。 / snippet.description: string 必須 NULL不可, プロジェクトの名前と改行と公開ページの住所（https://公開の住所/p/<slug>）。公開していないときは名前だけ。動画の声（本体のvideos.voice）がVOICEVOXの話者なら、最後に話者の表記の行を足す（表記は声の詳細設計の表記の表から作る）。<と>は全角にし、5000バイトを超えるなら、表記の行を残したまま、その前の本文を文字の境で切る。 / status.privacyStatus: string 必須 NULL不可, unlisted固定。 / status.selfDeclaredMadeForKids: boolean 必須 NULL不可, false固定（子ども向けではない）。 / 応答: success: 上げ終えた。 (youtube_video_id: string 必須 NULL不可, YouTubeが返したID。) / quota_exceeded: 1日の上限に当たった。 (code: string 必須 NULL不可, QUOTA_EXCEEDED固定。) / auth_error: 許可が失効した。 (code: string 必須 NULL不可, AUTH_REQUIRED固定。) / failed: 送れなかった。 (detail: string 必須 NULL不可, ログに残す本文。) / unknown: 送った後に答えが届かなかった。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / 最大サイズ: MP4は256GBまでである。<br>[YouTubeの設定を変える](interfaces.md#IF025) — YouTubeの動画のIDと、公開の設定か題を送る。 / 変えた後の値を返す。 / 認証の失効、上限、失敗、不明を区別する。 / 入力: youtube_video_id: string 必須 NULL不可, youtube_uploadsにあるID。 / status.privacyStatus: string 任意 NULL不可, unlistedかprivate。公開の設定を変えるときに送る。 / status.selfDeclaredMadeForKids: boolean 任意 NULL不可, statusを送るときは必ずfalseを送る。 / snippet.title: string 任意 NULL不可, 題を変えるときに送る。<と>は全角にし、100文字以下。 / snippet.description: string 任意 NULL不可, snippetを送るときは、先に読んだ今の説明文を必ず送る。 / snippet.categoryId: string 任意 NULL不可, snippetを送るときは、先に読んだ今の分類を必ず送る（YouTubeの必須）。 / 応答: privacy_changed: 公開の設定を変えた。 (privacy: string 必須 NULL不可, unlistedかprivate。) / title_changed: 題だけを変えた。 () / failed: 変えられなかった。 (code: string 必須 NULL不可, AUTH_REQUIRED・QUOTA_EXCEEDED・NOT_FOUND・INVALID_METADATA・FAILED・RESULT_UNKNOWNのどれか。非公開にする依頼でNOT_FOUNDなら、その依頼はdoneとする（遷移「stopping → unpublished（公開をやめ終えた）」）。) / 最大サイズ: 小さいJSONである。<br>[YouTubeのアカウントをつなぐ](interfaces.md#IF026) — 学習者は先に自分のGoogle Cloudのプロジェクトで、YouTube Data APIを有効にし（gcloudで行える）、同意の画面とデスクトップアプリの種類のOAuthクライアントを管理画面で作り、クライアントのJSONを設定の画面で選ぶ。中核はクライアントのIDと秘密の値をOSの資格情報の保管のyoutube_clientに置く。その後、学習者がブラウザーで許可する。 / つないだチャンネルの名前を返す。 / クライアントのJSONが無いか形が違えばCLIENT_MISSINGとし、ブラウザーを開かない。取りやめ、拒否、失敗を区別する。関数の呼出しであり、終了値は非該当である。 / 入力:  / 応答: connected: 許可を得て、更新用の鍵をOSの資格情報の保管に置いた。 (channel_title: string 必須 NULL不可, チャンネルの名前。) / canceled: 学習者がやめた。 () / failed: 許可を得られなかったか、クライアントのJSONが無い。 (detail: string 必須 NULL不可, 理由。) / 最大サイズ: 非該当。<br>[YouTubeへの送信が半分まで進んでいる](verification.md#C023) — YouTubeへの送信が半分まで進んでいる。 / 接続を切って依頼を失敗にし、もう一度試す。送信が終わっていた場合も試す。 / 途中なら続きから送り、終わっていたなら新しく送らずに動画のIDを記録する。youtube_uploadsにその動画のcurrentの行が1つだけある。 |

#### Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…"]
  n1["未決の内容: 【試作】Googleの許可の更新用の鍵が切れる条件（アプリの公開の状態による期限など）と、学習者のアカウントで再開できる送信と設定の変更が資料のとおり動くか。"]
  n2["検証内容・状態: 公式の資料を読み、学習者のアカウントで送信を途中で切って再開する。"]
  n3["採用できる結果: 更新用の鍵の扱いと、「YouTubeに動画を上げる」・「YouTubeの設定を変える」・「YouTubeのアカウントをつなぐ」の手順が確定する。"]
  n4["影響する設計: 判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開で自動で上げる。公開をやめたとき…"]
  n5["独立して進める範囲: 公開の処理の状態と順序は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…](diagrams/local-U025.png)

図の原本: [Mermaid](diagrams/local-U025.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 変更

本書は本体から分けた。分ける前の変更の記録は本体の詳細設計にある。
