<!-- generated-by: write-detailed-design-document; body-sha256: 1bc439cc4a474bc5c1b8e44e50ed8f7b954c3d17c03d15046e7f7c3d3c568f74 -->
# 共通仕様

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **WAV**: 音声のファイルの形式。
- **MP3**: 音声のファイルの形式。
- **M4A**: 音声のファイルの形式。
- **MP4**: 動画のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **URL**: Webの住所。
- **XML**: データを書く形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。
- **ER**: 表と表の関係を表す図（実体関連図）。

[入口に戻る](README.md)

責務、用語、状態、時間条件を先に定義し、機能ごとの判断を揃える。

## 用語と時刻

保存する日時はUTCのミリ秒の整数とし、中核の時計で取る。画面の時計は判定に使わない。録音の長さは中核がWAVのdataの大きさから求めた秒で、5秒以上30秒以下を受ける（等号を含む）。声の道具の1回の待ちは40秒で、40秒ちょうどで終わっていなければ「作成中」を返す。voice addと試しの読み上げ（speak）は10分、FFmpegは60秒、VOICEVOX ENGINEと性能の読み取りは5秒で打ち切る。PCアプリの終了では、voice_speakが続けている合成の片付けを5秒まで待つ（人が決めた、2026-12-07、PR #189）。打ち切りは保存の不成立とみなさず、登録の行は遷移「registering → failed（voice addが失敗した、10分で打ち切った…）」で失敗にする。

- **声**: ナレーションを読む声である。録音から作った声（クローンの声）と、VOICEVOXの話者の2種類がある。
- **エンジン**: 文から音声を作る部品である。録音から声を作れるvoxcpm2とomnivoiceと、用意された話者だけを使うvoicevoxを扱う。s2は研究と非商用の利用だけ無償のため、この文書では選べるエンジンにしない。
- **声の登録**: 録音と、録音で話した内容（文字起こし）から、local-ttsに声を作らせることである。ボイスクローンともいう。表のvoice_registrationsの1行に当たる。
- **声の参照**: どのエンジンでどの声を使うかを1つの文字列で表した値である。「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」の3つの形がある。プロジェクトの声と既定の声はこの形で持つ。
- **話者**: VOICEVOX ENGINEが用意した声のスタイルである。IDは/speakersのstylesのidで、読み上げ（talk）のスタイルだけを使う。
- **表記**: VOICEVOXの話者で作った動画の説明に入れる「VOICEVOX:キャラクター名」の文である。表記は、中核が持つ表記の表（キャラクター名と表記の文の対応）から作る。表に無いキャラクターは「VOICEVOX:キャラクター名」とする。表には、2026-11-16に読んだVOICEVOXの公式ページで名前と違う表記を求める4件（もち子さんは「VOICEVOX:もち子(cv 明日葉よもぎ)」、Voidollは「VOICEVOX:Voidoll(CV:丹下桜)」、ユーレイちゃんは「VOICEVOX:ユーレイちゃん(CV:神崎零)」、里石ユカは「VOICEVOX:里石ユカ（つぼみ）」）を置く。
- **声の道具**: 作成のAIに渡すアプリの道具のうち、声を扱うvoice_list・voice_plan・voice_speakの3つである。
- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **UTC**: 協定世界時。日時の基準。
- **WAV**: 音声のファイルの形式。
- **MP3**: 音声のファイルの形式。
- **M4A**: 音声のファイルの形式。
- **MP4**: 動画のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **HTTP**: Webの通信の取り決め。
- **URL**: Webの住所。
- **XML**: データを書く形式。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。
- **ER**: 表と表の関係を表す図（実体関連図）。

## 責務

<a id="M001"></a>
### PCの画面：設定 › 声

