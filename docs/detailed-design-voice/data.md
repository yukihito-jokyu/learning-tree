<!-- generated-by: write-detailed-design-document; body-sha256: e2038df686b1e7b428cd853b0ac488b92f74c5470fba6e1d66acc71321a94fbb -->
# 物理データ

## この文書の略語

- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **WAV**: 音声のファイルの形式。

[入口に戻る](README.md)

状態を何に保存し、どの制約と更新単位で整合性を保つかを定義する。

## 表

<a id="T001"></a>
### voice_registrations

| 項目 | 内容 |
| --- | --- |
| 目的 | 声の登録と、その同意の記録を持つ。録音と声の本体はlocal-ttsのデータのフォルダにあり、ここには置かない。 |
| 主キーの列構成 | id |
| 一意キーの列構成 | name |
| キーの理由 | idで1件を識別する。nameはlocal-ttsの声の名前と1対1にするため重複を許さない。 |
| 制約 | stateのCHECK（registering・registered・failed）。<br>registeringの行は表の中で1件までとし、行を作る書込みのトランザクションの中で数えて確かめる。 |
| 索引 | なし |
| 索引の採用理由 | 件数が少ないため索引は要らない。 |
| 更新の単位 | 1行ずつ更新する。行の作成は検査とともに1つの書込みのトランザクション（BEGIN IMMEDIATE）で行う。 |
| 削除の単位と順序 | 同じ名前で登録し直すときだけ、その名前のfailedの行か、声がlocal-ttsに無くなったregisteredの行を、新しい行を作るのと同じトランザクションで消す。ほかは削除しない（local-ttsの声がある間は同意の記録として残す）。 |
| 移行手順 | 本体のアプリの記録の版の並びに入れ、本体と同じ規則（1つのトランザクションで順に）で作る。版の番号は本体の並びで続け、声の側で別の番号を持たない。 |

#### 物理列

| 名前 | 型 | NULL可否 | 既定値 | 制約 | 参照先 | 状態定義 | キーへの所属 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| id | TEXT | false | 中核が作る | UUID版4の36文字の文字列。 | 参照先なし。 | 非該当 | PK 1 |
| name | TEXT | false | なし | 英数字・-・_の1〜40文字。local-ttsの声の名前。 | 参照先なし。 | 非該当 | U1 1 |
| engine | TEXT | false | なし | voxcpm2かomnivoice。確認の文を作ったエンジン。 | 参照先なし。 | 非該当 | — |
| recording_seconds | REAL | false | なし | 5以上30以下。WAVにした録音の長さ。 | 参照先なし。 | 非該当 | — |
| transcript | TEXT | false | なし | 1〜500文字。 | 参照先なし。 | 非該当 | — |
| consent_text | TEXT | false | なし | 学習者が確かめた同意の文そのもの。 | 参照先なし。 | 非該当 | — |
| consented_at | INTEGER | false | なし | UTCミリ秒の整数。中核の時計で取る。 | 参照先なし。 | 非該当 | — |
| state | TEXT | false | 'registering' | registering・registered・failedのどれか。 | 参照先なし。 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない | — |
| error | TEXT | false | '' | failedのときの理由。2000文字まで。 | 参照先なし。 | 非該当 | — |
| created_at | INTEGER | false | なし | UTCミリ秒の整数。 | 参照先なし。 | 非該当 | — |
| updated_at | INTEGER | false | なし | UTCミリ秒の整数。 | 参照先なし。 | 非該当 | — |

#### voice_registrations

表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
erDiagram
  voice_registrations {
    TEXT id "id: TEXT"
    TEXT name "name: TEXT"
    TEXT engine "engine: TEXT"
    REAL recording_seconds "recording_seconds: REAL"
    TEXT transcript "transcript: TEXT"
    TEXT consent_text "consent_text: TEXT"
    INTEGER consented_at "consented_at: INTEGER"
    TEXT state "state: TEXT"
    TEXT error "error: TEXT"
    INTEGER created_at "created_at: INTEGER"
    INTEGER updated_at "updated_at: INTEGER"
  }
```

</details>

![voice_registrations](diagrams/local-T001.png)

図の原本: [Mermaid](diagrams/local-T001.mmd) — 表の物理列を示す。列名・型の全文、キー構成、参照先、更新・削除単位は直下の表を正本とする。
