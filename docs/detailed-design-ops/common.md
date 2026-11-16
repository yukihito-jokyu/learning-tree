<!-- generated-by: write-detailed-design-document; body-sha256: cfdefc4ff9ee23c7c9dcf898e094e2279a391a859ba586507ce055e48703b546 -->
# 共通仕様

## この文書の略語

- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **APK**: Androidのアプリのファイル。基盤ではmobile/bin/learning-tree.apk。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FID**: Firebase Installation ID。Firebaseがアプリの入れ物ごとに付ける識別子。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **PNG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **DNSSEC**: DNSの答えに署名する仕組み。
- **CNAME**: DNSの記録の種類（別の名前を指す）。
- **MX**: DNSの記録の種類（メールの受け先）。
- **TXT**: DNSの記録の種類（文字の情報）。
- **AAAA**: DNSの記録の種類（IPv6の番号）。
- **USB**: ケーブルで機器をつなぐ規格。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **NDK**: Androidのネイティブの部品を作る道具。
- **SDK**: 開発の道具一式。
- **JDK**: Javaの開発の道具。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **CLI**: 文字で命令を打って使う道具。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。

[入口に戻る](README.md)

責務、用語、状態、時間条件を先に定義し、機能ごとの判断を揃える。

## 用語と時刻

時刻はUTCで扱う。CIの実行と配備の時刻はGitHubとCloudflareの記録を正とする。GoogleのOAuthのアクセストークンは取り次ぎ役の時計で、期限の5分前（expires_inから300秒を引いた時刻）を過ぎたら作り直す（等号を含まない手前まで使う）。

- **ゾーン**: CloudflareでDNSを預かるドメインの単位。学習者のドメイン（yukihi.tokyo）で、ネームサーバーをCloudflareにしてある。
- **公開の住所**: 公開ページ・PCの接続・スマホアプリの窓口を受ける1つの住所。基盤ではstudy.yukihi.tokyo。経路（/api/・/pc/・/pub/）で窓口を分ける。
- **秘密の値**: Workerだけが読む値（Workers Secrets）。Cloudflareは版をまたいで残し、配備のたびに渡さなくてよい。
- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **サービスアカウントの鍵**: Googleのプロジェクトの中の、人ではない利用者の秘密鍵（JSON）。取り次ぎ役がFCMへ送るときに使う。
- **APK**: Androidのアプリのファイル。基盤ではmobile/bin/learning-tree.apk。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FID**: Firebase Installation ID。Firebaseがアプリの入れ物ごとに付ける識別子。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **PNG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **DNSSEC**: DNSの答えに署名する仕組み。
- **CNAME**: DNSの記録の種類（別の名前を指す）。
- **MX**: DNSの記録の種類（メールの受け先）。
- **TXT**: DNSの記録の種類（文字の情報）。
- **AAAA**: DNSの記録の種類（IPv6の番号）。
- **USB**: ケーブルで機器をつなぐ規格。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **NDK**: Androidのネイティブの部品を作る道具。
- **SDK**: 開発の道具一式。
- **JDK**: Javaの開発の道具。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **CLI**: 文字で命令を打って使う道具。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。

## 責務

<a id="M001"></a>
### 学習者のPC

