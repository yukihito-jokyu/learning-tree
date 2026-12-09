# pc（PC アプリ）

直下の [AGENTS.md](../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

## 構造

```
pc/
  main.go                       起動と、部品を手で組み立てる（DI）ところ
  internal/
    domain/<集約>/               ルールと値（標準ライブラリだけを使う）
    usecase/                    処理の手順。port.go に使う側の interface を置く
    adapter/wails/              画面からの呼び出しの入口（Wails のサービス）。dto.go・error.go
    adapter/sqlite/             アプリの記録（SQLite）。db.go・tx.go・<集約>.go
    adapter/sqlite/migrations/  起動時に流す SQL
    adapter/acp/                作成の AI（Claude Code・Codex）とのつなぎ
    adapter/command/            motion-deck・local-tts・FFmpeg の命令の実行
    adapter/relay/              取り次ぎ役への WebSocket
    adapter/youtube/            YouTube Data API
    adapter/keyring/            資格情報の保管（go-keyring）
    adapter/wrangler/           配備の命令が使う wrangler（取り込みと配備）。dist/ は task build:deploy が作る
    adapter/folder/             OS のフォルダを調べる（既存か・書き込めるか）
    adapter/voicevox/           学習者が起動した VOICEVOX ENGINE への HTTP
    infra/                      設定・ログ・保存先
  frontend/                     画面（React・Vite・Tailwind CSS v4）
    src/screens/<画面>/          画面ごとに1つのフォルダ。その画面だけの部品とフック（use-<名前>.ts）もここに置く
    bindings/                   Wails が作る（手で直さない）
  build/                        Wails の設定。macOS と Windows のものだけを置く
```

`internal/` の中のフォルダは、中身を入れるときに作る。

## 中核（Go）

- 画面に渡す型（DTO）は `adapter/wails/dto.go` に置き、公開の型にする。Wails が bindings を作るのに要る
- 中核のエラーは `adapter/wails/error.go` の対応表で、画面に渡すエラーの名前に変える
- 子のプロセス（作成の AI・motion-deck・local-tts・FFmpeg）は adapter の中でだけ `exec.CommandContext` で起動する
- 外への呼び出し（作成の AI・YouTube・取り次ぎ役）は、記録をコミットした後に行う

## 作成の AI の接続の部品（adapter/acp/agents）と配備の命令の wrangler（adapter/wrangler/npm）

- 直下の AGENTS.md の「部品は pnpm で入れる」の例外。配備の命令の wrangler も同じ形で取り込む（人が決めた（2026-12-09、#69 の質問で答えた））。接続の部品は、学習者の PC で node に付く npm の `npm ci` で取り込む（学習者の PC には pnpm が無い）。そのため `adapter/acp/agents` は pnpm の workspace の外に置き、`package.json` と npm の `package-lock.json` で版を固定する
- 版はぴったり固定する。公開から7日未満の版を入れない決まりは pnpm の `minimumReleaseAge` が効かないので、lock を作る手順で守る。lock は `adapter/acp/agents`（wrangler は `adapter/wrangler/npm`。版は relay と同じにそろえる）で `npm install --before=<7日前の日付>`（例：`--before=2026-11-29`）で作り、間接の部品も7日より前に公開された版にする

## アプリの記録（SQLite）

- 表の型と制約は [詳細設計の物理データ](../docs/detailed/app/data.md) に従う
- 実装は `var _ usecase.X = (*X)(nil)` で、port を満たすことをコンパイル時に確かめる
- DB は必ず `conn(ctx, r.db)` で触る。書き込みが2つ以上か、読んでから書く処理は `TxManager.Do` で囲む
- `sql.ErrNoRows` は `<集約>.ErrNotFound` に変える。`UPDATE`・`DELETE` は `RowsAffected` が 0 なら `ErrNotFound` を返す
- 一覧の `ORDER BY` は、最後に `id` を入れて順序を決める
- SQL はメソッドの中に `const q = ...` で書く
- 起動時の移行は道具を使わずに書く
  - `adapter/sqlite/migrations/` に `0001_<内容>.sql` の形で番号順に置き、embed でアプリに入れる。embed の変数は、最初の移行のファイルと同じ変更で足す（合うファイルのない embed はビルドが通らない）
  - 今の番号は `PRAGMA user_version` に持つ。まだ流していないファイルを、まとめて1つのトランザクションで流す。失敗したらロールバックし、記録を移行の前の版と表のまま残す
  - 戻す SQL は書かない。一度入れたファイルは直さず、新しい番号で足す

## 画面（frontend）

- 中核を呼ぶのは bindings だけにする。`fetch` で外へ出ない
- 見た目の正本は Claude Design の「学習ツリー 動画管理アプリ」（claude-artifacts の slug `a3fdcf0e-2cb7-4dfd-ad32-213614d9bcbc`）。`list_files` と `read_file` で、画面ごとのファイル（`project/ProjectList.dc.html` など。対応は pc-implement の rules 10.8）を読んでから作る
- 見た目（配置・部品・モーダルか画面か・文の書き方）はデザインに、中身（項目・機能・並び順の中身・呼び名）は `docs/detailed/app/ui.md` と設計書に合わせる。デザインにだけある機能は作らない
- 晴天の値（ボタンの高さ・文字の大きさ・余白など）は web/ui の晴天 3.5 のままにし、デザインからは配置と部品の形だけを取る
- 部品は `@learning-tree/ui` から使う。shadcn の部品をこの画面の中に入れない
- PC の部品を使う（NavItem・Menu・Tooltip）。すべての操作をキーボードだけでできるようにする。窓の最小は 960×600
- `@wailsio/runtime` は、bindings を使い始めるときに入れる（Vite 用の部品が bindings を要るため）
- 部品が状態・中核の呼び出し・フォーカスの移動などの判断を持つときは、その処理を `use-<名前>.ts` に分け、部品は見せることだけにする。置き場所は使う画面のフォルダ（`screens/<画面>/`）。中核を読み書きするものは今どおり `src/queries/` に置く。開く・閉じるだけのような小さな `useState` は部品に残してよい（pc-implement の rules 10.9）
- `useEffect` はできるだけ使わない。状態から決まる値は描画中に計算し、操作で起きることはイベントの手当てに書き、入力が替わったら初めからにするのは `key` で行う。中核の読み書きは TanStack Query、外の仕組みへの購読（Wails の `Events.On` など）は `useSyncExternalStore` にする。それらで書けない購読と DOM の命令（ref のコールバックや属性で代えられないもの）だけ `useEffect` にし、その行に理由のコメントを書く（rules 10.10）
- 判断を持つフックにはテストを書く。同じフォルダの `use-<名前>.test.ts(x)` に Vitest と Testing Library で書き、bindings は手書きの差し替えにする（rules 9.3）

## アイコン

- `build/appicon.png` は `web/ui/src/icons/app-icon.svg` から書き出す。手で描き直さない
- `build/appicon.icon` は macOS 26 用の元で、地は #0E96FF の単色、上に `app-icon-foreground.svg`（原本から地を除いたもの）を1枚置く
- macOS 26 用の `Assets.car` は macOS 26 の Mac でしか作れない。今は作らず、Info.plist の `CFBundleIconName` を外して `icons.icns` を使う

```sh
nix shell --inputs-from .. nixpkgs#librsvg -c rsvg-convert -w 1024 -h 1024 ../web/ui/src/icons/app-icon.svg -o build/appicon.png
cd build && wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename windows/icon.ico
```

## コマンド

| 目的         | コマンド（`pc/` で）                            |
| ------------ | ----------------------------------------------- |
| 開発の起動   | `wails3 dev`                                    |
| アプリを作る | `wails3 build`                                  |
| 画面のテスト | `pnpm --filter @learning-tree/pc-frontend test` |
