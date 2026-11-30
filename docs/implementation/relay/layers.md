# relay の層と依存

取り次ぎ役（relay/）の全体の実装の設計書。「層と依存」と「公開の名前」は `flow design gen` が src の .ts から作る部分で、手では直さない。

## 今の実態

入口（index.ts）が Durable Object（hub.ts の PcRelay）を出し直し、どの道も 404 を返すだけ。

## 層と依存

<!-- design:gen kind="layers" -->

```mermaid
flowchart LR
  src_hub_ts["src/hub.ts"]
  src_index_ts["src/index.ts"]
  src_index_ts --> src_hub_ts
```

<!-- design:end sha256=e471d727a18d616de6241d9243b15589c9366a3d29945f4264a94b0b93f2ece5 -->

## 公開の名前

<!-- design:gen kind="api" -->

| 層           | ファイル | 公開の名前       |
| ------------ | -------- | ---------------- |
| src/hub.ts   | hub.ts   | PcRelay          |
| src/index.ts | index.ts | PcRelay・default |

<!-- design:end sha256=ff942da5da488c5c4d0f401ffeeb9ffe7f86b410e49b7df3fa08dae83721d07f -->
