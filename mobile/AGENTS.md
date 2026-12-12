# mobile（スマホアプリ）

直下の [AGENTS.md](../AGENTS.md) の共通のルールに加えて、このフォルダだけのルールを書く。

## 構造

中の並びは [pc/AGENTS.md](../pc/AGENTS.md) と同じにする。違うところは次のとおり。

- 記録を持たない。SQLite（`adapter/sqlite`）は使わない
- adapter は取り次ぎ役とのつなぎ（`adapter/relay`）と、鍵の保管（`adapter/keystore`）だけになる見込み
- `build/` は Android のものだけを置く。パッケージ名は `tokyo.yukihi.learningtree`、最小は Android 7.0（API 24）

## ルール

- Android の対応は、Wails v3.1.0 では実験的である。Wails を上げるときは、Android のビルドを確かめる
- 鍵は Wails の `application.Mobile.SecureSet/Get/Delete`（`application.Android` は Android でしかビルドできない） で保管する。鍵のための Java は書かない
- FCM の知らせの受け取りは Wails にないので、`build/android/app/src/main/java` の Java と、`build/android/app/google-services.json`、Gradle の設定で書く。受け取った知らせは Wails の橋渡し（WailsBridge）で Go に渡す
- 画面はスマホの部品を使う（TabBar・BottomSheet・Header）。押せるものは 44px 以上にする
- 画面を作る・直す前に、pc-implement の rules 10.8 の表の「スマホアプリ（mobile）」の行で、デザインのファイルを読む
- `@wailsio/runtime` は、bindings を使い始めるときに入れる

## アイコン

- `build/android/app/src/main/res/mipmap-*/` の `ic_launcher.png` と `ic_launcher_round.png` は、`web/ui/src/icons/app-icon.svg` から書き出す（48・72・96・144・192px）
- 丸いアイコンは、同じ絵で地だけを丸（半径 508）にしたものから書き出す
- 知らせの小さなアイコンは `res/drawable/ic_notification.xml`（ベクター）。Android は知らせのアイコンの透明度だけを使うので、`app-icon.svg` の芽と顔を白一色にし、目・口・再生の印を抜いた形にする。アプリのアイコンの形を変えたら、これも合わせて直す
- 書き出しには Nix の librsvg を使う：`nix shell --inputs-from .. nixpkgs#librsvg -c rsvg-convert -w <大きさ> -h <大きさ> <SVG> -o <PNG>`

## コマンド

`task check` は lint だけを行い、APK は作らない（Android の SDK が要るため）。APK は Nix の既定の環境（`nix develop`）で、直下から作る。

| 目的 | コマンド（直下で） |
| --- | --- |
| APK を作る（`mobile/bin/learning-tree.apk`。取り次ぎ役の公開の住所を埋め込む） | `task build:android PUBLIC_HOST=<公開の住所>` |
| つないだ端末に上書きで入れて起動する | `task install:android` |
| APK を署名する専用の鍵を作る（初回だけ） | `task keygen:android` |

- APK は専用の鍵（`~/.android/learning-tree-release.jks`、パスワードは macOS のキーチェーンの項目 `learning-tree-android-keystore`）で署名する。鍵が無いと `task build:android` は止まり、開発用の鍵では作らない。鍵とパスワードをリポジトリ・ログに出さない（docs/detailed/ops/features.md「スマホアプリを専用の鍵で署名する」。`task keygen:android` の名前は人が決めた（2026-12-09、PR #245 の質問で答えた））
- 実機（利用者のスマホ）に入れるのは `task install:android` だけにする。Wails の `android:run:device`・`android:deploy-device` は消してから入れるので、端末の鍵も消える（人が決めた（2026-12-09、PR #239 の質問で答えた））
