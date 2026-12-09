<!-- generated-by: write-detailed-design-document; body-sha256: d2aa94e456bef1275023da65ea3d22f1348fc8f08482955cf42ddc2855ed7d4d -->
# 物理データ

## この文書の略語

- **FCM**: Firebase Cloud Messaging。Googleが、Google Play開発者サービスを通してAndroidのアプリに知らせを届ける仕組み。
- **CI**: GitHub Actionsで、pushとプルリクエストのたびに検査し、mainへのmergeで配備する仕組み。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **API**: ほかのプログラムから使うための窓口。

[入口に戻る](README.md)

状態を何に保存し、どの制約と更新単位で整合性を保つかを定義する。

## 表

<a id="T001"></a>
### github_settings

| 項目 | 内容 |
| --- | --- |
| 目的 | CIの配備に要る、リポジトリの秘密の値と変数である。値はリポジトリのファイルに置かない。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つのリポジトリの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | GitHubの画面で1つずつ差し替える。 |
| 削除の単位と順序 | 使わなくなったトークンはCloudflareで消し、ここからも消す。 |
| 移行手順 | 非該当。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CLOUDFLARE_API_TOKEN | TEXT | false | なし | 秘密の値。Workersの編集の権限だけのAPIトークン。environmentではなくリポジトリの秘密の値に置く（人が決めた（2026-12-09、PR #250 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| CLOUDFLARE_ACCOUNT_ID | TEXT | false | なし | 秘密の値。CloudflareのアカウントのID。environmentではなくリポジトリの秘密の値に置く（人が決めた（2026-12-09、PR #250 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| LT_PUBLIC_HOST | TEXT | false | なし | 変数。公開の住所（公開ページ・PC・スマホアプリの窓口）。PCの配備の命令で使った住所と同じ値（小文字の住所だけ）にし、住所を変えたら変数も変える（人が決めた（2026-12-09、PR #250 の質問で答えた））。 | 参照先なし。 | 非該当 | — |

#### github_settings

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  github_settings {
    TEXT CLOUDFLARE_API_TOKEN "CLOUDFLARE_API_TOKEN: TEXT"
    TEXT CLOUDFLARE_ACCOUNT_ID "CLOUDFLARE_ACCOUNT_ID: TEXT"
    TEXT LT_PUBLIC_HOST "LT_PUBLIC_HOST: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T002"></a>
### firebase_and_mobile_build

| 項目 | 内容 |
| --- | --- |
| 目的 | 知らせとスマホアプリの作成に要る、Firebaseと作成の設定である。 |
| 主キーの列構成 | なし |
| 一意キーの列構成 | なし |
| キーの理由 | 1つの設定のまとまりで行を持たないため、キーは無い。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 行を持たないため索引は要らない。 |
| 更新の単位 | 「Firebaseを用意してFCMの鍵を入れる」と「秘密の値を作り直す」の手順で変える。署名の鍵とパスワードは「スマホアプリを専用の鍵で署名する」の手順で一度だけ作る。 |
| 削除の単位と順序 | プロジェクトをやめるときは、Firebaseのプロジェクトと秘密の値を消す。 |
| 移行手順 | 非該当。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| project_id | TEXT | false | なし | Firebaseのプロジェクト。 | 参照先なし。 | 非該当 | — |
| android_package | TEXT | false | なし | applicationId。基盤ではtokyo.yukihi.learningtree。Firebaseに登録したものと同じにする。 | 参照先なし。 | 非該当 | — |
| google_services_json | TEXT | false | なし | mobile/build/android/app/google-services.json。秘密ではないが、プロジェクトの識別を含む。 | 参照先なし。 | 非該当 | — |
| min_sdk | INTEGER | false | 24 | FCMの条件のAndroid 7.0以上。 | 参照先なし。 | 非該当 | — |
| fcm_service_account | TEXT | false | なし | fcm-sender@プロジェクト.iam.gserviceaccount.com。鍵はWorkerの秘密の値FCM_SERVICE_ACCOUNTにだけ置く。 | 参照先なし。 | 非該当 | — |
| android_keystore_file | TEXT | false | ~/.android/learning-tree-release.jks | 専用の署名の鍵（PKCS12、RSA 4096ビット、有効期限10000日）。鍵の別名はlearning-tree（人が決めた（2026-12-09、PR #245 の質問で答えた））。リポジトリに入れず、.gitignoreで*.jks・*.keystore・*.p12を外す（.gitignoreの書き方は人が決めた（2026-12-09、PR #245 の質問で答えた））。 | 参照先なし。 | 非該当 | — |
| android_keystore_password | TEXT | false | なし | 署名の鍵のパスワード。macOSのキーチェーンの項目learning-tree-android-keystoreにだけ置く。PKCS12なので鍵のパスワードも同じ値にする（人が決めた（2026-12-09、PR #245 の質問で答えた））。項目のアカウントはlearning-tree（人が決めた（2026-12-09、PR #245 の質問で答えた））。 | 参照先なし。 | 非該当 | — |

#### firebase_and_mobile_build

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  firebase_and_mobile_build {
    TEXT project_id "project_id: TEXT"
    TEXT android_package "android_package: TEXT"
    TEXT google_services_json "google_services_json: TEXT"
    INTEGER min_sdk "min_sdk: INTEGER"
    TEXT fcm_service_account "fcm_service_account: TEXT"
    TEXT android_keystore_file "android_keystore_file: TEXT"
    TEXT android_keystore_password "android_keystore_password: TEXT"
  }
```

</details>


表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。
