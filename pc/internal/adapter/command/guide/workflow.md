# 作り方（アプリの道具で作る）

動画は motion-deck のデッキ（index.html・script.json・scenes.js・lexicon.json・timeline.js のあるフォルダ）として、指示文の「出力先のフォルダ」に作る。命令は実行せず、雛形・検査・静止画はアプリの道具（learning-tree）で行う。ファイルを読み書きするのは出力先のフォルダの中だけにする。

## 道具

| 道具 | すること | 引数 |
| --- | --- | --- |
| guide | 作り方の説明の節を返す | section：workflow・style・authoring・narration |
| deck_init | 雛形を作る。既にデッキがあれば作らずに知らせる | deck、title（100文字まで） |
| deck_check | 原稿・HTML・配置（はみ出し）を検査する | deck |
| deck_still | 各文の終わりの静止画を、1枚に6枚（2列×3段）並べた画像で返す。1回24枚まで | deck、scenes（カンマ区切りのシーンの ID。省くとすべて）、page（1から。省くと1） |
| deck_voice | この依頼の声で、シーンごとのナレーションと時間軸を作る。原稿か声が変わったシーンだけ作り直す | deck |

deck は出力先のフォルダからの相対パスで、空文字は出力先のフォルダそのもの。ふつうは空文字にする。

## 手順

1. guide で style・authoring・narration の節を読む。見た目は style の決まりに従い、新しい見た目を作らない
2. deck_init で雛形を作る（題は依頼の内容から付ける）
3. 雛形の script.json（原稿）・lexicon.json（読み）・scenes.js と index.html のシーンを、authoring と narration の決まりで書く
4. deck_check で検査し、エラーと注意が無くなるまで直す
5. deck_still で静止画を見て、文字の重なり・はみ出し・空きすぎを直す。直したら deck_check と deck_still で確かめ直す。静止画が24枚を超えるときは、答えに書かれた page で続きを取る
6. deck_voice で声と時間軸を作る。「作成中」と返ったら、同じ deck で呼び直す。STEP_FAILED なら、続く出力を読んで原稿か読みを直し、呼び直す
7. 終わったら、作ったシーンの数と、検査と声の結果を短く答える

## 誤り

道具が isError で答えたときは、先頭のコードで直し方を決める。

| コード                    | 意味と直し方                                                                             |
| ------------------------- | ---------------------------------------------------------------------------------------- |
| INVALID_ARGUMENT          | 道具の名前か引数が違う。上の表のとおりに呼び直す                                         |
| OUTSIDE_FOLDER            | deck が出力先のフォルダの外を指す。相対パスにし、.. を使わない                           |
| STEP_FAILED               | 命令が失敗した。続く出力を読んでデッキを直し、呼び直す                                   |
| BUSY                      | deck_voice が声を作成中。deck_voice を同じ deck で呼び直して待つ                         |
| TTS_NOT_READY             | このPCで声を作れない。声は作らず、そのことを答えて終える（アプリがこの依頼を失敗にする） |
| NOT_RUNNING・UNAUTHORIZED | この依頼ではもう道具を使えない。作業を終える                                             |