| 項目 | 内容 |
| --- | --- |
| 責務 | 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び付けた関数にbase64で渡す。local-ttsとVOICEVOXと直接やり取りしない。 |
| 依存先 | [PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |

#### PCの画面：設定 › 声

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの画面：設定 › 声"]
  n1["責務: 声の画面である。性能と勧めるエンジン、使うエンジン、登録した声、VOICEVOXの話者を示し、録音か音声のファイルを受けて中核に渡す。録音はMediaRecorderで取り、中核の結び…"]
  n2["依存先: 「PCの中核：声の部品」 PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M002"></a>
### PCの中核：声の部品

| 項目 | 内容 |
| --- | --- |
| 責務 | PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |
| 依存先 | [local-tts（同梱）](common.md#M004) — アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。<br>[VOICEVOX ENGINE（学習者が起動）](common.md#M005) — 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。 |

#### PCの中核：声の部品

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：声の部品"]
  n1["責務: PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voi…"]
  n2["依存先: 「local-tts（同梱）」 アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project …"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M003"></a>
### PCの中核：声の道具

| 項目 | 内容 |
| --- | --- |
| 責務 | 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。 |
| 依存先 | [PCの中核：声の部品](common.md#M002) — PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを呼ぶ。声の登録の記録（voice_registrations）を持つ。 |

#### PCの中核：声の道具

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCの中核：声の道具"]
  n1["責務: 作成のAIからの声の道具の呼出しを受け、依頼の出力先と声の参照を引いて、声の部品に頼む。40秒で終わらない合成は中核で続け、同じ引数の呼び直しで同じ作業を待たせる。"]
  n2["依存先: 「PCの中核：声の部品」 PCの性能を調べてエンジンを勧め、声の設定を保存し、録音をFFmpegでWAVにして長さを確かめ、local-ttsの命令とVOICEVOX ENGINEを…"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M004"></a>
### local-tts（同梱）

| 項目 | 内容 |
| --- | --- |
| 責務 | アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-ttsで呼ぶ。声とモデルは学習者のlocal-ttsのデータのフォルダにある。 |
| 依存先 | なし |

#### local-tts（同梱）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["local-tts（同梱）"]
  n1["責務: アプリの実行ファイルに同梱し、起動のときにアプリのデータのフォルダへ版ごとに展開したlocal-ttsの命令である。uv run --project 展開先/tools local-t…"]
  n2["依存先: なし"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="M005"></a>
### VOICEVOX ENGINE（学習者が起動）

| 項目 | 内容 |
| --- | --- |
| 責務 | 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。 |
| 依存先 | なし |

#### VOICEVOX ENGINE（学習者が起動）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["VOICEVOX ENGINE（学習者が起動）"]
  n1["責務: 学習者がこのPCで起動するVOICEVOXの音声合成のエンジンである。アプリは入れず、起動もしない。"]
  n2["依存先: なし"]
  n0 --> n1
  n0 --> n2
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 状態

<a id="ST001"></a>
### 声の登録の状態

| 項目 | 内容 |
| --- | --- |
| 対象 | 声の登録の状態（voice_registrations.state）。アプリの記録に保存する。 |
| 状態と意味 | 名前: registering<br>意味: 登録中。同意を記録し、local-ttsに声を作らせている<br>名前: registered<br>意味: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある<br>名前: failed<br>意味: 失敗。理由を残し、声は作られていない |

#### 声の登録の状態

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "registering" as s0
  state "registered" as s1
  state "failed" as s2
  s0 --> s1: voice addが終わり、確認の文のWAVを読…
  s0 --> s2: voice addが失敗した、10分で打ち切った…
  s0 --> s1: 起動の回復で、local-ttsの声のフォルダに…
  s0 --> s2: 起動の回復で、local-ttsの声のフォルダに…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> registering → registered / voice addが終わり、確認の文のWAVを読めた / 行がregisteringのまま。

> registering → failed / voice addが失敗した、10分で打ち切った、または確認の文が無い / 行がregisteringのまま。

> registering → registered / 起動の回復で、local-ttsの声のフォルダにその名前の名前.wavと名前.jsonがある / 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。

> registering → failed / 起動の回復で、local-ttsの声のフォルダにその名前の声が無い / 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。

## 判断

<a id="D001"></a>
### 作成のAIにはlocal-ttsのスキルを読ませず、声をアプリの…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 作成のAIにはlocal-ttsのスキル（SKILL.mdと資料）を読ませず、声をアプリの道具（learning-treeのMCP）の声の道具だけで扱う（学習者が決めた）。声の道具はvoice_list（この依頼の声の参照と、使えるエンジン・登録した声・VOICEVOXの話者を返す）、voice_plan（声を作らずにSSMLの区切り・間・印を返す）、voice_speak（300文字までの文をこの依頼の声でWAVにして出力先のフォルダに置く）の3つである。デッキのナレーションは本体のdeck_voiceで作り、voice_speakは読みを試すためだけに使う。声の登録と削除は道具にしない。録音した本人の同意は人が画面で示すものだからである。声の道具の名前はlearning-treeの道具の名前なので、本体の許可の決まり（アプリに組み込んだ道具の呼出しだけを自動で許す）がそのまま当てはまる。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。 |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

#### 作成のAIにはlocal-ttsのスキルを読ませず、声をアプリの…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成のAIにはlocal-ttsのスキルを読ませず、声をアプリの…"]
  n1["内容: 作成のAIにはlocal-ttsのスキル（SKILL.mdと資料）を読ませず、声をアプリの道具（learning-treeのMCP）の声の道具だけで扱う（学習者が決めた）。声の道具はv…"]
  n2["区分: proposed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D002"></a>
### 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホアプリと公開ページには置かない。録音はPCの中だけで扱い、取り次ぎ役に流さない（学習者が決めた）。画面はマイクで録音するか音声のファイルを選ばせ、中核が録音をFFmpegで24kHzのモノラルの16ビットのWAVにし、長さが5秒以上30秒以下のものだけを受ける（local-ttsの録音の目安）。学習者が「この録音は自分の声か、本人から使う許可を得た声です」を確かめたときだけ、同意をvoice_registrationsに記録してから、local-ttsのvoice addに録音と文字起こしのファイルと--no-previewと--engineを渡す。確認の文のWAVを画面に返して試聴させる。録音の大きさは20MiBまで、文字起こしは1〜500文字、声の名前は英数字・-・_の1〜40文字とする（追加の提案）。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。 |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。<br>[detailed-design/research.md の171行目](evidence.md#S008) — - 人の確認（2026-11-15、.appにまとめた基盤のPCアプリ。Info.plistにマイクを使う理由の文を入れ、ad-hocの署名をした）：利用者が.appを開いて「声」の画面の録音を試し、「確認できました」と報告した。WindowsのPCでは試していない。 |
| 外部検証への依存 | true |
| 関連する未決 | [WindowsのWebView2で、窓のPermissionsで…](evidence.md#U002) — 【技術調査】WindowsのWebView2で、窓のPermissionsでマイクを使えるか。macOSは、.appにまとめたPCアプリで学習者が録音を試して確かめた（根拠「detailed-design/research.md の171行目」）。 / 許可の問いが出て、許すと5〜30秒の録音が登録に使え、拒むと理由と代わりの操作が示される。 / 検証: WindowsのPCでPCアプリを動かし、人が「録音する」を押して許可の問いと録音の長さを確かめる。拒んだときに「ファイルを選ぶ」へ案内されるかも、macOSとWindowsで確かめる。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。macOSで拒んだときの案内だけを確かめる。<br>[作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…](evidence.md#U003) — 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモリが足りない）。別のエンジンが同時に動くとメモリはいくつ要るか。 / 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったときも待つだけで失敗しないかと、そのときのメモリが確かめられること。 / 検証: voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこのMac（メモリ32GiB）で試した結果: voxcpm2で12文の長い原稿を作っている途中の25秒目に、voxcpm2の1文とomnivoiceの1文を同時に頼んだ。どちらも失敗せず、omnivoiceは51秒（エンジンの起動を含む）、voxcpm2は63秒で終わった。同じエンジンへの頼みは断られず、前の作業を待って作られたと見られる。空きメモリの割合は最も低いときで23%だった。この間、別のプロジェクトも同じvoxcpm2のサーバーで声を作っていたため、時間は参考の値である。声の登録（voice add）の重なりは試していない。 |

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

[detailed-design/research.md の171行目](evidence.md#S008)

> - 人の確認（2026-11-15、.appにまとめた基盤のPCアプリ。Info.plistにマイクを使う理由の文を入れ、ad-hocの署名をした）：利用者が.appを開いて「声」の画面の録音を試し、「確認できました」と報告した。WindowsのPCでは試していない。

出典: [docs/detailed-design/research.md 171行目](../app/research.md#L171)

#### 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア…"]
  n1["内容: 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホアプリと公開ページには置かない。録音はPCの中だけで扱い、取り次ぎ役に流さない（学習者が決めた）。画面はマイクで録音するか…"]
  n2["区分: proposed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D003"></a>
### PCアプリは起動のときにPCの性能を調べ、エンジンを勧める

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | PCアプリは起動のときにPCの性能を調べ、エンジンを勧める（学習者が決めた）。macOSはsysctlのhw.memsizeとmachdep.cpu.brand_string、Windowsはnvidia-smiの1枚目のGPUの名前とメモリで調べる。Apple Siliconでメモリが24GiB以上ならvoxcpm2、16GiB以上ならomnivoice、WindowsでNVIDIAのGPUのメモリが10GiB以上ならvoxcpm2、6GiB以上ならomnivoice、それ以外（IntelのMac、NVIDIAのGPUの無いWindowsを含む）はvoicevoxを勧め、録音から声を作れないPCとする（閾値は追加の提案）。等号は上の段に入れる。学習者は画面で使うエンジンを変えられるが、声を作れないPCではvoxcpm2とomnivoiceを選べない。性能はPCアプリが動いている間は変わらないものとして、起動のときに1回だけ調べる。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | [勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか](evidence.md#U005) — 【技術調査】勧めるエンジンの閾値（Macのメモリ24GiBと16GiB、WindowsのGPUのメモリ10GiBと6GiB）は、書き出し（ChromeとFFmpeg）と同時に動かしても足りるか。 / 閾値が測った値で決まる。 / 検証: メモリの違うMacとGPUの違うWindowsで、声の作成と書き出しを同時に行い、メモリの不足と時間を測る。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Macのメモリの閾値だけを測る。 |

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

#### PCアプリは起動のときにPCの性能を調べ、エンジンを勧める

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリは起動のときにPCの性能を調べ、エンジンを勧める"]
  n1["内容: PCアプリは起動のときにPCの性能を調べ、エンジンを勧める（学習者が決めた）。macOSはsysctlのhw.memsizeとmachdep.cpu.brand_string、Wind…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D004"></a>
### VOICEVOXは、学習者がこのPCで起動したVOICEVOX …

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | VOICEVOXは、学習者がこのPCで起動したVOICEVOX ENGINEを使う。アプリは入れず、起動もしない。場所は既定でhttp://127.0.0.1:50021とし、127.0.0.1かlocalhostのhttpだけを受ける。話者の一覧は/versionと/speakersで読み、stylesのtypeがtalkか無いものだけを使う。local-ttsはVOICEVOXの話者を設定のspeakerからだけ読むため、中核は合成のたびに一時のフォルダに設定（engine=voicevox、speaker、[engines.voicevox]のurl）を書き、local-ttsの--configで渡す。VOICEVOXの話者で作った動画は、YouTubeに上げるときに説明の最後へ「VOICEVOX:キャラクター名」の表記を自動で足す（追加の提案）。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 外部検証への依存 | true |
| 関連する未決 | [VOICEVOXのキャラクターごとの利用規約で、表記「VOICE…](evidence.md#U004) — 【技術調査】VOICEVOXのキャラクターごとの利用規約で、表記「VOICEVOX:キャラクター名」をYouTubeの説明に入れることで足りるか。キャラクターごとに追加の条件（商用・クレジットの位置）があるか。 / 表記の文と置き場と、画面に示す注意が決まる。 表記は話者の名前から作らず、キャラクターごとの表記の表から作る。 / 検証: VOICEVOXの公式の利用規約と、各キャラクターの規約を読み、限定公開のYouTubeの動画と公開ページでの使い方に当てはめる。 2026-11-16に公式の規約を読んだ結果: ソフトの規約（https://voicevox.hiroshiba.jp/term/）はVOICEVOXを使ったと分かる表記を求める。キャラクターの多くは「VOICEVOX:キャラクター名」で営利・非営利とも使える。表記が名前と違うキャラクターがある（「VOICEVOX:もち子(cv 明日葉よもぎ)」「VOICEVOX:Voidoll(CV:丹下桜)」「VOICEVOX:ユーレイちゃん(CV:神崎零)」「VOICEVOX:里石ユカ（つぼみ）」）。No.7とユーレイちゃんは非営利だけで使える。ずんだもん・四国めたんなどの規約（https://zunko.jp/con_ongen_kiyaku.html）は、動画では説明欄か動画の中の分かる場所に書けばよいとする。Webページへの表記の決まりは読んだ規約に無い。政治・宗教の活動や、嘘を広める使い方は禁止である。 |

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

#### VOICEVOXは、学習者がこのPCで起動したVOICEVOX …

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["VOICEVOXは、学習者がこのPCで起動したVOICEVOX …"]
  n1["内容: VOICEVOXは、学習者がこのPCで起動したVOICEVOX ENGINEを使う。アプリは入れず、起動もしない。場所は既定でhttp://127.0.0.1:50021とし、127.…"]
  n2["区分: proposed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D005"></a>
### 声の参照は「voxcpm2:名前」「omnivoice:名前」「…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | 声の参照は「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」の1つの文字列にする。voxcpm2とomnivoiceの名前が空（「voxcpm2:」）ならモデルの声とする。プロジェクトの声（本体のprojectsのvoice）と既定の声（本体のapp_settingsのdefault_voice）はこの形で持ち、まだ保存していないときの既定の声は、勧めたエンジンがvoicevoxなら「voicevox:3」、そうでなければ勧めたエンジンのモデルの声（例「voxcpm2:」）にする（追加の提案）。「声の画面の値を読む（VoiceService.Page）」は、起動のときに始めた性能の読み取りが終わるまで最大5秒待ってから値を返す。エンジンと声を1つの値にするのは、録音から作った声はエンジンごとに声の情報を作り直すため、声とエンジンの組で同じ声が決まるからである。VOICEVOX ENGINEの場所は本体のapp_settingsのvoicevox_urlに置く。基盤のコードは、版1で別の4つの項目（tts.engineなど）に置いていた値を、版2の移行でこの形に直した（根拠「detailed-design/research.md の193行目」）。 |
| 根拠 | [requirement/requirement-document.md の931行目](evidence.md#S001) — - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）<br>[detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[requirement/requirement-document.md の931行目](evidence.md#S001)

> - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）

出典: [docs/requirement/requirement-document.md 931行目](../../requirement/requirement-document.md#L931)

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

#### 声の参照は「voxcpm2:名前」「omnivoice:名前」「…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["声の参照は「voxcpm2:名前」「omnivoice:名前」「…"]
  n1["内容: 声の参照は「voxcpm2:名前」「omnivoice:名前」「voicevox:話者のID」の1つの文字列にする。voxcpm2とomnivoiceの名前が空（「voxcpm2:」）…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D006"></a>
### local-ttsは、アプリの実行ファイルに同梱する（tools…

| 項目 | 内容 |
| --- | --- |
| 区分 | observed |
| 内容 | local-ttsは、アプリの実行ファイルに同梱する（tools/.venv・tests・__pycache__を除く。約1MB）。起動のときに、motion-deckと同じく版ごとのフォルダ（本体の表app_data_folderのruntime/local-tts/<版>/）へ展開し、uv run --project 展開先/tools local-ttsで呼ぶ。初めの呼出しでuvがPython 3.11と依存を入れる。状態はdoctorのJSON（home・engines）で読み（doctorには空の設定を--configで渡し、学習者の共有の設定を読ませない。人が決めた（2026-12-13、#333の質問で答えた））、声の一覧は学習者のlocal-ttsのデータのフォルダのvoicesの名前.jsonと名前.wavの組から読む。命令はアプリのデータのフォルダのtmp/ttsの中の一時のフォルダで実行し、終わったら消す。local-ttsの通信は自分のPCの中だけなので、プロキシを通さない。試作で、doctorとplanが1秒以内に返り、偽のVOICEVOX ENGINEで--configの話者が使われることを確かめた。 |
| 根拠 | [detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。<br>[detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。<br>[detailed-design/research.md の160行目](evidence.md#S006) — - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。 |
| 採用判断 | proposed |
| 判断の証拠 | なし |
| 検証内容・状態 | passed |
| 検証の証拠 | [detailed-design/research.md の169行目](evidence.md#S005) — - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。 |
| 外部検証への依存 | true |
| 関連する未決 | なし |

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[detailed-design/research.md の169行目](evidence.md#S005)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

出典: [docs/detailed-design/research.md 169行目](../app/research.md#L169)

[detailed-design/research.md の160行目](evidence.md#S006)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

出典: [docs/detailed-design/research.md 160行目](../app/research.md#L160)

#### local-ttsは、アプリの実行ファイルに同梱する（tools…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["local-ttsは、アプリの実行ファイルに同梱する（tools…"]
  n1["内容: local-ttsは、アプリの実行ファイルに同梱する（tools/.venv・tests・__pycache__を除く。約1MB）。起動のときに、motion-deckと同じく版ごとの…"]
  n2["区分: observed"]
  n3["検証内容・状態: passed"]
  n4["採用判断: proposed"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D007"></a>
### デッキのナレーションは、アプリの道具deck_voiceの中で中…

| 項目 | 内容 |
| --- | --- |
| 区分 | proposed |
| 内容 | デッキのナレーションは、アプリの道具deck_voiceの中で中核が作り、motion-deckのsynthは使わない（学習者が決めた。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具はアプリのものとして新しく作る）。中核はシーンごとのSSML（作り方は下のmotion-deckの決まりのとおりssml命令で作る）を、依頼の声の参照から作ったlocal-ttsの指定（voxcpm2とomnivoiceは--voiceと--engine、voicevoxは判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」の一時の設定の--config）でspeakに渡す。できたWAVと時刻の印（各文の始めと終わり）をシーンごとに置き、続けて時間軸を作る。どのエンジンでも同じ道を通すため、VOICEVOXの話者だけの別の道を作らない。 motion-deckの決まり（2026-12-07に同梱するmotion-deckとlocal-ttsの源を読み、偽のVOICEVOX ENGINEで試した。記録はdetailed-design/research.md の201〜208行目）：SSMLはmotion-deckのssml命令がbuild/ssml/<シーンのID>.ssmlに書き、各文の前後に印cNとcNe（Nは0から数えた文の番号）を置き、文の間には間が0より大きいときだけbreakを置く。シーンごとの声はnarration/scenes/<シーンのID>.wav、印は同じ名前の.jsonに置く。.jsonは、local-ttsのspeakが書く時刻のJSON（marksのnameとframe、sample_rate、audio_seconds）に、motionの欄（hash・tts・voice・engine・created）を足したものである。timelineは、motion.hashが今の原稿から作ったSSMLとmotionのtts・voice・engineから計算した値と同じシーンだけ印を使い、違えば文字数からの仮の尺にする。hashは、SSMLの全文・tts・voice・engineをこの順に改行でつなぎ（voiceとengineが無いときは空の文字）、UTF-8のSHA-256の16進の先頭16文字にしたものである。仮の尺のシーンがあると、renderは--allow-estimatedを付けたときだけ書き出す（中核はrenderに--outだけを渡すので書き出さない）。印の位置はlocal-ttsがWAVに書いたサンプル数から記録し、エンジンによらない。 中核の作り方は次のとおりとする（人が決めた、2026-12-07、PR #194）。中核はSSMLを自分で作らず、ssml命令を呼ぶ（timelineが比べるSSMLと1文字も違えないため）。呼ぶ前にbuild/ssmlを消し、できた.ssmlごとに、speakを一時のフォルダへ呼ぶ。SSMLの全ての印が結果にあることを確かめてから、WAVを写し、最後に.jsonを書く。印が足りなければSTEP_FAILEDにする。motionのttsはlocal、voiceは声の参照（例 voicevox:3）、engineはエンジンの名前にする。作り直しの判定は、motion-deckのsynthと同じく、.jsonのmotion.hashが今の値と同じでWAVもあるシーンを飛ばす。覚えておく場所はこの.jsonだけとし、表に持たない。全てのシーンの後にtimelineを呼ぶ。 |
| 根拠 | [detailed-design/research.md の170行目](evidence.md#S007) — - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。<br>[detailed-design/research.md の168行目](evidence.md#S004) — - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の170行目](evidence.md#S007) — - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | [detailed-design/research.md の207行目](evidence.md#S011) — - 結果（試し）：中核の代わりの台本でmotionの欄を足すと、timelineは6シーンとも印を使い（仮の尺なし、音声あり、1865フレーム）、renderは映像と音声のある62.17秒のMP4を書き出した。motionの欄の無い.jsonでは、そのシーンが仮の尺になり、「原稿が変わったので音声が古いシーン」の注意が出た。1文を直してからssmlと台本をもう一度動かすと、そのシーンだけを作り直し、ほかは飛ばした。<br>[detailed-design/research.md の208行目](evidence.md#S012) — - 未確認：本物のVOICEVOX ENGINEと、voxcpm2・omnivoiceの声で同じ道が通るか。印の記録はエンジンによらない処理なので通ると見ている（推測）。本物のVOICEVOX ENGINEとvoxcpm2で通すことは未決U006に残し、確認方法の「プロジェクトの声の参照がvoicevox:3の動画があり…」（詳細設計（声）のC013）と、#48の実装の確認で確かめる。 |
| 外部検証への依存 | true |
| 関連する未決 | [中核がシーンごとにlocal-ttsのspeakで作ったWAVと…](evidence.md#U006) — 【技術調査】deck_voiceで、本物のVOICEVOX ENGINEの話者とvoxcpm2の声のそれぞれで、シーンごとのWAVと全ての文の印ができ、見本のデッキの時間軸とMP4の書き出しまで通るか。 / 両方のエンジンで、シーンごとのWAVと全ての文の印ができ、時間軸と書き出しが通る。 / 検証: 基盤のコードでdeck_voiceを作り、2つのシーンの見本のデッキで、voxcpm2の声と本物のVOICEVOX ENGINEの話者のそれぞれで声と時間軸を作り、MP4に書き出す。 2026-12-07に、同梱するmotion-deckとlocal-ttsの源を読み、偽のVOICEVOX ENGINEと中核の代わりの台本で、6シーンの見本のデッキの声・時間軸・MP4の書き出しが通ることを確かめた。分かったmotion-deckの決まりは判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」に書いた。残りは、deck_voiceを作り、本物のVOICEVOX ENGINEとvoxcpm2で通すことである。 |

[detailed-design/research.md の170行目](evidence.md#S007)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

出典: [docs/detailed-design/research.md 170行目](../app/research.md#L170)

[detailed-design/research.md の168行目](evidence.md#S004)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

出典: [docs/detailed-design/research.md 168行目](../app/research.md#L168)

[detailed-design/research.md の207行目](evidence.md#S011)

> - 結果（試し）：中核の代わりの台本でmotionの欄を足すと、timelineは6シーンとも印を使い（仮の尺なし、音声あり、1865フレーム）、renderは映像と音声のある62.17秒のMP4を書き出した。motionの欄の無い.jsonでは、そのシーンが仮の尺になり、「原稿が変わったので音声が古いシーン」の注意が出た。1文を直してからssmlと台本をもう一度動かすと、そのシーンだけを作り直し、ほかは飛ばした。

出典: [docs/detailed-design/research.md 207行目](../app/research.md#L207)

[detailed-design/research.md の208行目](evidence.md#S012)

> - 未確認：本物のVOICEVOX ENGINEと、voxcpm2・omnivoiceの声で同じ道が通るか。印の記録はエンジンによらない処理なので通ると見ている（推測）。本物のVOICEVOX ENGINEとvoxcpm2で通すことは未決U006に残し、確認方法の「プロジェクトの声の参照がvoicevox:3の動画があり…」（詳細設計（声）のC013）と、#48の実装の確認で確かめる。

出典: [docs/detailed-design/research.md 208行目](../app/research.md#L208)

#### デッキのナレーションは、アプリの道具deck_voiceの中で中…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["デッキのナレーションは、アプリの道具deck_voiceの中で中…"]
  n1["内容: デッキのナレーションは、アプリの道具deck_voiceの中で中核が作り、motion-deckのsynthは使わない（学習者が決めた。motion-deckとlocal-ttsのスキ…"]
  n2["区分: proposed"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="D008"></a>
### PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…

| 項目 | 内容 |
| --- | --- |
| 区分 | inherited |
| 内容 | PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、この文書の項目と応答を、次の4つの決まりで実装の形にする。（1）名前：この文書の項目のパスはsnake_caseで、取り次ぎ役との1通とスマホアプリの操作ではこの名前のまま使う。Wailsで画面との間に渡すときは、同じ項目をcamelCaseの名前にする（project_idはprojectId、expected_revisionはexpectedRevision）。PCの中核が取り次ぎ役との1通に載せるときは、snake_caseに戻す。（2）切り方：opの値で操作を分ける境界は、opの値ごとに1つの関数にする（op=createとop=updateなら、作る関数と直す関数の2つ）。opの項目は関数の名前に入るので、引数から除く。（3）エラーのコード：INVALID_INPUTは、不合格の項目（field）ごとに「集約の名前_INVALID_項目の名前」を大文字にしたコードにし、応答のfieldは付けない（プロジェクトのnameならPROJECT_INVALID_NAME）。NOT_FOUNDは「集約の名前_NOT_FOUND」にする（PROJECT_NOT_FOUND）。集約の名前は、その記録の表の名前の単数形とする（projectsならproject）。SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTと、ほかの共通のコードは、そのまま使う。スマホアプリにも同じコードを返す。（4）revisionによる同時の直しの検査は、この文書のとおりに残す。 |
| 根拠 | [detailed-design/research.md の197行目](evidence.md#S010) — - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 採用判断 | accepted |
| 判断の証拠 | [detailed-design/research.md の197行目](evidence.md#S010) — - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。 |
| 検証内容・状態 | unverified |
| 検証の証拠 | なし |
| 外部検証への依存 | false |
| 関連する未決 | なし |

[detailed-design/research.md の197行目](evidence.md#S010)

> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

出典: [docs/detailed-design/research.md 197行目](../app/research.md#L197)

#### PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["PCアプリの画面とPCの中核の間の境界は、この文書の項目と応答を…"]
  n1["内容: PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、この文書の項目と応答を、次の4つの決まりで実装の形にする。（1）名前：この文書の項目のパスはsnake_case…"]
  n2["区分: inherited"]
  n3["検証内容・状態: unverified"]
  n4["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 遷移

<a id="TR001"></a>
### registering → registered（voice addが終わり、確認の文のWAVを読…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 現在状態 | registering |
| イベント | voice addが終わり、確認の文のWAVを読めた |
| 遷移条件 | 行がregisteringのまま。 |
| 次状態 | registered |
| 保存の内容と原子性 | state・updated_atを条件付きで更新する。 |
| 通知 | 画面に確認の文を返す。 |
| 確認条件 | [声を作れるPCで、本人の10秒の録音のファイルと、その話した内容…](verification.md#C006) — 声を作れるPCで、本人の10秒の録音のファイルと、その話した内容がある。 / ファイルを選び、話した内容と名前my-voice-2を入れ、同意を確かめて「声を作る」を押す。 / 画面は録音の長さを示し、登録中を示した後に確認の文を返して再生できる。local-ttsの声のフォルダにmy-voice-2.wavとmy-voice-2.jsonができ、voice_registrationsの行はregisteredで、同意の文と日時がある。一時のフォルダは消える。 |

#### registering → registered（voice addが終わり、確認の文のWAVを読…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "registering" as s0
  state "registered" as s1
  s0 --> s1: voice addが終わり、確認の文のWAVを読…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> registering → registered / voice addが終わり、確認の文のWAVを読めた / 行がregisteringのまま。

<a id="TR002"></a>
### registering → failed（voice addが失敗した、10分で打ち切った…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 現在状態 | registering |
| イベント | voice addが失敗した、10分で打ち切った、または確認の文が無い |
| 遷移条件 | 行がregisteringのまま。 |
| 次状態 | failed |
| 保存の内容と原子性 | state・error・updated_atを更新する。local-ttsが声を作り終えていれば、その声を消さずに残し、errorに書く。 |
| 通知 | 画面に理由を返す。 |
| 確認条件 | [声を作れるPCで、local-ttsのエンジンが入っていない](verification.md#C009) — 声を作れるPCで、local-ttsのエンジンが入っていない。 / 声を登録する。 / 行はfailedになり、local-ttsの出力の末尾が行のerrorとログに残る。画面には声を作れなかったことの日本語の文が出る。入力は残り、同じ名前で登録し直せる。 |

#### registering → failed（voice addが失敗した、10分で打ち切った…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "registering" as s0
  state "failed" as s1
  s0 --> s1: voice addが失敗した、10分で打ち切った…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> registering → failed / voice addが失敗した、10分で打ち切った、または確認の文が無い / 行がregisteringのまま。

<a id="TR003"></a>
### registering → registered（起動の回復で、local-ttsの声のフォルダに…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 現在状態 | registering |
| イベント | 起動の回復で、local-ttsの声のフォルダにその名前の名前.wavと名前.jsonがある |
| 遷移条件 | 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。 |
| 次状態 | registered |
| 保存の内容と原子性 | state・updated_atを更新し、errorに「確認の文は作られていない」と書く。 |
| 通知 | 画面を開いたときに、その声に「試しに聞いて確かめてください」を示す。 |
| 確認条件 | [声の登録がregisteringの間にPCアプリを止める試しを2…](verification.md#C010) — 声の登録がregisteringの間にPCアプリを止める試しを2回行う。1回目は名前aの登録でlocal-ttsが声を作り終えた後に、2回目は名前bの登録でlocal-ttsが声を作る前に止める。 / それぞれの後にPCアプリを起動し、声の画面を開く。 / 1回目のaはregisteredになり「試しに聞いて確かめてください」が出る。2回目のbはfailedになり「PCアプリが止まったため中断した」が出て、同じ名前bで登録し直せる。どちらも処理役が始まる前に変わる。local-ttsの声の一覧を読めないまま起動したときは、行はregisteringのまま残り、一覧を読めるようになった後の次の登録の前に同じ決め方で決まる（声がある行はfailedにならない）。 |

#### registering → registered（起動の回復で、local-ttsの声のフォルダに…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "registering" as s0
  state "registered" as s1
  s0 --> s1: 起動の回復で、local-ttsの声のフォルダに…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> registering → registered / 起動の回復で、local-ttsの声のフォルダにその名前の名前.wavと名前.jsonがある / 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。

<a id="TR004"></a>
### registering → failed（起動の回復で、local-ttsの声のフォルダに…）

| 項目 | 内容 |
| --- | --- |
| 状態定義 | [声の登録の状態](common.md#ST001) — registering: 登録中。同意を記録し、local-ttsに声を作らせている / registered: 登録済み。local-ttsの声のフォルダに録音と文字起こしがある / failed: 失敗。理由を残し、声は作られていない |
| 現在状態 | registering |
| イベント | 起動の回復で、local-ttsの声のフォルダにその名前の声が無い |
| 遷移条件 | 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。 |
| 次状態 | failed |
| 保存の内容と原子性 | state・updated_atを更新し、errorに「PCアプリが止まったため中断した」と書く。 |
| 通知 | 画面を開いたときに理由を示す。 |
| 確認条件 | [声の登録がregisteringの間にPCアプリを止める試しを2…](verification.md#C010) — 声の登録がregisteringの間にPCアプリを止める試しを2回行う。1回目は名前aの登録でlocal-ttsが声を作り終えた後に、2回目は名前bの登録でlocal-ttsが声を作る前に止める。 / それぞれの後にPCアプリを起動し、声の画面を開く。 / 1回目のaはregisteredになり「試しに聞いて確かめてください」が出る。2回目のbはfailedになり「PCアプリが止まったため中断した」が出て、同じ名前bで登録し直せる。どちらも処理役が始まる前に変わる。local-ttsの声の一覧を読めないまま起動したときは、行はregisteringのまま残り、一覧を読めるようになった後の次の登録の前に同じ決め方で決まる（声がある行はfailedにならない）。 |

#### registering → failed（起動の回復で、local-ttsの声のフォルダに…）

共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
stateDiagram-v2
  direction LR
  state "registering" as s0
  state "failed" as s1
  s0 --> s1: 起動の回復で、local-ttsの声のフォルダに…
```

</details>


共通定義の状態名と実在する遷移だけを示す。競合の勝敗、保存の原子性、等号条件は同じ項目の表にある。

> registering → failed / 起動の回復で、local-ttsの声のフォルダにその名前の声が無い / 処理役と画面の受付を始める前。声の一覧を読めなければ（local-ttsが答えないなど）行をregisteringのまま残し、このプロセスが登録を動かしていないときの次の登録の前に、一覧を読めたら同じ決め方で決める（人が決めた、2026-12-07、PR #182）。

## 並行制御

<a id="P001"></a>
### voice_registrationsの名前と、register…

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | voice_registrationsの名前と、registeringの件数。 |
| 排他の範囲 | 行の作成を1つの書込みのトランザクション（BEGIN IMMEDIATE）で行い、その中でregisteringの件数を数え、名前の一意キーに頼る。Goの排他だけに頼らない。 |
| 取得順序 | voice_registrationsだけを更新する。local-ttsの声の名前の重複は、トランザクションの前にdoctorの声の一覧で確かめる。 |
| 確保する時点 | 行をregisteringで作ったときに確保する。 |
| 解放する時点 | 遷移「registering → registered（voice addが終わり、確認の文のWAVを読…）」〜遷移「registering → failed（起動の回復で、local-ttsの声のフォルダに…）」でregisteringでなくなったときに解放する。 |
| 上限の更新 | 同時の登録は1件だけで、上限を変える操作は無い。 |
| 時刻と等号 | 時刻は勝敗に使わない。 |
| 競合の勝敗 | 同時の2つの登録は、先に書込みのトランザクションを取った1つだけが行を作り、ほかはregisteringの件数が1なので「ほかの声を登録しています」を返す。 |
| 確認条件 | [声を作れるPCで、2つの画面の操作からほぼ同時に声を登録する](verification.md#C008) — 声を作れるPCで、2つの画面の操作からほぼ同時に声を登録する（1つ目は名前a、2つ目は名前b）。 / 2つの「声を登録する（VoiceService.Add）」を同時に呼ぶ。続けて、registeredの声と同じ名前で登録する。 / 1つだけがregisteringの行を作ってlocal-ttsを呼び、もう1つは「ほかの声を登録しています」で断られる。同じ名前の登録は、名前が既にある理由で断られる。 |

#### voice_registrationsの名前と、register…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["voice_registrationsの名前と、register…"]
  n1["保護するデータ: voice_registrationsの名前と、registeringの件数。"]
  n2["排他の範囲: 行の作成を1つの書込みのトランザクション（BEGIN IMMEDIATE）で行い、その中でregisteringの件数を数え、名前の一意キーに頼る。Goの排他だけに頼らない。"]
  n3["取得順序: voice_registrationsだけを更新する。local-ttsの声の名前の重複は、トランザクションの前にdoctorの声の一覧で確かめる。"]
  n4["確保する時点: 行をregisteringで作ったときに確保する。"]
  n5["競合の勝敗: 同時の2つの登録は、先に書込みのトランザクションを取った1つだけが行を作り、ほかはregisteringの件数が1なので「ほかの声を登録しています」を返す。"]
  n6["解放する時点: 遷移「registering → registered（voice addが終わり、確認の文のWAVを読…）」〜遷移「registering → failed（起動の回復で、l…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P002"></a>
### 中核が続けているvoice_speakの作業の一覧

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | 中核が続けているvoice_speakの作業の一覧（依頼のIDと出力の場所で1つ。作業は読む文を持つ）（人が決めた、2026-12-07、PR #189）。 |
| 排他の範囲 | 中核のメモリの排他で一覧を守る。 |
| 取得順序 | 一覧だけを更新する。 |
| 確保する時点 | 最初の呼出しで作業を一覧に入れる。 |
| 解放する時点 | 結果を1回返したときに一覧から外す。同じ場所に違う文の呼出しが来たとき、依頼の実行が終わるか取り消されたとき、PCアプリを終了するときは、作業を止めて外す（人が決めた、2026-12-07、PR #189）。 |
| 上限の更新 | 1つの依頼で同時に続ける作業の数は決めない（作成のAIは1つずつ呼ぶ）。 |
| 時刻と等号 | 1回の呼出しで40秒まで待つ。40秒ちょうどで終わっていなければ「作成中」を返す。 |
| 競合の勝敗 | 同じ引数の2つ目の呼出しは新しい作業を始めず、1つ目の作業を待つ。同じ場所で文の違う呼出しは後のものが勝ち、前の作業を止めて片付けが終わってから始める（人が決めた、2026-12-07、PR #189）。 |
| 確認条件 | [runningの作成の依頼があり、エンジンのサーバーが止まってい…](verification.md#C003) — runningの作成の依頼があり、エンジンのサーバーが止まっていて、初めの合成に40秒より長くかかる。 / voice_speakを呼び、「作成中」が返ったら同じ引数ですぐ呼び直す。その後、同じ引数でもう一度呼ぶ。 / 1回目は「作成中」を返す。2回目は新しい作業を始めず1回目の作業の結果を返す。3回目は作り直す。依頼を取り消すかPCアプリを止めると、出力先のフォルダに作りかけのWAVは残らない。 |

#### 中核が続けているvoice_speakの作業の一覧

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["中核が続けているvoice_speakの作業の一覧"]
  n1["保護するデータ: 中核が続けているvoice_speakの作業の一覧（依頼のIDと出力の場所で1つ。作業は読む文を持つ）（人が決めた、2026-12-07、PR #189）。"]
  n2["排他の範囲: 中核のメモリの排他で一覧を守る。"]
  n3["取得順序: 一覧だけを更新する。"]
  n4["確保する時点: 最初の呼出しで作業を一覧に入れる。"]
  n5["競合の勝敗: 同じ引数の2つ目の呼出しは1つ目の作業を待つ。同じ場所で文の違う呼出しは前の作業を止めて始める。"]
  n6["解放する時点: 結果を1回返したとき、同じ場所に違う文が来たとき、依頼の実行の終わり・取り消し、PCアプリの終了で外す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="P003"></a>
### local-ttsのエンジンのサーバー

| 項目 | 内容 |
| --- | --- |
| 保護するデータ | local-ttsのエンジンのサーバー（このPCで1つずつ動く）。 |
| 排他の範囲 | アプリは排他しない。local-ttsとエンジンのサーバーに任せる。 |
| 取得順序 | 非該当。 |
| 確保する時点 | 非該当。 |
| 解放する時点 | 非該当。 |
| 上限の更新 | 非該当。 |
| 時刻と等号 | voice addは10分で打ち切る。試しの読み上げは、Wailsの呼出しが終わったときか、voice addと同じ10分が過ぎたときに打ち切る。 |
| 競合の勝敗 | 同じエンジンへの頼みは、エンジンのサーバーが前の作業を終えてから作り、断らない（2026-11-16にこのMacで、voxcpm2の長い原稿の途中に頼んだ1文が失敗せず、待って作られた）。違うエンジンは並んで動く。画面は試しの文を読ませている間いつも「試しの文を読ませています。ほかの声を作っているときは、終わるまで待ちます。」と示す。声の登録が重なったときは未決「作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…」で確かめる。 |
| 確認条件 | [作成キューの依頼が、voxcpm2で長い原稿の声を作っている](verification.md#C014) — 作成キューの依頼が、voxcpm2で長い原稿の声を作っている。 / 声の画面で登録した声の「聞く」を押し、続けて声を登録する。 / 試しの読み上げは断られず、同じエンジンの前の作業が終わるまで待ってから作られ、画面は読ませている間いつも「試しの文を読ませています。ほかの声を作っているときは、終わるまで待ちます。」と示す。作成キューの依頼は失敗しない。 |

#### local-ttsのエンジンのサーバー

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["local-ttsのエンジンのサーバー"]
  n1["保護するデータ: local-ttsのエンジンのサーバー（このPCで1つずつ動く）。"]
  n2["排他の範囲: アプリは排他しない。local-ttsとエンジンのサーバーに任せる。"]
  n3["取得順序: 非該当。"]
  n4["確保する時点: 非該当。"]
  n5["競合の勝敗: 同じエンジンへの頼みは、エンジンのサーバーが前の作業を終えてから作り、断らない（2026-11-16にこのMacで、voxcpm2の長い原稿の途中に頼んだ1文が失敗せず、待って作…"]
  n6["解放する時点: 非該当。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
