# AGENTS.md

AI コーディングエージェント（Claude Code・Codex）向けの作業ルール。`CLAUDE.md` はこのファイルを読み込むだけにする。

## プロジェクト概要

- 学ぶ内容をマップで整理し、AI と解説動画を作って管理するアプリ
- 設計書：[要件定義](docs/requirement/requirement-document.md)・[基本設計](docs/basic-design/basic-design-document.md)・[詳細設計](docs/detailed/)（app・ops・publish・voice）
- 道具の版は Nix（`flake.nix`・`flake.lock`）で固定する。direnv（`.envrc`）でこのフォルダに入ると開発の環境に入る。CI は検査の道具だけの `nix develop .#ci` を使う

## コマンド

| 目的                                      | コマンド           |
| ----------------------------------------- | ------------------ |
| 検証一式（完了前に必須）                  | `task check`       |
| 整形                                      | `task fmt`         |
| lint                                      | `task lint`        |
| コミット前の検査を有効にする（最初に1回） | `lefthook install` |

## ディレクトリと置き場所

フォルダは、その中身を入れる issue で初めて作る。空のフォルダを先に作らない。

pc・mobile を作る issue では、`Taskfile.yml` の fmt と lint、`lefthook.yml` に Go の整形と lint を足す。

```
pc/                        PC アプリ（Wails v3。Go モジュール github.com/yukihito-jokyu/learning-tree/pc）
  main.go                  起動と、部品を手で組み立てる（DI）ところ
  internal/domain/<集約>/   ルールと値（標準ライブラリだけを使う）
  internal/usecase/        処理の手順。port.go に使う側の interface を置く
  internal/adapter/wails/  画面からの呼び出しの入口（Wails のサービス）
  internal/adapter/<外部>/  取り次ぎ役・local-tts・motion-deck・保存などとのつなぎ
  internal/infra/          設定・ログ・保存先
  frontend/                画面（Vite・TypeScript）
  build/                   Wails が作るビルドの設定
mobile/                    スマホアプリ（Wails v3、Android。モジュール …/learning-tree/mobile）。中の並びは pc/ と同じ
relay/                     取り次ぎ役（Cloudflare Worker、TypeScript）
web/public/  web/ui/       公開のページと、共通の画面部品（TypeScript）
docs/                      設計書
```

## 絶対に守るルール（Go の依存の向き）

- 依存は `main.go → adapter → usecase → domain` の一方向。逆向きの import をしない
- domain は標準ライブラリと domain 以外を import しない。Wails も使わない
- usecase は `database/sql`・`net/http`・Wails を import しない。外とのやりとりは `port.go` の interface を通す
- adapter 同士は import しない。adapter は infra を import しない
- infra は domain・usecase・adapter を import しない
- pc と mobile は別々のモジュール。互いのコードを import しない
- これらは `.golangci.yml` の depguard で検出される。**lint の指摘を設定の変更で黙らせない**

## 実装ルール（Go）

- interface は **使う側** で定義する。コンストラクタは struct を返す
- domain のフィールドは非公開にし、`New` で不変条件を検証する。保存したものからの復元は `Reconstruct` で行う
- domain に `json` タグを付けない。画面に渡す型は `adapter/wails` に置き、JSON の名前は camelCase にする
- usecase は他の usecase を呼ばない
- エラーは `%w` で包み、`errors.Is` で判定する。ログは `adapter/wails` でだけ `log/slog` で出す
- 現在時刻は usecase の `now` から受け取る。環境変数は `infra/config` でだけ読む
- `util`・`common`・`pkg`・`helper`・`shared` を作らない。DI は `main.go` に手書きし、DI の部品を入れない
- 使ってよい外の部品は `.golangci.yml` の gomodguard の許可にあるものだけ。足すときは先に承認を得る

## 実装ルール（TypeScript）

- lint は oxlint（型の情報を使う検査を含む）、整形は Prettier。設定は直下の `.oxlintrc.json`・`.prettierrc.json`
- tsconfig は直下の `tsconfig.base.json` を extends する。画面は `DOM` と `jsx` を自分の tsconfig で足す。取り次ぎ役は `wrangler types` で作った型を使う
- Wails が作る bindings と、wrangler が作る型は手で直さない
- 部品は pnpm で入れ、版はぴったり固定する。公開から7日未満の版は入れない
- 危ない不具合を直す版が公開から7日未満のときは、`pnpm audit --fix` を使うか、その版だけを `pnpm-workspace.yaml` の `minimumReleaseAgeExclude` に `'<部品>@<版>'` の形で足して入れる。例外を足すときは、人の承認を得てから PR にする

## テスト

- 既存のテストに倣い、テーブル駆動で書く。usecase は手書きのフェイクを使う（モックを作る道具は使わない）
- domain と usecase は必ずテストを書く

## 作業の進め方

- 作る前に、何を・どこに・どう作るか（コミットの分け方も含む）を示して人の承認を得る。示していないものは作らない
- 作業ごとに issue → 枝 `feature/<issue番号>` → develop への PR。main へ入れるのは人が確かめてから
- コミットは [commit スキル](.agents/skills/commit/SKILL.md)、PR は [pr スキル](.agents/skills/pr/SKILL.md) に従う
- 道具や部品の版を決めるときは、公式の資料（手当ての期間など）の根拠を示してから決める
- スキルの正本は `.agents/skills/`。`.claude/skills` はそこへのリンク

## スキル

- CI のワークフローを作る・直すときは gha-workflow、見直すときは gha-review を使う。直した後は `uv run --locked --script .gha/gha.py check` を通す
- 業務の概念と関係を図にするときは drawio-domain-model を使う

## やってはいけないこと

- 依頼なしに `go.mod` の `go` ディレクティブ、`flake.lock`、`package.json` の版を変える
- Nix の環境の外の道具（Homebrew の golangci-lint など）を使う。例外は wails3 だけで、`go install` で入れる
- 理由を書かずに `nolint` で指摘を消す
- 依頼されていない範囲の作り直し（必要なら提案して承認を待つ）
- `task check` が通らない状態での完了報告

## 完了前チェックリスト

1. `task check` が通る
2. 成功・失敗・未実施・人の確認待ちを分けて報告する