| 項目 | 内容 |
| --- | --- |
| 責務 | PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。 |
| 依存先 | [Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。 |

#### 学習者のPC

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["学習者のPC"]
  n1["責務: PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwran…"]
  n2["依存先: 「Cloudflare」 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durabl…"]
  n0 --> n1
  n0 --> n2
```

</details>

![学習者のPC](diagrams/local-M001.png)

図の原本: [Mermaid](diagrams/local-M001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M002"></a>
### Cloudflare

| 項目 | 内容 |
| --- | --- |
| 責務 | 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |
| 依存先 | [Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。 |

#### Cloudflare

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Cloudflare"]
  n1["責務: 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRel…"]
  n2["依存先: 「Google」 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロ…"]
  n0 --> n1
  n0 --> n2
```

</details>

![Cloudflare](diagrams/local-M002.png)

図の原本: [Mermaid](diagrams/local-M002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M003"></a>
### Google

| 項目 | 内容 |
| --- | --- |
| 責務 | 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。 |
| 依存先 | なし |

#### Google

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Google"]
  n1["責務: 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う…"]
  n2["依存先: なし"]
  n0 --> n1
  n0 --> n2
```

</details>

![Google](diagrams/local-M003.png)

図の原本: [Mermaid](diagrams/local-M003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M004"></a>
### GitHub

| 項目 | 内容 |
| --- | --- |
| 責務 | リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持つ。 |
| 依存先 | [Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |

#### GitHub

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["GitHub"]
  n1["責務: リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持…"]
  n2["依存先: 「Cloudflare」 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durabl…"]
  n0 --> n1
  n0 --> n2
```

</details>

![GitHub](diagrams/local-M004.png)

図の原本: [Mermaid](diagrams/local-M004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M005"></a>
### 学習者のスマホ

| 項目 | 内容 |
| --- | --- |
| 責務 | Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。 |
| 依存先 | [Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。 |

#### 学習者のスマホ

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["学習者のスマホ"]
  n1["責務: Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号…"]
  n2["依存先: 「Cloudflare」 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durabl…"]
  n0 --> n1
  n0 --> n2
```

</details>

![学習者のスマホ](diagrams/local-M005.png)

図の原本: [Mermaid](diagrams/local-M005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M006"></a>
### ドメインの登録先

| 項目 | 内容 |
| --- | --- |
| 責務 | ドメインの登録（基盤では国内のドメインの登録業者）。ネームサーバーをCloudflareに向け、DNSの中身はCloudflareのゾーンが持つ。 |
| 依存先 | [Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |

#### ドメインの登録先

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["ドメインの登録先"]
  n1["責務: ドメインの登録（基盤では国内のドメインの登録業者）。ネームサーバーをCloudflareに向け、DNSの中身はCloudflareのゾーンが持つ。"]
  n2["依存先: 「Cloudflare」 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durabl…"]
  n0 --> n1
  n0 --> n2
```

</details>

![ドメインの登録先](diagrams/local-M006.png)

図の原本: [Mermaid](diagrams/local-M006.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 状態

本書の手順は新しい状態を持たない。資格情報の保管のrelayとrelay_next、スマホの状態は本体の詳細設計が扱う。

## 判断

<a id="D001"></a>
### ドメインはCloudflareで取ったものでなくてよく、登録先は…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | ドメインはCloudflareで取ったものでなくてよく、登録先はそのままでネームサーバーをCloudflareに向ける（Workersのcustom domainはCloudflareにあるゾーンだけで使える）。住所は公開の住所の1つとし、そのゾーンの中で、まだDNSの記録の無い住所にする（CNAMEの記録がある住所には作れない。AとAAAAの記録があるときの動きは資料に無いため避ける）。基盤ではドメインそのものに既存のポートフォリオがあるため、study.yukihi.tokyoにした。初めはスマホアプリの窓口をapp.yukihi.tokyoに分けていたが、1つにまとめた（学習者が決めた）。 |
| 根拠 | [requirement/requirement-document.md の1299行目](evidence.md#S027) — > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい<br>[basic-design/basic-design-document.md の330行目](evidence.md#S028) — 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。<br>[detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。<br>[detailed-design-ops/research.md の15行目](evidence.md#S006) — - Cloudflare の説明では、Workers の Custom Domain は「既に CNAME の記録がある住所には作れない」。A・AAAA の記録がある場合の動きは書かれていない（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/ 、2026-11-12 更新）。<br>[detailed-design/research.md の195〜196行目](evidence.md#S034) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。 |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の14行目](evidence.md#S005) — - yukihi.tokyo のネームサーバーは elmo.ns.cloudflare.com と haley.ns.cloudflare.com。MX と TXT の記録は無く、DS の記録（DNSSEC）も無い。study. と app. には記録が無かった（cloudflare-dns.com の DNS over HTTPS で引いた）。<br>[detailed-design-ops/research.md の16行目](evidence.md#S007) — - `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[requirement/requirement-document.md の1299行目](evidence.md#S027)

> > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい

出典: [docs/requirement/requirement-document.md 1299行目](../requirement/requirement-document.md#L1299)

[basic-design/basic-design-document.md の330行目](evidence.md#S028)

> 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。

出典: [docs/basic-design/basic-design-document.md 330行目](../basic-design/basic-design-document.md#L330)

[detailed-design-ops/research.md の7行目](evidence.md#S001)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

出典: [docs/detailed-design-ops/research.md 7行目](research.md#L7)

[detailed-design-ops/research.md の8行目](evidence.md#S002)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

出典: [docs/detailed-design-ops/research.md 8行目](research.md#L8)

[detailed-design-ops/research.md の15行目](evidence.md#S006)

> - Cloudflare の説明では、Workers の Custom Domain は「既に CNAME の記録がある住所には作れない」。A・AAAA の記録がある場合の動きは書かれていない（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/ 、2026-11-12 更新）。

出典: [docs/detailed-design-ops/research.md 15行目](research.md#L15)

[detailed-design/research.md の195〜196行目](evidence.md#S034)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。

出典: [docs/detailed-design/research.md 195行目](../detailed-design/research.md#L195)

[detailed-design-ops/research.md の14行目](evidence.md#S005)

> - yukihi.tokyo のネームサーバーは elmo.ns.cloudflare.com と haley.ns.cloudflare.com。MX と TXT の記録は無く、DS の記録（DNSSEC）も無い。study. と app. には記録が無かった（cloudflare-dns.com の DNS over HTTPS で引いた）。

出典: [docs/detailed-design-ops/research.md 14行目](research.md#L14)

[detailed-design-ops/research.md の16行目](evidence.md#S007)

> - `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。

出典: [docs/detailed-design-ops/research.md 16行目](research.md#L16)

#### ドメインはCloudflareで取ったものでなくてよく、登録先は…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["ドメインはCloudflareで取ったものでなくてよく、登録先は…"]
  n1["内容: ドメインはCloudflareで取ったものでなくてよく、登録先はそのままでネームサーバーをCloudflareに向ける（Workersのcustom domainはCloudflare…"]
  n2["区分: inherited"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![ドメインはCloudflareで取ったものでなくてよく、登録先は…](diagrams/local-D001.png)

図の原本: [Mermaid](diagrams/local-D001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D002"></a>
### 開発はdevelopで行い、developへのpushとプルリク…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 開発はdevelopで行い、developへのpushとプルリクエストでは検査だけを、mainへのpush（merge）では検査が通ったら配備する（学習者が決めた）。CIはコードだけを上げ、秘密の値は渡さない。秘密の値は、初めての配備と鍵の作り直しのときに学習者のPCの配備の命令が入れ、Cloudflareが版をまたいで残す。 |
| 根拠 | [detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |

[detailed-design-ops/research.md の9行目](evidence.md#S003)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

出典: [docs/detailed-design-ops/research.md 9行目](research.md#L9)

#### 開発はdevelopで行い、developへのpushとプルリク…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開発はdevelopで行い、developへのpushとプルリク…"]
  n1["内容: 開発はdevelopで行い、developへのpushとプルリクエストでは検査だけを、mainへのpush（merge）では検査が通ったら配備する（学習者が決めた）。CIはコードだけを…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![開発はdevelopで行い、developへのpushとプルリク…](diagrams/local-D002.png)

図の原本: [Mermaid](diagrams/local-D002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D003"></a>
### スマホへの知らせはFCMのHTTP v1で送る

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | スマホへの知らせはFCMのHTTP v1で送る（学習者が選んだ）。取り次ぎ役には、学習者のFirebaseのプロジェクトのサービスアカウントfcm-senderの鍵だけを入れ、役割はFirebase Cloud Messagingの送信（roles/firebasecloudmessaging.admin）だけにする。鍵はgcloudの出力をwrangler secret putへ直接渡し、ファイルに残さない。 |
| 根拠 | [detailed-design-ops/research.md の31行目](evidence.md#S015) — - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：<br>[detailed-design-ops/research.md の32行目](evidence.md#S016) —   - FCM：Firebase の料金の表で Cloud Messaging は Spark で「No-cost」（https://firebase.google.com/pricing ）。端末は Android 7.0 以上で Google Play ストアが入っている必要があり、Google Play で配らなくてもよい（https://firebase.google.com/docs/cloud-messaging/android/client ）。アプリは google-services.json と Google services の Gradle のプラグインと firebase-messaging を使う（https://firebase.google.com/docs/android/setup ）。サーバーからは HTTP v1 の API に、サービスアカウントから作る短い期限の OAuth 2.0 の鍵で送る。Android の Doze の説明は、急ぎの知らせに FCM の優先度の高い通知を勧める（https://developer.android.com/training/monitoring-device-state/doze-standby ）。<br>[detailed-design-ops/research.md の42行目](evidence.md#S019) — - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の31行目](evidence.md#S015) — - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実： |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の43行目](evidence.md#S020) — - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。<br>[detailed-design-ops/research.md の47行目](evidence.md#S024) — - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。<br>[detailed-design-ops/research.md の49行目](evidence.md#S025) — - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。 |
| 外部検証への依存 | true |
| 関連する未決 | [スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…](evidence.md#U002) — 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。 / 届くまでの時間が分かり、遅いなら設定の案内を決める。 / 検証: スマホを充電から外して画面を消し、しばらく置いてからPCから知らせを送る。 |

[detailed-design-ops/research.md の31行目](evidence.md#S015)

> - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：

出典: [docs/detailed-design-ops/research.md 31行目](research.md#L31)

[detailed-design-ops/research.md の32行目](evidence.md#S016)

>   - FCM：Firebase の料金の表で Cloud Messaging は Spark で「No-cost」（https://firebase.google.com/pricing ）。端末は Android 7.0 以上で Google Play ストアが入っている必要があり、Google Play で配らなくてもよい（https://firebase.google.com/docs/cloud-messaging/android/client ）。アプリは google-services.json と Google services の Gradle のプラグインと firebase-messaging を使う（https://firebase.google.com/docs/android/setup ）。サーバーからは HTTP v1 の API に、サービスアカウントから作る短い期限の OAuth 2.0 の鍵で送る。Android の Doze の説明は、急ぎの知らせに FCM の優先度の高い通知を勧める（https://developer.android.com/training/monitoring-device-state/doze-standby ）。

出典: [docs/detailed-design-ops/research.md 32行目](research.md#L32)

[detailed-design-ops/research.md の42行目](evidence.md#S019)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

出典: [docs/detailed-design-ops/research.md 42行目](research.md#L42)

[detailed-design-ops/research.md の43行目](evidence.md#S020)

> - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。

出典: [docs/detailed-design-ops/research.md 43行目](research.md#L43)

[detailed-design-ops/research.md の47行目](evidence.md#S024)

> - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。

出典: [docs/detailed-design-ops/research.md 47行目](research.md#L47)

[detailed-design-ops/research.md の49行目](evidence.md#S025)

> - 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。

出典: [docs/detailed-design-ops/research.md 49行目](research.md#L49)

#### スマホへの知らせはFCMのHTTP v1で送る

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホへの知らせはFCMのHTTP v1で送る"]
  n1["内容: スマホへの知らせはFCMのHTTP v1で送る（学習者が選んだ）。取り次ぎ役には、学習者のFirebaseのプロジェクトのサービスアカウントfcm-senderの鍵だけを入れ、役割はF…"]
  n2["区分: proposed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![スマホへの知らせはFCMのHTTP v1で送る](diagrams/local-D003.png)

図の原本: [Mermaid](diagrams/local-D003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D004"></a>
### スマホアプリはWails v3で作り、ストアに出さない

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | スマホアプリはWails v3で作り、ストアに出さない。AndroidはMacで作ったAPKをUSBのadbで直接入れ、iPhoneはApple Developer Programに登録しない無料のアカウントで入れる。実機で確かめるのはAndroidだけで、iPhoneとWindowsは今は試さない（学習者が決めた）。 |
| 根拠 | [detailed-design-ops/research.md の27行目](evidence.md#S012) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design-ops/research.md の29行目](evidence.md#S013) — - Android は、Mac で作った APK を直接入れる（選択式の答え）。<br>[detailed-design-ops/research.md の30行目](evidence.md#S014) — - iPhone は、Apple Developer Program に登録せず、無料のアカウントのまま使う（選択式の答え）。Apple の説明では、無料のアカウント（Personal Team）で入れたアプリの許可は 7 日で切れ、作り直して入れ直す（https://developer.apple.com/support/compare-memberships/ ）。無料のアカウントでプッシュ通知を使えるかは、Apple の表（https://developer.apple.com/help/account/reference/supported-capabilities-ios ）の文字から読み取れず、未確認である。Xcode で試し、使えなければ iPhone では開いている間だけ知らせる。登録の料金は Apple の日本語のページでは年 99 ドルで、円の額は書かれていない。<br>[detailed-design-ops/research.md の10行目](evidence.md#S004) — - Windows は今は試さない。スマホアプリは Android と iPhone の両方に対応し、試すのは Android だけにする。<br>[detailed-design-ops/research.md の50行目](evidence.md#S026) — - iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、実機での確かめ（無料のアカウントでの入れ方と知らせ）は行わない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の27行目](evidence.md#S012) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design-ops/research.md の29行目](evidence.md#S013) — - Android は、Mac で作った APK を直接入れる（選択式の答え）。<br>[detailed-design-ops/research.md の50行目](evidence.md#S026) — - iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、実機での確かめ（無料のアカウントでの入れ方と知らせ）は行わない。 |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の47行目](evidence.md#S024) — - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[detailed-design-ops/research.md の27行目](evidence.md#S012)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](research.md#L27)

[detailed-design-ops/research.md の29行目](evidence.md#S013)

> - Android は、Mac で作った APK を直接入れる（選択式の答え）。

出典: [docs/detailed-design-ops/research.md 29行目](research.md#L29)

[detailed-design-ops/research.md の30行目](evidence.md#S014)

> - iPhone は、Apple Developer Program に登録せず、無料のアカウントのまま使う（選択式の答え）。Apple の説明では、無料のアカウント（Personal Team）で入れたアプリの許可は 7 日で切れ、作り直して入れ直す（https://developer.apple.com/support/compare-memberships/ ）。無料のアカウントでプッシュ通知を使えるかは、Apple の表（https://developer.apple.com/help/account/reference/supported-capabilities-ios ）の文字から読み取れず、未確認である。Xcode で試し、使えなければ iPhone では開いている間だけ知らせる。登録の料金は Apple の日本語のページでは年 99 ドルで、円の額は書かれていない。

出典: [docs/detailed-design-ops/research.md 30行目](research.md#L30)

[detailed-design-ops/research.md の10行目](evidence.md#S004)

> - Windows は今は試さない。スマホアプリは Android と iPhone の両方に対応し、試すのは Android だけにする。

出典: [docs/detailed-design-ops/research.md 10行目](research.md#L10)

[detailed-design-ops/research.md の50行目](evidence.md#S026)

> - iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、実機での確かめ（無料のアカウントでの入れ方と知らせ）は行わない。

出典: [docs/detailed-design-ops/research.md 50行目](research.md#L50)

[detailed-design-ops/research.md の47行目](evidence.md#S024)

> - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。

出典: [docs/detailed-design-ops/research.md 47行目](research.md#L47)

#### スマホアプリはWails v3で作り、ストアに出さない

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリはWails v3で作り、ストアに出さない"]
  n1["内容: スマホアプリはWails v3で作り、ストアに出さない。AndroidはMacで作ったAPKをUSBのadbで直接入れ、iPhoneはApple Developer Programに登…"]
  n2["区分: inherited"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![スマホアプリはWails v3で作り、ストアに出さない](diagrams/local-D004.png)

図の原本: [Mermaid](diagrams/local-D004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D005"></a>
### 配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…

| 項目 | 内容 |
| --- | --- |
| 区分 | observed |
| 内容 | 配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所と違えば、初めての配備として鍵を全部作る。配備の命令は新しい値をrelay_nextに書くだけで、relayへは移さない。PCアプリは、つなぐたびに保管を読み直し、relay_nextの住所がrelayと違えばrelay_nextを先に使い、同じ住所でもrelayの鍵が断られればrelay_nextを使い、hello_okを受けたらrelay_nextをrelayへ移す（本体の「取り次ぎ役と画面を配備する」と同じ規則）。新しい鍵で通ったことを確かめてから移すため、また手元の試しの取り次ぎ役の接続先が残っていても本物の配備に移れるようにするためである。 |
| 根拠 | [detailed-design-ops/research.md の17行目](evidence.md#S008) — - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。<br>[detailed-design-ops/research.md の18行目](evidence.md#S009) — - PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に使うように直した。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の17行目](evidence.md#S008) — - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。<br>[detailed-design-ops/research.md の18行目](evidence.md#S009) — - PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に使うように直した。 |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design-ops/research.md の17行目](evidence.md#S008)

> - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。

出典: [docs/detailed-design-ops/research.md 17行目](research.md#L17)

[detailed-design-ops/research.md の18行目](evidence.md#S009)

> - PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に使うように直した。

出典: [docs/detailed-design-ops/research.md 18行目](research.md#L18)

#### 配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…"]
  n1["内容: 配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所と違えば、初めての配備として鍵を全部作る。配備の命令は新しい値をrelay_nextに書くだけで、relayへは移さない…"]
  n2["区分: observed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…](diagrams/local-D005.png)

図の原本: [Mermaid](diagrams/local-D005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D006"></a>
### WorkersのWeb CryptoはPBKDF2の反復を100…

| 項目 | 内容 |
| --- | --- |
| 区分 | observed |
| 内容 | WorkersのWeb CryptoはPBKDF2の反復を100,000回までしか受けず、手元のwrangler devでは超えても通る。取り次ぎ役は100,000回を超える公開の情報を置く時点で断り、手元の試験では気づけない上限を本物の配備の前に止める。 |
| 根拠 | [detailed-design-ops/research.md の20行目](evidence.md#S010) — - Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration counts above 100000 are not supported (requested 600000).」で失敗した。手元の wrangler dev では 600,000 回が通っていたので、手元の試験では気づけない。<br>[detailed-design-ops/research.md の23行目](evidence.md#S011) — - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design-ops/research.md の20行目](evidence.md#S010) — - Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration counts above 100000 are not supported (requested 600000).」で失敗した。手元の wrangler dev では 600,000 回が通っていたので、手元の試験では気づけない。<br>[detailed-design-ops/research.md の23行目](evidence.md#S011) — - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[detailed-design-ops/research.md の20行目](evidence.md#S010)

> - Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration counts above 100000 are not supported (requested 600000).」で失敗した。手元の wrangler dev では 600,000 回が通っていたので、手元の試験では気づけない。

出典: [docs/detailed-design-ops/research.md 20行目](research.md#L20)

[detailed-design-ops/research.md の23行目](evidence.md#S011)

> - 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。

出典: [docs/detailed-design-ops/research.md 23行目](research.md#L23)

#### WorkersのWeb CryptoはPBKDF2の反復を100…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["WorkersのWeb CryptoはPBKDF2の反復を100…"]
  n1["内容: WorkersのWeb CryptoはPBKDF2の反復を100,000回までしか受けず、手元のwrangler devでは超えても通る。取り次ぎ役は100,000回を超える公開の情報…"]
  n2["区分: observed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![WorkersのWeb CryptoはPBKDF2の反復を100…](diagrams/local-D006.png)

図の原本: [Mermaid](diagrams/local-D006.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D007"></a>
### 基盤のフォルダのリポジトリは、作る順番の最初のまとまりができてか…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 基盤のフォルダ（foundation）のリポジトリは、作る順番の最初のまとまりができてから作る。それまでgitの管理に入れず、CIも動かさない（学習者が決めた）。 |
| 根拠 | [detailed-design-ops/research.md の54行目](evidence.md#S035) — - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。<br>[detailed-design-ops/research.md の55行目](evidence.md#S036) — - リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の55行目](evidence.md#S036) — - リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |

[detailed-design-ops/research.md の54行目](evidence.md#S035)

> - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。

出典: [docs/detailed-design-ops/research.md 54行目](research.md#L54)

[detailed-design-ops/research.md の55行目](evidence.md#S036)

> - リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。

出典: [docs/detailed-design-ops/research.md 55行目](research.md#L55)

#### 基盤のフォルダのリポジトリは、作る順番の最初のまとまりができてか…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["基盤のフォルダのリポジトリは、作る順番の最初のまとまりができてか…"]
  n1["内容: 基盤のフォルダ（foundation）のリポジトリは、作る順番の最初のまとまりができてから作る。それまでgitの管理に入れず、CIも動かさない（学習者が決めた）。"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![基盤のフォルダのリポジトリは、作る順番の最初のまとまりができてか…](diagrams/local-D007.png)

図の原本: [Mermaid](diagrams/local-D007.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D008"></a>
### スマホアプリのAPKは、このアプリ専用の署名の鍵で署名する

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | スマホアプリのAPKは、このアプリ専用の署名の鍵（~/.android/learning-tree-release.jks）で署名する。鍵のパスワードはmacOSのキーチェーンに置く。鍵の控えは取らない（データの控えを取らない決定に合わせる）。今の開発用の鍵（~/.android/debug.keystore）からの切り替えは一度だけで、そのときアプリを消して入れ直し、つなぎ直す（学習者が決めた）。 |
| 根拠 | [detailed-design-ops/research.md の56行目](evidence.md#S037) — - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。<br>[detailed-design-ops/research.md の63行目](evidence.md#S041) — - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の56行目](evidence.md#S037) — - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design-ops/research.md の56行目](evidence.md#S037)

> - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。

出典: [docs/detailed-design-ops/research.md 56行目](research.md#L56)

[detailed-design-ops/research.md の63行目](evidence.md#S041)

> - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。

出典: [docs/detailed-design-ops/research.md 63行目](research.md#L63)

#### スマホアプリのAPKは、このアプリ専用の署名の鍵で署名する

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリのAPKは、このアプリ専用の署名の鍵で署名する"]
  n1["内容: スマホアプリのAPKは、このアプリ専用の署名の鍵（~/.android/learning-tree-release.jks）で署名する。鍵のパスワードはmacOSのキーチェーンに置く。…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![スマホアプリのAPKは、このアプリ専用の署名の鍵で署名する](diagrams/local-D008.png)

図の原本: [Mermaid](diagrams/local-D008.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D009"></a>
### 作ったプロジェクト、アプリの記録、登録した声の控えは取らない

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 作ったプロジェクト、アプリの記録、登録した声の控えは取らない。Time Machineも使わず、アプリの記録の写しも作らない。動画はYouTubeに、絵は公開ページに残り、記録が壊れたら作り直す（学習者が決めた）。 |
| 根拠 | [detailed-design-ops/research.md の69行目](evidence.md#S044) — - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。<br>[detailed-design-ops/research.md の57行目](evidence.md#S038) — - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の69行目](evidence.md#S044) — - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design-ops/research.md の69行目](evidence.md#S044)

> - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。

出典: [docs/detailed-design-ops/research.md 69行目](research.md#L69)

[detailed-design-ops/research.md の57行目](evidence.md#S038)

> - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。

出典: [docs/detailed-design-ops/research.md 57行目](research.md#L57)

#### 作ったプロジェクト、アプリの記録、登録した声の控えは取らない

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作ったプロジェクト、アプリの記録、登録した声の控えは取らない"]
  n1["内容: 作ったプロジェクト、アプリの記録、登録した声の控えは取らない。Time Machineも使わず、アプリの記録の写しも作らない。動画はYouTubeに、絵は公開ページに残り、記録が壊れた…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![作ったプロジェクト、アプリの記録、登録した声の控えは取らない](diagrams/local-D009.png)

図の原本: [Mermaid](diagrams/local-D009.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D010"></a>
### 使っている部品の版は月に1度まとめて上げ、手元の検査と実機の知ら…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | 使っている部品（Goの部品・npmの部品・Wails・FirebaseのAndroidの部品）の版は月に1度まとめて上げ、手元の検査と実機の知らせで確かめる。Wailsは試作の段階の版なので、変更の記録を読んでから上げる。漏れの勧告があれば月を待たない（学習者が決めた）。 |
| 根拠 | [detailed-design-ops/research.md の58行目](evidence.md#S039) — - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design-ops/research.md の58行目](evidence.md#S039) — - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | true |
| 関連する未決 | [FCMの送り先のtokenが非推奨になり、FIDに移る途中である](evidence.md#U004) — 【技術調査】FCMの送り先のtokenが非推奨になり、FIDに移る途中である。いつFIDに移すか（Firebaseの部品を上げるとgetTokenが使えなくなるか）。 / FIDで送る形（スマホが送る値、取り次ぎ役のmessageの欄）と、移す時期が決まる。 / 検証: Firebaseの資料と部品の版の記録を、部品を上げるときに読む。FIDで受けて送る試作を作る。 |

[detailed-design-ops/research.md の58行目](evidence.md#S039)

> - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。

出典: [docs/detailed-design-ops/research.md 58行目](research.md#L58)

#### 使っている部品の版は月に1度まとめて上げ、手元の検査と実機の知ら…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["使っている部品の版は月に1度まとめて上げ、手元の検査と実機の知ら…"]
  n1["内容: 使っている部品（Goの部品・npmの部品・Wails・FirebaseのAndroidの部品）の版は月に1度まとめて上げ、手元の検査と実機の知らせで確かめる。Wailsは試作の段階の版…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![使っている部品の版は月に1度まとめて上げ、手元の検査と実機の知ら…](diagrams/local-D010.png)

図の原本: [Mermaid](diagrams/local-D010.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 遷移

状態を持たないため、遷移も無い。

## 並行制御

<a id="P001"></a>
### Cloudflareの取り次ぎ役の版

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | Cloudflareの取り次ぎ役の版。 |
| 排他の範囲 | GitHub Actionsのconcurrencyの群ci-枝の名前。 |
| 取得順序 | 同じ枝の実行を1つずつ動かす。 |
| 確保する時点 | 実行の始まりで群に入る。 |
| 解放する時点 | 実行の終わり。 |
| 上限の更新 | 非該当。 |
| 時刻と等号 | 非該当。 |
| 競合の勝敗 | main以外は新しいpushが古い実行を取り消す。mainは取り消さず、配備を途中で止めない。 |
| 確認条件 | [mainへの配備の仕事が動いている](verification.md#C006) — mainへの配備の仕事が動いている。 / mainへもう1つmergeする。 / 前の実行は取り消されず最後まで動き、次の実行はその後に動く。 |

#### Cloudflareの取り次ぎ役の版

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Cloudflareの取り次ぎ役の版"]
  n1["保護するデータ: Cloudflareの取り次ぎ役の版。"]
  n2["排他の範囲: GitHub Actionsのconcurrencyの群ci-枝の名前。"]
  n3["取得順序: 同じ枝の実行を1つずつ動かす。"]
  n4["確保する時点: 実行の始まりで群に入る。"]
  n5["競合の勝敗: main以外は新しいpushが古い実行を取り消す。mainは取り消さず、配備を途中で止めない。"]
  n6["解放する時点: 実行の終わり。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>

![Cloudflareの取り次ぎ役の版](diagrams/local-P001.png)

図の原本: [Mermaid](diagrams/local-P001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P002"></a>
### 取り次ぎ役とPCの1本の接続

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | 取り次ぎ役とPCの1本の接続。 |
| 排他の範囲 | Durable Objectは、同じPCの鍵で新しい接続が来ると古い接続を1012（replaced）で閉じる。 |
| 取得順序 | 後から来た接続が勝つ。 |
| 確保する時点 | helloが通ったとき。 |
| 解放する時点 | 閉じたとき。 |
| 上限の更新 | 非該当。 |
| 時刻と等号 | PCアプリは切れると1秒から60秒まで間を空けてつなぎ直す。 |
| 競合の勝敗 | 後から来た接続。PCアプリと試験が同じ鍵でつなぐと互いに取り合うため、本物の取り次ぎ役で試すときはPCアプリを止める。 |
| 確認条件 | [PCアプリが取り次ぎ役につながっている](verification.md#C012) — PCアプリが取り次ぎ役につながっている。 / 同じPCの鍵で試験の接続を開く。 / 取り次ぎ役はPCアプリの接続を1012で閉じ、試験の接続が使われる。PCアプリはつなぎ直そうとする。 |

#### 取り次ぎ役とPCの1本の接続

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["取り次ぎ役とPCの1本の接続"]
  n1["保護するデータ: 取り次ぎ役とPCの1本の接続。"]
  n2["排他の範囲: Durable Objectは、同じPCの鍵で新しい接続が来ると古い接続を1012（replaced）で閉じる。"]
  n3["取得順序: 後から来た接続が勝つ。"]
  n4["確保する時点: helloが通ったとき。"]
  n5["競合の勝敗: 後から来た接続。PCアプリと試験が同じ鍵でつなぐと互いに取り合うため、本物の取り次ぎ役で試すときはPCアプリを止める。"]
  n6["解放する時点: 閉じたとき。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>

![取り次ぎ役とPCの1本の接続](diagrams/local-P002.png)

図の原本: [Mermaid](diagrams/local-P002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
