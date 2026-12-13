<!-- generated-by: write-detailed-design-document; body-sha256: 6aca0c7530817ce6c054ed433c0d4ad7c169b8f1b6f6257c1dcfd547045c3296 -->
# 境界の契約

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **WAV**: 音声のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **URL**: Webの住所。
- **XML**: データを書く形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。

[入口に戻る](README.md)

境界の両側が同じ意味で実装できるよう、入力、出力、失敗、切断と再送を定義する。

## 境界

<a id="IF001"></a>
### 声の道具：この依頼の声と使える声を返す（voice_list）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 作成のAI（接続の部品が起動したアプリの道具のサーバー） |
| 呼出し先 | PCの中核：声の道具 |
| 通信経路 | MCPのstdioのtools/call。道具のサーバーは、実行中の中核にこのPCの中だけの接続で、依頼の一度だけの鍵をAuthorizationで、依頼のIDを本文で送る（本体の「作成のAIにアプリの道具を提供する」と同じ）。 |
| 入力と制約 | 引数は無い。依頼のIDから声の参照を引き、local-ttsのdoctor、声のフォルダ、VOICEVOX ENGINEの/speakersを読む。 |
| 出力 | textの内容に、current（声の参照）・recommended（エンジン・録音から作れるか・理由）・engines（名前・準備・録音から作れるか）・voices（名前・長さ・登録の日時・文字起こしの先頭40文字）・voicevoxSpeakers（ID・キャラクター名・スタイル・表記）をJSONで返す。VOICEVOX ENGINEが答えなければ、話者を省いてnotesにその旨を書く。 |
| エラーと終了値 | 鍵が合わないとUNAUTHORIZED、依頼がrunningでないとNOT_RUNNING、local-ttsのdoctorが失敗するとTTS_NOT_READY、呼出しの本文が132KiBを超えるか形が違うとINVALID_ARGUMENTを返す（本体の「作成のAIにアプリの道具を提供する」の一覧と同じ）。 |
| 最大サイズ | 返す文字は64KiBまでとする。 |
| 検査順 | 鍵、依頼がrunningか、道具の名前、の順とする。 |
| 再送・重複 | 何度呼んでも、その時点の状態を返す。 |
| 切断後の扱い | 接続の部品が終わると道具のサーバーも終わる。道具のサーバーとの接続が切れても、中核で続けている合成は終わるまで続け、結果は捨てる。依頼の取り消し（本体の「作成のAIに取り消しを送る」）のときは止める（本体の「作成のAIにアプリの道具を提供する」と同じ）。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：声の道具](common.md#M003) — 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: tool<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voice_list・voice_plan・voice_speakのどれか。 |
| 要求の欠落と未知項目 | 引数の未知のキーは無視する。必須の引数の欠落・型違いはINVALID_ARGUMENTで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 一覧を返した。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: textの内容1つ。JSONの文字列。<br>名前: tool_error<br>意味と条件: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_RUNNING・TTS_NOT_READY・INVALID_ARGUMENTのどれか。<br>項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由と、命令の出力の末尾。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | runningの依頼だけが呼べる。状態を変えない。 |

#### 声の道具：この依頼の声と使える声を返す（voice_list）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 作成のAI（接続の部品が起動したアプリの道具のサーバー）
  participant B as PCの中核：声の道具
  A->>B: 引数は無い。依頼のIDから声の参照を引き、local-ttsのdoctor、声のフォルダ、VOICEVOX ENGINEの/speakersを読む。
  alt ok 一覧を返した。
    B-->>A: ok
  else tool_error 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。
    B-->>A: tool_error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF002"></a>
### 声の道具：SSMLの区切りを確かめる（voice_plan）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 作成のAI（接続の部品が起動したアプリの道具のサーバー） |
| 呼出し先 | PCの中核：声の道具 |
| 通信経路 | MCPのstdioのtools/call。道具のサーバーは、実行中の中核にこのPCの中だけの接続で、依頼の一度だけの鍵をAuthorizationで、依頼のIDを本文で送る（本体の「作成のAIにアプリの道具を提供する」と同じ）。 |
| 入力と制約 | arguments.ssmlのSSMLを一時のファイルに書き、local-ttsのplanを呼ぶ。声を作らない。 |
| 出力 | textの内容に、planのJSON（発話の区間・間・印）をそのまま返す（空白だけを詰める）。答えが64KiBを超えるときは途中で切らず、SSMLを分けて呼ぶよう書いたSTEP_FAILEDを返す。成功したplanのJSONは、ほかの道具と同じく命令の出力として依頼のログ（request_logs）に残す（人が決めた、2026-12-07、PR #186）。 |
| エラーと終了値 | 鍵が合わないとUNAUTHORIZED、ssmlが無いか空ならINVALID_ARGUMENT、ssmlが64KiBを超えるとINVALID_ARGUMENT、planが失敗するか打ち切られるか、答えが64KiBを超えるとSTEP_FAILEDを返す。 |
| 最大サイズ | ssmlは64KiBまで（ssmlそのもののUTF-8のバイト数で数える。呼出しの本文の上限は本体の「作成のAIにアプリの道具を提供する」の132KiBで、作成のAIがJSONにしたときssmlが2倍以内に収まる送り方である前提で、それを超える送り方（XMLで使えない制御文字を\u00XXにする、非ASCIIを\uに書き換えるなど）では、ssmlが64KiB以下でも本文の上限で断られることがある）、返す文字は64KiBまでとする（人が決めた、2026-12-07、PR #186）。 |
| 検査順 | 鍵、依頼がrunningか、道具の名前、ssmlの形と大きさ、の順とする。 |
| 再送・重複 | 同じssmlなら同じ結果を返す。 |
| 切断後の扱い | 接続の部品が終わると道具のサーバーも終わる。道具のサーバーとの接続が切れても、中核で続けている合成は終わるまで続け、結果は捨てる。依頼の取り消し（本体の「作成のAIに取り消しを送る」）のときは止める（本体の「作成のAIにアプリの道具を提供する」と同じ）。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：声の道具](common.md#M003) — 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: tool<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voice_list・voice_plan・voice_speakのどれか。<br>項目パス: arguments.ssml<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1文字以上、64KiBまで。 |
| 要求の欠落と未知項目 | 引数の未知のキーは無視する。必須の引数の欠落・型違いはINVALID_ARGUMENTで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 区切りを返した。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: textの内容1つ。planのJSON。<br>名前: tool_error<br>意味と条件: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_RUNNING・INVALID_ARGUMENT・STEP_FAILEDのどれか。<br>項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由と、命令の出力の末尾。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | runningの依頼だけが呼べる。状態を変えない。 |

#### 声の道具：SSMLの区切りを確かめる（voice_plan）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 作成のAI（接続の部品が起動したアプリの道具のサーバー）
  participant B as PCの中核：声の道具
  A->>B: arguments.ssmlのSSMLを一時のファイルに書き、local-ttsのplanを呼ぶ。声を作らない。
  alt ok 区切りを返した。
    B-->>A: ok
  else tool_error 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。
    B-->>A: tool_error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF003"></a>
### 声の道具：短い文をこの依頼の声でWAVにする（voice_speak）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | 作成のAI（接続の部品が起動したアプリの道具のサーバー） |
| 呼出し先 | PCの中核：声の道具 |
| 通信経路 | MCPのstdioのtools/call。道具のサーバーは、実行中の中核にこのPCの中だけの接続で、依頼の一度だけの鍵をAuthorizationで、依頼のIDを本文で送る（本体の「作成のAIにアプリの道具を提供する」と同じ）。 |
| 入力と制約 | arguments.textの文を1つのSSML（XMLの記号は文字参照にする）にし、arguments.outの場所に、依頼の声の参照でlocal-ttsのspeakを呼んで作る。outは出力先のフォルダからの相対パスで、.wavで終える。 |
| 出力 | 40秒までに終われば、textの内容に、出力先のフォルダからの相対パス・長さ（秒）・エンジン・声の名前か話者のIDをJSONで返す。40秒で終わらなければ「作成中」の文を返し、中核で作業を続ける。 |
| エラーと終了値 | 鍵が合わないとUNAUTHORIZED、textが無いか空か300文字を超えるとINVALID_ARGUMENT、outが.wavで終わらないとINVALID_ARGUMENT、outが出力先のフォルダの外（..・絶対パス・外へのシンボリックリンク）を指すとOUTSIDE_FOLDER、その動画の声をdeck_voiceで作成中ならBUSY、local-ttsを使えないとTTS_NOT_READY、speakが失敗するとSTEP_FAILEDを返す。40秒で終わらなければ、エラーではなくspeak_running（経過の秒数と、同じ引数で呼び直すことを書いた文）を返す（本体の「作成のAIにアプリの道具を提供する」のvoice_runningと同じ）。 |
| 最大サイズ | textは300文字まで（Unicodeの文字の数で数え、空白だけの文は空とみなす）、outは1000文字まで（deck_のデッキの相対パスと同じ）、返す文字は64KiBまでとする（追加の提案）。この大きさの引数は、呼出しの本文の上限（本体の「作成のAIにアプリの道具を提供する」の132KiB）に収まる（#42）。 |
| 検査順 | 鍵、依頼がrunningか、道具の名前、text、outの形、outが出力先の中か（今ある一番深い祖先の実体で確かめてから、足りないフォルダを作る）、の順とする。 |
| 再送・重複 | 同じ依頼・同じ場所・同じ文の呼出しは、作業が続いていれば同じ作業を待ち、終わった結果を1回返す。返した後に呼ぶと作り直す。同じ場所は、シンボリックリンクを解いた出力先の中の実体のパスで比べる。作業は依頼と場所ごとに1つだけ持ち、同じ場所に違う文の呼出しが来たら、前の作業を止めて結果を捨て、その子のプロセスと一時のフォルダの片付けが終わってから新しい合成を始める。続けている作業と返していない結果は中核のメモリにだけ持つ（人が決めた、2026-12-07、PR #189）。 |
| 切断後の扱い | 道具のサーバーとの接続だけが切れたときは、中核で続けている合成は終わるまで続け、結果は同じ引数の呼び直しまで持つ。依頼の実行が終わるか（ふつうに終わったときも）取り消されたら、合成を止めて結果を捨てる。PCアプリの終了の手順8でも合成を止め、子のプロセスと一時のフォルダの片付けが終わるまで5秒まで待つ（人が決めた、2026-12-07、PR #189）。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：声の道具](common.md#M003) — 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: tool<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voice_list・voice_plan・voice_speakのどれか。<br>項目パス: arguments.text<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1〜300文字。<br>項目パス: arguments.out<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 出力先のフォルダからの相対パス。.wavで終える。 |
| 要求の欠落と未知項目 | 引数の未知のキーは無視する。必須の引数の欠落・型違いはINVALID_ARGUMENTで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: WAVを作った。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: textの内容1つ。out・seconds・engine・voice・speakerのJSON。<br>名前: speak_running<br>意味と条件: 40秒で終わらず、中核で続いている。<br>項目: 項目パス: content<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 「作成中」と、同じ引数で呼び直すことを書いたtextの内容1つ。<br>名前: tool_error<br>意味と条件: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。<br>項目: 項目パス: code<br>型: string<br>必須: true<br>NULL可否: false<br>制約: NOT_RUNNING・INVALID_ARGUMENT・OUTSIDE_FOLDER・STEP_FAILEDのどれか。<br>項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由と、命令の出力の末尾。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | runningの依頼だけが呼べる。出力先のフォルダの中に1つのWAVを作るほかは状態を変えない。 |

#### 声の道具：短い文をこの依頼の声でWAVにする（voice_speak）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as 作成のAI（接続の部品が起動したアプリの道具のサーバー）
  participant B as PCの中核：声の道具
  A->>B: arguments.textの文を1つのSSML（XMLの記号は文字参照にする）にし、arguments.outの場所に、依頼の声の参照でlocal-ttsのspeakを呼んで作る。outは出…
  alt ok WAVを作った。
    B-->>A: ok
  else speak_running 40秒で終わらず、中核で続いている。
    B-->>A: speak_running
  else tool_error 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。
    B-->>A: tool_error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF004"></a>
### 声の画面の値を読む（VoiceService.Page）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面：設定 › 声 |
| 呼出し先 | PCの中核：声の部品 |
| 通信経路 | Wailsの結び付けた関数（VoiceServiceの関数）。引数と戻り値はJSONで、バイト列はbase64の文字列になる。 |
| 入力と制約 | 入力は無い。 |
| 出力 | 性能（OS・中央処理装置・メモリ・GPUとそのメモリ）、勧めるエンジン、既定の声の参照、doctorのエンジンの一覧、登録した声、VOICEVOX ENGINEの版と話者を返す。local-ttsを使えなければerrorに理由を入れ、ほかの値は返す。 |
| エラーと終了値 | アプリの記録を読めないときだけエラーにする。 |
| 最大サイズ | 返す値は1MiBまでとする。 |
| 検査順 | 検査する入力は無い。 |
| 再送・重複 | 何度呼んでも、その時点の値を返す。 |
| 切断後の扱い | 画面を閉じても中核の処理は終わるまで続ける。結果は捨て、次に画面を開いたときに「声の画面の値を読む（VoiceService.Page）」で読み直す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | なし |
| 要求の欠落と未知項目 | 未知のキーは無視する。必須の欠落・null・型違いはエラーで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 値を返した。<br>項目: 項目パス: spec<br>型: object<br>必須: true<br>NULL可否: false<br>制約: os・arch・cpu・memoryGiB・gpu・vramGiB。<br>項目パス: recommended<br>型: object<br>必須: true<br>NULL可否: false<br>制約: engine・clone・reason。<br>項目パス: selection<br>型: object<br>必須: true<br>NULL可否: false<br>制約: 既定の声の参照を分けたもの（engine・voice・speaker・voicevoxUrl）。<br>項目パス: engines<br>型: array<br>必須: true<br>NULL可否: true<br>制約: doctorのengines。local-ttsを使えなければnull。<br>項目パス: voices<br>型: array<br>必須: true<br>NULL可否: true<br>制約: 登録した声。<br>項目パス: voicevoxSpeakers<br>型: array<br>必須: true<br>NULL可否: true<br>制約: VOICEVOX ENGINEが答えなければnull。<br>項目パス: error<br>型: string<br>必須: true<br>NULL可否: false<br>制約: local-ttsを使えない理由。使えれば空文字。<br>名前: error<br>意味と条件: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかと、どうすればよいかの文。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。 |

#### 声の画面の値を読む（VoiceService.Page）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面：設定 › 声
  participant B as PCの中核：声の部品
  A->>B: 入力は無い。
  alt ok 値を返した。
    B-->>A: ok
  else error 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。
    B-->>A: error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF005"></a>
### 使うエンジンと既定の声を保存する（VoiceService.Save）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面：設定 › 声 |
| 呼出し先 | PCの中核：声の部品 |
| 通信経路 | Wailsの結び付けた関数（VoiceServiceの関数）。引数と戻り値はJSONで、バイト列はbase64の文字列になる。 |
| 入力と制約 | selectionを受け、声の参照の文字列にしてapp_settingsのdefault_voiceに、voicevoxUrlをvoicevox_urlに、1つのトランザクションで保存する。 |
| 出力 | 戻り値は無い。 |
| エラーと終了値 | エンジンが選べないもの、声を作れないPCでvoxcpm2かomnivoice、声の名前の形が違う、話者のIDが負、VOICEVOXの場所が自分のPCの外のときはエラーにし、保存しない。 |
| 最大サイズ | 入力は1KiBまでとする。 |
| 検査順 | エンジン、声を作れるPCか（性能をまだ読めていないときは断らない）、声の名前の形、話者のID、VOICEVOXの場所（URLを解いて、httpで、ホストが127.0.0.1かlocalhostで、ポートがあり、利用者の名前と経路が無いか）、の順とする。本体の「プロジェクトを作る・直す」のvoiceも、このうち声の参照の形と、登録した声か話者が有るかを同じ規則で確かめる。VOICEVOX ENGINEが答えないときは、話者の有無を確かめずに形だけで保存する。録音から作った声も、local-ttsが答えないときは、登録した声かを確かめずに形だけで保存する（VOICEVOXと同じ）。 |
| 再送・重複 | 同じ値なら何度保存しても同じ結果になる。 |
| 切断後の扱い | 画面を閉じても中核の処理は終わるまで続ける。結果は捨て、次に画面を開いたときに「声の画面の値を読む（VoiceService.Page）」で読み直す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: selection.engine<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voxcpm2・omnivoice・voicevoxのどれか。<br>項目パス: selection.voice<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。<br>項目パス: selection.speaker<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: voicevoxの話者のID。0以上。ほかのエンジンでは使わない。<br>項目パス: selection.voicevoxUrl<br>型: string<br>必須: true<br>NULL可否: false<br>制約: http://127.0.0.1:ポート か http://localhost:ポート。文字の前方一致ではなくURLを解いて確かめる（http://127.0.0.1:1@外の住所/ を通さない）。 |
| 要求の欠落と未知項目 | 未知のキーは無視する。必須の欠落・null・型違いはエラーで返す。 |
| 応答の種類と項目 | 名前: saved<br>意味と条件: 保存した。<br>項目: なし<br>名前: error<br>意味と条件: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかと、どうすればよいかの文。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。保存は1つのトランザクションで、途中で止まっても前の値か新しい値のどちらかになる。 |

#### 使うエンジンと既定の声を保存する（VoiceService.Save）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面：設定 › 声
  participant B as PCの中核：声の部品
  A->>B: selectionを受け、声の参照の文字列にしてapp_settingsのdefault_voiceに、voicevoxUrlをvoicevox_urlに、1つのトランザクションで保存する。
  alt saved 保存した。
    B-->>A: saved
  else error 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。
    B-->>A: error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF006"></a>
### 試しに読む（VoiceService.Try）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面：設定 › 声 |
| 呼出し先 | PCの中核：声の部品 |
| 通信経路 | Wailsの結び付けた関数（VoiceServiceの関数）。引数と戻り値はJSONで、バイト列はbase64の文字列になる。 |
| 入力と制約 | textを1つのSSMLにし、selectionでlocal-ttsのspeakを呼び、一時のファイルのWAVを読んで返す。返した後に一時のファイルを消す。 |
| 出力 | WAVのバイト列（base64）を返す。 |
| エラーと終了値 | textが空か200文字を超えるとエラーにする。VOICEVOX ENGINEが答えないとき（合成の途中で止まったときを含む）はVOICEVOX_NOT_RUNNINGにし、local-ttsを使えないときのTTS_NOT_READYと分ける。speakが失敗すると、画面には日本語の文だけを返し、local-ttsの出力の末尾（1500文字）はログに残す。 |
| 最大サイズ | textは200文字まで、返すWAVは20MiBまでとし、speakは10分で打ち切る。 |
| 検査順 | text、selection、の順とする。 |
| 再送・重複 | 呼ぶたびに作り直す。 |
| 切断後の扱い | 画面を閉じても中核の処理は終わるまで続ける。結果は捨て、次に画面を開いたときに「声の画面の値を読む（VoiceService.Page）」で読み直す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: text<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1〜200文字。<br>項目パス: selection.engine<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voxcpm2・omnivoice・voicevoxのどれか。<br>項目パス: selection.voice<br>型: string<br>必須: true<br>NULL可否: false<br>制約: voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。<br>項目パス: selection.speaker<br>型: integer<br>必須: true<br>NULL可否: false<br>制約: voicevoxの話者のID。0以上。ほかのエンジンでは使わない。<br>項目パス: selection.voicevoxUrl<br>型: string<br>必須: true<br>NULL可否: false<br>制約: http://127.0.0.1:ポート か http://localhost:ポート。 |
| 要求の欠落と未知項目 | 未知のキーは無視する。必須の欠落・null・型違いはエラーで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: WAVを返した。<br>項目: 項目パス: wav<br>型: string<br>必須: true<br>NULL可否: false<br>制約: WAVのバイト列のbase64。<br>名前: error<br>意味と条件: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかと、どうすればよいかの文。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。 |

#### 試しに読む（VoiceService.Try）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面：設定 › 声
  participant B as PCの中核：声の部品
  A->>B: textを1つのSSMLにし、selectionでlocal-ttsのspeakを呼び、一時のファイルのWAVを読んで返す。返した後に一時のファイルを消す。
  alt ok WAVを返した。
    B-->>A: ok
  else error 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。
    B-->>A: error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF007"></a>
### 録音を確かめる（VoiceService.CheckRecording）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面：設定 › 声 |
| 呼出し先 | PCの中核：声の部品 |
| 通信経路 | Wailsの結び付けた関数（VoiceServiceの関数）。引数と戻り値はJSONで、バイト列はbase64の文字列になる。 |
| 入力と制約 | recordingをアプリのデータのフォルダのtmp/ttsの一時のフォルダに書き、FFmpegで24kHz・モノラル・16ビットのWAVにして、dataの大きさから長さを求める。一時のフォルダは返す前に消す。 |
| 出力 | 長さ（秒）を返す。 |
| エラーと終了値 | 拡張子が受けるもの（webm・mp4・m4a・wav・mp3・ogg・aac）でない、録音が空か20MiBを超える、FFmpegが変換できない、長さが5秒未満か30秒を超えるときはエラーにする。長さの誤りの文には測った長さを入れる。学習者のシェルでFFmpegが見つからないときと、シェルが答えないときはFFMPEG_NOT_READYにし、画面は題「録音を確かめる FFmpeg を使えません。」と説明「FFmpeg を入れてから、もう一度お試しください。入れてあるときは、ターミナルが開くかを確かめてください。」を示す。 |
| 最大サイズ | 録音は20MiBまで、FFmpegは60秒で打ち切る。 |
| 検査順 | 拡張子、大きさ、変換、長さ、の順とする。 |
| 再送・重複 | 同じ録音なら同じ長さを返す。 |
| 切断後の扱い | 画面を閉じても中核の処理は終わるまで続ける。結果は捨て、次に画面を開いたときに「声の画面の値を読む（VoiceService.Page）」で読み直す。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: recording<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 録音のバイト列のbase64。20MiBまで。<br>項目パス: ext<br>型: string<br>必須: true<br>NULL可否: false<br>制約: webm・mp4・m4a・wav・mp3・ogg・aacのどれか（先頭の.は除く）。 |
| 要求の欠落と未知項目 | 未知のキーは無視する。必須の欠落・null・型違いはエラーで返す。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 長さを返した。<br>項目: 項目パス: seconds<br>型: number<br>必須: true<br>NULL可否: false<br>制約: 5以上30以下。<br>名前: error<br>意味と条件: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかと、どうすればよいかの文。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を変えない。 |

#### 録音を確かめる（VoiceService.CheckRecording）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面：設定 › 声
  participant B as PCの中核：声の部品
  A->>B: recordingをアプリのデータのフォルダのtmp/ttsの一時のフォルダに書き、FFmpegで24kHz・モノラル・16ビットのWAVにして、dataの大きさから長さを求める。一時のフォル…
  alt ok 長さを返した。
    B-->>A: ok
  else error 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。
    B-->>A: error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF008"></a>
### 声を登録する（VoiceService.Add）

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの画面：設定 › 声 |
| 呼出し先 | PCの中核：声の部品 |
| 通信経路 | Wailsの結び付けた関数（VoiceServiceの関数）。引数と戻り値はJSONで、バイト列はbase64の文字列になる。 |
| 入力と制約 | 名前・話した内容・録音・拡張子・同意を受け、検査の後に録音をWAVにし、voice_registrationsにregisteringの行を書いてから、local-ttsのvoice addを呼ぶ。終わったら行をregisteredにし、確認の文のWAVを返す。 |
| 出力 | 名前・録音の長さ・使ったエンジン・確認の文のWAV（base64）を返す。 |
| エラーと終了値 | 同意がfalse、名前の形が違うか既にある（local-ttsの声かregisteringの行）、話した内容が空か500文字を超える、録音の形式か大きさか長さが違う、声を作れないPC、ほかの登録がregisteringのときは行を作らずにエラーにする。voice addが失敗すると行をfailedにし、local-ttsの出力の末尾を行のerrorとログに残して、画面には日本語の文だけを返す。 |
| 最大サイズ | 録音は20MiBまで、話した内容は500文字まで、voice addは10分で打ち切る（追加の提案）。 |
| 検査順 | 同意、名前の形、話した内容、録音の形式と大きさ、声を作れるPCか、録音の変換と長さ、名前の重複とほかの登録（1つの書込みのトランザクションで確かめて行を書く）、の順とする。 |
| 再送・重複 | 同じ名前で2回呼ぶと、2回目は名前が既にあるエラーになる。失敗した後は同じ名前で登録し直せる（failedの行を消して新しい行を作る）。 |
| 切断後の扱い | 画面を閉じても中核の処理は終わるまで続ける。結果は捨て、次に画面を開いたときに「声の画面の値を読む（VoiceService.Page）」で読み直す。 |
| 共通の状態 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 担当する責務 | [PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 要求の項目 | 項目パス: name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 英数字・-・_の1〜40文字。<br>項目パス: transcript<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 1〜500文字。録音で話した内容をそのまま書く。<br>項目パス: recording<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 録音のバイト列のbase64。20MiBまで。<br>項目パス: ext<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 「録音を確かめる（VoiceService.CheckRecording）」と同じ。<br>項目パス: consent<br>型: boolean<br>必須: true<br>NULL可否: false<br>制約: trueのときだけ受ける。自分の声か、本人の許可を得た声であることを学習者が確かめた。 |
| 要求の欠落と未知項目 | 未知のキーは無視する。必須の欠落・null・型違いはエラーで返す。 |
| 応答の種類と項目 | 名前: registered<br>意味と条件: 声を登録した。<br>項目: 項目パス: name<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 登録した名前。<br>項目パス: seconds<br>型: number<br>必須: true<br>NULL可否: false<br>制約: 録音の長さ。<br>項目パス: engine<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 確認の文を作ったエンジン（voxcpm2かomnivoice）。<br>項目パス: sample<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 確認の文のWAVのbase64。<br>名前: failed<br>意味と条件: voice addが失敗した。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかの日本語の文。local-ttsの出力の末尾は行のerrorとログに残し、ここには入れない。<br>名前: error<br>意味と条件: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 何が起きたかと、どうすればよいかの文。 |
| 応答と状態の対応 | 状態定義: [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない<br>現在状態: registering<br>応答名: registered<br>次状態: registered<br>遷移: [registering → registered（voice addが終わり、確認の文のWAVを読…）](common.md#TR001) — 行がregisteringのまま。 / state・updated_atを条件付きで更新する。 / 画面に確認の文を返す。<br>理由: 確認の文を受け取った。<br>状態定義: [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない<br>現在状態: registering<br>応答名: failed<br>次状態: failed<br>遷移: [registering → failed（voice addが失敗した、10分で打ち切った…）](common.md#TR002) — 行がregisteringのまま。 / state・error・updated_atを更新する。local-ttsが声を作り終えていれば、その声を消さずに残し、errorに書く。 / 画面に理由を返す。<br>理由: 理由を残す。 |
| 許可状態と権利と副作用 | 行を作る前の検査で断るときは状態を変えない。行はregisteringで作り、これは遷移ではない。voice addの結果で遷移する。 |

#### 声を登録する（VoiceService.Add）

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの画面：設定 › 声
  participant B as PCの中核：声の部品
  A->>B: 名前・話した内容・録音・拡張子・同意を受け、検査の後に録音をWAVにし、voice_registrationsにregisteringの行を書いてから、local-ttsのvoice addを…
  alt registered 声を登録した。
    B-->>A: registered
  else failed voice addが失敗した。
    B-->>A: failed
  else error 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。
    B-->>A: error
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF009"></a>
### local-ttsの命令を呼ぶ

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：声の部品 |
| 呼出し先 | local-tts（同梱） |
| 通信経路 | 子のプロセスの起動。uv run --quiet --project 展開先/tools local-tts [--config 一時の設定] 命令 引数 で呼ぶ（判断「local-ttsは、アプリの実行ファイルに同梱する（tools…」）。作業のフォルダは一時のフォルダで、環境変数NO_PROXYに127.0.0.1とlocalhostを足す。 |
| 入力と制約 | 命令はdoctor・plan・speak・voice addの4つである。speakは入力のSSMLの場所・--output・--force・--engine・--voice（voicevoxでは渡さない。モデルの声のときはdefaultを渡し、学習者の共有の設定のvoiceを使わせない。人が決めた（2026-12-13、#333の質問で答えた））を、voice addは名前・録音・--text-file・--no-preview・--engineを渡す。voicevoxのときは--configで話者の設定を渡す（判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」）。doctorには空の設定を--configで渡し、学習者の共有の設定（local-ttsのデータのフォルダのconfig.toml。ほかのlocal-ttsと共有し、同梱の版の知らないengineを持つことがある）を読ませない（人が決めた（2026-12-13、#333の質問で答えた））。 |
| 出力 | 終了値と標準出力を返す。doctorとplanは標準出力がJSONである。speakは--outputのWAVと、同じ名前の.jsonにaudio_seconds（長さ）・sample_rate・印（marks。SSMLのmarkのnameと、WAVの先頭からのサンプル数frame）を書く。voice addは作業のフォルダのoutputs/voice-名前.wavに確認の文を書く。 |
| エラーと終了値 | 終了値0を成功、0以外を失敗とし、標準エラーと標準出力の末尾1500文字を理由にする。起動できないときも失敗とする。 |
| 最大サイズ | 読む標準出力は1MiBまでとする。 |
| 検査順 | 呼ぶ側が引数を確かめてから呼ぶ。 |
| 再送・重複 | 自動で送り直さない。 |
| 切断後の扱い | 非該当。子のプロセスは呼ぶ側の打ち切りで止める。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。 |
| 要求の項目 | 項目パス: command<br>型: string<br>必須: true<br>NULL可否: false<br>制約: doctor・plan・speak・voice addのどれか。<br>項目パス: args<br>型: array<br>必須: true<br>NULL可否: false<br>制約: 命令ごとの引数。<br>項目パス: config<br>型: string<br>必須: false<br>NULL可否: true<br>制約: doctorと、voicevoxのspeakのときだけ。一時の設定の場所（doctorでは空の設定）。 |
| 要求の欠落と未知項目 | 中核が組み立てる。 |
| 応答の種類と項目 | 名前: succeeded<br>意味と条件: 終了値0で終わった。<br>項目: 項目パス: stdout<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 標準出力。<br>名前: exited_nonzero<br>意味と条件: 0以外で終わったか起動できなかった。<br>項目: 項目パス: exit_code<br>型: integer<br>必須: true<br>NULL可否: true<br>制約: 終了値。起動できないときはnull。<br>項目パス: tail<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 出力の末尾。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない。呼ぶ側が結果で状態を変える。 |

#### local-ttsの命令を呼ぶ

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：声の部品
  participant B as local-tts（同梱）
  A->>B: 命令はdoctor・plan・speak・voice addの4つである。speakは入力のSSMLの場所・--output・--force・--engine・--voice（voicevox…
  alt succeeded 終了値0で終わった。
    B-->>A: succeeded
  else exited_nonzero 0以外で終わったか起動できなかった。
    B-->>A: exited_nonzero
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<a id="IF010"></a>
### VOICEVOX ENGINEの版と話者を読む

| 項目 | 内容 |
| --- | --- |
| 呼出し元 | PCの中核：声の部品 |
| 呼出し先 | VOICEVOX ENGINE（学習者が起動） |
| 通信経路 | HTTPのGET /version と GET /speakers。プロキシを通さず、5秒で打ち切る。 |
| 入力と制約 | 場所はapp_settingsのvoicevox_url（既定 http://127.0.0.1:50021）。 |
| 出力 | 版の文字列と、話者（キャラクター名・スタイルの名前・ID）の一覧を返す。stylesのtypeがtalkか無いものだけを残し、表記の表から作った表記を付ける。非営利だけで使えるキャラクター（No.7とユーレイちゃん）には、そのことを示す印を付ける。 |
| エラーと終了値 | GET /versionとGET /speakersにVOICEVOX ENGINEが答えないとき（つながらないときと打ち切り）と、200以外の答えは失敗とする。この失敗の扱いは呼ぶ関数ごとに分ける。試しに読む（VoiceService.Try）はVOICEVOX_NOT_RUNNINGを返す。声の画面の値を読む（VoiceService.Page）はエラーにせず、版と話者を空にして返す。使うエンジンと既定の声を保存する（VoiceService.Save）は、話者を確かめずに形だけで保存する。 |
| 最大サイズ | 応答は4MiBまで読む。 |
| 検査順 | /version、/speakers、の順とする。 |
| 再送・重複 | 画面を開くたびと「確かめ直す」で読む。 |
| 切断後の扱い | 打ち切りで失敗とする。 |
| 共通の状態 | なし |
| 担当する責務 | [PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[VOICEVOX ENGINE（学習者が起動）](common.md#M005) — 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。 |
| 要求の項目 | 項目パス: baseUrl<br>型: string<br>必須: true<br>NULL可否: false<br>制約: http://127.0.0.1:ポート か http://localhost:ポート。 |
| 要求の欠落と未知項目 | 中核が組み立てる。 |
| 応答の種類と項目 | 名前: ok<br>意味と条件: 答えた。<br>項目: 項目パス: version<br>型: string<br>必須: true<br>NULL可否: false<br>制約: VOICEVOX ENGINEの版。<br>項目パス: speakers<br>型: array<br>必須: true<br>NULL可否: false<br>制約: id・character・style・credit。<br>名前: not_running<br>意味と条件: つながらないか200以外。<br>項目: 項目パス: message<br>型: string<br>必須: true<br>NULL可否: false<br>制約: 理由。 |
| 応答と状態の対応 | なし |
| 許可状態と権利と副作用 | 状態を持たない。 |

#### VOICEVOX ENGINEの版と話者を読む

要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant A as PCの中核：声の部品
  participant B as VOICEVOX ENGINE（学習者が起動）
  A->>B: 場所はapp_settingsのvoicevox_url（既定 http://127.0.0.1:50021）。
  alt ok 答えた。
    B-->>A: ok
  else not_running つながらないか200以外。
    B-->>A: not_running
  end
```

</details>


要求と応答候補を示す。altは応答の選択肢であり、全候補を順次返す意味ではない。入力検査・エラー・状態条件は同じ項目の表にある。
