<!-- generated-by: write-detailed-design-document; body-sha256: f8cc1d3b5292280c6724fe8afec75a691bfbdcc16f590c0b3ef14b6d0f847d09 -->
# 要件との対応と確認条件

## この文書の略語

- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **APK**: Androidのアプリのファイル。基盤ではmobile/bin/learning-tree.apk。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **API**: ほかのプログラムから使うための窓口。
- **DNS**: 住所（ドメイン名）から接続先を引く仕組み。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。

[入口に戻る](README.md)

要件を設計と観測できる結果へ対応付ける。試験条件は実施結果を意味しない。

## 要件

<a id="R001"></a>
### 学習者は、自分のCloudflareのアカウントと既にあるドメイ…

| 項目 | 内容 |
| --- | --- |
| 内容 | 学習者は、自分のCloudflareのアカウントと既にあるドメインだけで、取り次ぎ役と公開ページを配備できる。 |
| 理由 | ゾーンと住所と配備の命令を決める。 |
| 根拠 | [requirement/requirement-document.md の1299行目](evidence.md#S027) — > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい<br>[detailed-design-ops/research.md の7行目](evidence.md#S001) — - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。<br>[detailed-design-ops/research.md の8行目](evidence.md#S002) — - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。 |
| 対象機能 | [インフラ層の全体を置く](features.md#F001) — どの部品がどの事業者のどこで動き、何が何へつながるかを、運用と障害の切り分けの起点にする。<br>[ドメインと住所を用意して取り次ぎ役を配備する](features.md#F002) — 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。 |
| 確認条件 | [取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている](verification.md#C001) — 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている。 / 全体図（「インフラ層の全体図」）の線を順にたどる：PCの外向きの接続、スマホの操作、公開ページ、知らせ、YouTube。 / PCには外からの入り口が無く、各線が全体図の向きで通る。<br>[ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…](verification.md#C002) — ゾーンがCloudflareで有効で、公開の住所にDNSの記録が無い。 / pc deploy --public-host 公開の住所を実行する。 / 公開の住所がcustom domainになり、/は200、鍵の無い/api/opは401、ドメインそのものの既存のサイトは変わらない。<br>[資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている](verification.md#C003) — 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。 / 本物の住所へ配備の命令を実行し、PCアプリを起動し直す。 / 初めての配備として秘密の値が入り（PC_IDとPC_KEY_SHA256）、PCアプリは新しい取り次ぎ役につながってrelayへ移す。<br>[PCアプリが取り次ぎ役につながっている](verification.md#C012) — PCアプリが取り次ぎ役につながっている。 / 同じPCの鍵で試験の接続を開く。 / 取り次ぎ役はPCアプリの接続を1012で閉じ、試験の接続が使われる。PCアプリはつなぎ直そうとする。 |
| 関連する未決 | なし |
| 設計の状態 | designed |

[requirement/requirement-document.md の1299行目](evidence.md#S027)

> > 置き場=Cloudflare、スマホアプリ=Webアプリをホーム画面に置く、Claude Codeに許す操作=決まった範囲だけ自動で許す、公開していない動画のスマホでの再生=見られないままでよい

出典: [docs/requirement/requirement-document.md 1299行目](../requirement/requirement-document.md#L1299)

[detailed-design-ops/research.md の7行目](evidence.md#S001)

> - ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。

出典: [docs/detailed-design-ops/research.md 7行目](research.md#L7)

[detailed-design-ops/research.md の8行目](evidence.md#S002)

> - yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。

出典: [docs/detailed-design-ops/research.md 8行目](research.md#L8)

#### 学習者は、自分のCloudflareのアカウントと既にあるドメイ…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["学習者は、自分のCloudflareのアカウントと既にあるドメイ…"]
  n1["内容: 学習者は、自分のCloudflareのアカウントと既にあるドメインだけで、取り次ぎ役と公開ページを配備できる。"]
  n2["対象機能: 「インフラ層の全体を置く」 どの部品がどの事業者のどこで動き、何が何へつながるかを、運用と障害の切り分けの起点にする。 / 「ドメインと住所を用意して取り次ぎ役を配備する」 学習者…"]
  n3["確認条件: 確認条件「取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている」 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている。 / 全体図（「インフラ層の全体図」）の線を…"]
  n4["関連する未決: なし"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![学習者は、自分のCloudflareのアカウントと既にあるドメイ…](diagrams/local-R001.png)

図の原本: [Mermaid](diagrams/local-R001.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="R002"></a>
### developでは検査だけを行い、mainへのmergeで検査が…

| 項目 | 内容 |
| --- | --- |
| 内容 | developでは検査だけを行い、mainへのmergeで検査が通ったら配備する。 |
| 理由 | CIのワークフローと、秘密の値をCIで扱わない分け方を決める。 |
| 根拠 | [detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。 |
| 対象機能 | [CIで検査し、mainへのmergeで配備する](features.md#F003) — 人の手順を減らし、検査の通ったコードだけを配備する。 |
| 確認条件 | [リポジトリに表github_settingsの設定がある](verification.md#C004) — リポジトリに表github_settingsの設定がある。 / developへpushし、別にdevelopへのプルリクエストを作る。 / 検査の仕事だけが動き、配備の仕事は動かない。<br>[mainへ入れるコミットの試験が1つ失敗する](verification.md#C005) — mainへ入れるコミットの試験が1つ失敗する。 / mainへmergeする。 / 検査の仕事が失敗し、配備の仕事は動かず、Cloudflareの版は変わらない。<br>[mainへの配備の仕事が動いている](verification.md#C006) — mainへの配備の仕事が動いている。 / mainへもう1つmergeする。 / 前の実行は取り消されず最後まで動き、次の実行はその後に動く。 |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |
| 設計の状態 | designed |

[detailed-design-ops/research.md の9行目](evidence.md#S003)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

出典: [docs/detailed-design-ops/research.md 9行目](research.md#L9)

#### developでは検査だけを行い、mainへのmergeで検査が…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["developでは検査だけを行い、mainへのmergeで検査が…"]
  n1["内容: developでは検査だけを行い、mainへのmergeで検査が通ったら配備する。"]
  n2["対象機能: 「CIで検査し、mainへのmergeで配備する」 人の手順を減らし、検査の通ったコードだけを配備する。"]
  n3["確認条件: 確認条件「リポジトリに表github_settingsの設定がある」 リポジトリに表github_settingsの設定がある。 / developへpushし、別にdevelop…"]
  n4["関連する未決: 未決「CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…」 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![developでは検査だけを行い、mainへのmergeで検査が…](diagrams/local-R002.png)

図の原本: [Mermaid](diagrams/local-R002.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="R003"></a>
### 学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても…

| 項目 | 内容 |
| --- | --- |
| 内容 | 学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても作成の知らせを受ける。 |
| 理由 | Firebaseの用意、FCMの鍵、APKの作り方と入れ方を決める。 |
| 根拠 | [detailed-design-ops/research.md の27行目](evidence.md#S012) — - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。<br>[detailed-design-ops/research.md の31行目](evidence.md#S015) — - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：<br>[detailed-design-ops/research.md の29行目](evidence.md#S013) — - Android は、Mac で作った APK を直接入れる（選択式の答え）。 |
| 対象機能 | [Firebaseを用意してFCMの鍵を入れる](features.md#F004) — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。<br>[スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |
| 確認条件 | [FCM_SERVICE_ACCOUNTを入れてある](verification.md#C007) — FCM_SERVICE_ACCOUNTを入れてある。 / 形だけのトークンへ知らせを送る。 / FCMは400を返し、知らせはfailed（status 400）になる。OAuthが通ったことが分かる。<br>[FCM_SERVICE_ACCOUNTが無いか壊れている](verification.md#C008) — FCM_SERVICE_ACCOUNTが無いか壊れている。 / 知らせを送る。 / 知らせはstatus 0のfailedになり記録されず、PCは次につながったときに送り直す。<br>[スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…](verification.md#C009) — スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めてある。 / PCから知らせを送る。 / 端末の通知の一覧に「作成が終わりました」と依頼の題が出る。<br>[スマホアプリでつないである](verification.md#C010) — スマホアプリでつないである。 / 同じMacで作った新しい版のAPKをtask install:androidで上書きして開く。 / スマホの鍵が残り、つなぎ直さずにPCに確かめられる。 |
| 関連する未決 | [スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…](evidence.md#U002) — 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。 / 届くまでの時間が分かり、遅いなら設定の案内を決める。 / 検証: スマホを充電から外して画面を消し、しばらく置いてからPCから知らせを送る。<br>[Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U003) — 【試作】Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵が、日を空けても、同じ署名のAPKを上書きしても残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: 数日後に開く。新しい版を上書きで入れて開く。 2026-11-16に、同じ署名の新しい版を上書きで入れても鍵が残ることを確かめた。数日後に開く確認だけが残る。 |
| 設計の状態 | designed |

[detailed-design-ops/research.md の27行目](evidence.md#S012)

> - 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。

出典: [docs/detailed-design-ops/research.md 27行目](research.md#L27)

[detailed-design-ops/research.md の31行目](evidence.md#S015)

> - Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：

出典: [docs/detailed-design-ops/research.md 31行目](research.md#L31)

[detailed-design-ops/research.md の29行目](evidence.md#S013)

> - Android は、Mac で作った APK を直接入れる（選択式の答え）。

出典: [docs/detailed-design-ops/research.md 29行目](research.md#L29)

#### 学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても…"]
  n1["内容: 学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても作成の知らせを受ける。"]
  n2["対象機能: 「Firebaseを用意してFCMの鍵を入れる」 取り次ぎ役がスマホアプリへ知らせを送れるようにする。 / 「スマホアプリを作って入れる」 学習者のAndroidに、知らせを受ける…"]
  n3["確認条件: 確認条件「FCM_SERVICE_ACCOUNTを入れてある」 FCM_SERVICE_ACCOUNTを入れてある。 / 形だけのトークンへ知らせを送る。 / FCMは400を返し…"]
  n4["関連する未決: 未決「スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…」 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。 / 届く…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![学習者は、スマホのアプリを自分の端末に入れ、アプリを閉じていても…](diagrams/local-R003.png)

図の原本: [Mermaid](diagrams/local-R003.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="R004"></a>
### 秘密の値は、リポジトリとCIの記録に置かず、漏れたら作り直せる

| 項目 | 内容 |
| --- | --- |
| 内容 | 秘密の値（PCの鍵、FCMの鍵、CloudflareのAPIトークン）は、リポジトリとCIの記録に置かず、漏れたら作り直せる。 |
| 理由 | 秘密の値の置き場と作り直しの手順を決める。 |
| 根拠 | [detailed-design-ops/research.md の9行目](evidence.md#S003) — - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。<br>[detailed-design-ops/research.md の42行目](evidence.md#S019) — - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。 |
| 対象機能 | [ドメインと住所を用意して取り次ぎ役を配備する](features.md#F002) — 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。<br>[Firebaseを用意してFCMの鍵を入れる](features.md#F004) — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。<br>[秘密の値を作り直す](features.md#F006) — 鍵が漏れたときや端末を替えたときに、古い鍵を使えなくする。 |
| 確認条件 | [資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている](verification.md#C003) — 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。 / 本物の住所へ配備の命令を実行し、PCアプリを起動し直す。 / 初めての配備として秘密の値が入り（PC_IDとPC_KEY_SHA256）、PCアプリは新しい取り次ぎ役につながってrelayへ移す。<br>[FCMの鍵が1つ入っている](verification.md#C011) — FCMの鍵が1つ入っている。 / 「秘密の値を作り直す」の順で新しい鍵を入れ、試しの知らせを送ってから古い鍵を消す。 / 知らせは途切れずに届き、gcloudの一覧に利用者の鍵が1つだけ残る。 |
| 関連する未決 | なし |
| 設計の状態 | designed |

[detailed-design-ops/research.md の9行目](evidence.md#S003)

> - 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。

出典: [docs/detailed-design-ops/research.md 9行目](research.md#L9)

[detailed-design-ops/research.md の42行目](evidence.md#S019)

> - 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。

出典: [docs/detailed-design-ops/research.md 42行目](research.md#L42)

#### 秘密の値は、リポジトリとCIの記録に置かず、漏れたら作り直せる

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["秘密の値は、リポジトリとCIの記録に置かず、漏れたら作り直せる"]
  n1["内容: 秘密の値（PCの鍵、FCMの鍵、CloudflareのAPIトークン）は、リポジトリとCIの記録に置かず、漏れたら作り直せる。"]
  n2["対象機能: 「ドメインと住所を用意して取り次ぎ役を配備する」 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。 / 「Firebaseを用意してFCMの鍵を入れる」 取…"]
  n3["確認条件: 確認条件「資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている」 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。 / 本物の住所へ配備の命令を実行し、PCア…"]
  n4["関連する未決: なし"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![秘密の値は、リポジトリとCIの記録に置かず、漏れたら作り直せる](diagrams/local-R004.png)

図の原本: [Mermaid](diagrams/local-R004.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="R005"></a>
### 学習者は、APKを作るMacや開発の道具が変わっても上書きで入れ…

| 項目 | 内容 |
| --- | --- |
| 内容 | 学習者は、APKを作るMacや開発の道具が変わっても上書きで入れられ、部品の版を月に1度上げられる。データの控えは取らない。 |
| 理由 | 開発に移る前の基盤（署名の鍵、データの控え、部品の版）を決める。 |
| 根拠 | [detailed-design-ops/research.md の54行目](evidence.md#S035) — - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。<br>[detailed-design-ops/research.md の56行目](evidence.md#S037) — - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。<br>[detailed-design-ops/research.md の57行目](evidence.md#S038) — - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。<br>[detailed-design-ops/research.md の58行目](evidence.md#S039) — - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。<br>[detailed-design-ops/research.md の69行目](evidence.md#S044) — - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。 |
| 対象機能 | [スマホアプリを専用の鍵で署名する](features.md#F007) — APKを作るMacや開発の道具が変わっても同じ署名で上書きでき、スマホの鍵が消えないようにする。<br>[部品の版を月に1度上げる](features.md#F009) — 部品の版を古いまま置かず、上げた後も検査と知らせが通る状態を保つ。 |
| 確認条件 | [専用の鍵とキーチェーンのパスワードがある](verification.md#C013) — 専用の鍵とキーチェーンのパスワードがある。 / build:androidを実行する。 / apksigner verify --print-certsの証明書のSHA-256が、keytool -listで見た専用の鍵の値と同じで、開発用の鍵の値と違う。<br>[専用の鍵のファイルが無い](verification.md#C014) — 専用の鍵のファイルが無い。 / build:androidを実行する。 / 命令は理由を示して止まり、APKを作らない（開発用の鍵で作らない）。<br>[部品の版を上げた](verification.md#C017) — 部品の版を上げた。 / task checkを実行し、APKを上書きで入れて試しの知らせを送る。 / 検査が全て通り、スマホの通知の一覧に試しの知らせが出る。 |
| 関連する未決 | なし |
| 設計の状態 | designed |

[detailed-design-ops/research.md の54行目](evidence.md#S035)

> - 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。

出典: [docs/detailed-design-ops/research.md 54行目](research.md#L54)

[detailed-design-ops/research.md の56行目](evidence.md#S037)

> - スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。

出典: [docs/detailed-design-ops/research.md 56行目](research.md#L56)

[detailed-design-ops/research.md の57行目](evidence.md#S038)

> - 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。

出典: [docs/detailed-design-ops/research.md 57行目](research.md#L57)

[detailed-design-ops/research.md の58行目](evidence.md#S039)

> - 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。

出典: [docs/detailed-design-ops/research.md 58行目](research.md#L58)

[detailed-design-ops/research.md の69行目](evidence.md#S044)

> - Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。

出典: [docs/detailed-design-ops/research.md 69行目](research.md#L69)

#### 学習者は、APKを作るMacや開発の道具が変わっても上書きで入れ…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["学習者は、APKを作るMacや開発の道具が変わっても上書きで入れ…"]
  n1["内容: 学習者は、APKを作るMacや開発の道具が変わっても上書きで入れられ、部品の版を月に1度上げられる。データの控えは取らない。"]
  n2["対象機能: 「スマホアプリを専用の鍵で署名する」 APKを作るMacや開発の道具が変わっても同じ署名で上書きでき、スマホの鍵が消えないようにする。 / 「部品の版を月に1度上げる」 部品の版を…"]
  n3["確認条件: 確認条件「専用の鍵とキーチェーンのパスワードがある」 専用の鍵とキーチェーンのパスワードがある。 / build:androidを実行する。 / apksigner verify …"]
  n4["関連する未決: なし"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>

![学習者は、APKを作るMacや開発の道具が変わっても上書きで入れ…](diagrams/local-R005.png)

図の原本: [Mermaid](diagrams/local-R005.mmd) — 矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 確認条件

<a id="C001"></a>
### 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている。 |
| 行う操作・発生する事象 | 全体図（「インフラ層の全体図」）の線を順にたどる：PCの外向きの接続、スマホの操作、公開ページ、知らせ、YouTube。 |
| 観測する結果 | PCには外からの入り口が無く、各線が全体図の向きで通る。 |
| 対象機能 | [インフラ層の全体を置く](features.md#F001) — どの部品がどの事業者のどこで動き、何が何へつながるかを、運用と障害の切り分けの起点にする。 |
| 関連する未決 | なし |

#### 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている"]
  n1["開始時の条件: 取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている。"]
  n2["行う操作・発生する事象: 全体図（「インフラ層の全体図」）の線を順にたどる：PCの外向きの接続、スマホの操作、公開ページ、知らせ、YouTube。"]
  n3["観測する結果: PCには外からの入り口が無く、各線が全体図の向きで通る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![取り次ぎ役を配備し、PCアプリとスマホアプリがつながっている](diagrams/local-C001.png)

図の原本: [Mermaid](diagrams/local-C001.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C002"></a>
### ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | ゾーンがCloudflareで有効で、公開の住所にDNSの記録が無い。 |
| 行う操作・発生する事象 | pc deploy --public-host 公開の住所を実行する。 |
| 観測する結果 | 公開の住所がcustom domainになり、/は200、鍵の無い/api/opは401、ドメインそのものの既存のサイトは変わらない。 |
| 対象機能 | [ドメインと住所を用意して取り次ぎ役を配備する](features.md#F002) — 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。 |
| 関連する未決 | なし |

#### ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…"]
  n1["開始時の条件: ゾーンがCloudflareで有効で、公開の住所にDNSの記録が無い。"]
  n2["行う操作・発生する事象: pc deploy --public-host 公開の住所を実行する。"]
  n3["観測する結果: 公開の住所がcustom domainになり、/は200、鍵の無い/api/opは401、ドメインそのものの既存のサイトは変わらない。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![ゾーンがCloudflareで有効で、公開の住所にDNSの記録が…](diagrams/local-C002.png)

図の原本: [Mermaid](diagrams/local-C002.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C003"></a>
### 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている

| 項目 | 内容 |
| --- | --- |
| 区分 | restart |
| 開始時の条件 | 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。 |
| 行う操作・発生する事象 | 本物の住所へ配備の命令を実行し、PCアプリを起動し直す。 |
| 観測する結果 | 初めての配備として秘密の値が入り（PC_IDとPC_KEY_SHA256）、PCアプリは新しい取り次ぎ役につながってrelayへ移す。 |
| 対象機能 | [ドメインと住所を用意して取り次ぎ役を配備する](features.md#F002) — 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。 |
| 関連する未決 | なし |

#### 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている"]
  n1["開始時の条件: 資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている。"]
  n2["行う操作・発生する事象: 本物の住所へ配備の命令を実行し、PCアプリを起動し直す。"]
  n3["観測する結果: 初めての配備として秘密の値が入り（PC_IDとPC_KEY_SHA256）、PCアプリは新しい取り次ぎ役につながってrelayへ移す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![資格情報の保管に、手元の試しの取り次ぎ役の接続先が残っている](diagrams/local-C003.png)

図の原本: [Mermaid](diagrams/local-C003.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C004"></a>
### リポジトリに表github_settingsの設定がある

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | リポジトリに表github_settingsの設定がある。 |
| 行う操作・発生する事象 | developへpushし、別にdevelopへのプルリクエストを作る。 |
| 観測する結果 | 検査の仕事だけが動き、配備の仕事は動かない。 |
| 対象機能 | [CIで検査し、mainへのmergeで配備する](features.md#F003) — 人の手順を減らし、検査の通ったコードだけを配備する。 |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |

#### リポジトリに表github_settingsの設定がある

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["リポジトリに表github_settingsの設定がある"]
  n1["開始時の条件: リポジトリに表github_settingsの設定がある。"]
  n2["行う操作・発生する事象: developへpushし、別にdevelopへのプルリクエストを作る。"]
  n3["観測する結果: 検査の仕事だけが動き、配備の仕事は動かない。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![リポジトリに表github_settingsの設定がある](diagrams/local-C004.png)

図の原本: [Mermaid](diagrams/local-C004.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C005"></a>
### mainへ入れるコミットの試験が1つ失敗する

| 項目 | 内容 |
| --- | --- |
| 区分 | error |
| 開始時の条件 | mainへ入れるコミットの試験が1つ失敗する。 |
| 行う操作・発生する事象 | mainへmergeする。 |
| 観測する結果 | 検査の仕事が失敗し、配備の仕事は動かず、Cloudflareの版は変わらない。 |
| 対象機能 | [CIで検査し、mainへのmergeで配備する](features.md#F003) — 人の手順を減らし、検査の通ったコードだけを配備する。 |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |

#### mainへ入れるコミットの試験が1つ失敗する

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["mainへ入れるコミットの試験が1つ失敗する"]
  n1["開始時の条件: mainへ入れるコミットの試験が1つ失敗する。"]
  n2["行う操作・発生する事象: mainへmergeする。"]
  n3["観測する結果: 検査の仕事が失敗し、配備の仕事は動かず、Cloudflareの版は変わらない。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![mainへ入れるコミットの試験が1つ失敗する](diagrams/local-C005.png)

図の原本: [Mermaid](diagrams/local-C005.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C006"></a>
### mainへの配備の仕事が動いている

| 項目 | 内容 |
| --- | --- |
| 区分 | race |
| 開始時の条件 | mainへの配備の仕事が動いている。 |
| 行う操作・発生する事象 | mainへもう1つmergeする。 |
| 観測する結果 | 前の実行は取り消されず最後まで動き、次の実行はその後に動く。 |
| 対象機能 | [CIで検査し、mainへのmergeで配備する](features.md#F003) — 人の手順を減らし、検査の通ったコードだけを配備する。 |
| 関連する未決 | [CIのワークフローは、リポジトリがまだ無いため一度も動かしていな…](evidence.md#U001) — 【試作】CIのワークフローは、リポジトリがまだ無いため一度も動かしていない。macOSの検査の仕事（Wailsの道具、golangci-lint、Goの部品）と、wrangler-actionの配備が通るか。 / 確認条件「リポジトリに表github_settingsの設定がある」〜確認条件「mainへの配備の仕事が動いている」が通り、必要な権限が決まる。 / 検証: リポジトリを作り、developとmainで動かす。CloudflareのAPIトークンはWorkersの編集の権限だけで作る。 リポジトリは、作る順番の最初のまとまりができてから作る（判断「基盤のフォルダ（foundation）のリポジトリは…」）。 |

#### mainへの配備の仕事が動いている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["mainへの配備の仕事が動いている"]
  n1["開始時の条件: mainへの配備の仕事が動いている。"]
  n2["行う操作・発生する事象: mainへもう1つmergeする。"]
  n3["観測する結果: 前の実行は取り消されず最後まで動き、次の実行はその後に動く。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![mainへの配備の仕事が動いている](diagrams/local-C006.png)

図の原本: [Mermaid](diagrams/local-C006.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C007"></a>
### FCM_SERVICE_ACCOUNTを入れてある

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | FCM_SERVICE_ACCOUNTを入れてある。 |
| 行う操作・発生する事象 | 形だけのトークンへ知らせを送る。 |
| 観測する結果 | FCMは400を返し、知らせはfailed（status 400）になる。OAuthが通ったことが分かる。 |
| 対象機能 | [Firebaseを用意してFCMの鍵を入れる](features.md#F004) — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。 |
| 関連する未決 | なし |

#### FCM_SERVICE_ACCOUNTを入れてある

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["FCM_SERVICE_ACCOUNTを入れてある"]
  n1["開始時の条件: FCM_SERVICE_ACCOUNTを入れてある。"]
  n2["行う操作・発生する事象: 形だけのトークンへ知らせを送る。"]
  n3["観測する結果: FCMは400を返し、知らせはfailed（status 400）になる。OAuthが通ったことが分かる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![FCM_SERVICE_ACCOUNTを入れてある](diagrams/local-C007.png)

図の原本: [Mermaid](diagrams/local-C007.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C008"></a>
### FCM_SERVICE_ACCOUNTが無いか壊れている

| 項目 | 内容 |
| --- | --- |
| 区分 | error |
| 開始時の条件 | FCM_SERVICE_ACCOUNTが無いか壊れている。 |
| 行う操作・発生する事象 | 知らせを送る。 |
| 観測する結果 | 知らせはstatus 0のfailedになり記録されず、PCは次につながったときに送り直す。 |
| 対象機能 | [Firebaseを用意してFCMの鍵を入れる](features.md#F004) — 取り次ぎ役がスマホアプリへ知らせを送れるようにする。 |
| 関連する未決 | なし |

#### FCM_SERVICE_ACCOUNTが無いか壊れている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["FCM_SERVICE_ACCOUNTが無いか壊れている"]
  n1["開始時の条件: FCM_SERVICE_ACCOUNTが無いか壊れている。"]
  n2["行う操作・発生する事象: 知らせを送る。"]
  n3["観測する結果: 知らせはstatus 0のfailedになり記録されず、PCは次につながったときに送り直す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![FCM_SERVICE_ACCOUNTが無いか壊れている](diagrams/local-C008.png)

図の原本: [Mermaid](diagrams/local-C008.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C009"></a>
### スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めてある。 |
| 行う操作・発生する事象 | PCから知らせを送る。 |
| 観測する結果 | 端末の通知の一覧に「作成が終わりました」と依頼の題が出る。 |
| 対象機能 | [スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |
| 関連する未決 | [スマホが長く眠っているときに、FCMの優先度の高い知らせがすぐ届…](evidence.md#U002) — 【試作】スマホが長く眠っている（Doze）ときに、FCMの優先度の高い知らせがすぐ届くか。 / 届くまでの時間が分かり、遅いなら設定の案内を決める。 / 検証: スマホを充電から外して画面を消し、しばらく置いてからPCから知らせを送る。 |

#### スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…"]
  n1["開始時の条件: スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めてある。"]
  n2["行う操作・発生する事象: PCから知らせを送る。"]
  n3["観測する結果: 端末の通知の一覧に「作成が終わりました」と依頼の題が出る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![スマホアプリを入れてつなぎ、アプリをホームに戻すか、処理を止めて…](diagrams/local-C009.png)

図の原本: [Mermaid](diagrams/local-C009.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C010"></a>
### スマホアプリでつないである

| 項目 | 内容 |
| --- | --- |
| 区分 | restart |
| 開始時の条件 | スマホアプリでつないである。 |
| 行う操作・発生する事象 | 同じMacで作った新しい版のAPKをtask install:androidで上書きして開く。 |
| 観測する結果 | スマホの鍵が残り、つなぎ直さずにPCに確かめられる。 |
| 対象機能 | [スマホアプリを作って入れる](features.md#F005) — 学習者のAndroidに、知らせを受けるスマホアプリを入れる。 |
| 関連する未決 | [Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵…](evidence.md#U003) — 【試作】Androidのアプリで、端末の暗号化した保管に置いたスマホの鍵が、日を空けても、同じ署名のAPKを上書きしても残るか。 / 鍵の置き場が確定し、消えたときにつなぎ直す手順が決まる。 / 検証: 数日後に開く。新しい版を上書きで入れて開く。 2026-11-16に、同じ署名の新しい版を上書きで入れても鍵が残ることを確かめた。数日後に開く確認だけが残る。 |

#### スマホアプリでつないである

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["スマホアプリでつないである"]
  n1["開始時の条件: スマホアプリでつないである。"]
  n2["行う操作・発生する事象: 同じMacで作った新しい版のAPKをtask install:androidで上書きして開く。"]
  n3["観測する結果: スマホの鍵が残り、つなぎ直さずにPCに確かめられる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![スマホアプリでつないである](diagrams/local-C010.png)

図の原本: [Mermaid](diagrams/local-C010.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C011"></a>
### FCMの鍵が1つ入っている

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | FCMの鍵が1つ入っている。 |
| 行う操作・発生する事象 | 「秘密の値を作り直す」の順で新しい鍵を入れ、試しの知らせを送ってから古い鍵を消す。 |
| 観測する結果 | 知らせは途切れずに届き、gcloudの一覧に利用者の鍵が1つだけ残る。 |
| 対象機能 | [秘密の値を作り直す](features.md#F006) — 鍵が漏れたときや端末を替えたときに、古い鍵を使えなくする。 |
| 関連する未決 | なし |

#### FCMの鍵が1つ入っている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["FCMの鍵が1つ入っている"]
  n1["開始時の条件: FCMの鍵が1つ入っている。"]
  n2["行う操作・発生する事象: 「秘密の値を作り直す」の順で新しい鍵を入れ、試しの知らせを送ってから古い鍵を消す。"]
  n3["観測する結果: 知らせは途切れずに届き、gcloudの一覧に利用者の鍵が1つだけ残る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![FCMの鍵が1つ入っている](diagrams/local-C011.png)

図の原本: [Mermaid](diagrams/local-C011.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C012"></a>
### PCアプリが取り次ぎ役につながっている

| 項目 | 内容 |
| --- | --- |
| 区分 | race |
| 開始時の条件 | PCアプリが取り次ぎ役につながっている。 |
| 行う操作・発生する事象 | 同じPCの鍵で試験の接続を開く。 |
| 観測する結果 | 取り次ぎ役はPCアプリの接続を1012で閉じ、試験の接続が使われる。PCアプリはつなぎ直そうとする。 |
| 対象機能 | [ドメインと住所を用意して取り次ぎ役を配備する](features.md#F002) — 学習者のアカウントに、取り次ぎ役と公開ページを初めて置き、PCをつなぐ。 |
| 関連する未決 | なし |

#### PCアプリが取り次ぎ役につながっている

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリが取り次ぎ役につながっている"]
  n1["開始時の条件: PCアプリが取り次ぎ役につながっている。"]
  n2["行う操作・発生する事象: 同じPCの鍵で試験の接続を開く。"]
  n3["観測する結果: 取り次ぎ役はPCアプリの接続を1012で閉じ、試験の接続が使われる。PCアプリはつなぎ直そうとする。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![PCアプリが取り次ぎ役につながっている](diagrams/local-C012.png)

図の原本: [Mermaid](diagrams/local-C012.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C013"></a>
### 専用の鍵とキーチェーンのパスワードがある

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | 専用の鍵とキーチェーンのパスワードがある。 |
| 行う操作・発生する事象 | build:androidを実行する。 |
| 観測する結果 | apksigner verify --print-certsの証明書のSHA-256が、keytool -listで見た専用の鍵の値と同じで、開発用の鍵の値と違う。 |
| 対象機能 | [スマホアプリを専用の鍵で署名する](features.md#F007) — APKを作るMacや開発の道具が変わっても同じ署名で上書きでき、スマホの鍵が消えないようにする。 |
| 関連する未決 | なし |

#### 専用の鍵とキーチェーンのパスワードがある

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["専用の鍵とキーチェーンのパスワードがある"]
  n1["開始時の条件: 専用の鍵とキーチェーンのパスワードがある。"]
  n2["行う操作・発生する事象: build:androidを実行する。"]
  n3["観測する結果: apksigner verify --print-certsの証明書のSHA-256が、keytool -listで見た専用の鍵の値と同じで、開発用の鍵の値と違う。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![専用の鍵とキーチェーンのパスワードがある](diagrams/local-C013.png)

図の原本: [Mermaid](diagrams/local-C013.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C014"></a>
### 専用の鍵のファイルが無い

| 項目 | 内容 |
| --- | --- |
| 区分 | error |
| 開始時の条件 | 専用の鍵のファイルが無い。 |
| 行う操作・発生する事象 | build:androidを実行する。 |
| 観測する結果 | 命令は理由を示して止まり、APKを作らない（開発用の鍵で作らない）。 |
| 対象機能 | [スマホアプリを専用の鍵で署名する](features.md#F007) — APKを作るMacや開発の道具が変わっても同じ署名で上書きでき、スマホの鍵が消えないようにする。 |
| 関連する未決 | なし |

#### 専用の鍵のファイルが無い

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["専用の鍵のファイルが無い"]
  n1["開始時の条件: 専用の鍵のファイルが無い。"]
  n2["行う操作・発生する事象: build:androidを実行する。"]
  n3["観測する結果: 命令は理由を示して止まり、APKを作らない（開発用の鍵で作らない）。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![専用の鍵のファイルが無い](diagrams/local-C014.png)

図の原本: [Mermaid](diagrams/local-C014.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<a id="C017"></a>
### 部品の版を上げた

| 項目 | 内容 |
| --- | --- |
| 区分 | normal |
| 開始時の条件 | 部品の版を上げた。 |
| 行う操作・発生する事象 | task checkを実行し、APKを上書きで入れて試しの知らせを送る。 |
| 観測する結果 | 検査が全て通り、スマホの通知の一覧に試しの知らせが出る。 |
| 対象機能 | [部品の版を月に1度上げる](features.md#F009) — 部品の版を古いまま置かず、上げた後も検査と知らせが通る状態を保つ。 |
| 関連する未決 | なし |

#### 部品の版を上げた

矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["部品の版を上げた"]
  n1["開始時の条件: 部品の版を上げた。"]
  n2["行う操作・発生する事象: task checkを実行し、APKを上書きで入れて試しの知らせを送る。"]
  n3["観測する結果: 検査が全て通り、スマホの通知の一覧に試しの知らせが出る。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
```

</details>

![部品の版を上げた](diagrams/local-C017.png)

図の原本: [Mermaid](diagrams/local-C017.mmd) — 矢印は確認の順序または停止後の回復判断を示す。省略した全文は同じ項目の表にある。
