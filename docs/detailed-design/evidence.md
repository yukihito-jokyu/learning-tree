<!-- generated-by: write-detailed-design-document; body-sha256: b9d682d8cdfb6c57614f695d43ffb03f3cf1de3c278dc1a0a06ae7bfc6e2e7cf -->
# 根拠と未決事項と変更

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **FID**: Firebase Installation ID。Firebaseがアプリの入れ物ごとに付ける識別子。
- **UTC**: 協定世界時。日時の基準。
- **MP4**: 動画のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **APK**: Androidのアプリを入れるファイル。
- **HTTP**: Webの通信の取り決め。
- **HTML**: Webページを書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **CSP**: Content-Security-Policy。ページが読み込める先を制限する見出し。
- **HSTS**: いつもHTTPSで開くようブラウザーに指示する見出し（Strict-Transport-Security）。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

引き継いだ記述と追加提案を分け、未決の影響と要件変更の判断を辿れるようにする。

## 根拠

<a id="S001"></a>
### requirement/requirement-document.md の450行目

[requirement-document.md 450行目](../requirement/requirement-document.md#L450)

> 学習者は、動画のまとまりごとにプロジェクトを作り、名前と説明を変え、削除できる。プロジェクト一覧から1つを選ぶと、そのプロジェクトのマップを開く。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の450行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の450行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、動画のまとまりごとにプロジェクトを作り、名前と説明を変え、削除できる。プロジェクト一覧から1つを選ぶと、そのプロジェクトのマップを開く。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の450行目](diagrams/local-S001.png)

