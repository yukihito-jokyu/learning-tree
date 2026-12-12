<!-- generated-by: write-detailed-design-document; body-sha256: f2a5f4ff2039fba0797fef622914f2c17c899c0ca76ec4976a49dd16ec8dbebc -->
# 境界の契約

## この文書の略語

- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **APK**: Androidのアプリのファイル。基盤ではmobile/bin/learning-tree.apk。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **HTTPS**: 暗号化したHTTP。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **USB**: ケーブルで機器をつなぐ規格。
- **NDK**: Androidのネイティブの部品を作る道具。
- **SDK**: 開発の道具一式。
- **RS256**: 鍵の組で署名する方式の名前。
- **JWT**: 署名付きの小さな証明の形式（JSON Web Token）。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **CLI**: 文字で命令を打って使う道具。

[入口に戻る](README.md)

境界の両側が同じ意味で実装できるよう、入力、出力、失敗、切断と再送を定義する。

## 境界

<a id="IF001"></a>
### 配備の命令（初めてと鍵の作り直し）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 学習者（ターミナル） |
| 呼出し先 | PCアプリの実行ファイルとwrangler |
| 通信経路 | 命令の行。learning-tree deploy --public-host 公開の住所 [--rekey] [--dry-run]。中でwrangler whoamiとwrangler deploy --secrets-fileを呼ぶ。 |
| 入力と制約 | 公開の住所と、鍵を作り直すかと、上げずに確かめるだけかを受ける。 |
| 出力 | 配備した版のID、住所、pc_id、入れた秘密の値の名前（値は出さない）を表示する。 |
| エラーと終了値 | USAGE（終了値1）、WRANGLER_LOGIN（2）、DOMAIN_NOT_FOUND（3）、DEPLOY_FAILED（4）、KEYRING_FAILED（5）。 |
| 最大サイズ | 非該当。 |
| 検査順 | 住所の形、wranglerのログイン、住所のゾーンがアカウントにあるか、配備、の順とする。ゾーンが無ければ配備の前に DOMAIN_NOT_FOUND で止まり、何も変えない（人が決めた（2026-12-09、#69 の質問で答えた））。 |
| 再送・重複 | 同じ住所で繰り返すとコードだけを上げ直す。--rekeyのたびにPCの鍵を作り直す。 |
| 切断後の扱い | 命令が途中で止まっても、Cloudflareは前の版か新しい版のどちらかで、資格情報の保管にはrelay_nextが残る（本体の回復に従う）。 |
| 共通の状態 | なし |
| 担当する責務 | [学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |
| 要求の項目 | 項目パス: public_host<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 小文字の住所。Cloudflareのアカウントのゾーンの中で、DNSの記録が無いもの。<br>項目パス: rekey<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: 既定はfalse。<br>項目パス: dry_run<br>型: boolean<br>必須: false<br>NULL可否: false<br>制約: 既定はfalse。trueなら上げず、資格情報の保管にも書かない。 |
| 要求の欠落と未知項目 | 知らない引数は使い方を示して終了値1で終わる。 |
| 応答の種類と項目 | 名前: deployed<br>意味と条件: 配備した。<br>項目: 項目パス: version_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: Cloudflareの版のID。<br>項目パス: secrets<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 入れた秘密の値の名前。2回目からは空。ただし、WorkerにFCM_SERVICE_ACCOUNTが無いときは、空の文字列を入れたFCM_SERVICE_ACCOUNTを含む（#83）。<br>名前: failed<br>意味と条件: 止まった。理由と終了値を表示する。<br>項目: 項目パス: exit_code<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 1〜5。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 資格情報の保管の状態は本体の設計（relayとrelay_next）が扱い、本書の命令の境界は新しい状態を持たない。 |

#### 配備の命令（初めてと鍵の作り直し）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 学習者（ターミナル）
  participant B as PCアプリの実行ファイルとwrangler
  A->>B: 公開の住所と、鍵を作り直すかと、上げずに確かめるだけかを受ける。
  alt deployed 配備した。
    B-->>A: deployed
  else failed 止まった。理由と終了値を表示する。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF002"></a>
### CIのワークフロー

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | GitHub（pushとプルリクエスト） |
| 呼出し先 | GitHub Actionsのci（検査の仕事と配備の仕事） |
| 通信経路 | 検査は.github/workflows/ci.yml（developへのpushとプルリクエスト）、配備は.github/workflows/deploy-production.yml（mainへのpush）。どちらも検査の仕事に.github/workflows/reusable-check.ymlを呼び、ubuntu-24.04で動かす。配備の仕事はubuntu-24.04で環境production、relayでwrangler deploy --domain 公開の住所（relay/package.jsonの版のwrangler）を行う（人が決めた（2026-12-09、PR #250 の質問で答えた））。 |
| 入力と制約 | 枝（developかmain）と出来事（pushかプルリクエスト）を受ける。 |
| 出力 | 検査の結果と、mainへのpushなら配備の結果をActionsの記録に残す。 |
| エラーと終了値 | 検査の失敗、配備の失敗（APIトークンが無い・権限が足りない・住所の変数が無い）。 |
| 最大サイズ | 非該当。 |
| 検査順 | 出来事と枝、検査、（mainへのpushのときだけ）配備、の順とする。 |
| 再送・重複 | 同じコミットを動かし直しても、同じコードを配備するだけで秘密の値は変わらない。 |
| 切断後の扱い | 実行が途中で止まると、Cloudflareは前の版のままか新しい版になっている。動かし直せば同じ結果になる。 |
| 共通の状態 | なし |
| 担当する責務 | [GitHub](common.md#M004) — リポジトリ（developとmain）と、GitHub Actionsの検査と配備を持つ。Cloudflareへの配備に要るAPIトークンとアカウントのIDを、リポジトリの秘密の値に持つ。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |
| 要求の項目 | 項目パス: ref<br>型: string<br>必須: true<br>NULL可否: false<br>制約: refs/heads/developかrefs/heads/main。<br>項目パス: event_name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: pushかpull_request。 |
| 要求の欠落と未知項目 | ほかの枝と出来事では動かない。ただしdeploy-productionは手動の実行（workflow_dispatch）も受け、main以外の枝から起動したときは検査だけを行って配備しない（人が決めた（2026-12-09、PR #250 の質問で答えた））。 |
| 応答の種類と項目 | 名前: checked<br>意味と条件: 検査だけを行った（developかプルリクエスト）。<br>項目: なし<br>名前: deployed<br>意味と条件: 検査が通り、mainのコードを配備した。<br>項目: なし<br>名前: failed<br>意味と条件: 検査か配備が失敗した。配備の仕事は検査が通らないと動かない。<br>項目: なし |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | CIは本書の状態を持たない。 |

#### CIのワークフロー

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as GitHub（pushとプルリクエスト）
  participant B as GitHub Actionsのci（検査の仕事と配備の仕事）
  A->>B: 枝（developかmain）と出来事（pushかプルリクエスト）を受ける。
  alt checked 検査だけを行った（developかプルリクエスト）。
    B-->>A: checked
  else deployed 検査が通り、mainのコードを配備した。
    B-->>A: deployed
  else failed 検査か配備が失敗した。配備の仕事は検査が通らないと動かない。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF003"></a>
### Firebaseの用意（CLI）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 開発者（学習者のPCの端末） |
| 呼出し先 | Firebase CLI（firebase-tools 15.36.0）とGoogle Cloud CLI |
| 通信経路 | firebase projects:create、firebase apps:create ANDROID、firebase apps:sdkconfig、gcloud iam service-accounts create、gcloud projects add-iam-policy-binding、gcloud iam service-accounts keys create -とwrangler secret putのパイプ。 |
| 入力と制約 | プロジェクトのID、パッケージ名、サービスアカウントの名前を受ける。 |
| 出力 | プロジェクトとアプリのID、google-services.json、Workerの秘密の値FCM_SERVICE_ACCOUNTを作る。 |
| エラーと終了値 | ログインしていない、プロジェクトのIDが既にある、権限が足りない。 |
| 最大サイズ | 非該当。 |
| 検査順 | ログイン、プロジェクト、アプリ、サービスアカウント、役割、鍵、の順とする。 |
| 再送・重複 | 鍵の作成は繰り返すたびに新しい鍵が増える。古い鍵は「秘密の値を作り直す」で消す。 |
| 切断後の扱い | 鍵の作成と秘密の値への入力の間で止まると、鍵はGoogleにだけ残り値はどこにも残らない。その鍵を消して作り直す。 |
| 共通の状態 | なし |
| 担当する責務 | [学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。<br>[Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。 |
| 要求の項目 | 項目パス: project_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 6〜30文字の英小文字・数字・ハイフン。<br>項目パス: package_name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: Androidのパッケージ名。基盤ではtokyo.yukihi.learningtree。<br>項目パス: service_account<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 基盤ではfcm-sender。 |
| 要求の欠落と未知項目 | 人のログインはブラウザーで行い、ほかは命令で行う。 |
| 応答の種類と項目 | 名前: ready<br>意味と条件: 知らせを送れる状態になった。<br>項目: なし<br>名前: failed<br>意味と条件: 途中で止まった。止まった段から続ける。<br>項目: なし |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない。 |

#### Firebaseの用意（CLI）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 開発者（学習者のPCの端末）
  participant B as Firebase CLI（firebase-tools 15.36.0）とGoogle Cloud CLI
  A->>B: プロジェクトのID、パッケージ名、サービスアカウントの名前を受ける。
  alt ready 知らせを送れる状態になった。
    B-->>A: ready
  else failed 途中で止まった。止まった段から続ける。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF004"></a>
### GoogleのOAuthとFCMへの送信（取り次ぎ役から）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 取り次ぎ役（Durable Object） |
| 呼出し先 | Google（oauth2.googleapis.comとfcm.googleapis.com） |
| 通信経路 | HTTPS。POST token_uri（grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer、assertion=RS256のJWT、scope=https://www.googleapis.com/auth/firebase.messaging）と、POST /v1/projects/プロジェクト/messages:send（Bearerのアクセストークン）。 |
| 入力と制約 | FCMのトークン、知らせの種類、題、依頼のIDを受ける。 |
| 出力 | FCMの状態値を返す。 |
| エラーと終了値 | OAuthの失敗と、FCMへ送れなかったとき（つながらない・答えが壊れている）は状態値0として扱う。FCMの404と、400でerrorCodeがUNREGISTEREDのときだけトークンを無効とし、ほかの400は中身の誤りとして届け先を消さない（FCMの資料はINVALID_ARGUMENTが中身の誤りでも返るとする）。 |
| 最大サイズ | 題は100文字で切る。 |
| 検査順 | 鍵の読み取り、アクセストークン（期限の5分前まで使い回す）、送信、の順とする。 |
| 再送・重複 | 同じ知らせのIDは取り次ぎ役が1回だけ送る（本体の設計）。 |
| 切断後の扱い | 送信が例外で終わっても、取り次ぎ役はstatus 0のfailedをPCに返す（根拠「detailed-design/research.md の192行目」）。failedは記録せず、PCがpending_notificationsから送り直す（本体の「完了と失敗をスマホに知らせる」）。 |
| 共通の状態 | なし |
| 担当する責務 | [Cloudflare](common.md#M002) — 学習者のアカウントの無料の枠で、ゾーン（DNS）、1つのWorker（learning-tree-relay）、その静的ファイル（公開ページ）、Durable Object（PcRelay、SQLite）、秘密の値を持つ。公開の住所をWorkerのcustom domainにする。<br>[Google](common.md#M003) — 学習者のアカウントのFirebaseのプロジェクトで、FCMとOAuth 2.0（取り次ぎ役のアクセストークン）を提供する。同じアカウントでYouTubeのアップロードと埋め込みを使う。 |
| 要求の項目 | 項目パス: message.token<br>型: string<br>必須: true<br>NULL可否: false<br>制約: FCMの登録トークン。<br>項目パス: message.notification.title<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 作成が終わりましたか作成に失敗しました。<br>項目パス: message.notification.body<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 依頼の題。<br>項目パス: message.data.kind<br>型: string<br>必須: true<br>NULL可否: false<br>制約: doneかfailed。<br>項目パス: message.data.request_id<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 依頼のUUID。<br>項目パス: message.android.priority<br>型: string<br>必須: true<br>NULL可否: false<br>制約: high固定。眠っている端末にも届けるため。 |
| 要求の欠落と未知項目 | 知らせの中身はこの6つだけにし、プロジェクトの中身や動画は送らない。 |
| 応答の種類と項目 | 名前: sent<br>意味と条件: FCMが受け付けた（2xx）。<br>項目: なし<br>名前: unregistered<br>意味と条件: トークンが無効。取り次ぎ役は届け先を消す。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: 404か、errorCodeがUNREGISTEREDの400。<br>名前: failed<br>意味と条件: OAuthか送信が失敗した。<br>項目: 項目パス: status<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: FCMの状態値。OAuthの失敗と鍵が無いときは0。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 取り次ぎ役の届け先の消去は本体の設計が扱う。 |

#### GoogleのOAuthとFCMへの送信（取り次ぎ役から）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 取り次ぎ役（Durable Object）
  participant B as Google（oauth2.googleapis.comとfcm.googleapis.com）
  A->>B: FCMのトークン、知らせの種類、題、依頼のIDを受ける。
  alt sent FCMが受け付けた（2xx）。
    B-->>A: sent
  else unregistered トークンが無効。取り次ぎ役は届け先を消す。
    B-->>A: unregistered
  else failed OAuthか送信が失敗した。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF005"></a>
### スマホアプリを作って入れる命令

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 開発者（学習者のPCの端末） |
| 呼出し先 | Taskfile（build:androidとinstall:android）、Wails v3のandroid:package、adb |
| 通信経路 | task build:android（mobileでenv -u CGO_CFLAGS -u CGO_LDFLAGS -u MACOSX_DEPLOYMENT_TARGET task android:package）とtask install:android（adb install -rと起動）。install:androidは、adb install -rがSuccessを返してから3秒待って am start -W で起動し、2秒後にdumpsys activity activitiesでアプリが前（ResumedActivity）にあるかを確かめ、無ければ一度だけ起動し直す。adb install -rは置き換えの知らせ（PACKAGE_REMOVED）の処理が終わる前に返り、その処理がアプリを止めて直後に起動した画面も消すためである。am start -Wは画面が消されてもStatus: okを返すので、確かめには使わない（人が決めた（2026-12-09、PR #243 の質問で答えた））。build:androidは、専用の署名の鍵（~/.android/learning-tree-release.jks）とキーチェーンの項目learning-tree-android-keystoreのパスワードがあるかを確かめてから作り、無ければ作らずに止まる。鍵はtask keygen:androidで一度だけ作る（人が決めた（2026-12-09、PR #245 の質問で答えた））。install:androidはAPKを作り直さず、mobile/bin/learning-tree.apkが無ければadbを呼ぶ前に止まる。adbは$ANDROID_HOME（無ければ~/Library/Android/sdk）のplatform-tools/adbを使う（人が決めた（2026-12-09、PR #239 の質問で答えた））。 |
| 入力と制約 | Androidのsdkの場所（既定は~/Library/Android/sdk）と、USBでつないだ端末を受ける。 |
| 出力 | mobile/bin/learning-tree.apkを作り、端末に入れて起動する。 |
| エラーと終了値 | NDKが無い、端末が無い（adbにdeviceが出ない）、署名が違って上書きできない。専用の署名の鍵かキーチェーンのパスワードが無いときは、APKを作らずに止まる（「スマホアプリを専用の鍵で署名する」）。入れた後、起動し直してもアプリが前に出ない（画面がロックされているなど）ときは、画面のロックを外して入れ直すよう示し、0以外で終わる（人が決めた（2026-12-09、PR #243 の質問で答えた））。 |
| 最大サイズ | APKは約25MB（libwails.soが圧縮されずに入るため。人が決めた（2026-12-09、PR #239 の質問で答えた））。 |
| 検査順 | 署名の鍵、キーチェーンのパスワード、道具、画面の作成、Goの部品、Gradle、adb、の順とする（署名の鍵とパスワードを先に見るのは人が決めた（2026-12-09、PR #245 の質問で答えた））。 |
| 再送・重複 | 同じ署名のAPKを何度でも上書きで入れられる。 |
| 切断後の扱い | 入れる途中でUSBが抜けると前の版のまま残る。入れ直す。 |
| 共通の状態 | なし |
| 担当する責務 | [学習者のPC](common.md#M001) — PCアプリ（中核、作成のAIとのつなぎ、local-ttsとmotion-deck）、アプリの記録、OSの資格情報の保管（取り次ぎ役の住所・pc_id・PCの鍵）、配備の命令とwrangler、Androidの開発の道具（SDK・NDK・adb）を持つ。取り次ぎ役へは外向きにだけつなぐ。<br>[学習者のスマホ](common.md#M005) — Wails v3で作ったAndroidのアプリ（tokyo.yukihi.learningtree）と、FCMを受けるGoogle Play開発者サービスを持つ。スマホの鍵は端末の暗号化した保管に置く。 |
| 要求の項目 | 項目パス: android_home<br>型: string<br>必須: false<br>NULL可否: false<br>制約: 既定は~/Library/Android/sdk。<br>項目パス: device<br>型: string<br>必須: true<br>NULL可否: false<br>制約: adb devicesでdeviceと出る1台。 |
| 要求の欠落と未知項目 | 端末が2台以上あるときはadbの選び方に従う（基盤では1台）。選ぶときは環境変数ANDROID_SERIALに端末の番号を入れる（人が決めた（2026-12-09、PR #239 の質問で答えた））。 |
| 応答の種類と項目 | 名前: installed<br>意味と条件: 入れて起動し、アプリが前に出た。<br>項目: なし<br>名前: failed<br>意味と条件: 作成か入れるのが失敗した。または、起動し直してもアプリが前に出なかった。<br>項目: なし |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない。 |

#### スマホアプリを作って入れる命令

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 開発者（学習者のPCの端末）
  participant B as Taskfile（build:androidとinstall:android）、Wails v3のandroid:package、adb
  A->>B: Androidのsdkの場所（既定は~/Library/Android/sdk）と、USBでつないだ端末を受ける。
  alt installed 入れて起動し、アプリが前に出た。
    B-->>A: installed
  else failed 作成か入れるのが失敗した。または、起動し直してもアプリが前に出なかった。
    B-->>A: failed
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。
