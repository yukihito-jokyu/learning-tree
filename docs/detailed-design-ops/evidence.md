<!-- generated-by: write-detailed-design-document; body-sha256: 7271a8f2745eba119288113c531ebbb64b6aec332b3397caa0d97c199d01c381 -->
# 根拠と未決事項と変更

## この文書の略語

- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **APK**: Androidのアプリのファイル。基盤ではmobile/bin/learning-tree.apk。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **FID**: Firebase Installation ID。Firebaseがアプリの入れ物ごとに付ける識別子。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **HTTP**: Webの通信の取り決め。
- **HTTPS**: 暗号化したHTTP。
- **API**: ほかのプログラムから使うための窓口。
- **CPU**: 中央処理装置。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **DNSSEC**: DNSの答えに署名する仕組み。
- **CNAME**: DNSの記録の種類（別の名前を指す）。
- **MX**: DNSの記録の種類（メールの受け先）。
- **TXT**: DNSの記録の種類（文字の情報）。
- **AAAA**: DNSの記録の種類（IPv6の番号）。
- **VAPID**: Webプッシュで送り元を示す鍵の取り決め（本書では使わなくなった）。
- **NDK**: Androidのネイティブの部品を作る道具。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **PBKDF2**: 合言葉から照合用の値を作る計算の方式。わざと時間をかけて総当たりを難しくする。
- **CLI**: 文字で命令を打って使う道具。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。

[入口に戻る](README.md)

引き継いだ記述と追加提案を分け、未決の影響と要件変更の判断を辿れるようにする。

## 根拠

<a id="S001"></a>
### detailed-design-ops/research.md の7行目

