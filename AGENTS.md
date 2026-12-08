# AGENTS.md

AI コーディングエージェント（Claude Code・Codex）向けの作業ルール。`CLAUDE.md` はこのファイルを読み込むだけにする。

## プロジェクト概要

- 学ぶ内容をマップで整理し、AI と解説動画を作って管理するアプリ
- 設計書：[要件定義](docs/requirement/requirement-document.md)・[基本設計](docs/basic-design/basic-design-document.md)・[詳細設計](docs/detailed/)（app・ops・publish・voice）
- 道具の版は Nix（`flake.nix`・`flake.lock`）で固定する。direnv（`.envrc`）でこのフォルダに入ると開発の環境に入る。CI は検査の道具だけの `nix develop .#ci` を使う

## コマンド

| 目的                                      | コマンド              |
| ----------------------------------------- | --------------------- |
| 検証一式（完了前に必須）                  | `task check`          |
| 整形                                      | `task fmt`            |
| lint                                      | `task lint`           |
| 画面のビルド                              | `task build:frontend` |
| コミット前の検査を有効にする（最初に1回） | `lefthook install`    |

## ディレクトリと置き場所

| 領域 | 中身 | ルール |
| --- | --- | --- |
| `pc/` | PC アプリ（Wails v3。Go の中核と React の画面。Go モジュール github.com/yukihito-jokyu/learning-tree/pc） | [pc/AGENTS.md](pc/AGENTS.md) |
| `mobile/` | スマホアプリ（Wails v3、Android。モジュール …/learning-tree/mobile） | [mobile/AGENTS.md](mobile/AGENTS.md) |
| `relay/` | 取り次ぎ役（Cloudflare Workers と Durable Objects、TypeScript） | [relay/AGENTS.md](relay/AGENTS.md) |
| `web/ui/` | 晴天のデザインシステムを実装した、3つの画面の共通の部品 | [web/ui/AGENTS.md](web/ui/AGENTS.md) |
| `web/public/` | 公開ページ（取り次ぎ役が静的ファイルとして配る） | [web/public/AGENTS.md](web/public/AGENTS.md) |
| `docs/` | 設計書 | — |

- ある領域のファイルを触る前に、その領域の AGENTS.md を読む
- フォルダは、その中身を入れるときに初めて作る。空のフォルダを先に作らない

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
- domain に setter を作らない。状態を変えるメソッドには操作の名前を付け、`New` と同じ規則で検証する
- domain は他の集約を ID だけで持つ。数値は下限だけでなく上限も検証する。エラーは `errors.go` に書く。1つなら `var ErrXxx = errors.New("<集約>: ...")` の1行、2つ以上なら `var ( ... )` のブロックにする（gofumpt が整形したあとの形）
- usecase は `<動詞><集約>Input`・`<集約>Usecase`・`<集約>Output` の形にする。interface は `port.go` にだけ置き、domain の型を外へ出さない
- adapter は `var _ usecase.X = (*X)(nil)` で port を満たすことを確かめる。`http.Client` や接続先は自分で作らず、コンストラクタで受け取る
- domain に `json` タグを付けない。画面に渡す型は `adapter/wails` に置き、JSON の名前は camelCase にする
- usecase は他の usecase を呼ばない
- エラーは `%w` で包み、`errors.Is` で判定する。ログは `adapter/wails` と、`main.go` の起動と終了でだけ `log/slog` で出す（例外は pc-implement の rules 8）
- 現在時刻は usecase の `now` から受け取る。環境変数は `infra/config` でだけ読む
- `util`・`common`・`pkg`・`helper`・`shared` を作らない。DI は `main.go` に手書きし、DI の部品を入れない
- 使ってよい外の部品は `.golangci.yml` の gomodguard の許可にあるものだけ。足すときは先に承認を得る

## 実装ルール（TypeScript）

