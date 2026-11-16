<!-- generated-by: write-detailed-design-document; body-sha256: d8e279c0e2b5994bccbe401a636953578cc0c9893ce8bf311b865c15b860ac91 -->
# 物理データ

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **UTC**: 協定世界時。日時の基準。
- **IP**: 通信の相手を示す番号（IPアドレス）。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

状態を何に保存し、どの制約と更新単位で整合性を保つかを定義する。

## 表

<a id="T007"></a>
### publications

| 項目 | 内容 |
| --- | --- |
| 目的 | プロジェクトごとの公開の設定と状態を持つ。 |
| 主キーの列構成 | project_id |
| 一意キーの列構成 | slug |
| キーの理由 | プロジェクトごとに1行を持つ。slugは公開ページの住所に使うため重複を許さない。 |
| 制約 | CHECK(viewer='link' OR passphrase_hash IS NOT NULL)。 |
| 索引 | なし |
| 索引の採用理由 | 主キーと一意キーで読むため追加の索引は要らない。 |
| 更新の単位 | 状態とrun_idは公開の処理の段階ごとに1つのトランザクションで更新する。 |
| 削除の単位と順序 | プロジェクトとともに消える。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| project_id | TEXT | false | なし | プロジェクト。 | projects.id ON DELETE CASCADE | 非該当 | PK 1 |
| state | TEXT | false | 'unpublished' | CHECK(state IN ('unpublished','preparing','published','updating','stopping'))。 | 参照先なし。 | [プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている | — |
| scope | TEXT | false | 'all' | CHECK(scope IN ('all','selected'))。 | 参照先なし。 | 非該当 | — |
| viewer | TEXT | false | 'link' | CHECK(viewer IN ('link','passphrase'))。 | 参照先なし。 | 非該当 | — |
| passphrase_salt | BLOB | true | NULL | viewer=passphraseでは16バイト。 | 参照先なし。 | 非該当 | — |
| passphrase_iterations | INTEGER | true | NULL | 1,000〜100,000（判断「合言葉はPCアプリが自動で作る」。Workersが受ける上限が100,000回）。 | 参照先なし。 | 非該当 | — |
| passphrase_hash | BLOB | true | NULL | 32バイト。 | 参照先なし。 | 非該当 | — |
| slug | TEXT | false | 中核が作る | 英小文字と数字の12文字の乱数。 | 参照先なし。 | 非該当 | U1 1 |
| run_id | TEXT | true | NULL | 進んでいる公開の処理。 | 参照先なし。 | 非該当 | — |
| map_revision | INTEGER | false | 0 | 置いた公開の情報の版。 | 参照先なし。 | 非該当 | — |
| last_reflected_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| revision | INTEGER | false | 0 | 0以上。更新ごとに1増やし、条件付き更新で比べる。 | 参照先なし。 | 非該当 | — |

#### publications

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  publications {
    TEXT project_id "project_id: TEXT"
    TEXT state "state: TEXT"
    TEXT scope "scope: TEXT"
    TEXT viewer "viewer: TEXT"
    BLOB passphrase_salt "passphrase_salt: BLOB"
    INTEGER passphrase_iterations "passphrase_iterations: INTEGER"
    BLOB passphrase_hash "passphrase_hash: BLOB"
    TEXT slug "slug: TEXT"
    TEXT run_id "run_id: TEXT"
    INTEGER map_revision "map_revision: INTEGER"
    INTEGER last_reflected_at "last_reflected_at: INTEGER"
    INTEGER revision "revision: INTEGER"
  }
```

</details>

![publications](diagrams/local-T007.png)

図の原本: [Mermaid](diagrams/local-T007.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T008"></a>
### publication_roots

| 項目 | 内容 |
| --- | --- |
| 目的 | 範囲が選んだ元の動画のときの元の動画の一覧を持つ。 |
| 主キーの列構成 | project_id<br>video_id |
| 一意キーの列構成 | なし |
| キーの理由 | 同じ元の動画を2回選ばない。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読む。 |
| 更新の単位 | 「公開する・反映する」で全て置き換える。 |
| 削除の単位と順序 | 公開の設定とともに消える。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| project_id | TEXT | false | なし | プロジェクト。 | publications.project_id ON DELETE CASCADE | 非該当 | PK 1 |
| video_id | TEXT | false | なし | 元の動画。 | videos.id ON DELETE CASCADE | 非該当 | PK 2 |

#### publication_roots

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  publication_roots {
    TEXT project_id "project_id: TEXT"
    TEXT video_id "video_id: TEXT"
  }
```

</details>

![publication_roots](diagrams/local-T008.png)

図の原本: [Mermaid](diagrams/local-T008.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T009"></a>
### published_videos

| 項目 | 内容 |
| --- | --- |
| 目的 | 最後に反映した動画の一覧を持つ。 |
| 主キーの列構成 | project_id<br>video_id |
| 一意キーの列構成 | なし |
| キーの理由 | プロジェクトごとに動画1本1行とする。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読む。 |
| 更新の単位 | 公開の情報を置けたときに、1つのトランザクションでプロジェクトの全行を置き換える。 |
| 削除の単位と順序 | 公開をやめ終えたら消す。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| project_id | TEXT | false | なし | プロジェクト。 | publications.project_id ON DELETE CASCADE | 非該当 | PK 1 |
| video_id | TEXT | false | なし | 載せた動画。行が消えても一覧は残す。 | 参照先なし。 | 非該当 | PK 2 |
| youtube_video_id | TEXT | false | なし | 載せたYouTubeの動画。 | 参照先なし。 | 非該当 | — |
| title_at_reflect | TEXT | false | なし | 反映したときの題。 | 参照先なし。 | 非該当 | — |
| content_revision_at_reflect | INTEGER | false | なし | 反映したときの内容の版。 | 参照先なし。 | 非該当 | — |
| reflected_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### published_videos

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  published_videos {
    TEXT project_id "project_id: TEXT"
    TEXT video_id "video_id: TEXT"
    TEXT youtube_video_id "youtube_video_id: TEXT"
    TEXT title_at_reflect "title_at_reflect: TEXT"
    INTEGER content_revision_at_reflect "content_revision_at_reflect: INTEGER"
    INTEGER reflected_at "reflected_at: INTEGER"
  }
```

</details>

![published_videos](diagrams/local-T009.png)

図の原本: [Mermaid](diagrams/local-T009.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T010"></a>
### youtube_uploads

| 項目 | 内容 |
| --- | --- |
| 目的 | YouTubeに上げた動画を持つ。動画の行が消えても残す。 |
| 主キーの列構成 | youtube_video_id |
| 一意キーの列構成 | なし |
| キーの理由 | YouTubeのIDで1行を識別する。currentが1の行が動画ごとに1つだけであることは、中核が同じトランザクションで前の行を0にして守る。 |
| 制約 | なし |
| 索引 | idx_youtube_video(video_id, current) |
| 索引の採用理由 | 動画の再生の切り替えと上げ直しの判定に使う。 |
| 更新の単位 | currentの切り替えは1つのトランザクションで行う。 |
| 削除の単位と順序 | 削除しない（YouTubeの動画を消さない決定に合わせる）。 |
| 移行手順 | アプリの記録の版（PRAGMA user_version）を1から始め、起動時に1つのトランザクションで順に移行する。移行に失敗したらロールバックし、画面に理由を示して処理役と受付を始めない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| youtube_video_id | TEXT | false | なし | YouTubeが返したID。 | 参照先なし。 | 非該当 | PK 1 |
| video_id | TEXT | false | なし | 上げた動画のID。外部参照にせず、掃除の後も残す。 | 参照先なし。 | 非該当 | — |
| project_id | TEXT | false | なし | 上げた時のプロジェクトのID。外部参照にしない。 | 参照先なし。 | 非該当 | — |
| content_revision | INTEGER | false | なし | 上げた内容の版。 | 参照先なし。 | 非該当 | — |
| privacy | TEXT | false | 'unlisted' | CHECK(privacy IN ('unlisted','private'))。 | 参照先なし。 | [YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない | — |
| current | INTEGER | false | 1 | 0か1。動画ごとに最新の1行だけが1。 | 参照先なし。 | 非該当 | — |
| uploaded_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| privacy_changed_at | INTEGER | true | NULL | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |

#### youtube_uploads

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  youtube_uploads {
    TEXT youtube_video_id "youtube_video_id: TEXT"
    TEXT video_id "video_id: TEXT"
    TEXT project_id "project_id: TEXT"
    INTEGER content_revision "content_revision: INTEGER"
    TEXT privacy "privacy: TEXT"
    INTEGER current "current: INTEGER"
    INTEGER uploaded_at "uploaded_at: INTEGER"
    INTEGER privacy_changed_at "privacy_changed_at: INTEGER"
  }
```

</details>

![youtube_uploads](diagrams/local-T010.png)

図の原本: [Mermaid](diagrams/local-T010.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T019"></a>
### relay_public_maps

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役が持つ公開の情報である。 |
| 主キーの列構成 | slug |
| 一意キーの列構成 | なし |
| キーの理由 | slugで1件を識別する。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | slugで読むため追加の索引は要らない。 |
| 更新の単位 | 「公開の情報を置く・消す」で1行を置き換える。revisionが小さければ置き換えない。 |
| 削除の単位と順序 | 公開をやめると消す。 |
| 移行手順 | 取り次ぎ役の保管はDurable ObjectsのSQLiteとする（本体の判断「取り次ぎ役と公開ページは学習者のCloudflareのアカウント…」）。wranglerの設定のnew_sqlite_classesで作り、表はDurable Objectの初回の起動で作る。作れなければ要求を断る。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| slug | TEXT | false | なし | 12文字。 | 参照先なし。 | 非該当 | PK 1 |
| pc_id | TEXT | false | なし | 置いたPC。 | 参照先なし。 | 非該当 | — |
| revision | INTEGER | false | なし | 「公開の情報を置く・消す」のrevision。 | 参照先なし。 | 非該当 | — |
| viewer | TEXT | false | なし | linkかpassphrase。 | 参照先なし。 | 非該当 | — |
| passphrase_json | TEXT | true | NULL | salt・iterations・hash。 | 参照先なし。 | 非該当 | — |
| map_json | TEXT | false | なし | 「公開の情報を置く・消す」のmap。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒。 | 参照先なし。 | 非該当 | — |

#### relay_public_maps

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_public_maps {
    TEXT slug "slug: TEXT"
    TEXT pc_id "pc_id: TEXT"
    INTEGER revision "revision: INTEGER"
    TEXT viewer "viewer: TEXT"
    TEXT passphrase_json "passphrase_json: TEXT"
    TEXT map_json "map_json: TEXT"
    INTEGER updated_at "updated_at: INTEGER"
  }
```

</details>

![relay_public_maps](diagrams/local-T019.png)

図の原本: [Mermaid](diagrams/local-T019.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T020"></a>
### relay_public_images

| 項目 | 内容 |
| --- | --- |
| 目的 | 取り次ぎ役が持つ公開ページの画像（始まりと切り出し点の画面）である。Durable ObjectsのSQLiteに1枚204800バイト以下で置く（無料の枠はアカウント全体5GB、1行8MBまで）。 |
| 主キーの列構成 | slug<br>image_hash |
| 一意キーの列構成 | なし |
| キーの理由 | 同じ公開ページの同じ中身の画像は1行にする。ハッシュは推測できないため、マップを受け取った人だけが住所を知る。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読むため追加の索引は要らない。 |
| 更新の単位 | 「公開の情報を置く・消す」のPUT_IMAGEで1行を加える。同じ主キーなら何もしない。 |
| 削除の単位と順序 | 「公開の情報を置く・消す」のPUTの後に、新しいmapが指さない同じslugの行を消す。公開をやめるとslugの行を全て消す。 |
| 移行手順 | 表relay_public_mapsと同じくDurable Objectの初回の起動で作る。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| slug | TEXT | false | なし | relay_public_mapsのslug。 | relay_public_maps.slug。 | 非該当 | PK 1 |
| image_hash | TEXT | false | なし | 画像の本体のSHA-256の16進数64文字。 | 参照先なし。 | 非該当 | PK 2 |
| content_type | TEXT | false | なし | CHECK(content_type = 'image/jpeg')。 | 参照先なし。 | 非該当 | — |
| bytes | BLOB | false | なし | 1〜204800バイト。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒。 | 参照先なし。 | 非該当 | — |

#### relay_public_images

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_public_images {
    TEXT slug "slug: TEXT"
    TEXT image_hash "image_hash: TEXT"
    TEXT content_type "content_type: TEXT"
    BLOB bytes "bytes: BLOB"
    INTEGER created_at "created_at: INTEGER"
  }
```

</details>

![relay_public_images](diagrams/local-T020.png)

図の原本: [Mermaid](diagrams/local-T020.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<a id="T021"></a>
### relay_passphrase_attempts

| 項目 | 内容 |
| --- | --- |
| 目的 | 公開ページの合言葉の間違いを、プロジェクトと見る人の住所ごとに数える（判断「合言葉はPCアプリが自動で作る」の追加の提案を学習者が採用した）。 |
| 主キーの列構成 | slug<br>client_key |
| 一意キーの列構成 | なし |
| キーの理由 | プロジェクトと見る人の住所の組で1件にする。1人の間違いで他の人を止めないためである。 |
| 制約 | なし |
| 索引 | なし |
| 索引の採用理由 | 主キーで読むため追加の索引は要らない。 |
| 更新の単位 | 「マップの情報を取る」の照合ごとに同じDurable Objectの処理の中で1行を更新する。正しければ行を消す。 |
| 削除の単位と順序 | 正しい合言葉で消す。locked_untilを過ぎた行は次の照合で0から数え直す。公開をやめるとslugの行を全て消す。 |
| 移行手順 | 表relay_public_mapsと同じくDurable Objectの初回の起動で作る。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| slug | TEXT | false | なし | relay_public_mapsのslug。 | relay_public_maps.slug。 | 非該当 | PK 1 |
| client_key | TEXT | false | なし | CF-Connecting-IPのSHA-256の16進数64文字。住所そのものは保存しない。 | 参照先なし。 | 非該当 | PK 2 |
| failed_count | INTEGER | false | 0 | 0〜5。 | 参照先なし。 | 非該当 | — |
| locked_until | INTEGER | true | NULL | UTCミリ秒。取り次ぎ役の時計で、5回目の間違いの時刻+900000。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒。 | 参照先なし。 | 非該当 | — |

#### relay_passphrase_attempts

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  relay_passphrase_attempts {
    TEXT slug "slug: TEXT"
    TEXT client_key "client_key: TEXT"
    INTEGER failed_count "failed_count: INTEGER"
    INTEGER locked_until "locked_until: INTEGER"
    INTEGER updated_at "updated_at: INTEGER"
  }
```

</details>

![relay_passphrase_attempts](diagrams/local-T021.png)

図の原本: [Mermaid](diagrams/local-T021.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。
