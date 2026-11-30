# pc の層と依存

PC アプリ（pc/）の全体の実装の設計書。「層と依存」と「公開の名前」は `flow design gen` が今のコードから作る部分で、手では直さない。

## 今の実態

起動の枠（main.go）と、SQLite を開く infra/database、番号順に SQL を流して表を作る adapter/sqlite（Migrate）だけがある。main.go はまだどちらも import していない（部品を組み立てるコードを書く前）ので、図は矢印のない箱になる。

## 層と依存

<!-- design:gen kind="layers" -->

```mermaid
flowchart LR
  internal_adapter_sqlite["internal/adapter/sqlite"]
  internal_infra_database["internal/infra/database"]
  main_go["main.go"]
```

<!-- design:end sha256=dc52d47e34566a829d69cfed271eee84bb834312908fbb6be1fa31ca86fbbfa3 -->

## 公開の名前

<!-- design:gen kind="api" -->

| 層                      | ファイル    | 公開の名前               |
| ----------------------- | ----------- | ------------------------ |
| internal/adapter/sqlite | migrate.go  | ErrMigrationGap・Migrate |
| internal/infra/database | database.go | ErrInvalidPath・Open     |
| main.go                 | main.go     | （なし）                 |

<!-- design:end sha256=13f595022751cc8b736995b174e73112b5c2c5bd499d5f12dc1b33afb1daafaf -->
