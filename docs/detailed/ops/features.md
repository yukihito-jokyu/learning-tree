<!-- generated-by: write-detailed-design-document; body-sha256: 3b168da1e3b1997deb06ced326d3add0d6e176bb5a5eb6c2492f4ef51fea7d15 -->
# 機能ごとの詳細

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
- **HTTP**: Webの通信の取り決め。
- **HTTPS**: 暗号化したHTTP。
- **WSS**: 暗号化したWebSocket（常時つなぐ通信）。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **DNSSEC**: DNSの答えに署名する仕組み。
- **MX**: DNSの記録の種類（メールの受け先）。
- **TXT**: DNSの記録の種類（文字の情報）。
- **USB**: ケーブルで機器をつなぐ規格。
- **NDK**: Androidのネイティブの部品を作る道具。
- **SDK**: 開発の道具一式。
- **JDK**: Javaの開発の道具。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **CLI**: 文字で命令を打って使う道具。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。

[入口に戻る](README.md)

開始条件から保存と結果までを追い、異常時の回復と確認方法へつなぐ。

## 機能

<a id="F001"></a>
## インフラ層の全体を置く

### 目的と根拠

どの部品がどの事業者のどこで動き、何が何へつながるかを、運用と障害の切り分けの起点にする。
[basic-design/basic-design-document.md の330行目](evidence.md#S028) — 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。<br>[detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。<br>[detailed-design-ops/research.md の27行目](evidence.md#S012) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design-ops/research.md の31行目](evidence.md#S015) — - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：<br>[detailed-design/research.md の179行目](evidence.md#S029) — - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。<br>[detailed-design/research.md の186行目](evidence.md#S031) — - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。<br>[GitHub](common.md#M004) — リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持つ。<br>[学習者のスマホ](common.md#M005) — Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。<br>[ドメインの登録先](common.md#M006) — ドメインの登録（基盤では国内のドメインの登録業者）。ネームサーバーをCloudflareに向け、DNSの中身はCloudflareのゾーンが持つ。

[basic-design/basic-design-document.md の330行目](evidence.md#S028)

> 取り次ぎ役と合言葉の確かめは、Webの処理を動かすCloudflareのWorkersに、公開ページとスマホアプリの画面は、Webページを置くCloudflareのPagesに置く。

出典: [docs/basic-design/basic-design-document.md 330行目](../../basic-design/basic-design-document.md#L330)

[detailed-design-ops/research.md の7行目](evidence.md#S001)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

出典: [docs/detailed-design-ops/research.md 7行目](research.md#L7)

[detailed-design-ops/research.md の8行目](evidence.md#S002)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

出典: [docs/detailed-design-ops/research.md 8行目](research.md#L8)

[detailed-design-ops/research.md の27行目](evidence.md#S012)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](research.md#L27)

[detailed-design-ops/research.md の31行目](evidence.md#S015)

> - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：

出典: [docs/detailed-design-ops/research.md 31行目](research.md#L31)

[detailed-design/research.md の179行目](evidence.md#S029)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。

出典: [docs/detailed-design/research.md 179行目](../app/research.md#L179)

[detailed-design/research.md の186行目](evidence.md#S031)

> - 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。

出典: [docs/detailed-design/research.md 186行目](../app/research.md#L186)

### 開始条件と入力

学習者がCloudflare・Google・GitHubのアカウントと、ドメインを持つ。
[配備の命令（初めてと鍵の作り直し）](interfaces.md#IF001) — 公開の住所と、鍵を作り直すかと、上げずに確かめるだけかを受ける。 / 配備した版のID、住所、pc_id、入れた秘密の値の名前（値は出さない）を表示する。 / USAGE（終了値1）、WRANGLER_LOGIN（2）、DOMAIN_NOT_FOUND（3）、DEPLOY_FAILED（4）、KEYRING_FAILED（5）。 / 入力: public_host: string 必須 NULL不可, 小文字の住所。Cloudflareのアカウントのゾーンの中で、DNSの記録が無いもの。 / rekey: boolean 任意 NULL不可, 既定はfalse。 / dry_run: boolean 任意 NULL不可, 既定はfalse。trueなら上げず、資格情報の保管にも書かない。 / 応答: deployed: 配備した。 (version_id: string 必須 NULL不可, Cloudflareの版のID。; secrets: array 必須 NULL不可, 入れた秘密の値の名前。2回目からは空。) / failed: 止まった。理由と終了値を表示する。 (exit_code: integer 必須 NULL不可, 1〜5。) / 最大サイズ: 非該当。<br>[CIのワークフロー](interfaces.md#IF002) — 枝（developかmain）と出来事（pushかプルリクエスト）を受ける。 / 検査の結果と、mainへのpushなら配備の結果をActionsの記録に残す。 / 検査の失敗、配備の失敗（APIトークンが無い・権限が足りない・住所の変数が無い）。 / 入力: ref: string 必須 NULL不可, refs/heads/developかrefs/heads/main。 / event_name: string 必須 NULL不可, pushかpull_request。 / 応答: checked: 検査だけを行った（developかプルリクエスト）。 () / deployed: 検査が通り、mainのコードを配備した。 () / failed: 検査か配備が失敗した。配備の仕事は検査が通らないと動かない。 () / 最大サイズ: 非該当。<br>[Firebaseの用意（CLI）](interfaces.md#IF003) — プロジェクトのID、パッケージ名、サービスアカウントの名前を受ける。 / プロジェクトとアプリのID、google-services.json、Workerの秘密の値FCM_SERVICE_ACCOUNTを作る。 / ログインしていない、プロジェクトのIDが既にある、権限が足りない。 / 入力: project_id: string 必須 NULL不可, 6〜30文字の英小文字・数字・ハイフン。 / package_name: string 必須 NULL不可, Androidのパッケージ名。基盤ではtokyo.yukihi.learningtree。 / service_account: string 必須 NULL不可, 基盤ではfcm-sender。 / 応答: ready: 知らせを送れる状態になった。 () / failed: 途中で止まった。止まった段から続ける。 () / 最大サイズ: 非該当。<br>[GoogleのOAuthとFCMへの送信（取り次ぎ役から）](interfaces.md#IF004) — FCMのトークン、知らせの種類、題、依頼のIDを受ける。 / FCMの状態値を返す。 / OAuthの失敗と、FCMへ送れなかったとき（つながらない・答えが壊れている）は状態値0として扱う。FCMの404と、400でerrorCodeがUNREGISTEREDのときだけトークンを無効とし、ほかの400は中身の誤りとして届け先を消さない（FCMの資料はINVALID_ARGUMENTが中身の誤りでも返るとする）。 / 入力: message.token: string 必須 NULL不可, FCMの登録トークン。 / message.notification.title: string 必須 NULL不可, 作成が終わりましたか作成に失敗しました。 / message.notification.body: string 必須 NULL不可, 依頼の題。 / message.data.kind: string 必須 NULL不可, doneかfailed。 / message.data.request_id: string 必須 NULL不可, 依頼のUUID。 / message.android.priority: string 必須 NULL不可, high固定。眠っている端末にも届けるため。 / 応答: sent: FCMが受け付けた（2xx）。 () / unregistered: トークンが無効。取り次ぎ役は届け先を消す。 (status: integer 必須 NULL不可, 404か、errorCodeがUNREGISTEREDの400。) / failed: OAuthか送信が失敗した。 (status: integer 必須 NULL不可, FCMの状態値。OAuthの失敗と鍵が無いときは0。) / 最大サイズ: 題は100文字で切る。

### 処理の流れ

1. 学習者のPCは、取り次ぎ役へ外向きのWSS（公開の住所の/pc/）でだけつなぐ。PCに外から入る経路は作らない。
2. スマホアプリは公開の住所の/api/へHTTPSで送る。公開ページを見る人も公開の住所へHTTPSで来る。窓口の経路は同じ1つのWorkerが受け、Durable Object（PcRelay）がPCとの接続と取り次ぎ役の表を持つ。公開ページの静的ファイルはWorkerを通さない。
3. 作成の知らせは、Durable ObjectからGoogleのOAuthでアクセストークンを作り、FCMへ送り、Google Play開発者サービスがスマホアプリに届ける。
4. PCアプリはYouTubeへ動画を上げ、公開ページとスマホアプリはYouTubeの再生の枠を埋め込む。
5. コードの配備は、初めてと鍵の作り直しを学習者のPCの配備の命令が、以後の更新をGitHub ActionsがmainへのmergeでCloudflareへ行う。
6. 全体の配置と線の意味は「インフラ層の全体図」に示す。
[github_settings](data.md#T001) — CIの配備に要る、リポジトリの秘密の値と変数である。値はリポジトリのファイルに置かない。 / GitHubの画面で1つずつ差し替える。 / 使わなくなったトークンはCloudflareで消し、ここからも消す。<br>[firebase_and_mobile_build](data.md#T002) — 知らせとスマホアプリの作成に要る、Firebaseと作成の設定である。 / 「Firebaseを用意してFCMの鍵を入れる」と「秘密の値を作り直す」の手順で変える。署名の鍵とパスワードは「スマホアプリを専用の鍵で署名する」の手順で一度だけ作る。 / プロジェクトをやめるときは、Firebaseのプロジェクトと秘密の値を消す。
なし

#### インフラ層の全体を置く

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 学習者がCloudflare・Google・GitHubのアカウントと、ドメインを持つ。"]
  n1["学習者のPCは、取り次ぎ役へ外向きのWSS（公開の住所の/pc/）でだけつなぐ。PCに外から入る経路は作らない。"]
  n2["スマホアプリは公開の住所の/api/へHTTPSで送る。公開ページを見る人も公開の住所へHTTPSで来る。窓口の経路は同じ1つのWorkerが受け、Durable Object（PcRelay…"]
  n3["作成の知らせは、Durable ObjectからGoogleのOAuthでアクセストークンを作り、FCMへ送り、Google Play開発者サービスがスマホアプリに届ける。"]
  n4["PCアプリはYouTubeへ動画を上げ、公開ページとスマホアプリはYouTubeの再生の枠を埋め込む。"]
  n5["コードの配備は、初めてと鍵の作り直しを学習者のPCの配備の命令が、以後の更新をGitHub ActionsがmainへのmergeでCloudflareへ行う。"]
  n6["全体の配置と線の意味は「インフラ層の全体図」に示す。"]
  n7["結果: 部品の置き場とつながりの向きが決まり、障害のときにどの線が切れたかを順に確かめられる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G001"></a>

#### インフラ層の全体図

どの部品がどの事業者のどこで動き、つながりがどちら向きかを示す。PCには外からの入り口が無く、取り次ぎ役のWorkerが公開の住所の1つで窓口を受け、知らせはGoogleを通ってスマホに届く。配備は初めてと鍵の作り直しを配備の命令が、以後をGitHub Actionsが行う。厳密な条件は「インフラ層の全体を置く」〜「秘密の値を作り直す」と各境界にある。 公開ページの静的ファイルはWorkerを通さずに配り（無料）、Workerは窓口の経路だけを受ける（学習者が決めた）。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TB
  subgraph PC[学習者のMac]
    APP[PCアプリ 中核]
    AI[Claude Code・Codex]
    MD[motion-deck・local-tts]
    KC[(資格情報の保管 relay・relay_next)]
    DB[(アプリの記録)]
    DEP[配備の命令 learning-tree deploy]
    WR[wrangler]
    ADB[Android SDK・adb]
  end
  subgraph REG[ドメインの登録先]
    DOM[yukihi.tokyo]
  end
  subgraph CF[Cloudflare 学習者のアカウント 無料の枠]
    ZONE[ゾーン DNS]
    W[Worker learning-tree-relay]
    ST[静的ファイル 公開ページ Workerを通さない]
    DO[(Durable Object PcRelay SQLite)]
    SEC[[秘密の値 PC_ID・PC_KEY_SHA256・FCM_SERVICE_ACCOUNT]]
  end
  subgraph G[Google 学習者のアカウント]
    OA[OAuth 2.0]
    FCM[FCM HTTP v1 Firebase]
    YT[YouTube]
  end
  subgraph GH[GitHub]
    REPO[リポジトリ develop・main]
    ACT[Actions 検査・配備]
  end
  subgraph PH[学習者のAndroid]
    MA[スマホアプリ Wails]
    GPS[Google Play 開発者サービス]
  end
  VIEW[公開ページを見る人]
  DOM -->|ネームサーバー| ZONE
  ZONE -->|公開の住所の窓口 /api/・/pc/・/pub/| W
  ZONE -->|ほかの経路| ST
  W --> DO
  SEC -.- W
  APP -->|WSS /pc/ 外向き| W
  MA -->|HTTPS /api/ 公開の住所| W
  VIEW -->|ページ| ST
  VIEW -->|/pub/ 公開の情報| W
  DO -->|署名したJWT| OA
  DO -->|知らせ| FCM
  FCM --> GPS
  GPS --> MA
  APP -->|アップロード| YT
  VIEW -. 埋め込み .-> YT
  MA -. 埋め込み .-> YT
  APP --> AI
  APP --> MD
  APP --> KC
  APP --> DB
  DEP --> WR
  WR -->|初めて・鍵の作り直し| W
  REPO --> ACT
  ACT -->|mainへのmerge コードだけ| W
  ADB -->|APKを入れる| MA
```

</details>


どの部品がどの事業者のどこで動き、つながりがどちら向きかを示す。PCには外からの入り口が無く、取り次ぎ役のWorkerが公開の住所の1つで窓口を受け、知らせはGoogleを通ってスマホに届く。配備は初めてと鍵の作り直しを配備の命令が、以後をGitHub Actionsが行う。厳密な条件は「インフラ層の全体を置く」〜「秘密の値を作り直す」と各境界にある。 公開ページの静的ファイルはWorkerを通さずに配り（無料）、Workerは窓口の経路だけを受ける（学習者が決めた）。

> 「インフラ層の全体を置く」 — どの部品がどの事業者のどこで動き、何が何へつながるかを、運用と障害の切り分けの起点にする。

### 結果

部品の置き場とつながりの向きが決まり、障害のときにどの線が切れたかを順に確かめられる。
なし

### 異常・競合・中断

どれか1つの事業者が止まると、その線だけが使えない。PCが止まっていても公開ページは見られ、スマホの操作はPC_OFFLINEになる。Googleが止まると知らせだけが届かない。
[配備の命令が、Cloudflareへの配備の後、relayへの入…](recovery.md#RC001) — PCアプリは、つなぐたびに保管を読み直し、relay_nextの住所がrelayと違えば先にrelay_nextでつなぎ、通ったらrelayへ移す（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…」）。 / PCアプリが取り次ぎ役につながる。
なし

### 確認方法

[取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている](verification.md#C001) — 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている。 / 全体図（「インフラ層の全体図」）の線を順にたどる：PCの外向きの接続、スマホの操作、公開ページ、知らせ、YouTube。 / PCには外からの入り口が無く、各線が全体図の向きで通る。

<a id="F002"></a>
## ドメインと住所を用意して取り次ぎ役を配備する

### 目的と根拠

学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。
[detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。<br>[detailed-design-ops/research.md の16行目](evidence.md#S007) — - `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。<br>[detailed-design-ops/research.md の17行目](evidence.md#S008) — - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。<br>[detailed-design/research.md の195〜196行目](evidence.md#S034) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。<br>- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[ドメインの登録先](common.md#M006) — ドメインの登録（基盤では国内のドメインの登録業者）。ネームサーバーをCloudflareに向け、DNSの中身はCloudflareのゾーンが持つ。

[detailed-design-ops/research.md の7行目](evidence.md#S001)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

出典: [docs/detailed-design-ops/research.md 7行目](research.md#L7)

[detailed-design-ops/research.md の8行目](evidence.md#S002)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

出典: [docs/detailed-design-ops/research.md 8行目](research.md#L8)

[detailed-design-ops/research.md の16行目](evidence.md#S007)

> - `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。

出典: [docs/detailed-design-ops/research.md 16行目](research.md#L16)

[detailed-design-ops/research.md の17行目](evidence.md#S008)

> - 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。

出典: [docs/detailed-design-ops/research.md 17行目](research.md#L17)

[detailed-design/research.md の195〜196行目](evidence.md#S034)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
> - 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。

出典: [docs/detailed-design/research.md 195行目](../app/research.md#L195)

### 開始条件と入力

ドメインのネームサーバーがCloudflareを向き、ゾーンが有効である。
学習者がwrangler loginを済ませている。
[配備の命令（初めてと鍵の作り直し）](interfaces.md#IF001) — 公開の住所と、鍵を作り直すかと、上げずに確かめるだけかを受ける。 / 配備した版のID、住所、pc_id、入れた秘密の値の名前（値は出さない）を表示する。 / USAGE（終了値1）、WRANGLER_LOGIN（2）、DOMAIN_NOT_FOUND（3）、DEPLOY_FAILED（4）、KEYRING_FAILED（5）。 / 入力: public_host: string 必須 NULL不可, 小文字の住所。Cloudflareのアカウントのゾーンの中で、DNSの記録が無いもの。 / rekey: boolean 任意 NULL不可, 既定はfalse。 / dry_run: boolean 任意 NULL不可, 既定はfalse。trueなら上げず、資格情報の保管にも書かない。 / 応答: deployed: 配備した。 (version_id: string 必須 NULL不可, Cloudflareの版のID。; secrets: array 必須 NULL不可, 入れた秘密の値の名前。2回目からは空。) / failed: 止まった。理由と終了値を表示する。 (exit_code: integer 必須 NULL不可, 1〜5。) / 最大サイズ: 非該当。

### 処理の流れ

1. 学習者は、ドメインの登録先でネームサーバーをCloudflareの2つに変える（変える前に、メールのMXとTXTの記録をCloudflareのゾーンへ写し、DNSSECを切る）。基盤のyukihi.tokyoは、既にCloudflareを向いていた。
2. 公開の住所に、DNSの記録が無いことを確かめる。
3. 学習者のPCで、配備の命令（learning-tree deploy --public-host 公開の住所）を実行する。命令は本体の詳細設計の「取り次ぎ役と画面を配備する」の手順で、PCの鍵とpc_idを作り、秘密の値と資格情報の保管に入れ、公開の住所をcustom domainにして配備する。
4. 保管にある接続先の住所が違えば、初めての配備として扱う（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…」）。
5. PCアプリは、起動し直さなくても、次につなぎ直すとき（最長60秒）にrelay_nextの鍵でつなぎ、relayへ移す（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…」）。
なし
なし

#### ドメインと住所を用意して取り次ぎ役を配備する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: ドメインのネームサーバーがCloudflareを向き、ゾーンが有効である。 / 学習者がwrangler loginを済ませている。"]
  n1["学習者は、ドメインの登録先でネームサーバーをCloudflareの2つに変える（変える前に、メールのMXとTXTの記録をCloudflareのゾーンへ写し、DNSSECを切る）。基盤のyuki…"]
  n2["公開の住所に、DNSの記録が無いことを確かめる。"]
  n3["学習者のPCで、配備の命令（learning-tree deploy --public-host 公開の住所）を実行する。命令は本体の詳細設計の「取り次ぎ役と画面を配備する」の手順で、PCの鍵とpc_idを作り、秘…"]
  n4["保管にある接続先の住所が違えば、初めての配備として扱う（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…」）。"]
  n5["PCアプリは、起動し直さなくても、次につなぎ直すとき（最長60秒）にrelay_nextの鍵でつなぎ、relayへ移す（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所……"]
  n6["結果: 公開の住所で公開ページが開け、/api/の窓口が鍵の無い要求を401で断り、PCアプリが取り次ぎ役につながる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

公開の住所で公開ページが開け、/api/の窓口が鍵の無い要求を401で断り、PCアプリが取り次ぎ役につながる。
なし

### 異常・競合・中断

住所のゾーンがアカウントに無いと、配備の前にDOMAIN_NOT_FOUNDで止まり、何も変えない（人が決めた（2026-12-09、#69 の質問で答えた））。配備が失敗するとCloudflareは前の版のままで、relay_nextだけが残る（本体の回復に従う）。
[配備の命令が、Cloudflareへの配備の後、relayへの入…](recovery.md#RC001) — PCアプリは、つなぐたびに保管を読み直し、relay_nextの住所がrelayと違えば先にrelay_nextでつなぎ、通ったらrelayへ移す（判断「配備の命令は、資格情報の保管にある接続先の住所が今回の公開の住所…」）。 / PCアプリが取り次ぎ役につながる。
なし

### 確認方法

[ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…](verification.md#C002) — ゾーンがCloudflareで有効で、公開の住所にDNSの記録が無い。 / learning-tree deploy --public-host 公開の住所を実行する。 / 公開の住所がcustom domainになり、/は200、鍵の無い/api/opは401、ドメインそのものの既存のサイトは変わらない。<br>[資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている](verification.md#C003) — 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。 / 本物の住所へ配備の命令を実行し、PCアプリを起動し直す。 / 初めての配備として秘密の値が入り（PC_IDとPC_KEY_SHA256）、PCアプリは新しい取り次ぎ役につながってrelayへ移す。<br>[PCアプリが取り次ぎ役につながっている](verification.md#C012) — PCアプリが取り次ぎ役につながっている。 / 同じPCの鍵で試験の接続を開く。 / 取り次ぎ役はPCアプリの接続を1012で閉じ、試験の接続が使われる。PCアプリはつなぎ直そうとする。

<a id="F003"></a>
## CIで検査し、mainへのmergeで配備する

### 目的と根拠

人の手順を減らし、検査の通ったコードだけを配備する。
[detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。
[GitHub](common.md#M004) — リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持つ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。

[detailed-design-ops/research.md の9行目](evidence.md#S003)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

出典: [docs/detailed-design-ops/research.md 9行目](research.md#L9)

### 開始条件と入力

リポジトリの秘密の値CLOUDFLARE_API_TOKENとCLOUDFLARE_ACCOUNT_ID、変数LT_PUBLIC_HOSTがある（表github_settings）。秘密の値はenvironmentではなくリポジトリに置き、environmentの秘密の値と配備できる枝の制限は必須にしない（人が決めた（2026-12-09、PR #250 の質問で答えた））。LT_PUBLIC_HOSTはPCの配備の命令で使った公開の住所と同じ値（小文字の住所だけ。https://や/を付けない）にし、住所を変えたら変数も変える。違うと、mainへのpushのたびにcustom domainがCIの住所に付け替わる（人が決めた（2026-12-09、PR #250 の質問で答えた））。
初めての配備を「ドメインと住所を用意して取り次ぎ役を配備する」で済ませてある（秘密の値がCloudflareにある）。
[CIのワークフロー](interfaces.md#IF002) — 枝（developかmain）と出来事（pushかプルリクエスト）を受ける。 / 検査の結果と、mainへのpushなら配備の結果をActionsの記録に残す。 / 検査の失敗、配備の失敗（APIトークンが無い・権限が足りない・住所の変数が無い）。 / 入力: ref: string 必須 NULL不可, refs/heads/developかrefs/heads/main。 / event_name: string 必須 NULL不可, pushかpull_request。 / 応答: checked: 検査だけを行った（developかプルリクエスト）。 () / deployed: 検査が通り、mainのコードを配備した。 () / failed: 検査か配備が失敗した。配備の仕事は検査が通らないと動かない。 () / 最大サイズ: 非該当。

### 処理の流れ

1. developへのpushとプルリクエストではci、mainへのpushではdeploy-productionが、検査の仕事（Ubuntu）を動かす（人が決めた（2026-12-09、PR #250 の質問で答えた））：Nixで道具を入れ、pnpmの部品を入れ、task check（整形・lint・型・試験、画面の作成を含む）を通す。検査の仕事は2つのワークフローが同じ再利用ワークフロー（reusable-check）を呼ぶ（人が決めた（2026-12-09、PR #250 の質問で答えた））。配備をciに入れないのは、プルリクエストで動くワークフローに配備の秘密の値を持たせないためである（人が決めた（2026-12-09、PR #250 の質問で答えた））。
2. mainへのpushのときだけ、検査が通った後に配備の仕事（Ubuntu、環境production）を動かす：公開ページを作り、変数LT_PUBLIC_HOSTが空なら配備せずに止め、relayの版のwranglerでwrangler deploy --domain 公開の住所を行う（relay/wrangler.jsoncに公開の住所をcustom domainとして足す。配備の命令が書く設定と同じroutesになる）。wrangler-actionは使ってよい外のアクションの表に無いため使わず、設定のファイルも作らない（人が決めた（2026-12-09、PR #250 の質問で答えた））。秘密の値は渡さない。手動の実行（workflow_dispatch）でもmain以外の枝からは配備しない（人が決めた（2026-12-09、PR #250 の質問で答えた））。
3. 同じ枝の実行は1つずつにする。main以外は新しいpushで古い実行を取り消し、mainは取り消さない（並行制御「Cloudflareの取り次ぎ役の版」）。
4. 取り次ぎ役の取り決めの版（PROTOCOL_VERSION）を上げる変更は、PCアプリの更新と同時にmainへ入れる。古いPCアプリはVERSION_MISMATCHでつながらなくなるためである。
5. スマホの取り決めの版（見出しLT-Protocol）を上げるときは、先に取り次ぎ役の版（relay/src/api.tsのphoneProtocolVersion）を上げる変更をmainへ入れて配備する。次に、確認方法C052の鍵の無い/api/opを、見出しに新しい版を付けて送り、426ではなく401になることで、配備が終わったことを確かめる。その後で、スマホの版（mobile/internal/adapter/relay/client.goのprotocolVersion）を同じ値に上げたAPKを作って入れる（人が決めた（2026-12-10、PR #272 の質問で答えた））。取り次ぎ役は今の版と1つ前の版だけを受ける（[「スマホの操作を取り次ぐ」](../app/interfaces.md#IF031)の要求の欠落と未知項目）ため、逆の順だと、取り次ぎ役の配備が終わるまで新しいアプリの要求が全て426のAPP_UPDATE_REQUIREDになる。取り次ぎ役の版を上げると、2つ前の版のアプリは426になる。版を2以上にすると、見出しの無い要求（版0として扱う）も426になる。
6. 配備の命令は同梱の取り次ぎ役のコードで上書きするため、mainが新しくなった後に--rekeyを使うときは、先にPCアプリをmainの版に更新してから行う。古いPCアプリの配備の命令でmainより古い取り次ぎ役に戻さないためである。
[github_settings](data.md#T001) — CIの配備に要る、リポジトリの秘密の値と変数である。値はリポジトリのファイルに置かない。 / GitHubの画面で1つずつ差し替える。 / 使わなくなったトークンはCloudflareで消し、ここからも消す。
なし

#### CIで検査し、mainへのmergeで配備する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: リポジトリの秘密の値CLOUDFLARE_API_TOKENとCLOUDFLARE_ACCOUNT_ID、変数LT_PUBLIC_HOSTがある（表github_settings）。 …"]
  n1["developへのpushとプルリクエストではci、mainへのpushではdeploy-productionが、検査の仕事（Ubuntu）を動かす：Nixで道具を入れ、pnpmの部品を入れ、task check…"]
  n2["mainへのpushのときだけ、検査が通った後に配備の仕事（Ubuntu、環境production）を動かす：公開ページを作り、変数LT_PUBLIC_HOSTが空なら配備せずに止め、relayの版のwrangler…"]
  n3["同じ枝の実行は1つずつにする。main以外は新しいpushで古い実行を取り消し、mainは取り消さない（並行制御「Cloudflareの取り次ぎ役の版」）。"]
  n4["取り次ぎ役の取り決めの版（PROTOCOL_VERSION）を上げる変更は、PCアプリの更新と同時にmainへ入れる。古いPCアプリはVERSION_MISMATCHでつながらなくなるためであ…"]
  n5["スマホの取り決めの版（見出しLT-Protocol）を上げるときは、先に取り次ぎ役の版（relay/src/api.tsのphoneProtocolVersion）を上げる変更をmainへ入れ…"]
  n6["配備の命令は同梱の取り次ぎ役のコードで上書きするため、mainが新しくなった後に--rekeyを使うときは、先にPCアプリをmainの版に更新してから行う。古いPCアプリの配備の命令でmain…"]
  n7["結果: mainのコードがCloudflareの新しい版になり、秘密の値は前のまま使われる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G002"></a>

#### CIでの検査と配備の順序

developでは検査だけ、mainでは検査が通ったときだけ配備する順序を示す。取り消しの決まりは並行制御「Cloudflareの取り次ぎ役の版」、失敗の扱いは回復「CIの配備の仕事が途中で失敗した」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant Dev as 開発者
  participant GH as GitHub
  participant Chk as 検査の仕事 Ubuntu
  participant Dep as 配備の仕事 Ubuntu
  participant CF as Cloudflare
  Dev->>GH: developへpush
  GH->>Chk: task check
  Chk-->>GH: 結果
  Dev->>GH: mainへmerge
  GH->>Chk: task check
  alt 検査が通った
    GH->>Dep: 公開ページと公開の住所
    Dep->>CF: wrangler deploy コードだけ
    CF-->>Dep: 新しい版
  else 検査が失敗した
    GH-->>Dev: 配備しない
  end
```

</details>


developでは検査だけ、mainでは検査が通ったときだけ配備する順序を示す。取り消しの決まりは並行制御「Cloudflareの取り次ぎ役の版」、失敗の扱いは回復「CIの配備の仕事が途中で失敗した」にある。

> 「CIで検査し、mainへのmergeで配備する」 — 人の手順を減らし、検査の通ったコードだけを配備する。

### 結果

mainのコードがCloudflareの新しい版になり、秘密の値は前のまま使われる。
なし

### 異常・競合・中断

検査が失敗すると配備の仕事は動かず、Cloudflareは前の版のままである。配備の仕事が失敗しても同じで、学習者はActionsの記録で理由を見て直す。
[CIの配備の仕事が途中で失敗した](recovery.md#RC002) — Actionsで動かし直すか、直したコードをmainへ入れる。前の版に戻すときはwrangler rollbackを使う。 / Actionsの記録に失敗の理由が出る。
[CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。Ubuntuの検査の仕事（Nixのciの環境でのtask check）と、relayの版のwranglerをrunで呼ぶ配備が通るか（人が決めた（2026-12-09、PR #250 の質問で答えた））。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。

### 確認方法

[リポジトリに表github_settingsの設定がある](verification.md#C004) — リポジトリに表github_settingsの設定がある。 / developへpushし、別にdevelopへのプルリクエストを作る。 / 検査の仕事だけが動き、配備の仕事は動かない。<br>[mainへ入れるコミットの試験が1つ失敗する](verification.md#C005) — mainへ入れるコミットの試験が1つ失敗する。 / mainへmergeする。 / 検査の仕事が失敗し、配備の仕事は動かず、Cloudflareの版は変わらない。<br>[mainへの配備の仕事が動いている](verification.md#C006) — mainへの配備の仕事が動いている。 / mainへもう1つmergeする。 / 前の実行は取り消されず最後まで動き、次の実行はその後に動く。

<a id="F004"></a>
## Firebaseを用意してFCMの鍵を入れる

### 目的と根拠

取り次ぎ役がスマホアプリへ知らせを送れるようにする。
[detailed-design-ops/research.md の41行目](evidence.md#S018) — - Firebase は CLI でできた（学習者の問い「firebaseのプロジェクトもcliで操作できないか？」）。学習者が `firebase login` と `gcloud auth login` をし、残りを CLI で行った：`firebase projects:create <プロジェクトのID> -n learning-tree`、`firebase apps:create ANDROID learning-tree -a tokyo.yukihi.learningtree`、`firebase apps:sdkconfig ANDROID <アプリのID> -o mobile/build/android/app/google-services.json`。初めての利用の同意の画面は出なかった。fcm.googleapis.com は作った時点で有効だった。<br>[detailed-design-ops/research.md の42行目](evidence.md#S019) — - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。<br>[detailed-design-ops/research.md の43行目](evidence.md#S020) — - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。

[detailed-design-ops/research.md の41行目](evidence.md#S018)

> - Firebase は CLI でできた（学習者の問い「firebaseのプロジェクトもcliで操作できないか？」）。学習者が `firebase login` と `gcloud auth login` をし、残りを CLI で行った：`firebase projects:create <プロジェクトのID> -n learning-tree`、`firebase apps:create ANDROID learning-tree -a tokyo.yukihi.learningtree`、`firebase apps:sdkconfig ANDROID <アプリのID> -o mobile/build/android/app/google-services.json`。初めての利用の同意の画面は出なかった。fcm.googleapis.com は作った時点で有効だった。

出典: [docs/detailed-design-ops/research.md 41行目](research.md#L41)

[detailed-design-ops/research.md の42行目](evidence.md#S019)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

出典: [docs/detailed-design-ops/research.md 42行目](research.md#L42)

[detailed-design-ops/research.md の43行目](evidence.md#S020)

> - 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。

出典: [docs/detailed-design-ops/research.md 43行目](research.md#L43)

### 開始条件と入力

学習者がfirebase loginとgcloud auth loginを済ませている（ブラウザーでの許可は人が行う）。
[Firebaseの用意（CLI）](interfaces.md#IF003) — プロジェクトのID、パッケージ名、サービスアカウントの名前を受ける。 / プロジェクトとアプリのID、google-services.json、Workerの秘密の値FCM_SERVICE_ACCOUNTを作る。 / ログインしていない、プロジェクトのIDが既にある、権限が足りない。 / 入力: project_id: string 必須 NULL不可, 6〜30文字の英小文字・数字・ハイフン。 / package_name: string 必須 NULL不可, Androidのパッケージ名。基盤ではtokyo.yukihi.learningtree。 / service_account: string 必須 NULL不可, 基盤ではfcm-sender。 / 応答: ready: 知らせを送れる状態になった。 () / failed: 途中で止まった。止まった段から続ける。 () / 最大サイズ: 非該当。<br>[GoogleのOAuthとFCMへの送信（取り次ぎ役から）](interfaces.md#IF004) — FCMのトークン、知らせの種類、題、依頼のIDを受ける。 / FCMの状態値を返す。 / OAuthの失敗と、FCMへ送れなかったとき（つながらない・答えが壊れている）は状態値0として扱う。FCMの404と、400でerrorCodeがUNREGISTEREDのときだけトークンを無効とし、ほかの400は中身の誤りとして届け先を消さない（FCMの資料はINVALID_ARGUMENTが中身の誤りでも返るとする）。 / 入力: message.token: string 必須 NULL不可, FCMの登録トークン。 / message.notification.title: string 必須 NULL不可, 作成が終わりましたか作成に失敗しました。 / message.notification.body: string 必須 NULL不可, 依頼の題。 / message.data.kind: string 必須 NULL不可, doneかfailed。 / message.data.request_id: string 必須 NULL不可, 依頼のUUID。 / message.android.priority: string 必須 NULL不可, high固定。眠っている端末にも届けるため。 / 応答: sent: FCMが受け付けた（2xx）。 () / unregistered: トークンが無効。取り次ぎ役は届け先を消す。 (status: integer 必須 NULL不可, 404か、errorCodeがUNREGISTEREDの400。) / failed: OAuthか送信が失敗した。 (status: integer 必須 NULL不可, FCMの状態値。OAuthの失敗と鍵が無いときは0。) / 最大サイズ: 題は100文字で切る。

### 処理の流れ

1. firebase projects:createでプロジェクトを作る。
2. firebase apps:create ANDROIDで、パッケージ名のAndroidのアプリを登録し、apps:sdkconfigでgoogle-services.jsonをスマホアプリの作成の場所に書く（表firebase_and_mobile_build）。
3. gcloudでサービスアカウントfcm-senderを作り、役割roles/firebasecloudmessaging.adminだけを付ける。
4. gcloud iam service-accounts keys create -の出力を、wrangler secret put FCM_SERVICE_ACCOUNTへ直接渡す。鍵をファイルに残さない。
5. 取り次ぎ役は、鍵でRS256のJWTを作り、GoogleのOAuth 2.0でアクセストークンに換え、期限の5分前まで使い回してFCMへ送る（「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」）。
[firebase_and_mobile_build](data.md#T002) — 知らせとスマホアプリの作成に要る、Firebaseと作成の設定である。 / 「Firebaseを用意してFCMの鍵を入れる」と「秘密の値を作り直す」の手順で変える。署名の鍵とパスワードは「スマホアプリを専用の鍵で署名する」の手順で一度だけ作る。 / プロジェクトをやめるときは、Firebaseのプロジェクトと秘密の値を消す。
なし

#### Firebaseを用意してFCMの鍵を入れる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 学習者がfirebase loginとgcloud auth loginを済ませている（ブラウザーでの許可は人が行う）。"]
  n1["firebase projects:createでプロジェクトを作る。"]
  n2["firebase apps:create ANDROIDで、パッケージ名のAndroidのアプリを登録し、apps:sdkconfigでgoogle-services.jsonをスマホアプリの…"]
  n3["gcloudでサービスアカウントfcm-senderを作り、役割roles/firebasecloudmessaging.adminだけを付ける。"]
  n4["gcloud iam service-accounts keys create -の出力を、wrangler secret put FCM_SERVICE_ACCOUNTへ直接渡す。鍵をファイ…"]
  n5["取り次ぎ役は、鍵でRS256のJWTを作り、GoogleのOAuth 2.0でアクセストークンに換え、期限の5分前まで使い回してFCMへ送る（「GoogleのOAuthとFCMへの送信（取り次…"]
  n6["結果: 取り次ぎ役が知らせを送ると、FCMが受け付ける（形だけのトークンには400を返し、OAuthが通ったことが分かる）。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G003"></a>

#### 作成の知らせがスマホに届く順序

取り次ぎ役がGoogleのOAuthでアクセストークンを作り、FCMとGoogle Play開発者サービスを通してスマホに届ける順序を示す。失敗の扱いは「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」と確認条件「FCM_SERVICE_ACCOUNTが無いか壊れている」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant PC as PCアプリ
  participant DO as 取り次ぎ役
  participant OA as Google OAuth
  participant F as FCM
  participant P as Play 開発者サービス
  participant A as スマホアプリ
  PC->>DO: notify 種類 題 依頼
  DO->>OA: 署名したJWT
  OA-->>DO: アクセストークン
  DO->>F: messages send
  F-->>DO: 2xx
  F->>P: 知らせ
  P->>A: 通知の一覧に出す
  DO-->>PC: sent
```

</details>


取り次ぎ役がGoogleのOAuthでアクセストークンを作り、FCMとGoogle Play開発者サービスを通してスマホに届ける順序を示す。失敗の扱いは「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」と確認条件「FCM_SERVICE_ACCOUNTが無いか壊れている」にある。

> 「Firebaseを用意してFCMの鍵を入れる」 — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。

### 結果

取り次ぎ役が知らせを送ると、FCMが受け付ける（形だけのトークンには400を返し、OAuthが通ったことが分かる）。
なし

### 異常・競合・中断

OAuthが失敗するか鍵が無いと、知らせは状態値0のfailedになり記録しない。PCは送れなかった知らせを残し、次につながったときに送り直す。
[FCMの鍵を作り直す途中で止まった](recovery.md#RC003) — 「秘密の値を作り直す」の2の、keys createとwrangler secret putの命令を流し直してから、試しの知らせが届くことを確かめる。届いたら、keys listで作った時刻が一番新しい鍵だけを残し、ほかの利用者の鍵をすべて消す。届かなければ、命令からやり直す。 / 知らせが届く。
[FCMの送り先のtokenが非推奨になり、FIDに移る途中である](evidence.md#U004) — 【技術調査】FCMの送り先のtokenが非推奨になり、FIDに移る途中である。いつFIDに移すか（Firebaseの部品を上げるとgetTokenが使えなくなるか）。 / FIDで送る形（スマホが送る値、取り次ぎ役のmessageの欄）と、移す時期が決まる。 / 検証: Firebaseの資料と部品の版の記録を、部品を上げるときに読む。FIDで受けて送る試作を作る。

### 確認方法

[FCM_SERVICE_ACCOUNTを入れてある](verification.md#C007) — FCM_SERVICE_ACCOUNTを入れてある。 / 形だけのトークンへ知らせを送る。 / FCMは400を返し、知らせはfailed（status 400）になる。OAuthが通ったことが分かる。<br>[FCM_SERVICE_ACCOUNTが無いか壊れている](verification.md#C008) — FCM_SERVICE_ACCOUNTが無いか壊れている。 / 知らせを送る。 / 知らせはstatus 0のfailedになり記録されず、PCは次につながったときに送り直す。

<a id="F005"></a>
## スマホアプリを作って入れる

### 目的と根拠

学習者のAndroidに、知らせを受けるスマホアプリを入れる。
[detailed-design-ops/research.md の44行目](evidence.md#S021) — - スマホアプリは mobile フォルダ（Wails v3.1.0、パッケージ名 tokyo.yukihi.learningtree、最小 Android 7.0）。画面は React（@lt/mobile-ui）で、取り次ぎ役との話と鍵の保管は Go（PhoneService、Android の暗号化した保管 application.Mobile.SecureSet）が受け持つ。Java の LtMessagingService と MainActivity が、知らせの許可を求め、FCM のトークンを Go の知らせ push:token で渡す。APK は 21.5MB。<br>[detailed-design-ops/research.md の29行目](evidence.md#S013) — - Android は、Mac で作った APK を直接入れる（選択式の答え）。<br>[detailed-design-ops/research.md の36行目](evidence.md#S017) — - Wails v3.1.0 のソース：Android と iOS の作り方（build/android の Gradle の一式、NDK、adb）がある。通知の部品（pkg/services/notifications）は iOS では中身の無い仮のもので、Android の実装は無い。閉じたアプリへの知らせは自分で作る。<br>[detailed-design-ops/research.md の46行目](evidence.md#S023) — - ルートの Taskfile の macOS 向けの cgo の設定（-mmacosx-version-min=13.0）は、Android の NDK の clang では誤りになるため、Android の作成では外す。<br>[detailed-design-ops/research.md の47行目](evidence.md#S024) — - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。<br>[detailed-design/research.md の181行目](evidence.md#S030) — - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[学習者のスマホ](common.md#M005) — Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。

[detailed-design-ops/research.md の44行目](evidence.md#S021)

> - スマホアプリは mobile フォルダ（Wails v3.1.0、パッケージ名 tokyo.yukihi.learningtree、最小 Android 7.0）。画面は React（@lt/mobile-ui）で、取り次ぎ役との話と鍵の保管は Go（PhoneService、Android の暗号化した保管 application.Mobile.SecureSet）が受け持つ。Java の LtMessagingService と MainActivity が、知らせの許可を求め、FCM のトークンを Go の知らせ push:token で渡す。APK は 21.5MB。

出典: [docs/detailed-design-ops/research.md 44行目](research.md#L44)

[detailed-design-ops/research.md の29行目](evidence.md#S013)

> - Android は、Mac で作った APK を直接入れる（選択式の答え）。

出典: [docs/detailed-design-ops/research.md 29行目](research.md#L29)

[detailed-design-ops/research.md の36行目](evidence.md#S017)

> - Wails v3.1.0 のソース：Android と iOS の作り方（build/android の Gradle の一式、NDK、adb）がある。通知の部品（pkg/services/notifications）は iOS では中身の無い仮のもので、Android の実装は無い。閉じたアプリへの知らせは自分で作る。

出典: [docs/detailed-design-ops/research.md 36行目](research.md#L36)

[detailed-design-ops/research.md の46行目](evidence.md#S023)

> - ルートの Taskfile の macOS 向けの cgo の設定（-mmacosx-version-min=13.0）は、Android の NDK の clang では誤りになるため、Android の作成では外す。

出典: [docs/detailed-design-ops/research.md 46行目](research.md#L46)

[detailed-design-ops/research.md の47行目](evidence.md#S024)

> - 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。

出典: [docs/detailed-design-ops/research.md 47行目](research.md#L47)

[detailed-design/research.md の181行目](evidence.md#S030)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。

出典: [docs/detailed-design/research.md 181行目](../app/research.md#L181)

### 開始条件と入力

MacにAndroidのSDKとNDK（26.3）とJDKがある。
スマホのUSBデバッグを有効にし、このMacを許可してある。
google-services.jsonがある（「Firebaseを用意してFCMの鍵を入れる」）。
[スマホアプリを作って入れる命令](interfaces.md#IF005) — Androidのsdkの場所（既定は~/Library/Android/sdk）と、USBでつないだ端末を受ける。 / mobile/bin/learning-tree.apkを作り、端末に入れて起動する。 / NDKが無い、端末が無い（adbにdeviceが出ない）、署名が違って上書きできない。専用の署名の鍵かキーチェーンのパスワードが無いときは、APKを作らずに止まる（「スマホアプリを専用の鍵で署名する」）。入れた後、起動し直してもアプリが前に出ないときは0以外で終わる（人が決めた（2026-12-09、PR #243 の質問で答えた））。 / 入力: android_home: string 任意 NULL不可, 既定は~/Library/Android/sdk。 / device: string 必須 NULL不可, adb devicesでdeviceと出る1台。 / 応答: installed: 入れて起動し、アプリが前に出た。 () / failed: 作成か入れるのが失敗した。または、起動し直してもアプリが前に出なかった。 () / 最大サイズ: APKは約25MB（libwails.soが圧縮されずに入るため。人が決めた（2026-12-09、PR #239 の質問で答えた））。

### 処理の流れ

1. task build:androidでAPKを作る。画面を作り、Goの部品をNDKでAndroid向けに作り、GradleでFirebaseの部品と一緒にまとめる。ルートの作業の設定のmacOS向けのcgoの値は外して作る。
2. task install:androidで、adbで上書きして入れ、起動する。置き換えが落ち着くのを待ってから起動し、アプリが前に出たかを確かめ、出なければ一度だけ起動し直す（人が決めた（2026-12-09、PR #243 の質問で答えた））。
3. アプリは起動すると知らせのチャンネルを作り、Android 13以上では知らせの許可を求め、FCMのトークンをアプリの中のGoに渡す。Goはつないであれば取り次ぎ役に置く。
4. APKは専用の鍵で署名する（「スマホアプリを専用の鍵で署名する」）。同じ鍵で署名したAPKなら上書きで入れられ、鍵は残る見込みである（未決「Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…」）。
5. iPhoneのアプリは同じ画面とGoで作れる形を保つが、実機には入れない（判断「スマホアプリはWails v3で作り、ストアに出さない」）。iPhone版は知らせの登録をせず、開いたときに作成の結果を一覧で示す（学習者が決めた。無料のアカウントではFCMに要るAppleの知らせを使えない見込みのため）。
6. スマホアプリが話しかける住所（公開の住所）は、APKを作るときに埋め込む（-ldflags "-X main.relayBase=https://公開の住所"）。住所を変えたら作り直して入れる。 住所は配備の命令の--public-hostと同じ値をtask build:android PUBLIC_HOST=公開の住所で渡し、無いか形が違えばAPKを作らずに止まる（人が決めた（2026-12-09、PR #254 の質問で答えた））。
[firebase_and_mobile_build](data.md#T002) — 知らせとスマホアプリの作成に要る、Firebaseと作成の設定である。 / 「Firebaseを用意してFCMの鍵を入れる」と「秘密の値を作り直す」の手順で変える。署名の鍵とパスワードは「スマホアプリを専用の鍵で署名する」の手順で一度だけ作る。 / プロジェクトをやめるときは、Firebaseのプロジェクトと秘密の値を消す。
なし

#### スマホアプリを作って入れる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: MacにAndroidのSDKとNDK（26.3）とJDKがある。 / スマホのUSBデバッグを有効にし、このMacを許可してある。 / google-services.jsonがある…"]
  n1["task build:androidでAPKを作る。画面を作り、Goの部品をNDKでAndroid向けに作り、GradleでFirebaseの部品と一緒にまとめる。ルートの作業の設定のmacO…"]
  n2["task install:androidで、adbで上書きして入れ、起動する。置き換えが落ち着くのを待ってから起動し、アプリが前に出たかを確かめ、出なければ一度だけ起動し直す…"]
  n3["アプリは起動すると知らせのチャンネルを作り、Android 13以上では知らせの許可を求め、FCMのトークンをアプリの中のGoに渡す。Goはつないであれば取り次ぎ役に置く。"]
  n4["APKは専用の鍵で署名する（「スマホアプリを専用の鍵で署名する」）。同じ鍵で署名したAPKなら上書きで入れられ、鍵は残る見込みである（未決「Androidのアプリで、端末の暗号化した保管に…"]
  n5["iPhoneのアプリは同じ画面とGoで作れる形を保つが、実機には入れない（判断「スマホアプリはWails v3で作り、ストアに出さない」）。iPhone版は知らせの登録をせず、開いたときに作成…"]
  n6["スマホアプリが話しかける住所（公開の住所）は、APKを作るときに埋め込む（-ldflags &quot;-X main.relayBase=https://公開の住所&quot;）。住所を変えたら作り直して入れる…"]
  n7["結果: スマホアプリが起動し、PCのコードでつなぐと、知らせを受ける状態になる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

スマホアプリが起動し、PCのコードでつなぐと、知らせを受ける状態になる。
なし

### 異常・競合・中断

Google Play開発者サービスの無い端末ではFCMのトークンを取れず、知らせは届かない。違う署名のAPKは上書きで入れられず、入れ直すと鍵が消えてつなぎ直しになる。
[スマホアプリを入れる途中でUSBが抜けた](recovery.md#RC004) — task install:androidで入れ直す。 / 新しい版のアプリが起動する。
[Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U003) — 【試作】Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵が、日を空けても、同じ署名のAPKを上書きしても残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: 数日後に開く。新しい版を上書きで入れて開く。 2026-11-16に、同じ署名の新しい版を上書きで入れても鍵が残ることを確かめた。数日後に開く確認だけが残る。

### 確認方法

[スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…](verification.md#C009) — スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めてある。 / PCから知らせを送る。 / 端末の通知の一覧に「作成が終わりました」と依頼の題が出る。<br>[スマホアプリでつないである](verification.md#C010) — スマホアプリでつないである。 / 専用の鍵で署名した新しい版のAPKをtask install:androidで上書きして開く。 / スマホの鍵が残り、つなぎ直さずにPCに確かめられる。

<a id="F006"></a>
## 秘密の値を作り直す

### 目的と根拠

鍵が漏れたときや端末を替えたときに、古い鍵を使えなくする。
[detailed-design-ops/research.md の42行目](evidence.md#S019) — - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。<br>[detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。<br>[GitHub](common.md#M004) — リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持つ。

[detailed-design-ops/research.md の42行目](evidence.md#S019)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

出典: [docs/detailed-design-ops/research.md 42行目](research.md#L42)

[detailed-design-ops/research.md の9行目](evidence.md#S003)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

出典: [docs/detailed-design-ops/research.md 9行目](research.md#L9)

### 開始条件と入力

作り直す鍵の持ち主（学習者）がそれぞれのアカウントにログインできる。
[配備の命令（初めてと鍵の作り直し）](interfaces.md#IF001) — 公開の住所と、鍵を作り直すかと、上げずに確かめるだけかを受ける。 / 配備した版のID、住所、pc_id、入れた秘密の値の名前（値は出さない）を表示する。 / USAGE（終了値1）、WRANGLER_LOGIN（2）、DOMAIN_NOT_FOUND（3）、DEPLOY_FAILED（4）、KEYRING_FAILED（5）。 / 入力: public_host: string 必須 NULL不可, 小文字の住所。Cloudflareのアカウントのゾーンの中で、DNSの記録が無いもの。 / rekey: boolean 任意 NULL不可, 既定はfalse。 / dry_run: boolean 任意 NULL不可, 既定はfalse。trueなら上げず、資格情報の保管にも書かない。 / 応答: deployed: 配備した。 (version_id: string 必須 NULL不可, Cloudflareの版のID。; secrets: array 必須 NULL不可, 入れた秘密の値の名前。2回目からは空。) / failed: 止まった。理由と終了値を表示する。 (exit_code: integer 必須 NULL不可, 1〜5。) / 最大サイズ: 非該当。<br>[Firebaseの用意（CLI）](interfaces.md#IF003) — プロジェクトのID、パッケージ名、サービスアカウントの名前を受ける。 / プロジェクトとアプリのID、google-services.json、Workerの秘密の値FCM_SERVICE_ACCOUNTを作る。 / ログインしていない、プロジェクトのIDが既にある、権限が足りない。 / 入力: project_id: string 必須 NULL不可, 6〜30文字の英小文字・数字・ハイフン。 / package_name: string 必須 NULL不可, Androidのパッケージ名。基盤ではtokyo.yukihi.learningtree。 / service_account: string 必須 NULL不可, 基盤ではfcm-sender。 / 応答: ready: 知らせを送れる状態になった。 () / failed: 途中で止まった。止まった段から続ける。 () / 最大サイズ: 非該当。

### 処理の流れ

1. PCの鍵：配備の命令を--rekeyで実行する。新しい鍵のSHA-256だけを秘密の値に入れ、古い鍵での接続を断る。mainが新しくなった後なら、先にPCアプリをmainの版に更新する（「CIで検査し、mainへのmergeで配備する」の6）。--public-hostには、前の配備と同じ住所（リポジトリの変数LT_PUBLIC_HOSTと同じ値）を渡す。住所が資格情報の保管の住所と違うと、--rekeyでも初めての配備として新しいpc_idを作り、つないだスマホは全て使えなくなる。そのため先に--rekey --dry-runで流し、出力のpc_idが前と同じで「（dry-run の仮の値。本番の配備では新しく作る）」が付いていないことを確かめてから、--dry-runを外して流す（人が決めた（2026-12-09、PR #256 の質問で答えた））。命令はpc_idをそのままにしてPCの鍵だけを作り直し、PC_IDとPC_KEY_SHA256だけを--secrets-fileで送る。送らない秘密の値（FCM_SERVICE_ACCOUNT）は、Workerにあるものが残る（本体の表relay_secrets）。配備の後、PCアプリは古い鍵でUNAUTHORIZEDを受け、relay_nextの新しい鍵でつなぎ直してrelayへ移す（本体の確認「取り次ぎ役を配備し、PCがつながっている」）。pc_idは変わらないので、スマホは外さない。スマホの鍵と知らせの届け先はそのまま使える。ただし、新しいpc_idの配備の後にスマホを外し終えていない印（資格情報の保管のrelay_unpair。#75で作った）が残っているときは、--rekeyの配備が成功した後に、そのpc_idのスマホを外す。外せたら印を消すので、外すのは1回だけである。命令が止まったら、止まった所で分けてやり直す。DEPLOY_FAILED（終了値4）で止まったか、配備の後に命令が止まったときは、--rekeyを付けずにもう一度実行する。relay_nextに残った新しい鍵を送り直して、作り直しを終えられる（本体の回復）。WRANGLER_LOGIN（2）・DOMAIN_NOT_FOUND（3）・KEYRING_FAILED（5）で止まったときは、relay_nextを書く前に止まっているので、原因を直してから--rekeyを付けて実行し直す（人が決めた（2026-12-09、PR #256 の質問で答えた））。流し直した出力のsecretsが空なら作り直しは済んでいないので、--rekeyを付けて実行し直す（人が決めた（2026-12-09、PR #256 の質問で答えた））。確かめるときは、命令の出力のpc_idが前と同じで、secretsが空でなくPC_IDとPC_KEY_SHA256があることと、PCアプリが最長60秒でつなぎ直すことを見る（人が決めた（2026-12-09、PR #256 の質問で答えた））。
2. FCMの鍵：gcloudで新しい鍵を作ってwrangler secret putへ直接渡し、届くことを確かめてから、古い鍵をgcloud iam service-accounts keys deleteで消す。gcloudの既定のプロジェクトが別のことがあるので、gcloudの命令にはすべて--project <プロジェクトのID>を付ける。サービスアカウントはfcm-sender@<プロジェクトのID>.iam.gserviceaccount.com（表firebase_and_mobile_buildのfcm_service_account）、Workerの名前はlearning-tree-relay（本体の表relay_wrangler_config）である。まず、gcloud iam service-accounts keys list --iam-account=<サービスアカウント> --managed-by=user --project <プロジェクトのID>で、今ある鍵のIDを控える。--managed-by=userを付けるのは、Googleが管理する鍵を数えず、利用者が作った鍵だけを出すためである。ここで鍵が1つだけあることを確かめる（確認「FCMの鍵が1つ入っている」の開始時の条件）。次に、gcloud iam service-accounts keys create - --iam-account=<サービスアカウント> --project <プロジェクトのID> | pnpm exec wrangler secret put FCM_SERVICE_ACCOUNT --name learning-tree-relayを、リポジトリのrelayフォルダの中で流し、新しい鍵をファイルに残さずにWorkerへ入れる。wranglerはNixの環境に無く、relay/node_modulesにだけ入っているので、relayの中でpnpm execを付けて呼ぶ。gcloudが失敗すると、wranglerが空の値を入れるおそれがある。そのときは試しの知らせが届かないので、この命令からやり直す。命令が成功したら、keys listで鍵が2つになったことを確かめる。次に、試しの知らせを送り、スマホに届くことを確かめる。試しの知らせを送るコードは「完了と失敗をスマホに知らせる」の issue（#83）で作るので、この段は#83の後に行う。届いたら、gcloud iam service-accounts keys delete <古い鍵のID> --iam-account=<サービスアカウント> --project <プロジェクトのID>で、控えた古い鍵を消す。最後にkeys listをもう一度流し、鍵が1つだけ残ったことを確かめる（確認「FCMの鍵が1つ入っている」）。途中で止まったときは、回復「FCMの鍵を作り直す途中で止まった」に従う。鍵をファイルに残さないので、作った鍵をあとからWorkerへ入れ直すことはできない。入れ直すときは、keys createとwrangler secret putの命令をもう一度流し、新しい鍵をもう1つ作る。古い鍵はまだ消していないので、Workerが古い鍵のままでも試しの知らせは届く。そのため、この命令が成功したか分からないまま止まったときは、命令を流し直してから試しの知らせを送る。古い鍵を消すときは、keys listで作った時刻が一番新しい鍵（最後にWorkerへ入れた鍵）だけを残し、ほかの利用者の鍵をすべて消す。
3. CloudflareのAPIトークン：Cloudflareの画面で新しいトークンを作ってGitHubの秘密の値を差し替え、古いトークンを消す。新しいトークンの権限はWorkersの編集だけにし（表github_settings）、GitHubの画面でリポジトリの秘密の値CLOUDFLARE_API_TOKENを差し替える。確かめるときは、GitHubの画面からdeploy-productionをmainで手動の実行（workflow_dispatch）し、配備の仕事が通ることを見る。通ってから、Cloudflareの画面で古いトークンを消す。通らなければ、古いトークンを消さずにGitHubの秘密の値を古いトークンに戻し、Actionsの記録の誤りを見て、権限を足したトークンを作り直す（人が決めた（2026-12-09、PR #256 の質問で答えた））。権限の名前は、「ドメインと住所を用意して取り次ぎ役を配備する」の issue（#67）で本物の配備が通ったときに、Cloudflareの画面の言葉で書き足す。
4. スマホの鍵：PCの一覧からそのスマホを外し、コードでつなぎ直す（本体の手順）。PCの一覧から外す操作は本体の「スマホを外す・名前を変える（PCから）」の issue（#76）で、コードでつなぎ直す操作は「スマホでコードを入れて PC とつなぐ」の issue（#75）で作る。
5. YouTubeの許可：PCの設定でYouTubeのアカウントを外す（本体の保管の更新用の鍵を消し、Googleの取り消しの窓口に送る。公開とYouTubeの詳細設計）。OAuthクライアントの秘密の値が漏れたときは、Google Cloudの管理画面でクライアントの秘密の値を作り直し、PCの設定でクライアントのJSONを選び直してから許可し直す。
[github_settings](data.md#T001) — CIの配備に要る、リポジトリの秘密の値と変数である。値はリポジトリのファイルに置かない。 / GitHubの画面で1つずつ差し替える。 / 使わなくなったトークンはCloudflareで消し、ここからも消す。<br>[firebase_and_mobile_build](data.md#T002) — 知らせとスマホアプリの作成に要る、Firebaseと作成の設定である。 / 「Firebaseを用意してFCMの鍵を入れる」と「秘密の値を作り直す」の手順で変える。署名の鍵とパスワードは「スマホアプリを専用の鍵で署名する」の手順で一度だけ作る。 / プロジェクトをやめるときは、Firebaseのプロジェクトと秘密の値を消す。
なし

#### 秘密の値を作り直す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 作り直す鍵の持ち主（学習者）がそれぞれのアカウントにログインできる。"]
  n1["PCの鍵：配備の命令を--rekeyで実行する。新しい鍵のSHA-256だけを秘密の値に入れ、古い鍵での接続を断る。mainが新しくなった後なら、先にPCアプリをmainの版に更新する（「CI…"]
  n2["FCMの鍵：gcloudで新しい鍵を作ってwrangler secret putへ直接渡し、届くことを確かめてから、古い鍵をgcloud iam service-accounts keys d…"]
  n3["CloudflareのAPIトークン：Cloudflareの画面で新しいトークンを作ってGitHubの秘密の値を差し替え、古いトークンを消す。新しいトークンの権限はWorkersの編集だけにし…"]
  n4["スマホの鍵：PCの一覧からそのスマホを外し、コードでつなぎ直す（本体の手順）。PCの一覧から外す操作は本体の「スマホを外す・名前を変える（PCから）」の issue（#76）で、コードでつなぎ…"]
  n5["YouTubeの許可：PCの設定でYouTubeのアカウントを外す（本体の保管の更新用の鍵を消し、Googleの取り消しの窓口に送る。公開とYouTubeの詳細設計）。OAuthクライアントの…"]
  n6["結果: 古い鍵では取り次ぎ役・Google・Cloudflareのどれにも入れなくなる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

古い鍵では取り次ぎ役・Google・Cloudflareのどれにも入れなくなる。
なし

### 異常・競合・中断

新しい鍵を入れる前に古い鍵を消すと、その間は配備か知らせが止まる。順序は必ず「新しい鍵を入れる→確かめる→古い鍵を消す」とする。
[FCMの鍵を作り直す途中で止まった](recovery.md#RC003) — 「秘密の値を作り直す」の2の、keys createとwrangler secret putの命令を流し直してから、試しの知らせが届くことを確かめる。届いたら、keys listで作った時刻が一番新しい鍵だけを残し、ほかの利用者の鍵をすべて消す。届かなければ、命令からやり直す。 / 知らせが届く。
なし

### 確認方法

[FCMの鍵が1つ入っている](verification.md#C011) — FCMの鍵が1つ入っている。 / 「秘密の値を作り直す」の順で新しい鍵を入れ、試しの知らせを送ってから古い鍵を消す。 / 知らせは途切れずに届き、gcloudの一覧に利用者の鍵が1つだけ残る。
PCの鍵は、本体の確認「配備の命令で取り次ぎ役を配備し、PCが接続している」と「取り次ぎ役を配備し、PCがつながっている」で確かめる。本物の住所での確かめは「ドメインと住所を用意して取り次ぎ役を配備する」の issue（#67）の後に行う。5つの段を通しで確かめるのは、#75・#76・#81・#67が終わった後に、この機能の issue（#71）で行う（人が決めた（2026-12-09、PR #256 の質問で答えた））。

<a id="F007"></a>
## スマホアプリを専用の鍵で署名する

### 目的と根拠

APKを作るMacや開発の道具が変わっても同じ署名で上書きでき、スマホの鍵が消えないようにする。
[detailed-design-ops/research.md の56行目](evidence.md#S037) — - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。<br>[detailed-design-ops/research.md の63行目](evidence.md#S041) — - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[学習者のスマホ](common.md#M005) — Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。

[detailed-design-ops/research.md の56行目](evidence.md#S037)

> - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。

出典: [docs/detailed-design-ops/research.md 56行目](research.md#L56)

[detailed-design-ops/research.md の63行目](evidence.md#S041)

> - 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。

出典: [docs/detailed-design-ops/research.md 63行目](research.md#L63)

### 開始条件と入力

この MacにJDKのkeytoolとAndroidの開発の道具（apksigner・adb）がある。
切り替えのときは、学習者がスマホをPCアプリのコードでつなぎ直せる。
なし

### 処理の流れ

1. 初回だけ、keytool -genkeypairでRSA 4096ビット・有効期限10000日の鍵を~/.android/learning-tree-release.jksに作る。パスワードは乱数で作り、macOSのキーチェーンの項目learning-tree-android-keystoreに置く。鍵のファイルはfoundationの外に置き、リポジトリに入れない。命令はtask keygen:androidとする。鍵の別名はlearning-tree、証明書の名前はCN=learning-tree（個人の情報を入れない）、パスワードは32バイトの乱数を16進にしたものとし、画面にもコマンドの引数にも出さない。鍵のファイルかキーチェーンの項目のどちらかが既にあれば、何も作らずに止まる（人が決めた（2026-12-09、PR #245 の質問で答えた））。キーチェーンの項目のアカウントはlearning-treeとする。鍵は一時の名前で作り、キーチェーンから読み返せてから本来の名前に移す。読み返せなければ一時の鍵を消して止まり、キーチェーンに項目が残っていればそれを伝える（項目は消さない）（人が決めた（2026-12-09、PR #245 の質問で答えた））。
2. build:androidの命令は、キーチェーンからパスワードを読み、ANDROID_KEYSTORE_FILEとパスワードの環境変数をその命令の中だけで渡して組み立てる。鍵のファイルかパスワードが無いときは、開発用の鍵に戻らずに止まる（開発用の鍵で作ると上書きできないAPKができるため）。パスワードはkeytoolとGradleに環境変数で渡し、画面とコマンドの引数に出さない。Gradleのreleaseも、鍵を渡されないときは開発用の鍵で署名しない（人が決めた（2026-12-09、PR #245 の質問で答えた））。鍵のファイルの場所はANDROID_KEYSTORE_FILE、キーチェーンのファイルはANDROID_KEYCHAINで差し替えられる（使い捨ての鍵で確かめるため）（人が決めた（2026-12-09、PR #245 の質問で答えた））。差し替えは/で始まるパスだけを受け付け、キーチェーンのパスは英数字と. _ / -に限る。Gradleのreleaseは、鍵を渡されないときは例外にせず署名の無いAPKにして止まる（人が決めた（2026-12-09、PR #245 の質問で答えた））。
3. 切り替えの一度だけ、開発用の鍵で署名した版をadb uninstallで消してから新しいAPKを入れ、スマホをPCアプリのコードでつなぎ直す（本体の手順）。PCの一覧から古いスマホを外す。
4. 以後はinstall:androidの上書き（adb install -r）で入れる。
なし
なし

#### スマホアプリを専用の鍵で署名する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: この MacにJDKのkeytoolとAndroidの開発の道具（apksigner・adb）がある。 / 切り替えのときは、学習者がスマホをPCアプリのコードでつなぎ直せる。"]
  n1["初回だけ、keytool -genkeypairでRSA 4096ビット・有効期限10000日の鍵を~/.android/learning-tree-release.jksに作る。パスワードは…"]
  n2["build:androidの命令は、キーチェーンからパスワードを読み、ANDROID_KEYSTORE_FILEとパスワードの環境変数をその命令の中だけで渡して組み立てる。鍵のファイルかパスワ…"]
  n3["切り替えの一度だけ、開発用の鍵で署名した版をadb uninstallで消してから新しいAPKを入れ、スマホをPCアプリのコードでつなぎ直す（本体の手順）。PCの一覧から古いスマホを外す。"]
  n4["以後はinstall:androidの上書き（adb install -r）で入れる。"]
  n5["結果: 以後のAPKは全て専用の鍵で署名され、上書きで入れてもスマホの鍵が残る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

以後のAPKは全て専用の鍵で署名され、上書きで入れてもスマホの鍵が残る。
なし

### 異常・競合・中断

鍵のファイルかパスワードをなくすと同じ署名のAPKを作れない。鍵の控えは取らないので、そのときは新しい鍵を作り、切り替えと同じく消して入れ直し、つなぎ直す。
なし
なし

### 確認方法

[専用の鍵とキーチェーンのパスワードがある](verification.md#C013) — 専用の鍵とキーチェーンのパスワードがある。 / build:androidを実行する。 / apksigner verify --print-certsの証明書のSHA-256が、keytool -listで見た専用の鍵の値と同じで、開発用の鍵の値と違う。<br>[専用の鍵のファイルが無い](verification.md#C014) — 専用の鍵のファイルが無い。 / build:androidを実行する。 / 命令は理由を示して止まり、APKを作らない（開発用の鍵で作らない）。

<a id="F009"></a>
## 部品の版を月に1度上げる

### 目的と根拠

部品の版を古いまま置かず、上げた後も検査と知らせが通る状態を保つ。
[detailed-design-ops/research.md の58行目](evidence.md#S039) — - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。
[学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。<br>[学習者のスマホ](common.md#M005) — Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。

[detailed-design-ops/research.md の58行目](evidence.md#S039)

> - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。

出典: [docs/detailed-design-ops/research.md 58行目](research.md#L58)

### 開始条件と入力

今の版で手元の検査（task check）が通っている。
なし

### 処理の流れ

1. 月に1度、Goの部品（pcとmobileでgo get -u ./...とgo mod tidy）、npmの部品（pnpm update -r）、Wails（wails3の版）、FirebaseのAndroidの部品（build.gradleの版）を上げる。Wailsは上げる前に変更の記録を読み、壊れる変更があれば上げずに次の月へ回す。
2. task checkを通し、APKを上書きで入れて、試しの知らせがスマホに届くか確かめる。
3. Firebaseの部品で送り先の形が変わるときは、未決「FCMの送り先のtokenが非推奨になり…」を進める。
4. 通らない部品だけを前の版に戻し、戻した理由を記録する。
なし
なし

#### 部品の版を月に1度上げる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 今の版で手元の検査（task check）が通っている。"]
  n1["月に1度、Goの部品（pcとmobileでgo get -u ./...とgo mod tidy）、npmの部品（pnpm update -r）、Wails（wails3の版）、Firebas…"]
  n2["task checkを通し、APKを上書きで入れて、試しの知らせがスマホに届くか確かめる。"]
  n3["Firebaseの部品で送り先の形が変わるときは、未決「FCMの送り先のtokenが非推奨になり…」を進める。"]
  n4["通らない部品だけを前の版に戻し、戻した理由を記録する。"]
  n5["結果: 部品の版が1か月より古くならず、上げた後も検査と知らせが通る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

部品の版が1か月より古くならず、上げた後も検査と知らせが通る。
なし

### 異常・競合・中断

通らない部品は前の版のまま残し、次の月に見直す。漏れの勧告があれば月を待たずに上げる。
なし
[FCMの送り先のtokenが非推奨になり、FIDに移る途中である](evidence.md#U004) — 【技術調査】FCMの送り先のtokenが非推奨になり、FIDに移る途中である。いつFIDに移すか（Firebaseの部品を上げるとgetTokenが使えなくなるか）。 / FIDで送る形（スマホが送る値、取り次ぎ役のmessageの欄）と、移す時期が決まる。 / 検証: Firebaseの資料と部品の版の記録を、部品を上げるときに読む。FIDで受けて送る試作を作る。

### 確認方法

[部品の版を上げた](verification.md#C017) — 部品の版を上げた。 / task checkを実行し、APKを上書きで入れて試しの知らせを送る。 / 検査が全て通り、スマホの通知の一覧に試しの知らせが出る。
