# relay（取り次ぎ役）

直下の [AGENTS.md](../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

## 構造

```
relay/
  wrangler.jsonc              Worker の設定。静的ファイルは web/public/dist を配る
  worker-configuration.d.ts   wrangler types が作る（手で直さない）
  src/
    index.ts                  入口。経路（/api/・/pc/・/pub/）を振り分けるだけ
    api.ts・pc.ts・pub.ts      経路ごとの処理
    hub.ts                    Durable Object（PcRelay。pc_id ごとに1つ）
```

## ルール

- 外から来た値は、検査してから使う
- Durable Object の保存（storage）を触るのは `hub.ts` の中だけにする
- 秘密の値は `env` から読み、コードに書かない
- `wrangler.jsonc` を直したら `pnpm --filter @learning-tree/relay types` で型を作り直す
- 住所（routes）は `wrangler.jsonc` に書かない。配備のときに入れる
- 配備の命令（初めての配備と鍵の作り直し）は、このフォルダに置く。普段の配備は main への merge で CI が行う
- テストは Vitest と `@cloudflare/vitest-plugin` で、Workers の中で動かす。`@cloudflare/vitest-pool-workers` は名前が変わって更新されないので使わない

## コマンド

| 目的         | コマンド（`relay/` で） |
| ------------ | ----------------------- |
| 手元で動かす | `pnpm dev`              |
| 型を作り直す | `pnpm types`            |
| 型の検査     | `pnpm typecheck`        |