図の原本: [Mermaid](diagrams/local-S001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S002"></a>
### requirement/requirement-document.md の469行目

[requirement-document.md 469行目](../requirement/requirement-document.md#L469)

> 学習者は、PCアプリのマップまたはスマホアプリから、題と解説する内容とテンプレートを選んで、元になる動画の作成を頼める。依頼は作成キューに入り、PCのClaude Codeがmotion-deckスキルで動画を作る。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の469行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の469行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、PCアプリのマップまたはスマホアプリから、題と解説する内容とテンプレートを選んで、元になる動画の作成を頼める。依頼は作成キューに入り、PCのClaude Codeがmotio…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の469行目](diagrams/local-S002.png)

図の原本: [Mermaid](diagrams/local-S002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S003"></a>
### requirement/requirement-document.md の488行目

[requirement-document.md 488行目](../requirement/requirement-document.md#L488)

> 学習者は、PCアプリでHTMLの動画を再生できる。マップの帯や切り出し点を選ぶと、その時刻から再生できる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の488行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の488行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、PCアプリでHTMLの動画を再生できる。マップの帯や切り出し点を選ぶと、その時刻から再生できる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の488行目](diagrams/local-S003.png)

図の原本: [Mermaid](diagrams/local-S003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S004"></a>
### requirement/requirement-document.md の506行目

[requirement-document.md 506行目](../requirement/requirement-document.md#L506)

> 学習者は、再生中の動画の時刻と用語を選び、派生用のテンプレートを選んで、その用語を解説する派生の作成を頼める。派生からも同じ操作で、さらに派生を切り出せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の506行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の506行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、再生中の動画の時刻と用語を選び、派生用のテンプレートを選んで、その用語を解説する派生の作成を頼める。派生からも同じ操作で、さらに派生を切り出せる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の506行目](diagrams/local-S004.png)

図の原本: [Mermaid](diagrams/local-S004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S005"></a>
### requirement/requirement-document.md の526行目

[requirement-document.md 526行目](../requirement/requirement-document.md#L526)

> マップは、1本の動画を始まりから終わりまでの帯で表し、切り出した時刻から派生の帯へ枝を出す。帯の上には、動画の始まりの画面と切り出し点の画面を重ねて表示する。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の526行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の526行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: マップは、1本の動画を始まりから終わりまでの帯で表し、切り出した時刻から派生の帯へ枝を出す。帯の上には、動画の始まりの画面と切り出し点の画面を重ねて表示する。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の526行目](diagrams/local-S005.png)

図の原本: [Mermaid](diagrams/local-S005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S006"></a>
### requirement/requirement-document.md の547行目

[requirement-document.md 547行目](../requirement/requirement-document.md#L547)

> 学習者は、マップの枝ごとに、派生の帯を折りたたんで隠し、また開いて表示できる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の547行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の547行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、マップの枝ごとに、派生の帯を折りたたんで隠し、また開いて表示できる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の547行目](diagrams/local-S006.png)

図の原本: [Mermaid](diagrams/local-S006.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S007"></a>
### requirement/requirement-document.md の566行目

[requirement-document.md 566行目](../requirement/requirement-document.md#L566)

> 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&ドロップでは付け替えない。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の566行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の566行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&amp;ドロップでは付け替えない。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の566行目](diagrams/local-S007.png)

図の原本: [Mermaid](diagrams/local-S007.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S008"></a>
### requirement/requirement-document.md の585行目

[requirement-document.md 585行目](../requirement/requirement-document.md#L585)

> 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の585行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の585行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の585行目](diagrams/local-S008.png)

図の原本: [Mermaid](diagrams/local-S008.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S009"></a>
### requirement/requirement-document.md の605行目

[requirement-document.md 605行目](../requirement/requirement-document.md#L605)

> 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には差し込む項目を、書いている位置へ入れられる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の605行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の605行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、AIへの指示文のテンプレートを作り、直し、複製し、削除できる。テンプレートには、帯の用語から派生を作るときに使うものと、元の動画を作るときに使うものの2種類がある。指示文には…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の605行目](diagrams/local-S009.png)

図の原本: [Mermaid](diagrams/local-S009.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S010"></a>
### requirement/requirement-document.md の627行目

[requirement-document.md 627行目](../requirement/requirement-document.md#L627)

> テンプレートはすべてのプロジェクトで共有し、学習者はプロジェクトごとに既定のテンプレートを選べる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の627行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の627行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: テンプレートはすべてのプロジェクトで共有し、学習者はプロジェクトごとに既定のテンプレートを選べる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の627行目](diagrams/local-S010.png)

図の原本: [Mermaid](diagrams/local-S010.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S011"></a>
### requirement/requirement-document.md の645行目

[requirement-document.md 645行目](../requirement/requirement-document.md#L645)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の645行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の645行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の645行目](diagrams/local-S011.png)

図の原本: [Mermaid](diagrams/local-S011.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S012"></a>
### requirement/requirement-document.md の666行目

[requirement-document.md 666行目](../requirement/requirement-document.md#L666)

> 学習者は、動画のメニューから、動画のHTMLをMP4とPowerPointの一方または両方に書き出せる。書き出しは作成キューに入り、終わると知らせる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の666行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の666行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、動画のメニューから、動画のHTMLをMP4とPowerPointの一方または両方に書き出せる。書き出しは作成キューに入り、終わると知らせる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の666行目](diagrams/local-S012.png)

図の原本: [Mermaid](diagrams/local-S012.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S015"></a>
### requirement/requirement-document.md の725行目

[requirement-document.md 725行目](../requirement/requirement-document.md#L725)

> 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の725行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の725行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、PCアプリの設定に出る6けたのコードをスマホアプリに入れて、スマホとPCをつなぐ。つないだスマホは、PCアプリとスマホアプリのどちらからも外せる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の725行目](diagrams/local-S015.png)

図の原本: [Mermaid](diagrams/local-S015.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S016"></a>
### requirement/requirement-document.md の744行目

[requirement-document.md 744行目](../requirement/requirement-document.md#L744)

> 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して頼む。依頼はPCの作成キューに入り、スマホでも作成中と待ちの依頼を見て、取り消し、失敗した依頼をもう一度試せる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の744行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の744行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、スマホアプリで作成を頼める。元の動画は、プロジェクトを選び、題と解説する内容とテンプレートを指定して頼む。派生は、プロジェクトと動画を選び、用語と時刻とテンプレートを指定して…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の744行目](diagrams/local-S016.png)

図の原本: [Mermaid](diagrams/local-S016.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S017"></a>
### requirement/requirement-document.md の767行目

[requirement-document.md 767行目](../requirement/requirement-document.md#L767)

> PCアプリ、スマホアプリ、公開ページのすべての画面に、明るい表示と暗い表示を用意する。学習者は設定の「表示」で、端末に合わせる・明・暗を選べる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の767行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の767行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: PCアプリ、スマホアプリ、公開ページのすべての画面に、明るい表示と暗い表示を用意する。学習者は設定の「表示」で、端末に合わせる・明・暗を選べる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の767行目](diagrams/local-S017.png)

図の原本: [Mermaid](diagrams/local-S017.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S018"></a>
### requirement/requirement-document.md の786行目

[requirement-document.md 786行目](../requirement/requirement-document.md#L786)

> PCアプリは、左のメニューからプロジェクト、テンプレート、作成キュー、Web公開、設定の画面へ移る。左のメニューは窓の高さで固定し、右の領域だけをスクロールする。左のメニューにポインターを重ねても下線を引かない。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の786行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の786行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: PCアプリは、左のメニューからプロジェクト、テンプレート、作成キュー、Web公開、設定の画面へ移る。左のメニューは窓の高さで固定し、右の領域だけをスクロールする。左のメニューにポインタ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の786行目](diagrams/local-S018.png)

図の原本: [Mermaid](diagrams/local-S018.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S019"></a>
### requirement/requirement-document.md の804行目

[requirement-document.md 804行目](../requirement/requirement-document.md#L804)

> PCアプリは、このPCのClaude CodeとAgent Client Protocolでつながっているかを画面に示す。動画はこのPCの資源で作る。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の804行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の804行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: PCアプリは、このPCのClaude CodeとAgent Client Protocolでつながっているかを画面に示す。動画はこのPCの資源で作る。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の804行目](diagrams/local-S019.png)

図の原本: [Mermaid](diagrams/local-S019.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S021"></a>
### requirement/requirement-document.md の846行目

[requirement-document.md 846行目](../requirement/requirement-document.md#L846)

> 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Codeに直しを頼むことの両方ができる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の846行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の846行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: 学習者は、PCアプリとスマホアプリのどちらでも、動画のメニューから動画の中身を手直しできる。場面の文字やナレーションの文を画面で直接直すことと、直したいことを書いてClaude Cod…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の846行目](diagrams/local-S021.png)

図の原本: [Mermaid](diagrams/local-S021.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S022"></a>
### requirement/requirement-document.md の919行目

[requirement-document.md 919行目](../requirement/requirement-document.md#L919)

> ### 品質の目標と確認方法をどう定めるか（マップの表示速度、1本を作る時間、稼働時間、ファイルの退避、ログの保管、キーボード操作）。試作を使ってから決める。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の919行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の919行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: ### 品質の目標と確認方法をどう定めるか（マップの表示速度、1本を作る時間、稼働時間、ファイルの退避、ログの保管、キーボード操作）。試作を使ってから決める。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の919行目](diagrams/local-S022.png)

図の原本: [Mermaid](diagrams/local-S022.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S023"></a>
### requirement/requirement-document.md の880行目

[requirement-document.md 880行目](../requirement/requirement-document.md#L880)

> スマホは、PCに出る期限付きのコードでつないだ端末だけが依頼を送れる。合言葉を知っている人に限ったプロジェクトの公開ページは、合言葉が合わなければ見せない。YouTubeの限定公開の動画は、リンクを知っていれば合言葉なしでも見られる。

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の880行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の880行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: スマホは、PCに出る期限付きのコードでつないだ端末だけが依頼を送れる。合言葉を知っている人に限ったプロジェクトの公開ページは、合言葉が合わなければ見せない。YouTubeの限定公開の動…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の880行目](diagrams/local-S023.png)

図の原本: [Mermaid](diagrams/local-S023.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S024"></a>
### requirement/requirement-document.md の910行目

[requirement-document.md 910行目](../requirement/requirement-document.md#L910)

> - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 · 発言1）](#src-01)）

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の910行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の910行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: - PCアプリはGo Wailsで作り、Agent Client ProtocolでこのPCのClaude Codeを使って動画を作る。（根拠: [最初の要望（貼り付けた文）（会話 ·…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の910行目](diagrams/local-S024.png)

図の原本: [Mermaid](diagrams/local-S024.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S025"></a>
### requirement/requirement-document.md の1299行目

[requirement-document.md 1299行目](../requirement/requirement-document.md#L1299)

> > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / decision

#### requirement/requirement-document.md の1299行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の1299行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: decision"]
  n3["引用: &gt; 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の1299行目](diagrams/local-S025.png)

図の原本: [Mermaid](diagrams/local-S025.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S028"></a>
### basic-design/basic-design-document.md の275行目

[basic-design-document.md 275行目](../basic-design/basic-design-document.md#L275)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の275行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の275行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の275行目](diagrams/local-S028.png)

図の原本: [Mermaid](diagrams/local-S028.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S029"></a>
### basic-design/basic-design-document.md の293行目

[basic-design-document.md 293行目](../basic-design/basic-design-document.md#L293)

> Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の293行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の293行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながって…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の293行目](diagrams/local-S029.png)

図の原本: [Mermaid](diagrams/local-S029.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S030"></a>
### basic-design/basic-design-document.md の330行目

[basic-design-document.md 330行目](../basic-design/basic-design-document.md#L330)

> 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の330行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の330行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の330行目](diagrams/local-S030.png)

図の原本: [Mermaid](diagrams/local-S030.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S031"></a>
### basic-design/basic-design-document.md の366行目

[basic-design-document.md 366行目](../basic-design/basic-design-document.md#L366)

> MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を動画のフォルダに対して直接実行する案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の366行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の366行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: MP4（動画ファイルの形式）とPowerPointへの書き出しは、作成キューの処理役が、motion-deckの書き出しの命令（MP4はrender、PowerPointはpptx）を…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の366行目](diagrams/local-S031.png)

図の原本: [Mermaid](diagrams/local-S031.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S033"></a>
### basic-design/basic-design-document.md の482行目

[basic-design-document.md 482行目](../basic-design/basic-design-document.md#L482)

> PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちらも、帯や切り出し点を選んだ時刻へ移し、再生している位置を読み取って、帯の再生した部分の色とマップの再生位置の印を更新する案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の482行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の482行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: PCアプリは、YouTubeに上げた動画をYouTubeの再生の枠として埋め込み、まだ上げていない動画はmotion-deckで作った動画のHTMLをアプリの中の再生の枠で開く。どちら…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の482行目](diagrams/local-S033.png)

図の原本: [Mermaid](diagrams/local-S033.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S034"></a>
### basic-design/basic-design-document.md の500行目

[basic-design-document.md 500行目](../basic-design/basic-design-document.md#L500)

> マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し点の時刻と選んでいる用語の印、灰色の点線は作成中の帯を表す。選んでいる用語の印と切り出し点に黒は使わない。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の500行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の500行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: マップの色は次のように意味を決める。薄い青はまだ再生していない帯、晴天のブランドの青は再生した部分と再生中の帯の枠、濃い青は再生位置の印と選んでいる切り出し点の縁、リンクの青は切り出し…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の500行目](diagrams/local-S034.png)

図の原本: [Mermaid](diagrams/local-S034.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S036"></a>
### basic-design/basic-design-document.md の555行目

[basic-design-document.md 555行目](../basic-design/basic-design-document.md#L555)

> 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホアプリでも、取り次ぎ役を通して同じ画面と操作を使える案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の555行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の555行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 動画のメニューの「手直し」で、場面ごとの文字とナレーションの文を一覧で示し、その場で直せるようにする。あわせて、直したいことを書いてClaude Codeに直しを頼む入力も置く。スマホ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の555行目](diagrams/local-S036.png)

図の原本: [Mermaid](diagrams/local-S036.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S037"></a>
### basic-design/basic-design-document.md の609行目

[basic-design-document.md 609行目](../basic-design/basic-design-document.md#L609)

> 動画のHTML・音声・書き出したMP4とPowerPointは、プロジェクトごとのフォルダに置く。プロジェクト、動画の親子の関係、テンプレート、作成の依頼、公開の設定、つないだスマホ、YouTubeに上げた動画の識別は、1つのファイルで動く組み込みのデータベースのSQLiteを使ったアプリの記録に置く案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の609行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の609行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 動画のHTML・音声・書き出したMP4とPowerPointは、プロジェクトごとのフォルダに置く。プロジェクト、動画の親子の関係、テンプレート、作成の依頼、公開の設定、つないだスマホ、…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の609行目](diagrams/local-S037.png)

図の原本: [Mermaid](diagrams/local-S037.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S038"></a>
### basic-design/basic-design-document.md の627行目

[basic-design-document.md 627行目](../basic-design/basic-design-document.md#L627)

> 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の627行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の627行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 動画は1つのプロジェクトに属する。派生の動画は、切り出し元の動画、切り出した時刻、用語を持ち、元の動画はこれらを持たない。マップは、この関係をたどって帯と枝を組み立てる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の627行目](diagrams/local-S038.png)

図の原本: [Mermaid](diagrams/local-S038.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S039"></a>
### basic-design/basic-design-document.md の644行目

[basic-design-document.md 644行目](../basic-design/basic-design-document.md#L644)

> 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの中のファイルを消す。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の644行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の644行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 動画を削除すると、その動画と一緒に消える派生に、削除した日時の印を付けてマップから隠す。30日の間は元に戻せ、元に戻すと関係も位置もそのまま戻る。30日が過ぎた動画は、記録とフォルダの…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の644行目](diagrams/local-S039.png)

図の原本: [Mermaid](diagrams/local-S039.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S040"></a>
### basic-design/basic-design-document.md の662行目

[basic-design-document.md 662行目](../basic-design/basic-design-document.md#L662)

> 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の662行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の662行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の662行目](diagrams/local-S040.png)

図の原本: [Mermaid](diagrams/local-S040.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S041"></a>
### basic-design/basic-design-document.md の679行目

[basic-design-document.md 679行目](../basic-design/basic-design-document.md#L679)

> テンプレートは、派生用と元の動画用の種類と、下書きか保存済みかを持ち、すべてのプロジェクトで共有する。プロジェクトは、種類ごとに既定のテンプレートを1つずつ指す案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の679行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の679行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: テンプレートは、派生用と元の動画用の種類と、下書きか保存済みかを持ち、すべてのプロジェクトで共有する。プロジェクトは、種類ごとに既定のテンプレートを1つずつ指す案とする。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の679行目](diagrams/local-S041.png)

図の原本: [Mermaid](diagrams/local-S041.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S043"></a>
### basic-design/basic-design-document.md の713行目

[basic-design-document.md 713行目](../basic-design/basic-design-document.md#L713)

> PCアプリの設定に出す6けたのコードは10分の期限を持つ。コードで取り次ぎ役につないだスマホには、そのスマホだけの鍵を渡し、PCアプリはつないだスマホの記録を持つ。スマホを外すと、その鍵を使えなくする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の713行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の713行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: PCアプリの設定に出す6けたのコードは10分の期限を持つ。コードで取り次ぎ役につないだスマホには、そのスマホだけの鍵を渡し、PCアプリはつないだスマホの記録を持つ。スマホを外すと、その…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の713行目](diagrams/local-S043.png)

図の原本: [Mermaid](diagrams/local-S043.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S044"></a>
### basic-design/basic-design-document.md の777行目

[basic-design-document.md 777行目](../basic-design/basic-design-document.md#L777)

> 作成の処理役は、Agent Client Protocol（エディターなどのアプリとAIのエージェントの間で、指示と結果をやり取りする取り決め）で、このPCのClaude Codeに依頼ごとに新しいセッションを開く。セッションにはプロジェクトのフォルダを作業の場所として渡し、依頼に写した指示文を送る案とする。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の777行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の777行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: 作成の処理役は、Agent Client Protocol（エディターなどのアプリとAIのエージェントの間で、指示と結果をやり取りする取り決め）で、このPCのClaude Codeに依…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の777行目](diagrams/local-S044.png)

図の原本: [Mermaid](diagrams/local-S044.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S045"></a>
### basic-design/basic-design-document.md の797行目

[basic-design-document.md 797行目](../basic-design/basic-design-document.md#L797)

> PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているときだけPCへ渡して、PCの答えを返す。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の797行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の797行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: PCアプリは起動している間、取り次ぎ役へ外向きにつないだままにする。スマホアプリは、依頼、プロジェクトと動画の一覧、キューの状況を取り次ぎ役に頼み、取り次ぎ役はPCにつながっているとき…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![basic-design/basic-design-document.md の797行目](diagrams/local-S045.png)

図の原本: [Mermaid](diagrams/local-S045.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S048"></a>
### detailed-design/research.md の16行目

[research.md 16行目](research.md#L16)

> - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の16行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の16行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の16行目](diagrams/local-S048.png)

図の原本: [Mermaid](diagrams/local-S048.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S049"></a>
### detailed-design/research.md の7行目

[research.md 7行目](research.md#L7)

> - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の7行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の7行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（No…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の7行目](diagrams/local-S049.png)

図の原本: [Mermaid](diagrams/local-S049.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S051"></a>
### detailed-design/research.md の17行目

[research.md 17行目](research.md#L17)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cloudflareは学習者のアカウントに無料の枠で配備する。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の17行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の17行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cl…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の17行目](diagrams/local-S051.png)

図の原本: [Mermaid](diagrams/local-S051.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S052"></a>
### detailed-design/research.md の18行目

[research.md 18行目](research.md#L18)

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

<a id="S053"></a>
### detailed-design/research.md の19行目

[research.md 19行目](research.md#L19)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の19行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の19行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の19行目](diagrams/local-S053.png)

図の原本: [Mermaid](diagrams/local-S053.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S054"></a>
### detailed-design/research.md の20行目

[research.md 20行目](research.md#L20)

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

<a id="S055"></a>
### detailed-design/research.md の21行目

[research.md 21行目](research.md#L21)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の21行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の21行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の21行目](diagrams/local-S055.png)

図の原本: [Mermaid](diagrams/local-S055.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S056"></a>
### detailed-design/research.md の10行目

[research.md 10行目](research.md#L10)

> - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の10行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の10行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-a…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の10行目](diagrams/local-S056.png)

図の原本: [Mermaid](diagrams/local-S056.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S057"></a>
### detailed-design/research.md の102行目

[research.md 102行目](research.md#L102)

> - 確かめた方法：このPCのlocal-ttsのスキルの説明を読んだ。動く環境の欄の要約：Apple SiliconのMac（OmniVoice・VoxCPM2はMPS、S2はMetal）、またはWindows 10/11とNVIDIAのGPU（OmniVoice・VoxCPM2はCUDA 12.8版のPyTorch、S2はCUDA 12.4以上で組み立てる）で動き、uvとFFmpegが要る。導入にはHugging Faceへの接続、S2の組み立てにはGit・CMake・WindowsではVisual Studio C++・MacではXcode Command Line Tools・GitHubへの接続が要る。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の102行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の102行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 確かめた方法：このPCのlocal-ttsのスキルの説明を読んだ。動く環境の欄の要約：Apple SiliconのMac（OmniVoice・VoxCPM2はMPS、S2はMeta…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の102行目](diagrams/local-S057.png)

図の原本: [Mermaid](diagrams/local-S057.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S058"></a>
### detailed-design/research.md の23行目

[research.md 23行目](research.md#L23)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：追加の提案と起動の試験（2回目の質問）。追加の提案のうち、スマホアプリの画像はPCから受け取る、合言葉の間違いは見る人の住所ごとに数える、作業フォルダを変えても既存のプロジェクトは動かさない、画面での手直しの保存をスマホから受けるかは既定のAIの接続で判定する、の4つをそのまま採用する。接続の部品を起動する試験は、試作の段階まで行わない。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の23行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の23行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：追加の提案と起動の試験（2回目の質問）。追加の提案のうち、スマホアプリの画像はPCから受け取る、合言葉の間違いは見る人の住…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の23行目](diagrams/local-S058.png)

図の原本: [Mermaid](diagrams/local-S058.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S059"></a>
### detailed-design/research.md の11行目

[research.md 11行目](research.md#L11)

> - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の11行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の11行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の11行目](diagrams/local-S059.png)

図の原本: [Mermaid](diagrams/local-S059.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S060"></a>
### detailed-design/research.md の12行目

[research.md 12行目](research.md#L12)

> - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の12行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の12行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openと…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の12行目](diagrams/local-S060.png)

図の原本: [Mermaid](diagrams/local-S060.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S061"></a>
### detailed-design/research.md の160行目

[research.md 160行目](research.md#L160)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の160行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の160行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の160行目](diagrams/local-S061.png)

図の原本: [Mermaid](diagrams/local-S061.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S062"></a>
### detailed-design/research.md の161行目

[research.md 161行目](research.md#L161)

> - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の161行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の161行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の161行目](diagrams/local-S062.png)

図の原本: [Mermaid](diagrams/local-S062.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S063"></a>
### detailed-design/research.md の163行目

[research.md 163行目](research.md#L163)

> - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の163行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の163行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-p…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の163行目](diagrams/local-S063.png)

図の原本: [Mermaid](diagrams/local-S063.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S064"></a>
### detailed-design/research.md の167行目

[research.md 167行目](research.md#L167)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の167行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の167行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の167行目](diagrams/local-S064.png)

図の原本: [Mermaid](diagrams/local-S064.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S065"></a>
### detailed-design/research.md の170行目

[research.md 170行目](research.md#L170)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の170行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の170行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の170行目](diagrams/local-S065.png)

図の原本: [Mermaid](diagrams/local-S065.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S066"></a>
### detailed-design/research.md の172行目

[research.md 172行目](research.md#L172)

> - 調査（2026-11-15、Googleの公式資料 https://developers.google.com/youtube/data/guides/auth/installed-apps と https://docs.cloud.google.com/sdk/gcloud/reference/iam/oauth-clients/create）：YouTubeの許可には、学習者のGoogle Cloudのプロジェクトで、YouTube Data APIの有効化、同意の画面、デスクトップアプリの種類のOAuthクライアントが要る。gcloudでログイン（gcloud auth login）、プロジェクトの作成（gcloud projects create）、APIの有効化（gcloud services enable youtube.googleapis.com）はできる。同意の画面とデスクトップアプリのクライアントを作る公式の命令は見つからず（gcloud iam oauth-clientsは従業員の認証の連携用である）、管理画面のGoogle Auth platformのClientsで作り、クライアントのJSONをダウンロードする。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の172行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の172行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-15、Googleの公式資料 https://developers.google.com/youtube/data/guides/auth/installed…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の172行目](diagrams/local-S066.png)

図の原本: [Mermaid](diagrams/local-S066.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S067"></a>
### detailed-design-ops/research.md の27行目

[research.md 27行目](../detailed-design-ops/research.md#L27)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の27行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の27行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の27行目](diagrams/local-S067.png)

図の原本: [Mermaid](diagrams/local-S067.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S068"></a>
### detailed-design-ops/research.md の49行目

[research.md 49行目](../detailed-design-ops/research.md#L49)

> - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の49行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の49行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の49行目](diagrams/local-S068.png)

図の原本: [Mermaid](diagrams/local-S068.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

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

<a id="S070"></a>
### detailed-design/research.md の178〜185行目

[research.md 178行目](research.md#L178)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
> - 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の178〜185行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の178〜185行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の178〜185行目](diagrams/local-S070.png)

図の原本: [Mermaid](diagrams/local-S070.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S071"></a>
### detailed-design/research.md の186〜194行目

[research.md 186行目](research.md#L186)

> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。
> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。
> - 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。
> - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。
> - 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。
> - 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。
> - 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。
> - 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。
> - 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の186〜194行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の186〜194行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/bill…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の186〜194行目](diagrams/local-S071.png)

図の原本: [Mermaid](diagrams/local-S071.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S072"></a>
### detailed-design/research.md の195〜196行目

[research.md 195行目](research.md#L195)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の195〜196行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の195〜196行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の195〜196行目](diagrams/local-S072.png)

図の原本: [Mermaid](diagrams/local-S072.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 未決事項

<a id="U001"></a>
### 品質の目標と確認方法をどう決めるか

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【質問】品質の目標と確認方法（マップの表示速度、1本を作る時間、稼働時間、ファイルの退避、ログと完了・取り消し済みの依頼の記録を残す期間、キーボード操作の範囲）をどう決めるか。要件どおり試作を使ってから決める。 |
| 検証内容・状態 | 試作を使い、各項目の目標の値と測り方を学習者に決めてもらう。 |
| 採用できる結果 | 各項目に値と測り方が決まり、要件定義書の品質の節に反映できる。 |
| 独立して進める範囲 | 全ての機能の設計は目標の値に依らず進められる。 |
| 確認する担当 | 学習者（質問） |
| 影響する設計 | [性能・可用性・運用・アクセシビリティの目標値と確認方法を定める](verification.md#R022) — 性能・可用性・運用・アクセシビリティの目標値と確認方法を定める。<br>[品質の目標が未決「品質の目標と確認方法をどう決めるか」で決まって…](verification.md#C039) — 品質の目標が未決「品質の目標と確認方法をどう決めるか」で決まっている。 / 決まった目標の測り方で測る。 / 目標の値を満たすかを記録する。目標が決まるまでこの確認は行わない。<br>[requests](data.md#T004) — 作成の依頼を持つ。指示文は作った時点の写しである。 / 状態の変更は1行の条件付き更新（WHERE state=? AND revision=?）で行う。 / 完了・失敗・取り消し済みの行を残す期間は未決「品質の目標と確認方法をどう決めるか」で決める。プロジェクトの削除で消える。<br>[request_logs](data.md#T005) — 依頼ごとのログを持つ。 / 追記だけを行う。 / 依頼とともに消える。保管の期間は未決「品質の目標と確認方法をどう決めるか」で決める。 |

#### 品質の目標と確認方法をどう決めるか

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["品質の目標と確認方法をどう決めるか"]
  n1["未決の内容: 【質問】品質の目標と確認方法（マップの表示速度、1本を作る時間、稼働時間、ファイルの退避、ログと完了・取り消し済みの依頼の記録を残す期間、キーボード操作の範囲）をどう決めるか。要…"]
  n2["検証内容・状態: 試作を使い、各項目の目標の値と測り方を学習者に決めてもらう。"]
  n3["採用できる結果: 各項目に値と測り方が決まり、要件定義書の品質の節に反映できる。"]
  n4["影響する設計: 要件「性能・可用性・運用・アクセシビリティの目標値と確認方法を定める」 性能・可用性・運用・アクセシビリティの目標値と確認方法を定める。 / 確認条件「品質の目標が未決「品質の…"]
  n5["独立して進める範囲: 全ての機能の設計は目標の値に依らず進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![品質の目標と確認方法をどう決めるか](diagrams/local-U001.png)

図の原本: [Mermaid](diagrams/local-U001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U026"></a>
### Windowsの画面とAndroidのアプリの画面とiPhone…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】Windowsの画面（wails.localhost、WebView2）とAndroidのアプリの画面（https://wails.localhost、WebView）とiPhoneのアプリで、YouTubeの限定公開の動画を埋め込んで再生し、seekToとgetCurrentTimeで操作できるか。macOSで確かめた方法（中核が127.0.0.1で配る埋め込みのページを画面のiframeで開き、位置をpostMessageで送る）が使えない端末では、別の方法を確かめる。 |
| 検証内容・状態 | AndroidとWindowsのPCで試作の画面を作り、限定公開の動画で試す。macOSは試作で確かめた。iPhoneは試さない（学習者の決定。根拠「detailed-design-ops/research.md の27行目」）。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsは確かめないまま、Androidだけを確かめる。 |
| 採用できる結果 | AndroidとWindowsの埋め込みの方法が決まる。iPhoneは確かめていないと記録に残る。 |
| 独立して進める範囲 | HTMLの再生とマップの表示は進められる。 |
| 確認する担当 | 開発者（試作。調査の結果は調査記録にある） |
| 影響する設計 | [動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…](common.md#D014) — 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で上がっていれば埋め込みの再生の枠で、そうでなければ動画のHTMLで行う。スマホアプリと公開ページは埋め込みだけを使う。PCアプリでは、動画のHTMLを画面と同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読む。ファイルはAssetOptions.Handlerがos.Openとhttp.ServeContentで配る（範囲の要求に答える。GoのFileServerはindex.htmlへの転送がwails://の中でたどられないため使わない）。YouTubeの埋め込みは、wails://localhostのページではRefererが無くエラー153になるため、中核がこのPCの中だけ（127.0.0.1の空いているポート）で配る埋め込みだけのページを画面のiframeで開き、位置はpostMessageで画面に送る（追加の提案）。macOSで試作して確かめた。Windowsでの同じ方法と限定公開の動画は未決「Windowsの画面とAndroidのアプリの画面とiPhone…」で確かめる。 / 採用: proposed / 検証: unverified<br>[動画を再生し再生した範囲を記録する](features.md#F010) — 動画を見ながら用語に気付き、帯の上でどこまで見たかを分かるようにする。<br>[YouTubeに今の版が限定公開で上がった動画と、上げていない動…](verification.md#C031) — YouTubeに今の版が限定公開で上がった動画と、上げていない動画がある。 / PCアプリで両方の切り出し点を選び、再生して止め、開き直す。 / 前者は埋め込み、後者はHTMLで開き、どちらも切り出し点の時刻から始まる。再生した範囲が帯に残る。スマホでは後者に「PCで公開すると見られます」と出る。 |

#### Windowsの画面とAndroidのアプリの画面とiPhone…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Windowsの画面とAndroidのアプリの画面とiPhone…"]
  n1["未決の内容: 【試作】Windowsの画面（wails.localhost、WebView2）とAndroidのアプリの画面（https://wails.localhost、WebView）と…"]
  n2["検証内容・状態: AndroidとWindowsのPCで試作の画面を作り、限定公開の動画で試す。macOSは試作で確かめた。iPhoneは試さない（学習者の決定。根拠「detailed-des…"]
  n3["採用できる結果: AndroidとWindowsの埋め込みの方法が決まる。iPhoneは確かめていないと記録に残る。"]
  n4["影響する設計: 判断「動画の再生は、その動画の今の内容の版がYouTubeに限定公開で…」 動画の再生は、その動画の今の内容の版がYouTubeに限定公開で上がっていれば埋め込みの再生の枠で、…"]
  n5["独立して進める範囲: HTMLの再生とマップの表示は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![Windowsの画面とAndroidのアプリの画面とiPhone…](diagrams/local-U026.png)

図の原本: [Mermaid](diagrams/local-U026.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U030"></a>
### Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】Androidのアプリで、端末の暗号化した保管（WailsのMobile.SecureSet）に置いたスマホの鍵が、日を空けても、アプリを入れ直しても（同じ署名のAPKで上書きするとき）残るか。 |
| 検証内容・状態 | Androidの実機でつないで、日を空けて開く。新しい版のAPKを上書きで入れて開く。iPhoneは試さない（根拠「detailed-design-ops/research.md の27行目」）。 2026-11-16に、同じ署名の新しい版のAPKを上書きで入れて開き、前の日の23:30につないだ鍵が残っていて、PCに確かめる操作が通ることを確かめた。日を空けて開く確認だけが残る。 |
| 採用できる結果 | 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 |
| 独立して進める範囲 | 取り次ぎ役の鍵の確認は進められる。 |
| 確認する担当 | 開発者（試作。調査の結果は調査記録にある） |
| 影響する設計 | [取り次ぎ役と公開ページは学習者のCloudflareのアカウント…](common.md#D002) — 取り次ぎ役と公開ページは学習者のCloudflareのアカウントに無料の枠で置き、スマホアプリはWails v3で作るAndroidとiPhoneのアプリとする（学習者が選んだ。初めはホーム画面に置くWebアプリだった）。スマホアプリはApp StoreとGoogle Playに出さず、AndroidはMacで作ったAPKを直接入れ、iPhoneは無料のアカウントで入れる。実機で確かめるのはAndroidだけとする。 取り次ぎ役と合言葉の確かめをWorkers、PCの常時の接続をDurable Objects、公開ページを同じWorkerの静的ファイル（変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）、スマホへの知らせをFirebase Cloud Messaging（FCM）のHTTP v1とする。FCMは、学習者のFirebaseのプロジェクトのサービスアカウントの鍵で送る。 住所は公開の住所の1つとし、公開ページ・PCとの接続・公開の窓口・スマホアプリの操作の窓口を、経路で分けて1つのWorkerで受ける（学習者が決めた。初めはスマホアプリの窓口をアプリの住所に分けていたが、スマホアプリがWebアプリだった頃の理由で、ネイティブのアプリにしてから要らなくなった）。住所はCloudflareのアカウントにあるゾーンの中で配備の命令の引数で決め、ゾーンのネームサーバーはCloudflareにする（基盤ではstudy.yukihi.tokyo）。 / 採用: accepted / 検証: unverified<br>[スマホとPCをつなぐ・外す](features.md#F016) — つないだスマホからだけPCに依頼を送れるようにする。<br>[スマホアプリを作って入れ、公開ページを配る](features.md#F023) — スマホアプリを学習者の端末に入れて知らせを受けられるようにし、公開ページを安全に配って新しい版に切り替える。<br>[スマホアプリ キューと設定](ui.md#UI013) — CODE_INVALIDは「コードが違うか期限が切れています」と示す。 / 失敗した依頼があれば印を付ける。<br>[phone_storage](data.md#T026) — スマホアプリが端末に持つ値である。スマホの鍵はアプリの中のGoが端末の暗号化した保管（WailsのMobile.SecureSet、名前learning-tree.device）に1つのJSONで置き、画面には渡さない。表示の明暗だけは画面の保管（localStorage）に置く。公開ページは端末に何も保存しない。 / 1項目ずつ書き換える。 / 外したとき（「スマホの操作を取り次ぐ」のop=unpair_selfか、UNAUTHORIZEDを受けたとき）にdevice_idとdevice_tokenを消す。 |

#### Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…"]
  n1["未決の内容: 【試作】Androidのアプリで、端末の暗号化した保管（WailsのMobile.SecureSet）に置いたスマホの鍵が、日を空けても、アプリを入れ直しても（同じ署名のAPKで…"]
  n2["検証内容・状態: Androidの実機でつないで、日を空けて開く。新しい版のAPKを上書きで入れて開く。iPhoneは試さない（根拠「detailed-design-ops/research.…"]
  n3["採用できる結果: 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。"]
  n4["影響する設計: 判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」 取り次ぎ役と公開ページは学習者のCloudflareのアカウントに無料の枠で置き、スマホアプリはWa…"]
  n5["独立して進める範囲: 取り次ぎ役の鍵の確認は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](diagrams/local-U030.png)

図の原本: [Mermaid](diagrams/local-U030.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U032"></a>
### WindowsのPCで、Wails v3の画面、go-keyri…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、local-tts（NVIDIAのGPUとCUDAが要る）での声の作成、パスの区切りの違い、作成のAIの設定の分け方（CODEX_HOMEの中のauth.jsonのリンクは権限が要る場合がある）が動くか。 |
| 検証内容・状態 | WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windowsで動くことは確かめないままとし、macOSで確かめた処理だけを動く処理として扱う。 |
| 採用できる結果 | Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。 |
| 独立して進める範囲 | macOSでの全ての機能の設計と実装は進められる。 |
| 確認する担当 | 開発者（試作。調査の結果は調査記録にある） |
| 影響する設計 | [PCアプリはWailsのv3で画面と中核に分け、macOSとWi…](common.md#D005) — PCアプリはWailsのv3（安定版v3.1.0）で画面と中核に分け、macOSとWindowsの両方で動かす（学習者が決めた）。v3を使うことは学習者が決めた。関係と状態はSQLiteのアプリの記録に、動画のファイルはプロジェクトのフォルダに置く。部品は、二重起動の防止にWailsのSingleInstanceOptions、資格情報の保管にgo-keyring、SQLiteにcgoの要らないmodernc.org/sqliteを使う案とする。 プロジェクトのフォルダを置く場所は、初めて起動したときに学習者が選び、設定で変えられる。 このPCに要る道具（Node.js 22以上・FFmpeg・Chrome系のブラウザー・local-ttsのエンジンと声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは入れない（学習者が決めた）。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。新しい版は手元でビルドして置き換え、アプリの記録は起動時に移行する（学習者が決めた）。PCアプリ・スマホアプリ・公開ページの画面はTypeScriptとReactで書いてViteでまとめ、部品を共有する（学習者が決めた）。アプリのデータのフォルダは、macOSでは~/Library/Application Support/<アプリ名>、Windowsでは%APPDATA%\<アプリ名>とし、SQLiteの記録・展開したmotion-deckとlocal-tts・接続の部品・Codexの設定のフォルダ・依頼ごとのログ（logs/requests/<依頼のID>.log）を置く（追加の提案）。 起動と終了の順番、子のプロセス、このPCの中だけの受け口、データのフォルダの中身は「PCアプリを起動し、終了する」と表app_data_folderに従う。 / 採用: proposed / 検証: unverified<br>[MP4とPowerPointに書き出す](features.md#F007) — motion-deckの書き出しをアプリの中から使い、作成のAIとつながっていないときも進める。<br>[motion-deck・local-ttsの命令を実行する](interfaces.md#IF023) — 命令の種類と動画のフォルダを渡す。 / 終了値と出力のファイルの場所を返す。renderは既定でout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは--outの場所のPNGである。標準出力と標準エラーはrequest_logsに残す。 / 終了値0を成功、0以外を失敗とする。起動できないときも失敗とする。 / 入力: command: string 必須 NULL不可, render・pptx・still・timeline・checkのどれか。synthは使わず、声は中核がシーンごとにlocal-ttsで作り、その後にtimelineを呼ぶ。 / folder: string 必須 NULL不可, 動画のフォルダの絶対パス。 / args: array 必須 NULL不可, 命令ごとの追加の引数。stillでは--frames（フレームの一覧）・--out・--no-contact、renderとpptxでは--out。 / 応答: succeeded: 終了値0で終わった。 (outputs: array 必須 NULL不可, できたファイルの絶対パスの一覧。) / exited_nonzero: 0以外で終わったか起動できなかった。 (exit_code: integer 必須 NULL可, 終了値。起動できないときはnull。) / killed: 取り消しで止めた。 () / 最大サイズ: 標準出力と標準エラーは1依頼あたり1MiBまでログに残し、超えた分は先頭と末尾を残す。<br>[PCアプリはGo Wailsで作り、Agent Client P…](verification.md#R024) — PCアプリはGo Wailsで作り、Agent Client ProtocolでClaude Codeを使い、動画はmotion-deckで作り、公開ページは見るだけとする。<br>[作成のAIは、Claude CodeとCodexの2つとし、依頼…](common.md#D007) — 作成のAIは、Claude CodeとCodexの2つとし、依頼ごとに学習者が選ぶ（既定は設定のdefault_agent）。選んだAIに依頼ごとにAgent Client Protocolの新しいセッションを開き、作業の場所をプロジェクトのフォルダ（指示での手直しは直す動画のフォルダ）にする。接続の部品は、Claude Codeは@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Codexは@agentclientprotocol/codex-acp v2.6.0を、それぞれ子のプロセスとして起動し、Goはcoder/acp-go-sdk v0.13.5で話す案とする。セッション・完了・取り消しの形はACPのv1の仕様で確かめた。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない（学習者が決めた）。作り方の説明と作業の道具は、アプリに組み込んだMCPのサーバーとしてsession/newのmcpServersで渡し、スキルのファイルはプロジェクトのフォルダにもユーザーの場所にも置かない（学習者が決めた。スキルのプロンプトを書き換えられる場所に置かないため）。どちらもログインで動き、その道具だけでデッキの検査・声・書き出しを終えられ、進み具合がsession/updateのtool_callとagent_message_chunkで届くことを起動の試験で確かめた。学習者のユーザーの設定（MCPのサーバー・プラグイン・フック・スキル・CLAUDE.md）は作成のAIに読み込ませない。Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空の配列にし、部品を環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動してclaude.aiのコネクターも読み込ませず、Codexの部品は、CODEX_HOMEをアプリのデータのフォルダの中（auth.jsonだけを学習者の~/.codex/auth.jsonへのリンクにする）、HOMEを空のフォルダにし、CODEX_CONFIGでplugins・apps・browser_use・browser_use_external・computer_use・in_app_browser・hooks・image_generation・remote_plugin・skill_mcp_dependency_install・goalsをfalseにして起動する。Codexのログインは、このauth.jsonのリンクで学習者のログインを共有する（学習者が決めた）。接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonをアプリに入れ、初めて使うときにnpm ciでアプリのデータのフォルダに取り込み、以後はそこから起動する。npxで毎回取りに行かない。取り込みは約800MBで、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い。試作で、取り込んだ部品から2つのAIが起動し、ログインが通ることを確かめた。試作で、ユーザーの設定のnode_repl（サンドボックスの外で動く）が許可の要求なしに使われ、分けると読み込まれなくなることを確かめた。 作成は2つのAIを合わせて1本ずつ進め（判断「処理役が同時に2本を実行しないことを、表queue_contro…」の実行枠を共有する）、選んだAIとつながらないときは依頼を待ちのまま残し、自動でもう一方のAIへ移さない（学習者が決めた）。 / 採用: proposed / 検証: passed<br>[書き出しと声の作り直しは、作成のAIを通さず、motion-de…](common.md#D008) — 書き出しと声の作り直しは、作成のAIを通さず、motion-deck・local-ttsの命令を処理役が直接実行する。命令はnode <motion-deck>/scripts/motion.mjs <命令> <動画のフォルダ>で呼び、終了値0を成功とする。motion-deckとlocal-ttsの本体は、アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開して使う。展開した中身のハッシュが同梱のものと違えば展開し直す（追加の提案）。資料とこのPCでの実行で確かめた。 声の道具・声の登録・エンジンの勧め・VOICEVOXは、docs/detailed-design-voiceの詳細設計で決める（学習者が決めた）。 / 採用: proposed / 検証: unverified<br>[PCアプリを起動し、終了する](features.md#F021) — 記録・子のプロセス・受け口・接続を決まった順番で用意し、止めるときに子のプロセスを残さない。 |

#### WindowsのPCで、Wails v3の画面、go-keyri…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["WindowsのPCで、Wails v3の画面、go-keyri…"]
  n1["未決の内容: 【試作】WindowsのPCで、Wails v3の画面（WebView2）、go-keyringの資格情報の保管（資格情報マネージャー）、motion-deckの書き出し、loc…"]
  n2["検証内容・状態: WindowsのPCで小さな試作を作り、見本のデッキで作成から書き出しまでを通す。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Windows…"]
  n3["採用できる結果: Windowsで動く条件（GPUの要否を含む）と、OSごとに分ける処理が決まる。 確かめないあいだは、Windowsで動くかは未確認と記録に残る。"]
  n4["影響する設計: 判断「PCアプリはWailsのv3で画面と中核に分け、macOSとWi…」 PCアプリはWailsのv3（安定版v3.1.0）で画面と中核に分け、macOSとWindowsの両…"]
  n5["独立して進める範囲: macOSでの全ての機能の設計と実装は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![WindowsのPCで、Wails v3の画面、go-keyri…](diagrams/local-U032.png)

図の原本: [Mermaid](diagrams/local-U032.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U033"></a>
### 作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】作成のAI（Claude CodeとCodex）が利用の上限に当たったとき、ACPの答え（stopReason・エラーの番号・文）で上限と戻る時刻をどう見分けられるか。 |
| 検証内容・状態 | 上限の近いアカウントで作成を続け、上限に当たったときのACPのsession/promptの答えとsession/updateの文を記録する。 |
| 採用できる結果 | 上限を見分ける条件と戻る時刻の読み方が決まり、「作成のAIのセッションで指示文を送る」のusage_limitedの条件に書ける。 |
| 独立して進める範囲 | 上限の状態の表示、遷移「running → waiting（作成のAIが利用の上限に当たった）」、キューの飛ばし方は進められる。見分けられないうちは、文に「limit」を含む失敗をusage_limitedとして扱う。 |
| 確認する担当 | 開発者（試作） |
| 影響する設計 | [作成の処理役が依頼を1本ずつ処理する](features.md#F006) — 作成中の依頼を常に1本以下にし、PCの資源を1本に集中する。<br>[作成のAIのセッションで指示文を送る](interfaces.md#IF020) — 依頼ごとにsession/newで作業の場所と、Claude Codeでは_meta.claudeCode.options.settingSources=[]と、mcpServersにアプリの道具のstdioのサーバー（「作成のAIにアプリの道具を提供する」、名前はlearning-tree）を渡し、session/set_modeでモードを決めてから（判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」）、session/promptで指示文を送る。進み具合はsession/updateの知らせで受ける。Claude Codeの部品は環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで、Codexの部品は環境変数CODEX_HOME・HOME・CODEX_CONFIGで、学習者の設定から分けて起動する（判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」）。項目の名前はACPのv1の仕様に従う（cwdは絶対パス、promptはtextの内容の配列）。 / session/promptの答えのstopReasonと、出力先のフォルダの確認の結果で完了か失敗かを決める。 / 接続の切断、JSON-RPCのエラー、stopReasonがend_turn以外、出力先のフォルダの不足を失敗とする。-32000（Authentication required）が返ったら依頼を失敗にし、そのAIの接続をログインが要るとしてdisconnectedにする（「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」）。終了値は子のプロセスの終了で、0以外は接続の切断として扱う。 / 入力: cwd: string 必須 NULL不可, 作業の場所の絶対パス。作成はプロジェクトのフォルダ、指示での手直しは直す動画のフォルダ。 / prompt: array 必須 NULL不可, text型の内容の1件。指示文の写しと、出力先のフォルダを書いた決まった文をつなげたもの。 / 応答: completed: stopReasonがend_turnで、出力先のフォルダにmotion-deckの動画がそろった。 (stop_reason: string 必須 NULL不可, end_turn固定。; duration_ms: integer 必須 NULL不可, 「motion-deck・local-ttsの命令を実行する」で読んだ長さ。1以上。; title: string 任意 NULL可, デッキのscript.jsonのtitle。派生の作成で、学習者が題を変えていなければvideos.titleにする（「用語と時刻から派生の作成を頼む」）。無ければnull。) / failed: 失敗した。 (reason: string 必須 NULL不可, disconnected・stop_reason（max_tokens・max_turn_requests・refusal）・missing_output・rpc_errorのどれか。; detail: string 必須 NULL不可, ログに残す本文。) / cancelled: 取り消しによって止まった。 (stop_reason: string 必須 NULL不可, cancelled固定。) / usage_limited: 作成のAIが利用の上限に当たった（答えの形は未決「作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…」で確かめる）。依頼は遷移「running → waiting（作成のAIが利用の上限に当たった）」で待ちに戻す。 (reset_at: integer 必須 NULL可, 上限が戻るUTCミリ秒。答えから読めなければnullで、1時間後に試す。) / 最大サイズ: 1通の上限は仕様に無い。指示文は4000文字以下とする（文字数の上限）。<br>[running → waiting（作成のAIが利用の上限に当たった）](common.md#TR035) — 取り消し中でない。「作成のAIのセッションで指示文を送る」の答えがusage_limited。 / 1つのトランザクションで状態とrevisionを更新し、実行枠を空ける。queue_positionは変えない（同じ順番で再開する）。作りかけのフォルダは作成の依頼なら消し、手直しなら写しから戻す（遷移「canceling → canceled（実行が止まった）」の後始末）。 / queue_changed。失敗の知らせは送らない。<br>[Claude Codeの依頼が2件とCodexの依頼が1件待ちで…](verification.md#C053) — Claude Codeの依頼が2件とCodexの依頼が1件待ちで、Claude Codeの1件目の作成中にClaude Codeが利用の上限に当たり、戻る時刻を答えた。 / 処理役が答えを受ける。 / 1件目は失敗にならずwaitingに戻り、順番は変わらない。戻る時刻まではClaude Codeの依頼を取り出さず、Codexの依頼は取り出す。キューに「上限です」と戻る時刻が出て、スマホへの失敗の知らせは無い。時刻を過ぎると1件目から再開する。 |

#### 作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…"]
  n1["未決の内容: 【試作】作成のAI（Claude CodeとCodex）が利用の上限に当たったとき、ACPの答え（stopReason・エラーの番号・文）で上限と戻る時刻をどう見分けられるか。"]
  n2["検証内容・状態: 上限の近いアカウントで作成を続け、上限に当たったときのACPのsession/promptの答えとsession/updateの文を記録する。"]
  n3["採用できる結果: 上限を見分ける条件と戻る時刻の読み方が決まり、「作成のAIのセッションで指示文を送る」のusage_limitedの条件に書ける。"]
  n4["影響する設計: 「作成の処理役が依頼を1本ずつ処理する」 作成中の依頼を常に1本以下にし、PCの資源を1本に集中する。 / 「作成のAIのセッションで指示文を送る」 依頼ごとにsession/…"]
  n5["独立して進める範囲: 上限の状態の表示、遷移「running → waiting（作成のAIが利用の上限に当たった）」、キューの飛ばし方は進められる。見分けられないうちは、文に「limit」を…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![作成のAIが利用の上限に当たったとき、ACPの答えで上限と戻る時…](diagrams/local-U033.png)

図の原本: [Mermaid](diagrams/local-U033.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 変更

<a id="CH001"></a>
### 作成の依頼の種類（基本設計の5.4）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 作成の依頼の種類（基本設計の5.4） |
| 変更前 | 元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映の6種類。 |
| 変更後 | YouTubeの設定を変える（限定公開と非公開の切り替え、題の変更）を加えた7種類。 |
| 理由 | 公開をやめる・範囲から外れる・上げ直すときに非公開にする処理と、題の変更を、作成キューのログともう一度試すで扱うため。 |
| 影響 | 表requestsのkind、処理役の振り分け、作成キューの表示に影響する。 |
| 根拠 | [basic-design/basic-design-document.md の662行目](evidence.md#S040) — 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。<br>[basic-design/basic-design-document.md の834行目](evidence.md#S047) — 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。 |
| 採用判断 | proposed |

[basic-design/basic-design-document.md の662行目](evidence.md#S040)

> 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。

出典: [docs/basic-design/basic-design-document.md 662行目](../basic-design/basic-design-document.md#L662)

[basic-design/basic-design-document.md の834行目](evidence.md#S047)

> 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。

出典: [docs/basic-design/basic-design-document.md 834行目](../basic-design/basic-design-document.md#L834)

#### 作成の依頼の種類（基本設計の5.4）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成の依頼の種類（基本設計の5.4）"]
  n1["変更前: 元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映の6種類。"]
  n2["変更後: YouTubeの設定を変える（限定公開と非公開の切り替え、題の変更）を加えた7種類。"]
  n3["理由: 公開をやめる・範囲から外れる・上げ直すときに非公開にする処理と、題の変更を、作成キューのログともう一度試すで扱うため。"]
  n4["影響: 表requestsのkind、処理役の振り分け、作成キューの表示に影響する。"]
  n5["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![作成の依頼の種類（基本設計の5.4）](diagrams/local-CH001.png)

図の原本: [Mermaid](diagrams/local-CH001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH002"></a>
### 作成の依頼の状態（基本設計の5.4と5.9）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 作成の依頼の状態（基本設計の5.4と5.9） |
| 変更前 | 待ち・作成中・完了・失敗・取り消し済み。 |
| 変更後 | 取り消し中（canceling）を加える。あわせて、失敗した依頼も取り消せるようにする（遷移「failed → canceled（失敗をやめる）」）。 |
| 理由 | 作成中の取り消しは実行の停止を待つ必要があり、その間に止まった場合の回復を区別するため。失敗の取り消しは、要件の業務の流れで失敗したら「もう一度試すか取り消す」を選ぶため。 |
| 影響 | 表requestsのstate、状態遷移、作成キューの表示（取り消し中）に影響する。 |
| 根拠 | [basic-design/basic-design-document.md の662行目](evidence.md#S040) — 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。<br>[requirement/requirement-document.md の645行目](evidence.md#S011) — PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。 |
| 採用判断 | proposed |

[basic-design/basic-design-document.md の662行目](evidence.md#S040)

> 作成の依頼は、種類（元の動画、派生、書き出し、YouTubeに上げる、指示での手直し、画面での手直しの反映）、頼んだ端末（PCかつないだスマホか）、送る指示文、状態、待ちの並び順、作成中のログ、できた動画を持つ。状態は、待ち・作成中・完了・失敗・取り消し済みとする。

出典: [docs/basic-design/basic-design-document.md 662行目](../basic-design/basic-design-document.md#L662)

[requirement/requirement-document.md の645行目](evidence.md#S011)

> PCアプリは、作成の依頼を作成キューに並べ、1本ずつ上から順に処理する。学習者は、待っている依頼の順番を変え、指示文を直し、依頼を取り消し、キューを止めて再開でき、失敗した依頼をもう一度試せる。

出典: [docs/requirement/requirement-document.md 645行目](../requirement/requirement-document.md#L645)

#### 作成の依頼の状態（基本設計の5.4と5.9）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成の依頼の状態（基本設計の5.4と5.9）"]
  n1["変更前: 待ち・作成中・完了・失敗・取り消し済み。"]
  n2["変更後: 取り消し中（canceling）を加える。あわせて、失敗した依頼も取り消せるようにする（遷移「failed → canceled（失敗をやめる）」）。"]
  n3["理由: 作成中の取り消しは実行の停止を待つ必要があり、その間に止まった場合の回復を区別するため。失敗の取り消しは、要件の業務の流れで失敗したら「もう一度試すか取り消す」を選ぶため。"]
  n4["影響: 表requestsのstate、状態遷移、作成キューの表示（取り消し中）に影響する。"]
  n5["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![作成の依頼の状態（基本設計の5.4と5.9）](diagrams/local-CH002.png)

図の原本: [Mermaid](diagrams/local-CH002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH003"></a>
### キャンバスの文（付け替えのダイアログ、削除の確認）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | キャンバスの文（付け替えのダイアログ、削除の確認） |
| 変更前 | 「マップで帯を別の帯へドラッグしても付け替えられます」「…本も一緒に消えます。元に戻せません。」 |
| 変更後 | 「どの動画の、どの時刻から切り出したことにするかを選びます。」「派生n本も一緒に消えます。30日の間は元に戻せます。」 |
| 理由 | ドラッグしない決定と、30日の間は元に戻せる決定に合わせるため。要件の付け替えと削除の決定に合わせる。 |
| 影響 | 画面「動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）」の文に影響する。 |
| 根拠 | [requirement/requirement-document.md の566行目](evidence.md#S007) — 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&ドロップでは付け替えない。<br>[requirement/requirement-document.md の585行目](evidence.md#S008) — 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。 |
| 採用判断 | proposed |

[requirement/requirement-document.md の566行目](evidence.md#S007)

> 学習者は、動画のメニューから、派生の切り出し元を別の動画または別の時刻に付け替えられる。マップのドラッグ&ドロップでは付け替えない。

出典: [docs/requirement/requirement-document.md 566行目](../requirement/requirement-document.md#L566)

[requirement/requirement-document.md の585行目](evidence.md#S008)

> 学習者は、動画のメニューから動画の題を変え、動画を削除できる。派生のある動画を削除するときは、その派生も一緒に消えることを示して確認する。削除した動画は30日の間は元に戻せる。

出典: [docs/requirement/requirement-document.md 585行目](../requirement/requirement-document.md#L585)

#### キャンバスの文（付け替えのダイアログ、削除の確認）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["キャンバスの文（付け替えのダイアログ、削除の確認）"]
  n1["変更前: 「マップで帯を別の帯へドラッグしても付け替えられます」「…本も一緒に消えます。元に戻せません。」"]
  n2["変更後: 「どの動画の、どの時刻から切り出したことにするかを選びます。」「派生n本も一緒に消えます。30日の間は元に戻せます。」"]
  n3["理由: ドラッグしない決定と、30日の間は元に戻せる決定に合わせるため。要件の付け替えと削除の決定に合わせる。"]
  n4["影響: 画面「動画のメニュー（名前を変える・付け替え・書き出す・手直し・削除）」の文に影響する。"]
  n5["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![キャンバスの文（付け替えのダイアログ、削除の確認）](diagrams/local-CH003.png)

図の原本: [Mermaid](diagrams/local-CH003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH004"></a>
### 処理役の取り出しの順（基本設計の3.2と3.3）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 処理役の取り出しの順（基本設計の3.2と3.3） |
| 変更前 | 待ちの依頼のうちいちばん上の1件を取り出す。 |
| 変更後 | 依頼のagentの作成のAI（Claude CodeかCodex）とつながっていないときは、その依頼を飛ばし、上から見て最初に実行できる依頼を取り出す。 |
| 理由 | 基本設計で、つながっていない間も書き出しとYouTubeへのアップロードは進めると決めているため。 |
| 影響 | 遷移「waiting → running（処理役が取り出す）」の条件、作成キューの順番の表示に影響する。 |
| 根拠 | [basic-design/basic-design-document.md の275行目](evidence.md#S028) — 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。<br>[basic-design/basic-design-document.md の293行目](evidence.md#S029) — Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。 |
| 採用判断 | proposed |

[basic-design/basic-design-document.md の275行目](evidence.md#S028)

> 作成キューの依頼を取り出して作る処理役を、PCアプリの中に1つだけ置く。処理役は、作成中の1本が終わってから、待ちの依頼のうちいちばん上の1件を取り出す。キューを止めたときは、作成中の1本が終わったところで取り出しをやめる。

出典: [docs/basic-design/basic-design-document.md 275行目](../basic-design/basic-design-document.md#L275)

[basic-design/basic-design-document.md の293行目](evidence.md#S029)

> Claude Codeとつながっていないとき、PCの画面からの作成の依頼は待ちに入れ、つながるまで取り出さない。スマホからの依頼は、PCが起動していてClaude Codeとつながっているときだけ受け付け、それ以外は送れないことをスマホに伝える。書き出しはClaude Codeを使わないため、つながっていなくても進める。

出典: [docs/basic-design/basic-design-document.md 293行目](../basic-design/basic-design-document.md#L293)

#### 処理役の取り出しの順（基本設計の3.2と3.3）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["処理役の取り出しの順（基本設計の3.2と3.3）"]
  n1["変更前: 待ちの依頼のうちいちばん上の1件を取り出す。"]
  n2["変更後: 依頼のagentの作成のAI（Claude CodeかCodex）とつながっていないときは、その依頼を飛ばし、上から見て最初に実行できる依頼を取り出す。"]
  n3["理由: 基本設計で、つながっていない間も書き出しとYouTubeへのアップロードは進めると決めているため。"]
  n4["影響: 遷移「waiting → running（処理役が取り出す）」の条件、作成キューの順番の表示に影響する。"]
  n5["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![処理役の取り出しの順（基本設計の3.2と3.3）](diagrams/local-CH004.png)

図の原本: [Mermaid](diagrams/local-CH004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH005"></a>
### 作成のAI（要件の構成の制約要件「PCアプリはGo Wailsで作り、Agent Client P…」、基本設計の外部連携）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 作成のAI（要件の構成の制約要件「PCアプリはGo Wailsで作り、Agent Client P…」、基本設計の外部連携） |
| 変更前 | Agent Client ProtocolでClaude Codeを使う。 |
| 変更後 | Agent Client ProtocolでClaude CodeとCodexの2つを使い、依頼ごとに選ぶ。既定は設定で決め、作成は2つを合わせて1本ずつ進め、選んだAIとつながらないときは待ちのまま止める。 |
| 理由 | 学習者が、AIの資源をClaude CodeとCodexの2つとすることを決めたため（2026-11-15の会話）。 |
| 影響 | 判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」・判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」、requests.agent、「作成キューに入れる依頼を作る（元の動画・派生・指示での手直し）」・「作成のAIのセッションで指示文を送る」〜「作成のAIに取り消しを送る」・「スマホの操作を取り次ぐ」、「作成の処理役が依頼を1本ずつ処理する」・「作成のAI（Claude CodeとCodex）とのつながりを保ち示す」・「スマホから頼む・キューを見る・操作する」、状態「PCアプリから外へのつながりの状態」、「動画を作る・ここから切り出す」・「設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）」・「スマホアプリ 頼む」、アプリの道具の試作（2つのAIとも道具だけで作り終えた）で確かめた。 |
| 根拠 | [detailed-design/research.md の21行目](evidence.md#S055) — - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。 |
| 採用判断 | accepted |

[detailed-design/research.md の21行目](evidence.md#S055)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。

出典: [docs/detailed-design/research.md 21行目](research.md#L21)

#### 作成のAI（要件の構成の制約要件「PCアプリはGo Wailsで作り、Agent Client P…」、基本設計の外部連携）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAI（要件の構成の制約要件「PCアプリはGo Wailsで作り、Agent Client P…」、基本設計の外部連携）"]
  n1["変更前: Agent Client ProtocolでClaude Codeを使う。"]
  n2["変更後: Agent Client ProtocolでClaude CodeとCodexの2つを使い、依頼ごとに選ぶ。既定は設定で決め、作成は2つを合わせて1本ずつ進め、選んだAIとつながらな…"]
  n3["理由: 学習者が、AIの資源をClaude CodeとCodexの2つとすることを決めたため（2026-11-15の会話）。"]
  n4["影響: 判断「作成のAIの許可の要求には、出力先のフォルダの中の読み取り・検索…」・判断「作成のAIは、Claude CodeとCodexの2つとし、依頼…」、requests.agent、「…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![作成のAI（要件の構成の制約要件「PCアプリはGo Wailsで作り、Agent Client P…」、基本設計の外部連携）](diagrams/local-CH005.png)

図の原本: [Mermaid](diagrams/local-CH005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH006"></a>
### 画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」） |
| 変更前 | 公開ページとスマホアプリの画面はCloudflare Pagesに置く。 |
| 変更後 | 公開ページとスマホアプリの画面は、取り次ぎ役と同じWorkerの静的ファイル（Workers Static Assets）で配る。 |
| 理由 | Cloudflareの公式の資料が、新しく作るものにはPagesではなくWorkersを使うよう勧め、新しい機能をWorkersに向けるとしているため。学習者は公式の推奨で決めることに同意した（2026-11-15の会話）。 |
| 影響 | 判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」、「スマホアプリと公開ページ」、配備の命令。独自のドメインのネームサーバーをCloudflareにする必要がある。 |
| 根拠 | [basic-design/basic-design-document.md の330行目](evidence.md#S030) — 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。<br>[detailed-design/research.md の161行目](evidence.md#S062) — - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。<br>[detailed-design/research.md の160行目](evidence.md#S061) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。 |
| 採用判断 | accepted |

[basic-design/basic-design-document.md の330行目](evidence.md#S030)

> 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。

出典: [docs/basic-design/basic-design-document.md 330行目](../basic-design/basic-design-document.md#L330)

[detailed-design/research.md の161行目](evidence.md#S062)

> - 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。

出典: [docs/detailed-design/research.md 161行目](research.md#L161)

[detailed-design/research.md の160行目](evidence.md#S061)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](research.md#L160)

#### 画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）"]
  n1["変更前: 公開ページとスマホアプリの画面はCloudflare Pagesに置く。"]
  n2["変更後: 公開ページとスマホアプリの画面は、取り次ぎ役と同じWorkerの静的ファイル（Workers Static Assets）で配る。"]
  n3["理由: Cloudflareの公式の資料が、新しく作るものにはPagesではなくWorkersを使うよう勧め、新しい機能をWorkersに向けるとしているため。学習者は公式の推奨で決めることに…"]
  n4["影響: 判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」、「スマホアプリと公開ページ」、配備の命令。独自のドメインのネームサーバーをCloudflareにする必要があ…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）](diagrams/local-CH006.png)

図の原本: [Mermaid](diagrams/local-CH006.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH007"></a>
### 声の扱い（作成のAIへの道具、声の登録、エンジンの選び方）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 声の扱い（作成のAIへの道具、声の登録、エンジンの選び方） |
| 変更前 | 作成のAIはdeck_voiceで声を作り、声の登録とエンジンの選び方は、アプリの外で学習者がlocal-ttsで行う。 |
| 変更後 | 作成のAIは声の道具（voice_list・voice_plan・voice_speak）も使い、学習者はPCアプリの「設定 › 声」で録音から声を登録し、エンジンと既定の声を選ぶ。声を作れない性能のPCではVOICEVOXの話者を使う。設計はdocs/detailed-design-voiceに分けた。 |
| 理由 | 学習者が、local-ttsのスキルではなくアプリの道具にすること、ボイスクローンのページを作ること、性能の足りないPCではVOICEVOXを使うことを求め、確認条件の文書の行数の上限のため別の詳細設計に分けることを選んだ（2026-11-15の会話）。 |
| 影響 | 「作成のAIにアプリの道具を提供する」の道具の一覧と符号、projects.voiceとapp_settingsの値の形、設定の画面（「設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）」）、判断「書き出しと声の作り直しは、作成のAIを通さず、motion-de…」。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S064) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。 |
| 採用判断 | accepted |

[detailed-design/research.md の167行目](evidence.md#S064)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](research.md#L167)

#### 声の扱い（作成のAIへの道具、声の登録、エンジンの選び方）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["声の扱い（作成のAIへの道具、声の登録、エンジンの選び方）"]
  n1["変更前: 作成のAIはdeck_voiceで声を作り、声の登録とエンジンの選び方は、アプリの外で学習者がlocal-ttsで行う。"]
  n2["変更後: 作成のAIは声の道具（voice_list・voice_plan・voice_speak）も使い、学習者はPCアプリの「設定 › 声」で録音から声を登録し、エンジンと既定の声を選ぶ。…"]
  n3["理由: 学習者が、local-ttsのスキルではなくアプリの道具にすること、ボイスクローンのページを作ること、性能の足りないPCではVOICEVOXを使うことを求め、確認条件の文書の行数の上限…"]
  n4["影響: 「作成のAIにアプリの道具を提供する」の道具の一覧と符号、projects.voiceとapp_settingsの値の形、設定の画面（「設定（表示・作業フォルダ・作成のAI・既定の値・…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![声の扱い（作成のAIへの道具、声の登録、エンジンの選び方）](diagrams/local-CH007.png)

図の原本: [Mermaid](diagrams/local-CH007.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH008"></a>
### ナレーションの作り方（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・「motion-deck・local-ttsの命令を実行する」・「作成のAIにアプリの道具を提供する」）とYouTubeの許可の準備（公開の設計の「YouTubeのアカウントをつなぐ」・表os_credentials）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | ナレーションの作り方（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・「motion-deck・local-ttsの命令を実行する」・「作成のAIにアプリの道具を提供する」）とYouTubeの許可の準備（公開の設計の「YouTubeのアカウントをつなぐ」・表os_credentials） |
| 変更前 | 声の作り直しはmotion-deckのsynthとtimelineの命令で行う。YouTubeの許可は、学習者がブラウザーで許可するだけとし、OAuthクライアントの用意を書いていなかった。 |
| 変更後 | 声は中核がシーンごとにlocal-ttsで作り、motion-deckのsynthは使わない。YouTubeの許可の前に、学習者が自分のGoogle CloudのプロジェクトでOAuthクライアントを作り、そのJSONを設定で選ぶ。 |
| 理由 | 利用者が、スキルは参考でありアプリの道具は新しく作ると決めた（2026-11-15の会話）。OAuthクライアントの用意は、Googleの公式資料で要ることを確かめた書き漏れである。 |
| 影響 | 判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」、「motion-deck・local-ttsの命令を実行する」の命令の一覧、「作成のAIにアプリの道具を提供する」のdeck_voiceの説明、公開の設計の「YouTubeのアカウントをつなぐ」の入力とエラー、表os_credentialsの項目youtube_client。 |
| 根拠 | [detailed-design/research.md の170行目](evidence.md#S065) — - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。<br>[detailed-design/research.md の172行目](evidence.md#S066) — - 調査（2026-11-15、Googleの公式資料 https://developers.google.com/youtube/data/guides/auth/installed-apps と https://docs.cloud.google.com/sdk/gcloud/reference/iam/oauth-clients/create）：YouTubeの許可には、学習者のGoogle Cloudのプロジェクトで、YouTube Data APIの有効化、同意の画面、デスクトップアプリの種類のOAuthクライアントが要る。gcloudでログイン（gcloud auth login）、プロジェクトの作成（gcloud projects create）、APIの有効化（gcloud services enable youtube.googleapis.com）はできる。同意の画面とデスクトップアプリのクライアントを作る公式の命令は見つからず（gcloud iam oauth-clientsは従業員の認証の連携用である）、管理画面のGoogle Auth platformのClientsで作り、クライアントのJSONをダウンロードする。 |
| 採用判断 | accepted |

[detailed-design/research.md の170行目](evidence.md#S065)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

出典: [docs/detailed-design/research.md 170行目](research.md#L170)

[detailed-design/research.md の172行目](evidence.md#S066)

> - 調査（2026-11-15、Googleの公式資料 https://developers.google.com/youtube/data/guides/auth/installed-apps と https://docs.cloud.google.com/sdk/gcloud/reference/iam/oauth-clients/create）：YouTubeの許可には、学習者のGoogle Cloudのプロジェクトで、YouTube Data APIの有効化、同意の画面、デスクトップアプリの種類のOAuthクライアントが要る。gcloudでログイン（gcloud auth login）、プロジェクトの作成（gcloud projects create）、APIの有効化（gcloud services enable youtube.googleapis.com）はできる。同意の画面とデスクトップアプリのクライアントを作る公式の命令は見つからず（gcloud iam oauth-clientsは従業員の認証の連携用である）、管理画面のGoogle Auth platformのClientsで作り、クライアントのJSONをダウンロードする。

出典: [docs/detailed-design/research.md 172行目](research.md#L172)

#### ナレーションの作り方（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・「motion-deck・local-ttsの命令を実行する」・「作成のAIにアプリの道具を提供する」）とYouTubeの許可の準備（公開の設計の「YouTubeのアカウントをつなぐ」・表os_credentials）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["ナレーションの作り方（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・「motion-deck・local-ttsの命令を実行する」・「作成のAIにアプリの道具を提…"]
  n1["変更前: 声の作り直しはmotion-deckのsynthとtimelineの命令で行う。YouTubeの許可は、学習者がブラウザーで許可するだけとし、OAuthクライアントの用意を書いていな…"]
  n2["変更後: 声は中核がシーンごとにlocal-ttsで作り、motion-deckのsynthは使わない。YouTubeの許可の前に、学習者が自分のGoogle CloudのプロジェクトでOAu…"]
  n3["理由: 利用者が、スキルは参考でありアプリの道具は新しく作ると決めた（2026-11-15の会話）。OAuthクライアントの用意は、Googleの公式資料で要ることを確かめた書き漏れである。"]
  n4["影響: 判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」、「motion-deck・local-ttsの命令を実行する」の命令の一覧、「作成のAIにアプリの道具を提供…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![ナレーションの作り方（判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・「motion-deck・local-ttsの命令を実行する」・「作成のAIにアプリの道具を提供する」）とYouTubeの許可の準備（公開の設計の「YouTubeのアカウントをつなぐ」・表os_credentials）](diagrams/local-CH008.png)

図の原本: [Mermaid](diagrams/local-CH008.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH009"></a>
### スマホアプリの作り方と知らせ（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | スマホアプリの作り方と知らせ（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」） |
| 変更前 | スマホアプリはホーム画面に置くWebアプリで、取り次ぎ役と同じWorkerから配り、知らせはWebプッシュ（VAPID）で送る。スマホの鍵はIndexedDBに置く。 |
| 変更後 | スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、ストアに出さずに入れる。知らせはFCMで送り、スマホの鍵はアプリの中のGoが端末の暗号化した保管に置く。スマホアプリの窓口は、のちに公開の住所の/api/にまとめた（次の変更）。 |
| 理由 | 学習者が、作りたいのはスマホ用のWebアプリではなくスマホのアプリであり、Wails v3を使うよう求めたのはそのためだと示した（2026-11-15の会話）。知らせの届け方は、FCM・UnifiedPush・アプリがつなぎ続ける方法・開いている間だけを比べ、学習者がFCMを選んだ（配備と運用の調査記録の31行目）。 |
| 影響 | スマホアプリの責務と配り方、知らせの送り方と登録の窓口、取り次ぎ役の秘密の値と届け先、端末の保管、新しい版の扱い、画面と確認条件。Webプッシュの公開鍵の窓口と、Webプッシュの未決は消した（FCMが実機に届いたため）。 |
| 根拠 | [detailed-design-ops/research.md の27行目](evidence.md#S067) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design-ops/research.md の49行目](evidence.md#S068) — - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。 |
| 採用判断 | accepted |

[detailed-design-ops/research.md の27行目](evidence.md#S067)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](../detailed-design-ops/research.md#L27)

[detailed-design-ops/research.md の49行目](evidence.md#S068)

> - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。

出典: [docs/detailed-design-ops/research.md 49行目](../detailed-design-ops/research.md#L49)

#### スマホアプリの作り方と知らせ（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリの作り方と知らせ（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）"]
  n1["変更前: スマホアプリはホーム画面に置くWebアプリで、取り次ぎ役と同じWorkerから配り、知らせはWebプッシュ（VAPID）で送る。スマホの鍵はIndexedDBに置く。"]
  n2["変更後: スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、ストアに出さずに入れる。知らせはFCMで送り、スマホの鍵はアプリの中のGoが端末の暗号化した保管に置く。ス…"]
  n3["理由: 学習者が、作りたいのはスマホ用のWebアプリではなくスマホのアプリであり、Wails v3を使うよう求めたのはそのためだと示した（2026-11-15の会話）。知らせの届け方は、FCM…"]
  n4["影響: スマホアプリの責務と配り方、知らせの送り方と登録の窓口、取り次ぎ役の秘密の値と届け先、端末の保管、新しい版の扱い、画面と確認条件。Webプッシュの公開鍵の窓口と、Webプッシュの未決は…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![スマホアプリの作り方と知らせ（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）](diagrams/local-CH009.png)

図の原本: [Mermaid](diagrams/local-CH009.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH010"></a>
### 住所（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウントに…」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 住所（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウントに…」） |
| 変更前 | 公開ページ・PCとの接続・公開の窓口を公開の住所（study.yukihi.tokyo）に、スマホアプリの操作の窓口をアプリの住所（app.yukihi.tokyo）に分ける。 |
| 変更後 | 住所を公開の住所の1つにし、スマホアプリの窓口は公開の住所の/api/で受ける。配備の命令の引数は--public-hostだけにする。 |
| 理由 | アプリの住所を分けた理由（Webアプリの画面と保管の場所を住所で分ける）は、スマホアプリをネイティブのアプリにしてから無くなった。住所を1つにすると、設定・配備の命令・CIの変数・DNSの記録が減る（学習者が決めた）。 |
| 影響 | 取り次ぎ役の住所の振り分け、配備の命令の引数と設定、CIの変数、スマホアプリが話しかける住所（APKを作り直す）、資格情報の保管の形。本物のCloudflareではapp.yukihi.tokyoを外した。 |
| 根拠 | [detailed-design/research.md の195〜196行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。 |
| 採用判断 | accepted |

[detailed-design/research.md の195〜196行目](evidence.md#S072)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。

出典: [docs/detailed-design/research.md 195行目](research.md#L195)

#### 住所（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウントに…」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["住所（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウントに…」）"]
  n1["変更前: 公開ページ・PCとの接続・公開の窓口を公開の住所（study.yukihi.tokyo）に、スマホアプリの操作の窓口をアプリの住所（app.yukihi.tokyo）に分ける。"]
  n2["変更後: 住所を公開の住所の1つにし、スマホアプリの窓口は公開の住所の/api/で受ける。配備の命令の引数は--public-hostだけにする。"]
  n3["理由: アプリの住所を分けた理由（Webアプリの画面と保管の場所を住所で分ける）は、スマホアプリをネイティブのアプリにしてから無くなった。住所を1つにすると、設定・配備の命令・CIの変数・DN…"]
  n4["影響: 取り次ぎ役の住所の振り分け、配備の命令の引数と設定、CIの変数、スマホアプリが話しかける住所（APKを作り直す）、資格情報の保管の形。本物のCloudflareではapp.yukihi…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![住所（判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウントに…」）](diagrams/local-CH010.png)

図の原本: [Mermaid](diagrams/local-CH010.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
