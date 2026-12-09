# relay（取り次ぎ役）

直下の [AGENTS.md](../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

## 構造

```
relay/
  wrangler.jsonc              Worker の設定。静的ファイルは web/public/dist を配る
  worker-configuration.d.ts   wrangler types が作る（手で直さない）
  src/
    index.ts                  入口。route.ts の答えで窓口に振り分けるだけ
    route.ts                  経路・方法から窓口を決める純粋な関数と窓口の表
    http.ts                   JSON の答えと見出し
    api.ts・pc.ts・pub.ts      経路ごとの処理
    hub.ts                    Durable Object（PcRelay。pc_id ごとに1つ）
  test/                       Vitest のテスト（今は Workers の外で動く純粋な関数だけ）
```

## ルール

- 外から来た値は、検査してから使う
- Durable Object の保存（storage）を触るのは `hub.ts` の中だけにする
- 秘密の値は `env` から読み、コードに書かない
- `wrangler.jsonc` を直したら `pnpm --filter @learning-tree/relay types` で型を作り直す
- 住所（routes）は `wrangler.jsonc` に書かない。配備のときに入れる。Worker は住所を確かめず、custom domain（完全に一致した住所だけを受ける）と `workers_dev`・`preview_urls` の `false` に任せる
- 配備の命令（初めての配備と鍵の作り直し）は、設計書どおり PC アプリの実行ファイルの命令（`learning-tree deploy`。`pc/deploy.go` と `pc/internal/adapter/wrangler`）にし、このフォルダには置かない（人が決めた（2026-12-09、#69 の質問で答えた））。PC のアプリは、このフォルダを `task build:deploy` でまとめたものを同梱する。普段の配備は main への merge で CI が行う
- `wrangler.jsonc` の名前・`compatibility_date`・`assets`・`durable_objects`・`migrations` を変えたら、`pc/internal/adapter/wrangler/deploy.go` の雛形も同じに直す（テストが突き合わせる）
- テストは Vitest と `@cloudflare/vitest-plugin` で、Workers の中で動かす。`@cloudflare/vitest-pool-workers` は名前が変わって更新されないので使わない

## コマンド

| 目的         | コマンド（`relay/` で） |
| ------------ | ----------------------- |
| 手元で動かす | `pnpm dev`              |
| 型を作り直す | `pnpm types`            |
| 型の検査     | `pnpm typecheck`        |
| テスト       | `pnpm test`             |