[research.md 7行目](research.md#L7)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の7行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の7行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudf…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の7行目](diagrams/local-S001.png)

図の原本: [Mermaid](diagrams/local-S001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S002"></a>
### detailed-design-ops/research.md の8行目

[research.md 8行目](research.md#L8)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の8行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の8行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の8行目](diagrams/local-S002.png)

図の原本: [Mermaid](diagrams/local-S002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S003"></a>
### detailed-design-ops/research.md の9行目

[research.md 9行目](research.md#L9)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の9行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の9行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の9行目](diagrams/local-S003.png)

図の原本: [Mermaid](diagrams/local-S003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S004"></a>
### detailed-design-ops/research.md の10行目

[research.md 10行目](research.md#L10)

> - Windows は今は試さない。スマホアプリは Android と iPhone の両方に対応し、試すのは Android だけにする。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の10行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の10行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - Windows は今は試さない。スマホアプリは Android と iPhone の両方に対応し、試すのは Android だけにする。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の10行目](diagrams/local-S004.png)

図の原本: [Mermaid](diagrams/local-S004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S005"></a>
### detailed-design-ops/research.md の14行目

[research.md 14行目](research.md#L14)

> - yukihi.tokyo のネームサーバーは elmo.ns.cloudflare.com と haley.ns.cloudflare.com。MX と TXT の記録は無く、DS の記録（DNSSEC）も無い。study. と app. には記録が無かった（cloudflare-dns.com の DNS over HTTPS で引いた）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の14行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の14行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - yukihi.tokyo のネームサーバーは elmo.ns.cloudflare.com と haley.ns.cloudflare.com。MX と TXT の記録は無く、DS…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の14行目](diagrams/local-S005.png)

図の原本: [Mermaid](diagrams/local-S005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S006"></a>
### detailed-design-ops/research.md の15行目

[research.md 15行目](research.md#L15)

> - Cloudflare の説明では、Workers の Custom Domain は「既に CNAME の記録がある住所には作れない」。A・AAAA の記録がある場合の動きは書かれていない（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/ 、2026-11-12 更新）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の15行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の15行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - Cloudflare の説明では、Workers の Custom Domain は「既に CNAME の記録がある住所には作れない」。A・AAAA の記録がある場合の動きは書かれ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の15行目](diagrams/local-S006.png)

図の原本: [Mermaid](diagrams/local-S006.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S007"></a>
### detailed-design-ops/research.md の16行目

[research.md 16行目](research.md#L16)

> - `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の16行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の16行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - &#96;pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo&#96; で配備した。wrangler 4.…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の16行目](diagrams/local-S007.png)

図の原本: [Mermaid](diagrams/local-S007.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S008"></a>
### detailed-design-ops/research.md の17行目

[research.md 17行目](research.md#L17)

> - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の17行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の17行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の17行目](diagrams/local-S008.png)

図の原本: [Mermaid](diagrams/local-S008.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S009"></a>
### detailed-design-ops/research.md の18行目

[research.md 18行目](research.md#L18)

> - PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に使うように直した。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の18行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の18行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の18行目](diagrams/local-S009.png)

図の原本: [Mermaid](diagrams/local-S009.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S010"></a>
### detailed-design-ops/research.md の20行目

[research.md 20行目](research.md#L20)

> - Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration counts above 100000 are not supported (requested 600000).」で失敗した。手元の wrangler dev では 600,000 回が通っていたので、手元の試験では気づけない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の20行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の20行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration c…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の20行目](diagrams/local-S010.png)

図の原本: [Mermaid](diagrams/local-S010.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S011"></a>
### detailed-design-ops/research.md の23行目

[research.md 23行目](research.md#L23)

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

![detailed-design-ops/research.md の23行目](diagrams/local-S011.png)

図の原本: [Mermaid](diagrams/local-S011.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S012"></a>
### detailed-design-ops/research.md の27行目

[research.md 27行目](research.md#L27)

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

![detailed-design-ops/research.md の27行目](diagrams/local-S012.png)

図の原本: [Mermaid](diagrams/local-S012.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S013"></a>
### detailed-design-ops/research.md の29行目

[research.md 29行目](research.md#L29)

> - Android は、Mac で作った APK を直接入れる（選択式の答え）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の29行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の29行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - Android は、Mac で作った APK を直接入れる（選択式の答え）。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の29行目](diagrams/local-S013.png)

図の原本: [Mermaid](diagrams/local-S013.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S014"></a>
### detailed-design-ops/research.md の30行目

[research.md 30行目](research.md#L30)

> - iPhone は、Apple Developer Program に登録せず、無料のアカウントのまま使う（選択式の答え）。Apple の説明では、無料のアカウント（Personal Team）で入れたアプリの許可は 7 日で切れ、作り直して入れ直す（https://developer.apple.com/support/compare-memberships/ ）。無料のアカウントでプッシュ通知を使えるかは、Apple の表（https://developer.apple.com/help/account/reference/supported-capabilities-ios ）の文字から読み取れず、未確認である。Xcode で試し、使えなければ iPhone では開いている間だけ知らせる。登録の料金は Apple の日本語のページでは年 99 ドルで、円の額は書かれていない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の30行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の30行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - iPhone は、Apple Developer Program に登録せず、無料のアカウントのまま使う（選択式の答え）。Apple の説明では、無料のアカウント（Personal…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の30行目](diagrams/local-S014.png)

図の原本: [Mermaid](diagrams/local-S014.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S015"></a>
### detailed-design-ops/research.md の31行目

[research.md 31行目](research.md#L31)

> - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の31行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の31行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実："]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の31行目](diagrams/local-S015.png)

図の原本: [Mermaid](diagrams/local-S015.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S016"></a>
### detailed-design-ops/research.md の32行目

[research.md 32行目](research.md#L32)

>   - FCM：Firebase の料金の表で Cloud Messaging は Spark で「No-cost」（https://firebase.google.com/pricing ）。端末は Android 7.0 以上で Google Play ストアが入っている必要があり、Google Play で配らなくてもよい（https://firebase.google.com/docs/cloud-messaging/android/client ）。アプリは google-services.json と Google services の Gradle のプラグインと firebase-messaging を使う（https://firebase.google.com/docs/android/setup ）。サーバーからは HTTP v1 の API に、サービスアカウントから作る短い期限の OAuth 2.0 の鍵で送る。Android の Doze の説明は、急ぎの知らせに FCM の優先度の高い通知を勧める（https://developer.android.com/training/monitoring-device-state/doze-standby ）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の32行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の32行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - FCM：Firebase の料金の表で Cloud Messaging は Spark で「No-cost」（https://firebase.google.com/pricing…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の32行目](diagrams/local-S016.png)

図の原本: [Mermaid](diagrams/local-S016.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S017"></a>
### detailed-design-ops/research.md の36行目

[research.md 36行目](research.md#L36)

> - Wails v3.1.0 のソース：Android と iOS の作り方（build/android の Gradle の一式、NDK、adb）がある。通知の部品（pkg/services/notifications）は iOS では中身の無い仮のもので、Android の実装は無い。閉じたアプリへの知らせは自分で作る。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の36行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の36行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - Wails v3.1.0 のソース：Android と iOS の作り方（build/android の Gradle の一式、NDK、adb）がある。通知の部品（pkg/serv…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の36行目](diagrams/local-S017.png)

図の原本: [Mermaid](diagrams/local-S017.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S018"></a>
### detailed-design-ops/research.md の41行目

[research.md 41行目](research.md#L41)

> - Firebase は CLI でできた（学習者の問い「firebaseのプロジェクトもcliで操作できないか？」）。学習者が `firebase login` と `gcloud auth login` をし、残りを CLI で行った：`firebase projects:create <プロジェクトのID> -n learning-tree`、`firebase apps:create ANDROID learning-tree -a tokyo.yukihi.learningtree`、`firebase apps:sdkconfig ANDROID <アプリのID> -o mobile/build/android/app/google-services.json`。初めての利用の同意の画面は出なかった。fcm.googleapis.com は作った時点で有効だった。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の41行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の41行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - Firebase は CLI でできた（学習者の問い「firebaseのプロジェクトもcliで操作できないか？」）。学習者が &#96;firebase login&#96; と &#96;gcloud …"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の41行目](diagrams/local-S018.png)

図の原本: [Mermaid](diagrams/local-S018.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S019"></a>
### detailed-design-ops/research.md の42行目

[research.md 42行目](research.md#L42)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の42行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の42行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は &#96;gclou…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の42行目](diagrams/local-S019.png)

図の原本: [Mermaid](diagrams/local-S019.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S020"></a>
### detailed-design-ops/research.md の43行目

[research.md 43行目](research.md#L43)

> - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の43行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の43行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の43行目](diagrams/local-S020.png)

図の原本: [Mermaid](diagrams/local-S020.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S021"></a>
### detailed-design-ops/research.md の44行目

[research.md 44行目](research.md#L44)

> - スマホアプリは mobile フォルダ（Wails v3.1.0、パッケージ名 tokyo.yukihi.learningtree、最小 Android 7.0）。画面は React（@lt/mobile-ui）で、取り次ぎ役との話と鍵の保管は Go（PhoneService、Android の暗号化した保管 application.Mobile.SecureSet）が受け持つ。Java の LtMessagingService と MainActivity が、知らせの許可を求め、FCM のトークンを Go の知らせ push:token で渡す。APK は 21.5MB。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の44行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の44行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - スマホアプリは mobile フォルダ（Wails v3.1.0、パッケージ名 tokyo.yukihi.learningtree、最小 Android 7.0）。画面は Reac…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の44行目](diagrams/local-S021.png)

図の原本: [Mermaid](diagrams/local-S021.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S022"></a>
### detailed-design-ops/research.md の45行目

[research.md 45行目](research.md#L45)

> - app.yukihi.tokyo は /api/ だけを受け、画面を配らない（404）ようにした。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の45行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の45行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - app.yukihi.tokyo は /api/ だけを受け、画面を配らない（404）ようにした。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の45行目](diagrams/local-S022.png)

図の原本: [Mermaid](diagrams/local-S022.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S023"></a>
### detailed-design-ops/research.md の46行目

[research.md 46行目](research.md#L46)

> - ルートの Taskfile の macOS 向けの cgo の設定（-mmacosx-version-min=13.0）は、Android の NDK の clang では誤りになるため、Android の作成では外す。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の46行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の46行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - ルートの Taskfile の macOS 向けの cgo の設定（-mmacosx-version-min=13.0）は、Android の NDK の clang では誤りにな…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の46行目](diagrams/local-S023.png)

図の原本: [Mermaid](diagrams/local-S023.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S024"></a>
### detailed-design-ops/research.md の47行目

[research.md 47行目](research.md#L47)

> - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の47行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の47行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC …"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の47行目](diagrams/local-S024.png)

図の原本: [Mermaid](diagrams/local-S024.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S025"></a>
### detailed-design-ops/research.md の49行目

[research.md 49行目](research.md#L49)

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

![detailed-design-ops/research.md の49行目](diagrams/local-S025.png)

図の原本: [Mermaid](diagrams/local-S025.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S026"></a>
### detailed-design-ops/research.md の50行目

[research.md 50行目](research.md#L50)

> - iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、実機での確かめ（無料のアカウントでの入れ方と知らせ）は行わない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の50行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の50行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の50行目](diagrams/local-S026.png)

図の原本: [Mermaid](diagrams/local-S026.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S027"></a>
### requirement/requirement-document.md の1299行目

[requirement-document.md 1299行目](../requirement/requirement-document.md#L1299)

> > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の1299行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の1299行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: &gt; 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![requirement/requirement-document.md の1299行目](diagrams/local-S027.png)

図の原本: [Mermaid](diagrams/local-S027.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S028"></a>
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

![basic-design/basic-design-document.md の330行目](diagrams/local-S028.png)

図の原本: [Mermaid](diagrams/local-S028.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S029"></a>
### detailed-design/research.md の179行目

[research.md 179行目](../detailed-design/research.md#L179)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の179行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の179行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の179行目](diagrams/local-S029.png)

図の原本: [Mermaid](diagrams/local-S029.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S030"></a>
### detailed-design/research.md の181行目

[research.md 181行目](../detailed-design/research.md#L181)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / decision

#### detailed-design/research.md の181行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の181行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にして…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の181行目](diagrams/local-S030.png)

図の原本: [Mermaid](diagrams/local-S030.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S031"></a>
### detailed-design/research.md の186行目

[research.md 186行目](../detailed-design/research.md#L186)

> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の186行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の186行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/bill…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の186行目](diagrams/local-S031.png)

図の原本: [Mermaid](diagrams/local-S031.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S032"></a>
### detailed-design/research.md の190行目

[research.md 190行目](../detailed-design/research.md#L190)

> - 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。

SHA-256: `afb369fad0c26eb21a5528df8d23f4a2e9feecc6985be23b47aca075beec6209` / verification

#### detailed-design/research.md の190行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の190行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/project…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design/research.md の190行目](diagrams/local-S032.png)

図の原本: [Mermaid](diagrams/local-S032.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S033"></a>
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

![detailed-design/research.md の192行目](diagrams/local-S033.png)

図の原本: [Mermaid](diagrams/local-S033.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S034"></a>
### detailed-design/research.md の195〜196行目

[research.md 195行目](../detailed-design/research.md#L195)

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

![detailed-design/research.md の195〜196行目](diagrams/local-S034.png)

図の原本: [Mermaid](diagrams/local-S034.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S035"></a>
### detailed-design-ops/research.md の54行目

[research.md 54行目](research.md#L54)

> - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の54行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の54行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の54行目](diagrams/local-S035.png)

図の原本: [Mermaid](diagrams/local-S035.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S036"></a>
### detailed-design-ops/research.md の55行目

[research.md 55行目](research.md#L55)

> - リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の55行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の55行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の55行目](diagrams/local-S036.png)

図の原本: [Mermaid](diagrams/local-S036.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S037"></a>
### detailed-design-ops/research.md の56行目

[research.md 56行目](research.md#L56)

> - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の56行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の56行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しと…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の56行目](diagrams/local-S037.png)

図の原本: [Mermaid](diagrams/local-S037.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S038"></a>
### detailed-design-ops/research.md の57行目

[research.md 57行目](research.md#L57)

> - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の57行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の57行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の57行目](diagrams/local-S038.png)

図の原本: [Mermaid](diagrams/local-S038.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S039"></a>
### detailed-design-ops/research.md の58行目

[research.md 58行目](research.md#L58)

> - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の58行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の58行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の58行目](diagrams/local-S039.png)

図の原本: [Mermaid](diagrams/local-S039.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S040"></a>
### detailed-design-ops/research.md の59行目

[research.md 59行目](research.md#L59)

> - 組織と責任、人の育成、引き継ぎと終わらせ方は、作る人も使う人も学習者1人なので対象外にする。人に渡すときか公開するときに見直す。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の59行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の59行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - 組織と責任、人の育成、引き継ぎと終わらせ方は、作る人も使う人も学習者1人なので対象外にする。人に渡すときか公開するときに見直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の59行目](diagrams/local-S040.png)

図の原本: [Mermaid](diagrams/local-S040.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S041"></a>
### detailed-design-ops/research.md の63行目

[research.md 63行目](research.md#L63)

> - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の63行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の63行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gr…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の63行目](diagrams/local-S041.png)

図の原本: [Mermaid](diagrams/local-S041.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S043"></a>
### detailed-design-ops/research.md の65行目

[research.md 65行目](research.md#L65)

> - アプリの記録（learning-tree.db）は SQLite の WAL の形で書く（本体の詳細設計）。WAL の形では、本体のファイルと -wal のファイルを別の時刻に写すと、写しが食い違うことがある。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / verification

#### detailed-design-ops/research.md の65行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の65行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: verification"]
  n3["引用: - アプリの記録（learning-tree.db）は SQLite の WAL の形で書く（本体の詳細設計）。WAL の形では、本体のファイルと -wal のファイルを別の時刻に写す…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の65行目](diagrams/local-S043.png)

図の原本: [Mermaid](diagrams/local-S043.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S044"></a>
### detailed-design-ops/research.md の69行目

[research.md 69行目](research.md#L69)

> - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。

SHA-256: `1612e58df9c3f44469fbed4cefdf085d57de9e353b4b5db619619a082eb1b809` / decision

#### detailed-design-ops/research.md の69行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design-ops/research.md の69行目"]
  n1["資料のパス: docs/detailed-design-ops/research.md"]
  n2["区分: decision"]
  n3["引用: - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>

![detailed-design-ops/research.md の69行目](diagrams/local-S044.png)

図の原本: [Mermaid](diagrams/local-S044.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 未決事項

<a id="U001"></a>
### CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 |
| 検証内容・状態 | リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |
| 採用できる結果 | 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 |
| 独立して進める範囲 | 手元の検査と配備の命令は動いている。 |
| 確認する担当 | 開発者（リポジトリを作った後） |
| 影響する設計 | [開発はdevelopで行い、developへのpushとプルリク…](common.md#D002) — 開発はdevelopで行い、developへのpushとプルリクエストでは検査だけを、mainへのpush（merge）では検査が通ったら配備する（学習者が決めた）。CIはコードだけを上げ、秘密の値は渡さない。秘密の値は、初めての配備と鍵の作り直しのときに学習者のPCの配備の命令が入れ、Cloudflareが版をまたいで残す。 / 採用: accepted / 検証: unverified<br>[基盤のフォルダのリポジトリは、作る順番の最初のまとまりができてか…](common.md#D007) — 基盤のフォルダ（foundation）のリポジトリは、作る順番の最初のまとまりができてから作る。それまでgitの管理に入れず、CIも動かさない（学習者が決めた）。 / 採用: accepted / 検証: unverified<br>[CIで検査し、mainへのmergeで配備する](features.md#F003) — 人の手順を減らし、検査の通ったコードだけを配備する。<br>[github_settings](data.md#T001) — CIの配備に要る、リポジトリの秘密の値と変数である。値はリポジトリのファイルに置かない。 / GitHubの画面で1つずつ差し替える。 / 使わなくなったトークンはCloudflareで消し、ここからも消す。 |

#### CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…"]
  n1["未決の内容: 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler…"]
  n2["検証内容・状態: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができ…"]
  n3["採用できる結果: 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。"]
  n4["影響する設計: 判断「開発はdevelopで行い、developへのpushとプルリク…」 開発はdevelopで行い、developへのpushとプルリクエストでは検査だけを、mainへのp…"]
  n5["独立して進める範囲: 手元の検査と配備の命令は動いている。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](diagrams/local-U001.png)

図の原本: [Mermaid](diagrams/local-U001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U002"></a>
### スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。 |
| 検証内容・状態 | スマホを充電から外して画面を消し、しばらく置いてからPCから知らせを送る。 |
| 採用できる結果 | 届くまでの時間が分かり、遅いなら設定の案内を決める。 |
| 独立して進める範囲 | 裏にあるときと処理が止められたときの到着は確かめた。 |
| 確認する担当 | 学習者と開発者（実機） |
| 影響する設計 | [スマホへの知らせはFCMのHTTP v1で送る](common.md#D003) — スマホへの知らせはFCMのHTTP v1で送る（学習者が選んだ）。取り次ぎ役には、学習者のFirebaseのプロジェクトのサービスアカウントfcm-senderの鍵だけを入れ、役割はFirebase Cloud Messagingの送信（roles/firebasecloudmessaging.admin）だけにする。鍵はgcloudの出力をwrangler secret putへ直接渡し、ファイルに残さない。 / 採用: accepted / 検証: passed<br>[スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |

#### スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…"]
  n1["未決の内容: 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。"]
  n2["検証内容・状態: スマホを充電から外して画面を消し、しばらく置いてからPCから知らせを送る。"]
  n3["採用できる結果: 届くまでの時間が分かり、遅いなら設定の案内を決める。"]
  n4["影響する設計: 判断「スマホへの知らせはFCMのHTTP v1で送る」 スマホへの知らせはFCMのHTTP v1で送る（学習者が選んだ）。取り次ぎ役には、学習者のFirebaseのプロジェクト…"]
  n5["独立して進める範囲: 裏にあるときと処理が止められたときの到着は確かめた。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…](diagrams/local-U002.png)

図の原本: [Mermaid](diagrams/local-U002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U003"></a>
### Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【試作】Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵が、日を空けても、同じ署名のAPKを上書きしても残るか。 |
| 検証内容・状態 | 数日後に開く。新しい版を上書きで入れて開く。 2026-11-16に、同じ署名の新しい版を上書きで入れても鍵が残ることを確かめた。数日後に開く確認だけが残る。 |
| 採用できる結果 | 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 |
| 独立して進める範囲 | つなぎ直しの手順は本体の設計にある。 |
| 確認する担当 | 学習者（数日後に開く）と開発者 |
| 影響する設計 | [スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |

#### Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…"]
  n1["未決の内容: 【試作】Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵が、日を空けても、同じ署名のAPKを上書きしても残るか。"]
  n2["検証内容・状態: 数日後に開く。新しい版を上書きで入れて開く。 2026-11-16に、同じ署名の新しい版を上書きで入れても鍵が残ることを確かめた。数日後に開く確認だけが残る。"]
  n3["採用できる結果: 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。"]
  n4["影響する設計: 「スマホアプリを作って入れる」 学習者のAndroidに、知らせを受けるスマホアプリを入れる。"]
  n5["独立して進める範囲: つなぎ直しの手順は本体の設計にある。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](diagrams/local-U003.png)

図の原本: [Mermaid](diagrams/local-U003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U004"></a>
### FCMの送り先のtokenが非推奨になり、FIDに移る途中である

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】FCMの送り先のtokenが非推奨になり、FIDに移る途中である。いつFIDに移すか（Firebaseの部品を上げるとgetTokenが使えなくなるか）。 |
| 検証内容・状態 | Firebaseの資料と部品の版の記録を、部品を上げるときに読む。FIDで受けて送る試作を作る。 |
| 採用できる結果 | FIDで送る形（スマホが送る値、取り次ぎ役のmessageの欄）と、移す時期が決まる。 |
| 独立して進める範囲 | 今のtokenの形で送れる。移す間はtokenの欄でもFIDを受ける（根拠「detailed-design/research.md の190行目」）。 |
| 確認する担当 | 開発者（調査） |
| 影響する設計 | [GoogleのOAuthとFCMへの送信（取り次ぎ役から）](interfaces.md#IF004) — FCMのトークン、知らせの種類、題、依頼のIDを受ける。 / FCMの状態値を返す。 / OAuthの失敗と、FCMへ送れなかったとき（つながらない・答えが壊れている）は状態値0として扱う。FCMの404と、400でerrorCodeがUNREGISTEREDのときだけトークンを無効とし、ほかの400は中身の誤りとして届け先を消さない（FCMの資料はINVALID_ARGUMENTが中身の誤りでも返るとする）。 / 入力: message.token: string 必須 NULL不可, FCMの登録トークン。 / message.notification.title: string 必須 NULL不可, 作成が終わりましたか作成に失敗しました。 / message.notification.body: string 必須 NULL不可, 依頼の題。 / message.data.kind: string 必須 NULL不可, doneかfailed。 / message.data.request_id: string 必須 NULL不可, 依頼のUUID。 / message.android.priority: string 必須 NULL不可, high固定。眠っている端末にも届けるため。 / 応答: sent: FCMが受け付けた（2xx）。 () / unregistered: トークンが無効。取り次ぎ役は届け先を消す。 (status: integer 必須 NULL不可, 404か、errorCodeがUNREGISTEREDの400。) / failed: OAuthか送信が失敗した。 (status: integer 必須 NULL不可, FCMの状態値。OAuthの失敗と鍵が無いときは0。) / 最大サイズ: 題は100文字で切る。<br>[Firebaseを用意してFCMの鍵を入れる](features.md#F004) — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。<br>[スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |

#### FCMの送り先のtokenが非推奨になり、FIDに移る途中である

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["FCMの送り先のtokenが非推奨になり、FIDに移る途中である"]
  n1["未決の内容: 【技術調査】FCMの送り先のtokenが非推奨になり、FIDに移る途中である。いつFIDに移すか（Firebaseの部品を上げるとgetTokenが使えなくなるか）。"]
  n2["検証内容・状態: Firebaseの資料と部品の版の記録を、部品を上げるときに読む。FIDで受けて送る試作を作る。"]
  n3["採用できる結果: FIDで送る形（スマホが送る値、取り次ぎ役のmessageの欄）と、移す時期が決まる。"]
  n4["影響する設計: 「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」 FCMのトークン、知らせの種類、題、依頼のIDを受ける。 / FCMの状態値を返す。 / OAuthの失敗と、F…"]
  n5["独立して進める範囲: 今のtokenの形で送れる。移す間はtokenの欄でもFIDを受ける（根拠「detailed-design/research.md の190行目」）。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![FCMの送り先のtokenが非推奨になり、FIDに移る途中である](diagrams/local-U004.png)

図の原本: [Mermaid](diagrams/local-U004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 変更

<a id="CH001"></a>
### 住所（判断「ドメインはCloudflareで取ったものでなくてよく、登録先は…」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 住所（判断「ドメインはCloudflareで取ったものでなくてよく、登録先は…」） |
| 変更前 | 公開ページはドメインそのもの、スマホアプリはapp.ドメインに置き、ドメインはCloudflare Registrarで取る。 |
| 変更後 | 既にあるドメインを使い、同じゾーンの中の住所を配備の命令の引数で決める（基盤ではstudy.yukihi.tokyo。初めはapp.yukihi.tokyoも使ったが、のちに1つにまとめた）。 |
| 理由 | 学習者が既にあるドメインを使うと決め、ドメインそのものには既存のポートフォリオがあった。 |
| 影響 | 配備の命令の引数、CIの変数、取り次ぎ役の住所の振り分け。 |
| 根拠 | [detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。<br>[detailed-design/research.md の195〜196行目](evidence.md#S034) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。 |
| 採用判断 | accepted |

[detailed-design-ops/research.md の7行目](evidence.md#S001)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

出典: [docs/detailed-design-ops/research.md 7行目](research.md#L7)

[detailed-design-ops/research.md の8行目](evidence.md#S002)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

出典: [docs/detailed-design-ops/research.md 8行目](research.md#L8)

[detailed-design/research.md の195〜196行目](evidence.md#S034)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。

出典: [docs/detailed-design/research.md 195行目](../detailed-design/research.md#L195)

#### 住所（判断「ドメインはCloudflareで取ったものでなくてよく、登録先は…」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["住所（判断「ドメインはCloudflareで取ったものでなくてよく、登録先は…」）"]
  n1["変更前: 公開ページはドメインそのもの、スマホアプリはapp.ドメインに置き、ドメインはCloudflare Registrarで取る。"]
  n2["変更後: 既にあるドメインを使い、同じゾーンの中の住所を配備の命令の引数で決める（基盤ではstudy.yukihi.tokyo。初めはapp.yukihi.tokyoも使ったが、のちに1つにま…"]
  n3["理由: 学習者が既にあるドメインを使うと決め、ドメインそのものには既存のポートフォリオがあった。"]
  n4["影響: 配備の命令の引数、CIの変数、取り次ぎ役の住所の振り分け。"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![住所（判断「ドメインはCloudflareで取ったものでなくてよく、登録先は…」）](diagrams/local-CH001.png)

図の原本: [Mermaid](diagrams/local-CH001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH002"></a>
### 知らせの鍵（判断「スマホへの知らせはFCMのHTTP v1で送る」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 知らせの鍵（判断「スマホへの知らせはFCMのHTTP v1で送る」） |
| 変更前 | 取り次ぎ役はWebプッシュのVAPIDの鍵を秘密の値に持ち、配備の命令が初めての配備で作る。 |
| 変更後 | 取り次ぎ役はFCMのサービスアカウントの鍵を秘密の値に持ち、Firebaseの用意のときに入れる。VAPIDの3つの秘密の値は消した。 |
| 理由 | スマホアプリをWails v3のアプリにし、知らせをFCMにした（学習者が選んだ）。 |
| 影響 | 配備の命令（VAPIDの鍵を作らない）、取り次ぎ役の秘密の値、手元の試験の偽のGoogle。 |
| 根拠 | [detailed-design-ops/research.md の31行目](evidence.md#S015) — - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：<br>[detailed-design-ops/research.md の42行目](evidence.md#S019) — - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。 |
| 採用判断 | accepted |

[detailed-design-ops/research.md の31行目](evidence.md#S015)

> - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：

出典: [docs/detailed-design-ops/research.md 31行目](research.md#L31)

[detailed-design-ops/research.md の42行目](evidence.md#S019)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

出典: [docs/detailed-design-ops/research.md 42行目](research.md#L42)

#### 知らせの鍵（判断「スマホへの知らせはFCMのHTTP v1で送る」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["知らせの鍵（判断「スマホへの知らせはFCMのHTTP v1で送る」）"]
  n1["変更前: 取り次ぎ役はWebプッシュのVAPIDの鍵を秘密の値に持ち、配備の命令が初めての配備で作る。"]
  n2["変更後: 取り次ぎ役はFCMのサービスアカウントの鍵を秘密の値に持ち、Firebaseの用意のときに入れる。VAPIDの3つの秘密の値は消した。"]
  n3["理由: スマホアプリをWails v3のアプリにし、知らせをFCMにした（学習者が選んだ）。"]
  n4["影響: 配備の命令（VAPIDの鍵を作らない）、取り次ぎ役の秘密の値、手元の試験の偽のGoogle。"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![知らせの鍵（判断「スマホへの知らせはFCMのHTTP v1で送る」）](diagrams/local-CH002.png)

図の原本: [Mermaid](diagrams/local-CH002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH003"></a>
### データの控え（判断「作ったプロジェクト、アプリの記録、登録した声の控えは取らない…」）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | データの控え（判断「作ったプロジェクト、アプリの記録、登録した声の控えは取らない…」） |
| 変更前 | 控えはTime Machineに任せ、アプリが1日1つ記録の写しを作る。 |
| 変更後 | 控えは取らない。Time Machineもアプリの記録の写しも使わない。 |
| 理由 | 学習者がTime Machineを使わないと決め、代わりの控えも取らないと選んだ。 |
| 影響 | 記録の写しを作る処理と、写しから戻す処理、その確認条件を除いた。記録が壊れたら作り直す。 |
| 根拠 | [detailed-design-ops/research.md の69行目](evidence.md#S044) — - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。<br>[detailed-design-ops/research.md の57行目](evidence.md#S038) — - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。 |
| 採用判断 | accepted |

[detailed-design-ops/research.md の69行目](evidence.md#S044)

> - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。

出典: [docs/detailed-design-ops/research.md 69行目](research.md#L69)

[detailed-design-ops/research.md の57行目](evidence.md#S038)

> - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。

出典: [docs/detailed-design-ops/research.md 57行目](research.md#L57)

#### データの控え（判断「作ったプロジェクト、アプリの記録、登録した声の控えは取らない…」）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["データの控え（判断「作ったプロジェクト、アプリの記録、登録した声の控えは取らない…」）"]
  n1["変更前: 控えはTime Machineに任せ、アプリが1日1つ記録の写しを作る。"]
  n2["変更後: 控えは取らない。Time Machineもアプリの記録の写しも使わない。"]
  n3["理由: 学習者がTime Machineを使わないと決め、代わりの控えも取らないと選んだ。"]
  n4["影響: 記録の写しを作る処理と、写しから戻す処理、その確認条件を除いた。記録が壊れたら作り直す。"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>

![データの控え（判断「作ったプロジェクト、アプリの記録、登録した声の控えは取らない…」）](diagrams/local-CH003.png)

図の原本: [Mermaid](diagrams/local-CH003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
