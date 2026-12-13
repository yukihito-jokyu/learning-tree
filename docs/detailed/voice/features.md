<!-- generated-by: write-detailed-design-document; body-sha256: a5ddc3118f4ba8ab3ddf9df1f3b83305a01c7219f919962147a1282085dc5688 -->
# 機能ごとの詳細

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **WAV**: 音声のファイルの形式。
- **MP3**: 音声のファイルの形式。
- **M4A**: 音声のファイルの形式。
- **MP4**: 動画のファイルの形式。
- **URL**: Webの住所。
- **XML**: データを書く形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。

[入口に戻る](README.md)

開始条件から保存と結果までを追い、異常時の回復と確認方法へつなぐ。

## 機能

<a id="F001"></a>
## 作成のAIに声の道具を渡す

### 目的と根拠

作成のAIが、local-ttsのスキルを読まずに、この依頼の声を確かめ、読みを試せるようにする。
[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。
[PCの中核：声の道具](common.md#M003) — 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

### 開始条件と入力

作成の依頼がrunningで、中核が依頼の出力先と声の参照を持っている。
作成のAIがlearning-treeの道具のサーバーにつながっている。
[声の道具：この依頼の声と使える声を返す（voice_list）](interfaces.md#IF001) — 引数は無い。依頼のIDから声の参照を引き、local-ttsのdoctor、声のフォルダ、VOICEVOX ENGINEの/speakersを読む。 / textの内容に、current（声の参照）・recommended（エンジン・録音から作れるか・理由）・engines（名前・準備・録音から作れるか）・voices（名前・長さ・登録の日時・文字起こしの先頭40文字）・voicevoxSpeakers（ID・キャラクター名・スタイル・表記）をJSONで返す。VOICEVOX ENGINEが答えなければ、話者を省いてnotesにその旨を書く。 / 鍵が合わないとUNAUTHORIZED、依頼がrunningでないとNOT_RUNNING、local-ttsのdoctorが失敗するとTTS_NOT_READY、呼出しの本文が132KiBを超えるか形が違うとINVALID_ARGUMENTを返す（本体の「作成のAIにアプリの道具を提供する」の一覧と同じ）。 / 入力: tool: string 必須 NULL不可, voice_list・voice_plan・voice_speakのどれか。 / 応答: ok: 一覧を返した。 (content: array 必須 NULL不可, textの内容1つ。JSONの文字列。) / tool_error: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。 (code: string 必須 NULL不可, NOT_RUNNING・TTS_NOT_READY・INVALID_ARGUMENTのどれか。; message: string 必須 NULL不可, 理由と、命令の出力の末尾。) / 最大サイズ: 返す文字は64KiBまでとする。<br>[声の道具：SSMLの区切りを確かめる（voice_plan）](interfaces.md#IF002) — arguments.ssmlのSSMLを一時のファイルに書き、local-ttsのplanを呼ぶ。声を作らない。 / textの内容に、planのJSON（発話の区間・間・印）をそのまま返す。 / 鍵が合わないとUNAUTHORIZED、ssmlが無いか空ならINVALID_ARGUMENT、ssmlが64KiBを超えるとINVALID_ARGUMENT、planが失敗するか打ち切られるか、答えが64KiBを超えるとSTEP_FAILEDを返す。 / 入力: tool: string 必須 NULL不可, voice_list・voice_plan・voice_speakのどれか。 / arguments.ssml: string 必須 NULL不可, 1文字以上、64KiBまで。 / 応答: ok: 区切りを返した。 (content: array 必須 NULL不可, textの内容1つ。planのJSON。) / tool_error: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。 (code: string 必須 NULL不可, NOT_RUNNING・INVALID_ARGUMENT・STEP_FAILEDのどれか。; message: string 必須 NULL不可, 理由と、命令の出力の末尾。) / 最大サイズ: ssmlは64KiBまで（ssmlそのもののバイト数で数える。JSONにしたとき2倍を超える送り方では、64KiB以下でも本文の上限の132KiBで断られることがある）、返す文字は64KiBまでとする（人が決めた、2026-12-07、PR #186）。<br>[声の道具：短い文をこの依頼の声でWAVにする（voice_speak）](interfaces.md#IF003) — arguments.textの文を1つのSSML（XMLの記号は文字参照にする）にし、arguments.outの場所に、依頼の声の参照でlocal-ttsのspeakを呼んで作る。outは出力先のフォルダからの相対パスで、.wavで終える。 / 40秒までに終われば、textの内容に、出力先のフォルダからの相対パス・長さ（秒）・エンジン・声の名前か話者のIDをJSONで返す。40秒で終わらなければ「作成中」の文を返し、中核で作業を続ける。 / 鍵が合わないとUNAUTHORIZED、textが無いか空か300文字を超えるとINVALID_ARGUMENT、outが.wavで終わらないとINVALID_ARGUMENT、outが出力先のフォルダの外（..・絶対パス・外へのシンボリックリンク）を指すとOUTSIDE_FOLDER、その動画の声をdeck_voiceで作成中ならBUSY、local-ttsを使えないとTTS_NOT_READY、speakが失敗するとSTEP_FAILEDを返す。40秒で終わらなければ、エラーではなくspeak_running（経過の秒数と、同じ引数で呼び直すことを書いた文）を返す（本体の「作成のAIにアプリの道具を提供する」のvoice_runningと同じ）。 / 入力: tool: string 必須 NULL不可, voice_list・voice_plan・voice_speakのどれか。 / arguments.text: string 必須 NULL不可, 1〜300文字。 / arguments.out: string 必須 NULL不可, 出力先のフォルダからの相対パス。.wavで終える。 / 応答: ok: WAVを作った。 (content: array 必須 NULL不可, textの内容1つ。out・seconds・engine・voice・speakerのJSON。) / speak_running: 40秒で終わらず、中核で続いている。 (content: array 必須 NULL不可, 「作成中」と、同じ引数で呼び直すことを書いたtextの内容1つ。) / tool_error: 検査に通らなかったか命令が失敗した。isError=trueの内容で返す。 (code: string 必須 NULL不可, NOT_RUNNING・INVALID_ARGUMENT・OUTSIDE_FOLDER・STEP_FAILEDのどれか。; message: string 必須 NULL不可, 理由と、命令の出力の末尾。) / 最大サイズ: textは300文字まで（Unicodeの文字の数で数え、空白だけの文は空とみなす）、outは1000文字まで（deck_のデッキの相対パスと同じ）、返す文字は64KiBまでとする（追加の提案）。この大きさの引数は、呼出しの本文の上限（本体の「作成のAIにアプリの道具を提供する」の132KiB）に収まる（#42）。

### 処理の流れ

1. 道具の一覧に、本体の道具（guideとdeck_で始まる道具）に加えて、voice_list・voice_plan・voice_speakを返す。どれもアプリの道具なので、許可の要求は自動で許される。
2. voice_listは、依頼の声の参照、勧めるエンジンと理由、エンジンごとの準備（voxcpm2とomnivoiceはinstalledとmodel、voicevoxはVOICEVOX ENGINEが答えるか）、登録した声（名前・長さ・文字起こしの先頭40文字）、VOICEVOXの話者と表記を返す（「声の道具：この依頼の声と使える声を返す（voice_list）」）。
3. voice_planは、SSMLを一時のファイルに書いてlocal-ttsのplanを呼び、区切り・間・印のJSONを返す。声を作らないので数秒で終わる（「声の道具：SSMLの区切りを確かめる（voice_plan）」）。
4. voice_speakは、出力先のフォルダの中の.wavの場所を確かめ、文を1つのSSMLにして、依頼の声の参照でlocal-ttsのspeakを呼ぶ。40秒で終わらなければ「作成中」を返して中核で続け、同じ依頼・同じ場所・同じ文の呼び直しでは同じ作業を待つ。同じ場所に違う文が来たら前の作業を止め、片付けを待ってから作り直す。依頼の実行が終わるか取り消されたら、続けている作業を止めて結果を捨てる（人が決めた、2026-12-07、PR #189）（「声の道具：短い文をこの依頼の声でWAVにする（voice_speak）」、並行制御「中核が続けているvoice_speakの作業の一覧」）。
なし
なし

#### 作成のAIに声の道具を渡す

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: 作成の依頼がrunningで、中核が依頼の出力先と声の参照を持っている。 / 作成のAIがlearning-treeの道具のサーバーにつながっている。"]
  n1["道具の一覧に、本体の道具（guideとdeck_で始まる道具）に加えて、voice_list・voice_plan・voice_speakを返す。どれもアプリの道具なので、許可の要求は自動で許…"]
  n2["voice_listは、依頼の声の参照、勧めるエンジンと理由、エンジンごとの準備（voxcpm2とomnivoiceはinstalledとmodel、voicevoxはVOICEVOX ENG…"]
  n3["voice_planは、SSMLを一時のファイルに書いてlocal-ttsのplanを呼び、区切り・間・印のJSONを返す。声を作らないので数秒で終わる（「声の道具：SSMLの区切りを確かめる…"]
  n4["voice_speakは、出力先のフォルダの中の.wavの場所を確かめ、文を1つのSSMLにして、依頼の声の参照でlocal-ttsのspeakを呼ぶ。40秒で終わらなければ「作成中」を返して…"]
  n5["結果: 作成のAIは、声の参照と使える声を知り、読みの不安な文を試しにWAVにできる。WAVは出力先のフォルダの中にだけできる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

作成のAIは、声の参照と使える声を知り、読みの不安な文を試しにWAVにできる。WAVは出力先のフォルダの中にだけできる。
なし

### 異常・競合・中断

依頼がrunningでなければNOT_RUNNING、local-ttsを使えなければTTS_NOT_READY、命令が失敗すればSTEP_FAILEDを返す。作成のAIはTTS_NOT_READYで作成をやめ、理由を答えに書く。中核は、声の道具がTTS_NOT_READYを返し、deck_voiceで声を作れないまま作成のAIが作り終えたら、依頼を失敗にし、声を作れなかったことを作成キューに示す（人が決めた（2026-12-12、#311）。本体の「作成の処理役が依頼を1本ずつ処理する」の7）。
[voice_speakの作業を中核で続けている間に、PCアプリが…](recovery.md#RC002) — 作業の一覧は消える。依頼はアプリが止まったことで本体の回復により失敗になる。 / 本体の作成キューに失敗と理由を示す。
[作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…](evidence.md#U003) — 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモリが足りない）。別のエンジンが同時に動くとメモリはいくつ要るか。 / 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったときも待つだけで失敗しないかと、そのときのメモリが確かめられること。 / 検証: voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこのMac（メモリ32GiB）で試した結果: voxcpm2で12文の長い原稿を作っている途中の25秒目に、voxcpm2の1文とomnivoiceの1文を同時に頼んだ。どちらも失敗せず、omnivoiceは51秒（エンジンの起動を含む）、voxcpm2は63秒で終わった。同じエンジンへの頼みは断られず、前の作業を待って作られたと見られる。空きメモリの割合は最も低いときで23%だった。この間、別のプロジェクトも同じvoxcpm2のサーバーで声を作っていたため、時間は参考の値である。声の登録（voice add）の重なりは試していない。

### 確認方法

[runningの作成の依頼があり、依頼の声の参照がvoxcpm2…](verification.md#C001) — runningの作成の依頼があり、依頼の声の参照がvoxcpm2:learnerで、local-ttsにその声がある。 / 作成のAIがvoice_listを呼び、続けてvoice_speakをtext=「こんにちは、声の道具の確認です。」、out=voice/check.wavで呼ぶ。 / voice_listのcurrentがvoxcpm2とlearnerで、voice_speakは出力先のフォルダのvoice/check.wavに1秒以上のWAVを作り、その長さを返す。作成のAIの文脈にlocal-ttsのSKILL.mdは入らない。<br>[runningの作成の依頼があり、出力先のフォルダの中に、外のフ…](verification.md#C002) — runningの作成の依頼があり、出力先のフォルダの中に、外のフォルダを指すシンボリックリンクlinkがある。 / voice_speakをoutに ../x.wav、/tmp/x.wav、link/x.wav、link/new/x.wav の4通りで呼ぶ。 / 4通りともOUTSIDE_FOLDERを返し、外のフォルダにファイルもフォルダもできない。<br>[runningの作成の依頼があり、エンジンのサーバーが止まってい…](verification.md#C003) — runningの作成の依頼があり、エンジンのサーバーが止まっていて、初めの合成に40秒より長くかかる。 / voice_speakを呼び、「作成中」が返ったら同じ引数ですぐ呼び直す。その後、同じ引数でもう一度呼ぶ。 / 1回目は「作成中」を返す。2回目は新しい作業を始めず1回目の作業の結果を返す。3回目は作り直す。依頼を取り消すかPCアプリを止めると、出力先のフォルダに作りかけのWAVは残らない。

<a id="F002"></a>
## 声の画面で、使うエンジンと声を選び、試しに聞く

### 目的と根拠

学習者が、このPCで使えるエンジンと声を知り、既定の声を選べるようにする。
[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。
[PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。<br>[VOICEVOX ENGINE（学習者が起動）](common.md#M005) — 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

### 開始条件と入力

PCアプリが起動し、中核が性能と勧めるエンジンを持っている（「PCの性能を調べてエンジンを勧める」）。
[声の画面の値を読む（VoiceService.Page）](interfaces.md#IF004) — 入力は無い。 / 性能（OS・中央処理装置・メモリ・GPUとそのメモリ）、勧めるエンジン、既定の声の参照、doctorのエンジンの一覧、登録した声、VOICEVOX ENGINEの版と話者を返す。local-ttsを使えなければerrorに理由を入れ、ほかの値は返す。 / アプリの記録を読めないときだけエラーにする。 / 入力:  / 応答: ok: 値を返した。 (spec: object 必須 NULL不可, os・arch・cpu・memoryGiB・gpu・vramGiB。; recommended: object 必須 NULL不可, engine・clone・reason。; selection: object 必須 NULL不可, 既定の声の参照を分けたもの（engine・voice・speaker・voicevoxUrl）。; engines: array 必須 NULL可, doctorのengines。local-ttsを使えなければnull。; voices: array 必須 NULL可, 登録した声。; voicevoxSpeakers: array 必須 NULL可, VOICEVOX ENGINEが答えなければnull。; error: string 必須 NULL不可, local-ttsを使えない理由。使えれば空文字。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 返す値は1MiBまでとする。<br>[使うエンジンと既定の声を保存する（VoiceService.Save）](interfaces.md#IF005) — selectionを受け、声の参照の文字列にしてapp_settingsのdefault_voiceに、voicevoxUrlをvoicevox_urlに、1つのトランザクションで保存する。 / 戻り値は無い。 / エンジンが選べないもの、声を作れないPCでvoxcpm2かomnivoice、声の名前の形が違う、話者のIDが負、VOICEVOXの場所が自分のPCの外のときはエラーにし、保存しない。 / 入力: selection.engine: string 必須 NULL不可, voxcpm2・omnivoice・voicevoxのどれか。 / selection.voice: string 必須 NULL不可, voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。 / selection.speaker: integer 必須 NULL不可, voicevoxの話者のID。0以上。ほかのエンジンでは使わない。 / selection.voicevoxUrl: string 必須 NULL不可, http://127.0.0.1:ポート か http://localhost:ポート。文字の前方一致ではなくURLを解いて確かめる（http://127.0.0.1:1@外の住所/ を通さない）。 / 応答: saved: 保存した。 () / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 入力は1KiBまでとする。<br>[試しに読む（VoiceService.Try）](interfaces.md#IF006) — textを1つのSSMLにし、selectionでlocal-ttsのspeakを呼び、一時のファイルのWAVを読んで返す。返した後に一時のファイルを消す。 / WAVのバイト列（base64）を返す。 / textが空か200文字を超えるとエラーにする。VOICEVOX ENGINEが答えないとき（合成の途中で止まったときを含む）はVOICEVOX_NOT_RUNNINGにし、local-ttsを使えないときのTTS_NOT_READYと分ける。speakが失敗すると、画面には日本語の文だけを返し、local-ttsの出力の末尾（1500文字）はログに残す。 / 入力: text: string 必須 NULL不可, 1〜200文字。 / selection.engine: string 必須 NULL不可, voxcpm2・omnivoice・voicevoxのどれか。 / selection.voice: string 必須 NULL不可, voxcpm2とomnivoiceでは登録した声の名前か空文字（モデルの声）。voicevoxでは空文字。 / selection.speaker: integer 必須 NULL不可, voicevoxの話者のID。0以上。ほかのエンジンでは使わない。 / selection.voicevoxUrl: string 必須 NULL不可, http://127.0.0.1:ポート か http://localhost:ポート。 / 応答: ok: WAVを返した。 (wav: string 必須 NULL不可, WAVのバイト列のbase64。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: textは200文字まで、返すWAVは20MiBまでとし、speakは10分で打ち切る。

### 処理の流れ

1. 設定の画面（本体の「設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）」）の「既定の値」の区画の「声を作る・選ぶ」から「設定 › 声」の画面を開く。画面の上の「設定に戻る」で設定の画面へ戻る。画面は「声の画面の値を読む（VoiceService.Page）」で性能・勧めるエンジン・既定の声の参照・エンジンの状態・登録した声・VOICEVOXの話者を読む。local-ttsを使えないときも画面を開き、理由を示す。
2. 使うエンジンを選ぶと、既定の声の参照のエンジンを変えて「使うエンジンと既定の声を保存する（VoiceService.Save）」で保存する。voxcpm2とomnivoiceの間では声の名前を保ち、voicevoxに変えると話者のIDにする。声を作れないPCではvoxcpm2とomnivoiceを選べない。
3. VOICEVOXを選んでいて、VOICEVOX ENGINEが答えないときは「VOICEVOXが起動していません」と「確かめ直す」を示す。答えるときは話者を選ばせ、その話者の表記を示す。
4. 登録した声の「聞く」と、VOICEVOXの「試しに聞く」は、200文字までの試しの文を「試しに読む（VoiceService.Try）」で読ませ、返ったWAVを画面で再生する。「既定にする」はその声の参照を「使うエンジンと既定の声を保存する（VoiceService.Save）」で保存する。
なし
なし

#### 声の画面で、使うエンジンと声を選び、試しに聞く

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリが起動し、中核が性能と勧めるエンジンを持っている（「PCの性能を調べてエンジンを勧める」）。"]
  n1["設定の画面（本体の「設定（表示・作業フォルダ・作成のAI・既定の値・スマホから頼む・YouTube・取り次ぎ役）」）の「既定の値」の区画の「声を作る・選ぶ」から「設定 › 声」の画面を開く。画…"]
  n2["使うエンジンを選ぶと、既定の声の参照のエンジンを変えて「使うエンジンと既定の声を保存する（VoiceService.Save）」で保存する。voxcpm2とomnivoiceの間では声の名前を…"]
  n3["VOICEVOXを選んでいて、VOICEVOX ENGINEが答えないときは「VOICEVOXが起動していません」と「確かめ直す」を示す。答えるときは話者を選ばせ、その話者の表記を示す。"]
  n4["登録した声の「聞く」と、VOICEVOXの「試しに聞く」は、200文字までの試しの文を「試しに読む（VoiceService.Try）」で読ませ、返ったWAVを画面で再生する。「既定にする」は…"]
  n5["結果: 既定の声の参照がapp_settingsのdefault_voiceに保存され、次に作るプロジェクトの声になる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

既定の声の参照がapp_settingsのdefault_voiceに保存され、次に作るプロジェクトの声になる。
[設定 › 声（PCアプリ）](ui.md#UI001) — 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 / 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。

### 異常・競合・中断

保存の検査に通らなければ理由を示し、値を変えない。試しの読み上げが失敗すれば、何が起きたかの文を示し、local-ttsの出力の末尾はログに残す。
なし
[作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…](evidence.md#U003) — 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモリが足りない）。別のエンジンが同時に動くとメモリはいくつ要るか。 / 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったときも待つだけで失敗しないかと、そのときのメモリが確かめられること。 / 検証: voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこのMac（メモリ32GiB）で試した結果: voxcpm2で12文の長い原稿を作っている途中の25秒目に、voxcpm2の1文とomnivoiceの1文を同時に頼んだ。どちらも失敗せず、omnivoiceは51秒（エンジンの起動を含む）、voxcpm2は63秒で終わった。同じエンジンへの頼みは断られず、前の作業を待って作られたと見られる。空きメモリの割合は最も低いときで23%だった。この間、別のプロジェクトも同じvoxcpm2のサーバーで声を作っていたため、時間は参考の値である。声の登録（voice add）の重なりは試していない。

### 確認方法

[声を作れるPCで、声の画面を開いている](verification.md#C004) — 声を作れるPCで、声の画面を開いている。 / エンジンをOmniVoiceに変え、声の一覧のmy-voiceの「既定にする」を押し、PCアプリを開き直す。 / app_settingsのdefault_voiceがomnivoice:my-voiceになり、開き直しても画面はOmniVoiceとmy-voiceの既定を示す。<br>[VOICEVOXを選んでいて、VOICEVOX ENGINEが起…](verification.md#C005) — VOICEVOXを選んでいて、VOICEVOX ENGINEが起動していない。 / 声の画面を開き、VOICEVOX ENGINEを起動してから「確かめ直す」を押し、話者を選んで「試しに聞く」を押す。 / 初めは「VOICEVOXが起動していません」と「確かめ直す」が出る。確かめ直すと話者の一覧と表記が出て、試しの文のWAVが再生される。<br>[作成キューの依頼が、voxcpm2で長い原稿の声を作っている](verification.md#C014) — 作成キューの依頼が、voxcpm2で長い原稿の声を作っている。 / 声の画面で登録した声の「聞く」を押し、続けて声を登録する。 / 試しの読み上げは断られず、同じエンジンの前の作業が終わるまで待ってから作られ、画面は読ませている間いつも「試しの文を読ませています。ほかの声を作っているときは、終わるまで待ちます。」と示す。作成キューの依頼は失敗しない。

<a id="F003"></a>
## 録音から声を登録する

### 目的と根拠

学習者が、自分の声か許可を得た声を、PCの中だけで登録できるようにする。
[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。<br>[requirement/requirement-document.md の931行目](evidence.md#S001) — - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）
[PCの画面：設定 › 声](common.md#M001) — 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。<br>[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

[requirement/requirement-document.md の931行目](evidence.md#S001)

> - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）

出典: [docs/requirement/requirement-document.md 931行目](../../requirement/requirement-document.md#L931)

### 開始条件と入力

このPCが録音から声を作れる（勧めるエンジンがvoxcpm2かomnivoice）。
ほかの声の登録がregisteringでない（並行制御「voice_registrationsの名前と、register…」）。
[録音を確かめる（VoiceService.CheckRecording）](interfaces.md#IF007) — recordingをアプリのデータのフォルダのtmp/ttsの一時のフォルダに書き、FFmpegで24kHz・モノラル・16ビットのWAVにして、dataの大きさから長さを求める。一時のフォルダは返す前に消す。 / 長さ（秒）を返す。 / 拡張子が受けるもの（webm・mp4・m4a・wav・mp3・ogg・aac）でない、録音が空か20MiBを超える、FFmpegが変換できない、長さが5秒未満か30秒を超えるときはエラーにする。長さの誤りの文には測った長さを入れる。学習者のシェルでFFmpegが見つからないときと、シェルが答えないときはFFMPEG_NOT_READYにし、画面は題「録音を確かめる FFmpeg を使えません。」と説明「FFmpeg を入れてから、もう一度お試しください。入れてあるときは、ターミナルが開くかを確かめてください。」を示す。 / 入力: recording: string 必須 NULL不可, 録音のバイト列のbase64。20MiBまで。 / ext: string 必須 NULL不可, webm・mp4・m4a・wav・mp3・ogg・aacのどれか（先頭の.は除く）。 / 応答: ok: 長さを返した。 (seconds: number 必須 NULL不可, 5以上30以下。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 録音は20MiBまで、FFmpegは60秒で打ち切る。<br>[声を登録する（VoiceService.Add）](interfaces.md#IF008) — 名前・話した内容・録音・拡張子・同意を受け、検査の後に録音をWAVにし、voice_registrationsにregisteringの行を書いてから、local-ttsのvoice addを呼ぶ。終わったら行をregisteredにし、確認の文のWAVを返す。 / 名前・録音の長さ・使ったエンジン・確認の文のWAV（base64）を返す。 / 同意がfalse、名前の形が違うか既にある（local-ttsの声かregisteringの行）、話した内容が空か500文字を超える、録音の形式か大きさか長さが違う、声を作れないPC、ほかの登録がregisteringのときは行を作らずにエラーにする。voice addが失敗すると行をfailedにし、local-ttsの出力の末尾を行のerrorとログに残して、画面には日本語の文だけを返す。 / 入力: name: string 必須 NULL不可, 英数字・-・_の1〜40文字。 / transcript: string 必須 NULL不可, 1〜500文字。録音で話した内容をそのまま書く。 / recording: string 必須 NULL不可, 録音のバイト列のbase64。20MiBまで。 / ext: string 必須 NULL不可, 「録音を確かめる（VoiceService.CheckRecording）」と同じ。 / consent: boolean 必須 NULL不可, trueのときだけ受ける。自分の声か、本人の許可を得た声であることを学習者が確かめた。 / 応答: registered: 声を登録した。 (name: string 必須 NULL不可, 登録した名前。; seconds: number 必須 NULL不可, 録音の長さ。; engine: string 必須 NULL不可, 確認の文を作ったエンジン（voxcpm2かomnivoice）。; sample: string 必須 NULL不可, 確認の文のWAVのbase64。) / failed: voice addが失敗した。 (message: string 必須 NULL不可, 何が起きたかの日本語の文。local-ttsの出力の末尾は行のerrorとログに残し、ここには入れない。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 録音は20MiBまで、話した内容は500文字まで、voice addは10分で打ち切る（追加の提案）。

### 処理の流れ

1. 画面は「録音する」でgetUserMediaとMediaRecorderで録音し、30秒で自動で止める。「ファイルを選ぶ」ではWAV・MP3・M4Aなどの音声のファイルを受ける。どちらも、受けたら「録音を確かめる（VoiceService.CheckRecording）」で中核に渡し、WAVにした長さを示す。5秒未満と30秒を超えるものは理由を示して断る。
2. 読み上げる文の例を示し、「この文を『話した内容』に入れる」で話した内容の欄に入れられる。話した内容・声の名前・同意の確認がそろい、長さを確かめた録音があるときだけ「声を作る」を押せる。
3. 「声を作る」で、画面は録音・拡張子・話した内容・名前・同意を「声を登録する（VoiceService.Add）」で送る。中核は検査の後、録音をWAVにし直して長さを確かめ、voice_registrationsにregisteringの行を同意の日時と同意の文とともに書いてから、local-ttsのvoice addを呼ぶ（「local-ttsの命令を呼ぶ」）。
4. voice addが終わると、確認の文のWAVを読んで行をregisteredにし（遷移「registering → registered（voice addが終わり、確認の文のWAVを読…）」）、確認の文を画面に返す。画面は「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗すると行をfailedにして理由を残す（遷移「registering → failed（voice addが失敗した、10分で打ち切った…）」）。
[voice_registrations](data.md#T001) — 声の登録と、その同意の記録を持つ。録音と声の本体はlocal-ttsのデータのフォルダにあり、ここには置かない。 / 1行ずつ更新する。行の作成は検査とともに1つの書込みのトランザクション（BEGIN IMMEDIATE）で行う。 / 同じ名前で登録し直すときだけ、その名前のfailedの行か、声がlocal-ttsに無くなったregisteredの行を、新しい行を作るのと同じトランザクションで消す。ほかは削除しない（local-ttsの声がある間は同意の記録として残す）。
[声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない

#### 録音から声を登録する

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: このPCが録音から声を作れる（勧めるエンジンがvoxcpm2かomnivoice）。 / ほかの声の登録がregisteringでない（並行制御「voice_registrations…"]
  n1["画面は「録音する」でgetUserMediaとMediaRecorderで録音し、30秒で自動で止める。「ファイルを選ぶ」ではWAV・MP3・M4Aなどの音声のファイルを受ける。どちらも、受け…"]
  n2["読み上げる文の例を示し、「この文を『話した内容』に入れる」で話した内容の欄に入れられる。話した内容・声の名前・同意の確認がそろい、長さを確かめた録音があるときだけ「声を作る」を押せる。"]
  n3["「声を作る」で、画面は録音・拡張子・話した内容・名前・同意を「声を登録する（VoiceService.Add）」で送る。中核は検査の後、録音をWAVにし直して長さを確かめ、voice_regi…"]
  n4["voice addが終わると、確認の文のWAVを読んで行をregisteredにし（遷移「registering → registered（voice addが終わり、確認の文のWAVを読…）…"]
  n5["結果: local-ttsのデータのフォルダに声（名前.wavと名前.json）ができ、登録の記録がregisteredになる。録音と一時のファイルは消える。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G001"></a>

#### 声を登録する順序

録音の確かめから登録までの順序を示す。検査の順と失敗の扱いは「録音を確かめる（VoiceService.CheckRecording）」と「声を登録する（VoiceService.Add）」、回復は回復「声の登録の途中で、PCアプリかOSが止まった」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant UI as 声の画面
  participant Core as 中核
  participant FF as FFmpeg
  participant DB as アプリの記録
  participant TTS as local-tts
  UI->>Core: CheckRecording 録音
  Core->>FF: WAVにする
  FF-->>Core: 長さ
  Core-->>UI: 長さ 5〜30秒
  UI->>Core: Add 名前 内容 録音 同意
  Core->>DB: registeringの行と同意
  Core->>TTS: voice add
  TTS-->>Core: 確認の文のWAV
  Core->>DB: registered
  Core-->>UI: 確認の文
```

</details>


録音の確かめから登録までの順序を示す。検査の順と失敗の扱いは「録音を確かめる（VoiceService.CheckRecording）」と「声を登録する（VoiceService.Add）」、回復は回復「声の登録の途中で、PCアプリかOSが止まった」にある。

> 「録音から声を登録する」 — 学習者が、自分の声か許可を得た声を、PCの中だけで登録できるようにする。

### 結果

local-ttsのデータのフォルダに声（名前.wavと名前.json）ができ、登録の記録がregisteredになる。録音と一時のファイルは消える。
[設定 › 声（PCアプリ）](ui.md#UI001) — 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 / 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。

### 異常・競合・中断

同意が無い・名前が正しくないか既にある・録音の形式か長さが違う・声を作れないPCのときは、行を作らずに理由を返す。voice addが失敗したときは行をfailedにし、画面には日本語の文を示して、local-ttsの出力の末尾は行のerrorとログに残す。
[声の登録の途中で、PCアプリかOSが止まった](recovery.md#RC001) — 起動の回復で、処理役と画面の受付を始める前に、registeringの行ごとにlocal-ttsの声のフォルダを見て、声があれば遷移「registering → registered（起動の回復で、local-ttsの声のフォルダに…）」でregistered、無ければ遷移「registering → failed（起動の回復で、local-ttsの声のフォルダに…）」でfailedにする。 / 声の画面に、確かめていない声には「試しに聞いて確かめてください」を、失敗には理由を示す。
[WindowsのWebView2で、窓のPermissionsで…](evidence.md#U002) — 【技術調査】WindowsのWebView2で、窓のPermissionsでマイクを使えるか。macOSは、.appにまとめたPCアプリで学習者が録音を試して確かめた（根拠「detailed-design/research.md の171行目」）。 / 許可の問いが出て、許すと5〜30秒の録音が登録に使え、拒むと理由と代わりの操作が示される。 / 検証: WindowsのPCでPCアプリを動かし、人が「録音する」を押して許可の問いと録音の長さを確かめる。拒んだときに「ファイルを選ぶ」へ案内されるかも、macOSとWindowsで確かめる。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。macOSで拒んだときの案内だけを確かめる。<br>[作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…](evidence.md#U003) — 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモリが足りない）。別のエンジンが同時に動くとメモリはいくつ要るか。 / 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったときも待つだけで失敗しないかと、そのときのメモリが確かめられること。 / 検証: voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこのMac（メモリ32GiB）で試した結果: voxcpm2で12文の長い原稿を作っている途中の25秒目に、voxcpm2の1文とomnivoiceの1文を同時に頼んだ。どちらも失敗せず、omnivoiceは51秒（エンジンの起動を含む）、voxcpm2は63秒で終わった。同じエンジンへの頼みは断られず、前の作業を待って作られたと見られる。空きメモリの割合は最も低いときで23%だった。この間、別のプロジェクトも同じvoxcpm2のサーバーで声を作っていたため、時間は参考の値である。声の登録（voice add）の重なりは試していない。

### 確認方法

[声を作れるPCで、本人の10秒の録音のファイルと、その話した内容…](verification.md#C006) — 声を作れるPCで、本人の10秒の録音のファイルと、その話した内容がある。 / ファイルを選び、話した内容と名前my-voice-2を入れ、同意を確かめて「声を作る」を押す。 / 画面は録音の長さを示し、登録中を示した後に確認の文を返して再生できる。local-ttsの声のフォルダにmy-voice-2.wavとmy-voice-2.jsonができ、voice_registrationsの行はregisteredで、同意の文と日時がある。一時のフォルダは消える。<br>[声を作れるPCで、声の画面を開いている](verification.md#C007) — 声を作れるPCで、声の画面を開いている。 / 長さが4.9秒、5.0秒、30.0秒、30.1秒の録音を順に選ぶ。同意を確かめずに「声を作る」を押そうとする。 / 4.9秒と30.1秒は測った長さを入れた理由で断られ、5.0秒と30.0秒は受ける。同意が無い間は「声を作る」を押せず、「声を登録する（VoiceService.Add）」を直接呼んでも行を作らずに断る。<br>[声を作れるPCで、2つの画面の操作からほぼ同時に声を登録する](verification.md#C008) — 声を作れるPCで、2つの画面の操作からほぼ同時に声を登録する（1つ目は名前a、2つ目は名前b）。 / 2つの「声を登録する（VoiceService.Add）」を同時に呼ぶ。続けて、registeredの声と同じ名前で登録する。 / 1つだけがregisteringの行を作ってlocal-ttsを呼び、もう1つは「ほかの声を登録しています」で断られる。同じ名前の登録は、名前が既にある理由で断られる。<br>[声を作れるPCで、local-ttsのエンジンが入っていない](verification.md#C009) — 声を作れるPCで、local-ttsのエンジンが入っていない。 / 声を登録する。 / 行はfailedになり、local-ttsの出力の末尾が行のerrorとログに残る。画面には声を作れなかったことの日本語の文が出る。入力は残り、同じ名前で登録し直せる。<br>[声の登録がregisteringの間にPCアプリを止める試しを2…](verification.md#C010) — 声の登録がregisteringの間にPCアプリを止める試しを2回行う。1回目は名前aの登録でlocal-ttsが声を作り終えた後に、2回目は名前bの登録でlocal-ttsが声を作る前に止める。 / それぞれの後にPCアプリを起動し、声の画面を開く。 / 1回目のaはregisteredになり「試しに聞いて確かめてください」が出る。2回目のbはfailedになり「PCアプリが止まったため中断した」が出て、同じ名前bで登録し直せる。どちらも処理役が始まる前に変わる。local-ttsの声の一覧を読めないまま起動したときは、行はregisteringのまま残り、一覧を読めるようになった後の次の登録の前に同じ決め方で決まる（声がある行はfailedにならない）。

<a id="F004"></a>
## PCの性能を調べてエンジンを勧める

### 目的と根拠

録音から声を作れるPCかを学習者が調べなくてよいようにする。
[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。
[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

### 開始条件と入力

PCアプリの起動で、アプリの記録の移行が終わった。
[声の画面の値を読む（VoiceService.Page）](interfaces.md#IF004) — 入力は無い。 / 性能（OS・中央処理装置・メモリ・GPUとそのメモリ）、勧めるエンジン、既定の声の参照、doctorのエンジンの一覧、登録した声、VOICEVOX ENGINEの版と話者を返す。local-ttsを使えなければerrorに理由を入れ、ほかの値は返す。 / アプリの記録を読めないときだけエラーにする。 / 入力:  / 応答: ok: 値を返した。 (spec: object 必須 NULL不可, os・arch・cpu・memoryGiB・gpu・vramGiB。; recommended: object 必須 NULL不可, engine・clone・reason。; selection: object 必須 NULL不可, 既定の声の参照を分けたもの（engine・voice・speaker・voicevoxUrl）。; engines: array 必須 NULL可, doctorのengines。local-ttsを使えなければnull。; voices: array 必須 NULL可, 登録した声。; voicevoxSpeakers: array 必須 NULL可, VOICEVOX ENGINEが答えなければnull。; error: string 必須 NULL不可, local-ttsを使えない理由。使えれば空文字。) / error: 検査に通らなかったか処理が失敗した。結び付けた関数のエラーとして返し、画面は文をそのまま示す。 (message: string 必須 NULL不可, 何が起きたかと、どうすればよいかの文。) / 最大サイズ: 返す値は1MiBまでとする。

### 処理の流れ

1. 起動のときに、OSと中央処理装置の種類を読み、macOSではsysctlでメモリと中央処理装置の名前を、Windowsではnvidia-smiでNVIDIAのGPUの名前とメモリを読む。5秒で答えなければ読めなかったものとする。
2. 判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」の閾値で勧めるエンジンと、録音から声を作れるかと、理由の文を決め、中核の状態に持つ。
3. 既定の声がまだ保存されていなければ、判断「声の参照は「voxcpm2:名前」「omnivoice:名前」「…」の初めの値を保存する。
なし
なし

#### PCの性能を調べてエンジンを勧める

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: PCアプリの起動で、アプリの記録の移行が終わった。"]
  n1["起動のときに、OSと中央処理装置の種類を読み、macOSではsysctlでメモリと中央処理装置の名前を、Windowsではnvidia-smiでNVIDIAのGPUの名前とメモリを読む。5秒で…"]
  n2["判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」の閾値で勧めるエンジンと、録音から声を作れるかと、理由の文を決め、中核の状態に持つ。"]
  n3["既定の声がまだ保存されていなければ、判断「声の参照は「voxcpm2:名前」「omnivoice:名前」「…」の初めの値を保存する。"]
  n4["結果: 画面と声の道具が、勧めるエンジンと理由を示せる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G002"></a>

#### 性能から勧めるエンジン

勧めるエンジンの分かれ道を示す。等号は上の段に入る。閾値は判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」にあり、未決「勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか」で測って決める。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  a[起動] --> b{OS}
  b -->|macOS| c{Apple Silicon}
  c -->|いいえ| vv[voicevox]
  c -->|はい| d{メモリ 24GiB以上}
  d -->|はい| x[voxcpm2]
  d -->|いいえ| e{16GiB以上}
  e -->|はい| o[omnivoice]
  e -->|いいえ| vv
  b -->|Windows| g{NVIDIAのGPUのメモリ}
  g -->|10GiB以上| x
  g -->|6GiB以上| o
  g -->|それ未満か無し| vv
```

</details>


勧めるエンジンの分かれ道を示す。等号は上の段に入る。閾値は判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」にあり、未決「勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか」で測って決める。

> 「PCの性能を調べてエンジンを勧める」 — 録音から声を作れるPCかを学習者が調べなくてよいようにする。

### 結果

画面と声の道具が、勧めるエンジンと理由を示せる。
[設定 › 声（PCアプリ）](ui.md#UI001) — 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 / 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。

### 異常・競合・中断

性能を読めないときは、声を作れないPCとして扱い、理由に「性能を読めなかった」を書く。学習者は画面で、選べるエンジン（voicevox）を使う。
なし
[勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか](evidence.md#U005) — 【技術調査】勧めるエンジンの閾値（Macのメモリ24GiBと16GiB、WindowsのGPUのメモリ10GiBと6GiB）は、書き出し（ChromeとFFmpeg）と同時に動かしても足りるか。 / 閾値が測った値で決まる。 / 検証: メモリの違うMacとGPUの違うWindowsで、声の作成と書き出しを同時に行い、メモリの不足と時間を測る。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Macのメモリの閾値だけを測る。

### 確認方法

[メモリが8GiB・16GiB・24GiBのApple Silic…](verification.md#C011) — メモリが8GiB・16GiB・24GiBのApple SiliconのMacと、IntelのMacと、GPUのメモリが4GiB・6GiB・10GiBのNVIDIAのGPUのあるWindowsと、NVIDIAのGPUの無いWindowsがある（性能の値を差し替えて試す）。 / PCアプリを起動し、声の画面を開く。 / 勧めるエンジンは順にvoicevox・omnivoice・voxcpm2・voicevox・voicevox・omnivoice・voxcpm2・voicevoxになり、voicevoxのPCではVoxCPM2とOmniVoiceを選べず、「録音から声を作る」が出ない。

<a id="F005"></a>
## VOICEVOXの話者でナレーションを作り、表記を入れる

### 目的と根拠

録音から声を作れないPCでも、動画のナレーションを作れるようにする。
[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。<br>[basic-design/basic-design-document.md の558行目](evidence.md#S002) — - ナレーションの文を直したときは、声と時間の情報を作り直す必要があるため、手直しの反映の依頼を作成キューに入れ、motion-deckとlocal-ttsの命令で作り直す。<br>[detailed-design/research.md の170行目](evidence.md#S007) — - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。
[PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。<br>[local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。<br>[VOICEVOX ENGINE（学習者が起動）](common.md#M005) — 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[basic-design/basic-design-document.md の558行目](evidence.md#S002)

> - ナレーションの文を直したときは、声と時間の情報を作り直す必要があるため、手直しの反映の依頼を作成キューに入れ、motion-deckとlocal-ttsの命令で作り直す。

出典: [docs/basic-design/basic-design-document.md 558行目](../../basic-design/basic-design-document.md#L558)

[detailed-design/research.md の170行目](evidence.md#S007)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

出典: [docs/detailed-design/research.md 170行目](../app/research.md#L170)

### 開始条件と入力

プロジェクトの声の参照がvoicevox:話者のIDである。
学習者がVOICEVOX ENGINEを起動している。
[local-ttsの命令を呼ぶ](interfaces.md#IF009) — 命令はdoctor・plan・speak・voice addの4つである。speakは入力のSSMLの場所・--output・--force・--engine・--voice（voicevoxでは渡さない。モデルの声のときはdefaultを渡し、学習者の共有の設定のvoiceを使わせない。人が決めた（2026-12-13、#333の質問で答えた））を、voice addは名前・録音・--text-file・--no-preview・--engineを渡す。voicevoxのときは--configで話者の設定を渡す（判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」）。doctorには空の設定を--configで渡し、学習者の共有の設定（local-ttsのデータのフォルダのconfig.toml。ほかのlocal-ttsと共有し、同梱の版の知らないengineを持つことがある）を読ませない（人が決めた（2026-12-13、#333の質問で答えた））。 / 終了値と標準出力を返す。doctorとplanは標準出力がJSONである。speakは--outputのWAVと、同じ名前の.jsonにaudio_seconds（長さ）・sample_rate・印（marks。SSMLのmarkのnameと、WAVの先頭からのサンプル数frame）を書く。voice addは作業のフォルダのoutputs/voice-名前.wavに確認の文を書く。 / 終了値0を成功、0以外を失敗とし、標準エラーと標準出力の末尾1500文字を理由にする。起動できないときも失敗とする。 / 入力: command: string 必須 NULL不可, doctor・plan・speak・voice addのどれか。 / args: array 必須 NULL不可, 命令ごとの引数。 / config: string 任意 NULL可, doctorと、voicevoxのspeakのときだけ。一時の設定の場所（doctorでは空の設定）。 / 応答: succeeded: 終了値0で終わった。 (stdout: string 必須 NULL不可, 標準出力。) / exited_nonzero: 0以外で終わったか起動できなかった。 (exit_code: integer 必須 NULL可, 終了値。起動できないときはnull。; tail: string 必須 NULL不可, 出力の末尾。) / 最大サイズ: 読む標準出力は1MiBまでとする。<br>[VOICEVOX ENGINEの版と話者を読む](interfaces.md#IF010) — 場所はapp_settingsのvoicevox_url（既定 http://127.0.0.1:50021）。 / 版の文字列と、話者（キャラクター名・スタイルの名前・ID）の一覧を返す。stylesのtypeがtalkか無いものだけを残し、表記の表から作った表記を付ける。非営利だけで使えるキャラクター（No.7とユーレイちゃん）には、そのことを示す印を付ける。 / GET /versionとGET /speakersにVOICEVOX ENGINEが答えないとき（つながらないときと打ち切り）と、200以外の答えは失敗とする。この失敗の扱いは呼ぶ関数ごとに分ける。試しに読む（VoiceService.Try）はVOICEVOX_NOT_RUNNINGを返す。声の画面の値を読む（VoiceService.Page）はエラーにせず、版と話者を空にして返す。使うエンジンと既定の声を保存する（VoiceService.Save）は、話者を確かめずに形だけで保存する。 / 入力: baseUrl: string 必須 NULL不可, http://127.0.0.1:ポート か http://localhost:ポート。 / 応答: ok: 答えた。 (version: string 必須 NULL不可, VOICEVOX ENGINEの版。; speakers: array 必須 NULL不可, id・character・style・credit。) / not_running: つながらないか200以外。 (message: string 必須 NULL不可, 理由。) / 最大サイズ: 応答は4MiBまで読む。

### 処理の流れ

1. 声の道具と試しの読み上げは、中核が話者を書いた一時の設定をlocal-ttsの--configで渡して作る（判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」）。
2. デッキのナレーションも、中核がシーンごとに同じ設定でlocal-ttsを呼んで作る（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」）。SSMLはmotion-deckのssmlで作り、WAVと印はnarration/scenes/<シーンのID>.wavと.jsonに置き、timelineで時間軸を作る。
3. VOICEVOXの話者で声を作った動画をYouTubeに上げるときは、説明の最後に、使った話者の表記を1行ずつ重ねずに足す。表記は、中核が持つ表記の表（キャラクター名と表記の文の対応）から作る。表に無いキャラクターは「VOICEVOX:キャラクター名」とする。表には、2026-11-16に読んだVOICEVOXの公式ページで名前と違う表記を求める4件（もち子さんは「VOICEVOX:もち子(cv 明日葉よもぎ)」、Voidollは「VOICEVOX:Voidoll(CV:丹下桜)」、ユーレイちゃんは「VOICEVOX:ユーレイちゃん(CV:神崎零)」、里石ユカは「VOICEVOX:里石ユカ（つぼみ）」）を置く。限定公開で収益を得ない使い方なので、非営利だけで使えるキャラクターも止めず、話者を選ぶ画面で「営利の目的では使えません」と示す。
4. VOICEVOX ENGINEが答えなければ、作成を始めずに失敗にし、「VOICEVOXを起動してから、もう一度試してください」と示す。
なし
なし

#### VOICEVOXの話者でナレーションを作り、表記を入れる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: プロジェクトの声の参照がvoicevox:話者のIDである。 / 学習者がVOICEVOX ENGINEを起動している。"]
  n1["声の道具と試しの読み上げは、中核が話者を書いた一時の設定をlocal-ttsの--configで渡して作る（判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」）。"]
  n2["デッキのナレーションも、中核がシーンごとに同じ設定でlocal-ttsを呼んで作る（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」）。"]
  n3["VOICEVOXの話者で声を作った動画をYouTubeに上げるときは、説明の最後に、使った話者の表記を1行ずつ重ねずに足す。表記は、中核が持つ表記の表（キャラクター名と表記の文の対応）から作る…"]
  n4["VOICEVOX ENGINEが答えなければ、作成を始めずに失敗にし、「VOICEVOXを起動してから、もう一度試してください」と示す。"]
  n5["結果: VOICEVOXの話者でできたWAVと、表記の入った動画の説明ができる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

VOICEVOXの話者でできたWAVと、表記の入った動画の説明ができる。
[設定 › 声（PCアプリ）](ui.md#UI001) — 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 / 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。

### 異常・競合・中断

VOICEVOX ENGINEが途中で止まったときは、その命令を失敗にし、作りかけのWAVを残さない。
[VOICEVOXの話者で合成している途中で、VOICEVOX E…](recovery.md#RC003) — 非該当（アプリは止まっていない）。 / 「VOICEVOXが起動していません」と理由を示す。
[VOICEVOXのキャラクターごとの利用規約で、表記「VOICE…](evidence.md#U004) — 【技術調査】VOICEVOXのキャラクターごとの利用規約で、表記「VOICEVOX:キャラクター名」をYouTubeの説明に入れることで足りるか。キャラクターごとに追加の条件（商用・クレジットの位置）があるか。 / 表記の文と置き場と、画面に示す注意が決まる。 表記は話者の名前から作らず、キャラクターごとの表記の表から作る。 / 検証: VOICEVOXの公式の利用規約と、各キャラクターの規約を読み、限定公開のYouTubeの動画と公開ページでの使い方に当てはめる。 2026-11-16に公式の規約を読んだ結果: ソフトの規約（https://voicevox.hiroshiba.jp/term/）はVOICEVOXを使ったと分かる表記を求める。キャラクターの多くは「VOICEVOX:キャラクター名」で営利・非営利とも使える。表記が名前と違うキャラクターがある（「VOICEVOX:もち子(cv 明日葉よもぎ)」「VOICEVOX:Voidoll(CV:丹下桜)」「VOICEVOX:ユーレイちゃん(CV:神崎零)」「VOICEVOX:里石ユカ（つぼみ）」）。No.7とユーレイちゃんは非営利だけで使える。ずんだもん・四国めたんなどの規約（https://zunko.jp/con_ongen_kiyaku.html）は、動画では説明欄か動画の中の分かる場所に書けばよいとする。Webページへの表記の決まりは読んだ規約に無い。政治・宗教の活動や、嘘を広める使い方は禁止である。<br>[中核がシーンごとにlocal-ttsのspeakで作ったWAVと…](evidence.md#U006) — 【技術調査】deck_voiceで、本物のVOICEVOX ENGINEの話者とvoxcpm2の声のそれぞれで、シーンごとのWAVと全ての文の印ができ、見本のデッキの時間軸とMP4の書き出しまで通るか。 / 両方のエンジンで、シーンごとのWAVと全ての文の印ができ、時間軸と書き出しが通る。 / 検証: 基盤のコードでdeck_voiceを作り、2つのシーンの見本のデッキで、voxcpm2の声と本物のVOICEVOX ENGINEの話者のそれぞれで声と時間軸を作り、MP4に書き出す。 2026-12-07に、同梱するmotion-deckとlocal-ttsの源を読み、偽のVOICEVOX ENGINEと中核の代わりの台本で、6シーンの見本のデッキの声・時間軸・MP4の書き出しが通ることを確かめた。分かったmotion-deckの決まりは判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」に書いた。残りは、deck_voiceを作り、本物のVOICEVOX ENGINEとvoxcpm2で通すことである。

### 確認方法

[プロジェクトの声の参照がvoicevox:3で、VOICEVOX…](verification.md#C012) — プロジェクトの声の参照がvoicevox:3で、VOICEVOX ENGINEが起動していないか、合成の途中で止まる。 / 声の道具で読ませ、画面で「試しに聞く」を押す。 / どちらも失敗し、「VOICEVOXが起動していません」と理由を示す。出力先のフォルダと一時のフォルダに作りかけのWAVは残らない。<br>[プロジェクトの声の参照がvoicevox:3の動画があり、VOI…](verification.md#C013) — プロジェクトの声の参照がvoicevox:3（表記はVOICEVOX:話者A）の動画があり、VOICEVOX ENGINEが起動している。 / voice_speakで読ませ、deck_voiceで2つのシーンの見本のデッキのナレーションを作り、その動画をYouTubeに上げる。 / local-ttsは話者3で/synthesisを呼び、WAVができる。deck_voiceはシーンごとのWAVと各文の始めと終わりの時刻の印と時間軸を作る。YouTubeの説明の最後に「VOICEVOX:話者A」が1回だけ入る。
