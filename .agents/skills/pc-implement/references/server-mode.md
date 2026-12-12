# server モードで動かして確かめる

PC アプリを Wails の server モード（窓を作らず、HTTP で画面を配る形）で起動し、headless の Chrome から CDP で操作して撮る。人が窓を操作しなくても、本物の中核・記録・取り次ぎ役につながった画面を確かめられる。Wails v3.1.0 で確かめた（2026-12-12、#290）。根拠は Wails の資料の `guides/server-build.md`。

## 差し替えとの使い分け

| 確かめたいこと | 使うもの |
| --- | --- |
| 画面だけの見た目と振る舞い。空・誤り・長い一覧など、作りにくい状態を作って撮る | 開発サーバーと bindings の差し替え（[lt-mode の見直す](../../lt-mode/playbooks/review.md) の「画面の画像と動画」） |
| 画面から中核・記録・取り次ぎ役・作成の AI まで通した動き。中核からの知らせが画面に届くこと | server モード（このページ） |

server モードは、学習者が使う PC アプリと同じ記録（`os.UserConfigDir()` の下の `learning-tree`）を読み書きする。画面で行った操作は本物の記録に残り、取り次ぎ役・作成の AI・YouTube にも本物の呼び出しが届く。枝に新しい移行があれば、起動したときにその記録へ流れ、戻す SQL は無い。変えた値は確かめた後に元へ戻す。

## 1. 同時に動かさない

窓のある PC アプリ・`wails3 dev`・ほかの server と同時に動かすと、同じ記録と取り次ぎ役の鍵を取り合う。始める前に、次の命令が何も出さないことを確かめる。

```sh
pgrep -fl '/learning-tree(-server)?( |$)'
```

`pgrep -fl learning-tree` だと、リポジトリのパスを含むほかの命令（`task check` など）まで当たる。

## 2. 作る

```sh
cd pc && task common:build:server DEV=true
```

`bin/learning-tree-server` ができる。`pc/Taskfile.yml` は `build/Taskfile.yml` を `common` として読み込むので、`task build:server` ではなく `common:` を付ける。この中で `pnpm install`・`go mod tidy`・bindings の生成・画面のビルド・配備の命令が同梱する取り次ぎ役の中身の生成も回る。新しい worktree でもこの1行で作れた。終わったら `git status` で、作業木のファイルが変わっていないことを確かめる。`pc/bin` は git の対象の外。

## 3. 起動する

一時のフォルダ（以下 `$W`。作業役ごとの scratchpad の中）にログを書き、`/health` が `{"status":"ok"}` を返すまで待つ。待つのは60秒までで、server が先に終わったらログの末尾を出して止める。`{"status":"ok"}` が出ないまま抜けたら、先へ進まずにログを読む。

```sh
WAILS_SERVER_PORT=8765 ./bin/learning-tree-server > "$W/server.log" 2>&1 &
echo $! > "$W/server.pid"
for i in $(seq 1 60); do
  curl -fsS http://localhost:8765/health && break
  kill -0 "$(cat "$W/server.pid")" || { tail "$W/server.log"; break; }
  sleep 1
done
```

`WAILS_SERVER_PORT` が受け口の番号を決める。`/` が画面、`POST /wails/runtime` が bindings の呼び出し、WebSocket の `/wails/events` が中核からの知らせ。

## 4. headless の Chrome を起動する

自分だけのプロファイルを使い、ほかの作業が使っていない番号で CDP を開ける。

```sh
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
  --remote-debugging-port=9333 --user-data-dir="$W/chrome-prof" --no-first-run about:blank > "$W/chrome.log" 2>&1 &
echo $! > "$W/chrome.pid"
for i in $(seq 1 20); do
  curl -fsS http://127.0.0.1:9333/json/version > /dev/null && break
  sleep 0.5
done
```

## 5. 操作して撮る

[scripts/drive.ts](../scripts/drive.ts) が、Chrome の最初のページで画面を開き（1280×800）、steps の台本を流す。bindings は差し替えない。新しい部品は使わず、node の標準と CDP だけで動く（node 26 は `.ts` をそのまま動かす）。

```sh
cd "$W" && node <リポジトリの直下>/.agents/skills/pc-implement/scripts/drive.ts http://localhost:8765/ steps.ts [--cdp-port 9333] [--dialog-path <パス>]
```

steps の台本は `export async function steps(tools: StepTools): Promise<void>` を書いた `.ts` で、`$W` に置く。型は `import type { StepTools } from "<リポジトリの直下>/.agents/skills/pc-implement/scripts/drive.ts";` で読む。見本は [scripts/steps-settings.ts](../scripts/steps-settings.ts)（設定の画面を開いて撮る）。相対のパスは node を動かしたフォルダから数える。

| 道具 | すること |
| --- | --- |
| `click(文字)` | 画面の文字を含むボタン・リンクなどを探してクリックする。無ければ `"notfound"` |
| `ev(式)` | 画面の中で式を評価し、値を返す |
| `text()` | `document.body.innerText` |
| `shot(パス)` | 画面を PNG で撮る |
| `sleep(ms)`・`send(命令, 引数)` | 待つ・CDP の命令を直に送る（`Page.reload` など） |
| `log` | 記録の行。自分の行も足せる |

終わると、`/wails/` への呼び出しと答えの状態（`REQ`・`RES`）、WebSocket の知らせ（`WS.recv`）、console と例外（`CONSOLE.*`・`EXC`）を1行ずつ JSON で出す。`RES` の状態が 200 以外の行と `EXC` を確かめる。記録には作業フォルダのパスや知らせの中身が入るので、そのまま PR に貼らない。

## 6. できないことと、その補い方

- OS のダイアログ（フォルダや JSON を選ぶ）は、server モードでは `POST /wails/runtime` が 422（`file dialogs not available in server mode`）を返し、画面は誤りを出す。`--dialog-path <パス>` を付けると、ダイアログの呼び出し（`object` が 5）だけを CDP の Fetch で止め、そのパスを選んだことにした答えを返す。ほかの呼び出しはそのまま中核へ届く。この形で作業フォルダを別のフォルダに変え、読み込み直しても新しい値が出る（保存された）ことを確かめた。1回の実行で返す答えは1つ
- `Browser.OpenURL` を使う操作（YouTube の「つなぐ」など）は、この Mac の本物のブラウザーが開く。自動の確かめでは押さない
- 窓のある PC アプリなどとは、1 のとおり同時に動かさない
- bindings を直に呼ぶときは、`x-wails-client-id` の見出しに、画面の `window._wails.clientId` の値を入れる。無いと 403 になる。画面の中から `ev` で `fetch` すれば値を取れる

## 7. 止める

server には SIGTERM を送り、ログの `Server stopped` を確かめる。Chrome も、自分が起動したものだけを番号で止める。`pkill` で名前を指して止めない。

```sh
kill -TERM "$(cat "$W/server.pid")"
grep 'Server stopped' "$W/server.log"
kill -TERM "$(cat "$W/chrome.pid")"
pgrep -fl '/learning-tree(-server)?( |$)'   # 何も出なければ止まっている
```
