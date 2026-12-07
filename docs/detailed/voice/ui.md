<!-- generated-by: write-detailed-design-document; body-sha256: 9db00c5538eb16f2b82ba5dc9bab1d53164b911498e9018206293654c7b94766 -->
# 画面と操作

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **WAV**: 音声のファイルの形式。
- **URL**: Webの住所。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。

[入口に戻る](README.md)

利用者が保存状態と操作結果を判断できるよう、項目、操作、表示とフォーカスを定義する。

## 画面

<a id="UI001"></a>
### 設定 › 声（PCアプリ）

| 項目 | 内容 |
| --- | --- |
| 項目 | 性能の知らせ（録音から作れるか・中央処理装置とメモリ・勧めるエンジン）、使うエンジン（VoxCPM2・OmniVoice・VOICEVOXの3つの選択肢と準備の状態）、VOICEVOXの話者と表記と「試しに聞く」・「確かめ直す」、録音から作った声の一覧（名前・既定・長さと登録の日・文字起こしの先頭・「聞く」・「既定にする」）、録音から声を作る（読み上げる文の例・「録音する」・「ファイルを選ぶ」・録音中の時間と「止める」・話した内容・声の名前・同意の確認・「声を作る」）。 |
| 入力検査 | 声の名前は英数字・-・_の1〜40文字で、既にある名前は受けない。録音は「録音を確かめる（VoiceService.CheckRecording）」で5〜30秒を確かめる。話した内容は1〜500文字。同意の確認が無いと「声を作る」を押せない。押せないときは「あと 録音・話した内容・声の名前・許可の確認 が要ります」のように足りないものを示す。 |
| 表示状態 | 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。 |
| 操作と可否 | 画面を開くと「声の画面の値を読む（VoiceService.Page）」、エンジンと既定は「使うエンジンと既定の声を保存する（VoiceService.Save）」、聞くは「試しに読む（VoiceService.Try）」、録音とファイルは「録音を確かめる（VoiceService.CheckRecording）」、声を作るは「声を登録する（VoiceService.Add）」を呼ぶ。「設定に戻る」で本体の設定の画面（本体の「設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）」）へ戻る。 |
| 保存結果 | 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 |
| フォーカスとキーボード操作 | 録音を止めたら「聞く」へ、登録が終わったら「確認の文を聞く」へ移る。すべての操作をキーボードだけでできる。 |
| 更新通知 | 画面を開くたびと「確かめ直す」で「声の画面の値を読む（VoiceService.Page）」を読み直す。登録が終わったら声の一覧を読み直す。 |
| 共通の状態 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 使う境界 | [声の画面の値を読む（VoiceService.Page）](interfaces.md#IF004) — 入力は無い。 / 性能（OS・中央処理装置・メモリ・GPUとそのメモリ）、勧めるエンジン、既定の声の参照、doctorのエンジンの一覧、登録した声、VOICEVOX ENGINEの版と話者を返す。local-ttsを使えなければerrorに理由を入れ、ほかの値は返す。 / アプリの記録を読めないときだけエラーにする。 / 入力:  / 応答: ok: 値を返した。 (spec: object 必須 NULL不可, os・arch・cpu・memoryGiB・gpu・vramGiB。; recommended: object 必須 NULL不可, engine・clone・reason。; selection: object 必須 NULL不可, 既定の声の参照を分けたもの（engine・voice・speaker・voicevoxUrl）。; engines: array 必須 NULL可, doctorのengines。local-ttsを使えなければnull。; voices: array 必須 NULL可, 登録した声。; voicevoxSpeakers: array 必須 NULL可, VOICEVOX ENGINEが答えなければnull。; error: string 必須 NULL不可, local-ttsを使えない理由。使えれば空文字。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 返す値は1MiBまでとする。<br>[使うエンジンと既定の声を保存する（VoiceService.Save）](interfaces.md#IF005) — selectionを受け、声の参照の文字列にしてapp_settingsのdefault_voiceに、voicevoxUrlをvoicevox_urlに、1つのトランザクションで保存する。 / 戻り値は無い。 / エンジンが選べないもの、声を作れないPCでvoxcpm2かomnivoice、声の名前の形が違う、話者のIDが負、VOICEVOXの場所が自分のPCの外のときはエラーにし、保存しない。 / 入力: selection.engine: string 必須 NULL不可, voxcpm2・omnivoice・voicevoxのどれか。 / selection.voice: string 必須 NULL不可, voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。 / selection.speaker: integer 必須 NULL不可, voicevoxの話者のID。0以上。ほかのエンジンでは使わない。 / selection.voicevoxUrl: string 必須 NULL不可, http://127.0.0.1:ポート か http://localhost:ポート。文字の前方一致ではなくURLを解いて確かめる（http://127.0.0.1:1@外の住所/ を通さない）。 / 応答: saved: 保存した。 () / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 入力は1KiBまでとする。<br>[試しに読む（VoiceService.Try）](interfaces.md#IF006) — textを1つのSSMLにし、selectionでlocal-ttsのspeakを呼び、一時のファイルのWAVを読んで返す。返した後に一時のファイルを消す。 / WAVのバイト列（base64）を返す。 / textが空か200文字を超えるとエラーにする。VOICEVOX ENGINEが答えないとき（合成の途中で止まったときを含む）はVOICEVOX_NOT_RUNNINGにし、local-ttsを使えないときのTTS_NOT_READYと分ける。speakが失敗すると、画面には日本語の文だけを返し、local-ttsの出力の末尾（1500文字）はログに残す。 / 入力: text: string 必須 NULL不可, 1〜200文字。 / selection.engine: string 必須 NULL不可, voxcpm2・omnivoice・voicevoxのどれか。 / selection.voice: string 必須 NULL不可, voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。 / selection.speaker: integer 必須 NULL不可, voicevoxの話者のID。0以上。ほかのエンジンでは使わない。 / selection.voicevoxUrl: string 必須 NULL不可, http://127.0.0.1:ポート か http://localhost:ポート。 / 応答: ok: WAVを返した。 (wav: string 必須 NULL不可, WAVのバイト列のbase64。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: textは200文字まで、返すWAVは20MiBまでとし、speakは10分で打ち切る。<br>[録音を確かめる（VoiceService.CheckRecording）](interfaces.md#IF007) — recordingをアプリのデータのフォルダのtmp/ttsの一時のフォルダに書き、FFmpegで24kHz・モノラル・16ビットのWAVにして、dataの大きさから長さを求める。一時のフォルダは返す前に消す。 / 長さ（秒）を返す。 / 拡張子が受けるもの（webm・mp4・m4a・wav・mp3・ogg・aac）でない、録音が空か20MiBを超える、FFmpegが変換できない、長さが5秒未満か30秒を超えるときはエラーにする。長さの誤りの文には測った長さを入れる。学習者のシェルでFFmpegが見つからないときと、シェルが答えないときはFFMPEG_NOT_READYにし、画面は題「録音を確かめる FFmpeg を使えません。」と説明「FFmpeg を入れてから、もう一度お試しください。入れてあるときは、ターミナルが開くかを確かめてください。」を示す。 / 入力: recording: string 必須 NULL不可, 録音のバイト列のbase64。20MiBまで。 / ext: string 必須 NULL不可, webm・mp4・m4a・wav・mp3・ogg・aacのどれか（先頭の.は除く）。 / 応答: ok: 長さを返した。 (seconds: number 必須 NULL不可, 5以上30以下。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 録音は20MiBまで、FFmpegは60秒で打ち切る。<br>[声を登録する（VoiceService.Add）](interfaces.md#IF008) — 名前・話した内容・録音・拡張子・同意を受け、検査の後に録音をWAVにし、voice_registrationsにregisteringの行を書いてから、local-ttsのvoice addを呼ぶ。終わったら行をregisteredにし、確認の文のWAVを返す。 / 名前・録音の長さ・使ったエンジン・確認の文のWAV（base64）を返す。 / 同意がfalse、名前の形が違うか既にある（local-ttsの声かregisteringの行）、話した内容が空か500文字を超える、録音の形式か大きさか長さが違う、声を作れないPC、ほかの登録がregisteringのときは行を作らずにエラーにする。voice addが失敗すると行をfailedにし、local-ttsの出力の末尾を行のerrorとログに残して、画面には日本語の文だけを返す。 / 入力: name: string 必須 NULL不可, 英数字・-・_の1〜40文字。 / transcript: string 必須 NULL不可, 1〜500文字。録音で話した内容をそのまま書く。 / recording: string 必須 NULL不可, 録音のバイト列のbase64。20MiBまで。 / ext: string 必須 NULL不可, 「録音を確かめる（VoiceService.CheckRecording）」と同じ。 / consent: boolean 必須 NULL不可, trueのときだけ受ける。自分の声か、本人の許可を得た声であることを学習者が確かめた。 / 応答: registered: 声を登録した。 (name: string 必須 NULL不可, 登録した名前。; seconds: number 必須 NULL不可, 録音の長さ。; engine: string 必須 NULL不可, 確認の文を作ったエンジン（voxcpm2かomnivoice）。; sample: string 必須 NULL不可, 確認の文のWAVのbase64。) / failed: voice addが失敗した。 (message: string 必須 NULL不可, 何が起きたかの日本語の文。local-ttsの出力の末尾は行のerrorとログに残し、ここには入れない。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 録音は20MiBまで、話した内容は500文字まで、voice addは10分で打ち切る（追加の提案）。 |

#### 設定 › 声（PCアプリ）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["設定 › 声（PCアプリ）"]
  n1["項目: 性能の知らせ（録音から作れるか・中央処理装置とメモリ・勧めるエンジン）、使うエンジン（VoxCPM2・OmniVoice・VOICEVOXの3つの選択肢と準備の状態）、VOICEVOX…"]
  n2["入力検査: 声の名前は英数字・-・_の1〜40文字で、既にある名前は受けない。録音は「録音を確かめる（VoiceService.CheckRecording）」で5〜30秒を確かめる。話した内…"]
  n3["操作と可否: 画面を開くと「声の画面の値を読む（VoiceService.Page）」、エンジンと既定は「使うエンジンと既定の声を保存する（VoiceService.Save）」、聞くは「試し…"]
  n4["保存結果: 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は…"]
  n5["フォーカスとキーボード操作: 録音を止めたら「聞く」へ、登録が終わったら「確認の文を聞く」へ移る。すべての操作をキーボードだけでできる。"]
  n6["更新通知: 画面を開くたびと「確かめ直す」で「声の画面の値を読む（VoiceService.Page）」を読み直す。登録が終わったら声の一覧を読み直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