- 画面は React・Vite・Tailwind CSS v4・shadcn/ui で作り、見た目は晴天のデザインシステムに従う。部品とテーマは `web/ui` に1つだけ置く
- lint は oxlint（型の情報を使う検査を含む）、整形は Prettier。設定は直下の `.oxlintrc.json`・`.prettierrc.json`。ルールごとの理由は `.oxlintrc.json` のコメントにある。**lint の指摘を設定の変更で黙らせない**
- テストの道具は Vitest にそろえる。取り次ぎ役は `@cloudflare/vitest-plugin`（旧 `@cloudflare/vitest-pool-workers`）で Workers の中で動かす。最初のテストを書くときに入れる
- tsconfig は直下の `tsconfig.base.json` を extends する。画面は `DOM` と `jsx` を自分の tsconfig で足す。取り次ぎ役は `wrangler types` で作った型を使う
- Wails が作る bindings と、wrangler が作る型は手で直さない
- 部品は pnpm で入れ、版はぴったり固定する。公開から7日未満の版は入れない
- 危ない不具合を直す版が公開から7日未満のときは、`pnpm audit --fix` を使うか、その版だけを `pnpm-workspace.yaml` の `minimumReleaseAgeExclude` に `'<部品>@<版>'` の形で足して入れる。例外を足すときは、人の承認を得てから PR にする

## テスト

- 既存のテストに倣い、テーブル駆動で書く。usecase は手書きのフェイクを使う（モックを作る道具は使わない）
- domain と usecase は必ずテストを書く
- 画面の判断を持つフック（`use-<名前>.ts`）はテストを書く（pc は pc-implement の rules 9.3）

## 作業の進め方

- 作業は入口のスキル [lt-mode](.agents/skills/lt-mode/SKILL.md)（`/lt-mode`）で進める。依頼を手順書に振り分け、原則を引いて判断する
- 戻せる作業（issue・枝・コミット・push・PR の作成など）は聞かずに進め、確かめた結果を見せる。止まって聞くのは、共有の枝への force-push・配備・データの削除・main への merge・外の人への連絡と、この文書が承認を求めるもの（外の部品の追加・版の例外）だけ
- 作業ごとに issue → 枝 `feature/<issue番号>` → develop への PR → AI の見直しと直し → develop への merge → 次の issue。見直しで人に聞く指摘が残ったら merge しない。main へ入れるのは人が確かめてから
- コミットは [commit スキル](.agents/skills/commit/SKILL.md)、PR は [pr スキル](.agents/skills/pr/SKILL.md) に従う
- 道具や部品の版を決めるときは、公式の資料（手当ての期間など）の根拠を示してから決める
- スキルの正本は `.agents/skills/`。`.claude/skills` はそこへのリンク

## スキル

- 入口は lt-mode。手順書は `.agents/skills/lt-mode/playbooks/`、原則は `.agents/skills/principle-*/`
- 領域の葉のスキル：pc-implement・mobile-implement・relay-implement・ui-implement・public-implement
- CI のワークフローを作る・直すときは gha-workflow、見直すときは gha-review を使う。直した後は `uv run --locked --script .gha/gha.py check` を通す
- 業務の概念と関係を図にするときは drawio-domain-model を使う
- 日本語の文章を書く・直すときは japanese-writing を使う

## やってはいけないこと

- 依頼なしに `go.mod` の `go` ディレクティブ、`flake.lock`、`package.json` の版を変える
- Nix の環境の外の道具（Homebrew の golangci-lint など）を使う。例外は wails3 だけで、`go install` で入れる。`task check` の bindings の検査も、`pc/go.mod` の版の wails3 を `go run github.com/wailsapp/wails/v3/cmd/wails3@<版>` で動かす
- 理由を書かずに `nolint` で指摘を消す。oxlint の `oxlint-disable` も同じで、ルールの名前と理由を書いたときだけ使う
- 依頼されていない範囲の作り直し（必要なら提案する）
- `task check` が通らない状態での完了報告

## 完了前チェックリスト

1. `task check` が通る
2. 成功・失敗・未実施・人の確認待ちを分けて報告する
