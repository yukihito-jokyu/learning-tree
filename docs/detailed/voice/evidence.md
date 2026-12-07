<!-- generated-by: write-detailed-design-document; body-sha256: b9058c26e17206155402c6bb1837b80d68d4697ca27494e7bb997e0fa074a14b -->
# 根拠と未決事項と変更

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **WAV**: 音声のファイルの形式。
- **MP4**: 動画のファイルの形式。
- **CPU**: 中央処理装置。
- **GPU**: 画像処理装置。声の合成の速さに効く。
- **CUDA**: NVIDIAのGPUで計算する仕組み。
- **MCP**: Model Context Protocol。AIに道具を渡す取り決め。
- **ACP**: Agent Client Protocol。アプリが作成のAIを動かす取り決め。
- **SSML**: 読み上げの文に、読み方や間を書き込む形式。

[入口に戻る](README.md)

引き継いだ記述と追加提案を分け、未決の影響と要件変更の判断を辿れるようにする。

## 根拠

<a id="S001"></a>
### requirement/requirement-document.md の931行目

[requirement-document.md 931行目](../../requirement/requirement-document.md#L931)

> - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）

SHA-256: `1c44d7431901d58193cf24db3aa56881cf3b1872216238a4fed8bc4511600e61` / requirement

#### requirement/requirement-document.md の931行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["requirement/requirement-document.md の931行目"]
  n1["資料のパス: docs/requirement/requirement-document.md"]
  n2["区分: requirement"]
  n3["引用: - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S002"></a>
### basic-design/basic-design-document.md の558行目

[basic-design-document.md 558行目](../../basic-design/basic-design-document.md#L558)

> - ナレーションの文を直したときは、声と時間の情報を作り直す必要があるため、手直しの反映の依頼を作成キューに入れ、motion-deckとlocal-ttsの命令で作り直す。

SHA-256: `6344a4dbbb035aa6f8319eb130cbcf229c6924a6e8acfc843688cb6ac2af1535` / basic_design

#### basic-design/basic-design-document.md の558行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["basic-design/basic-design-document.md の558行目"]
  n1["資料のパス: docs/basic-design/basic-design-document.md"]
  n2["区分: basic_design"]
  n3["引用: - ナレーションの文を直したときは、声と時間の情報を作り直す必要があるため、手直しの反映の依頼を作成キューに入れ、motion-deckとlocal-ttsの命令で作り直す。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S003"></a>
### detailed-design/research.md の167行目

[research.md 167行目](../app/research.md#L167)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / decision

#### detailed-design/research.md の167行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の167行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れ…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S004"></a>
### detailed-design/research.md の168行目

[research.md 168行目](../app/research.md#L168)

> - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / verification

#### detailed-design/research.md の168行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の168行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omn…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S005"></a>
### detailed-design/research.md の169行目

[research.md 169行目](../app/research.md#L169)

> - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / verification

#### detailed-design/research.md の169行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の169行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project &lt;展開先&gt;/toolsで呼び、doctorとplanが1秒以…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S006"></a>
### detailed-design/research.md の160行目

[research.md 160行目](../app/research.md#L160)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / decision

#### detailed-design/research.md の160行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の160行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S007"></a>
### detailed-design/research.md の170行目

[research.md 170行目](../app/research.md#L170)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / decision

#### detailed-design/research.md の170行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の170行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S008"></a>
### detailed-design/research.md の171行目

[research.md 171行目](../app/research.md#L171)

> - 人の確認（2026-11-15、.appにまとめた基盤のPCアプリ。Info.plistにマイクを使う理由の文を入れ、ad-hocの署名をした）：利用者が.appを開いて「声」の画面の録音を試し、「確認できました」と報告した。WindowsのPCでは試していない。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / verification

#### detailed-design/research.md の171行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の171行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 人の確認（2026-11-15、.appにまとめた基盤のPCアプリ。Info.plistにマイクを使う理由の文を入れ、ad-hocの署名をした）：利用者が.appを開いて「声」の画…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S009"></a>
### detailed-design/research.md の193行目

[research.md 193行目](../app/research.md#L193)

> - 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / verification

#### detailed-design/research.md の193行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の193行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うとき…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S010"></a>
### detailed-design/research.md の197行目

[research.md 197行目](../app/research.md#L197)

> - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

SHA-256: `6b1c0f318f21c20e8e8223e7545a2195230b44e32b9e1b09000050c1d9d0d214` / decision

#### detailed-design/research.md の197行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の197行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: decision"]
  n3["引用: - 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S011"></a>
### detailed-design/research.md の207行目

[research.md 207行目](../app/research.md#L207)

> - 結果（試し）：中核の代わりの台本でmotionの欄を足すと、timelineは6シーンとも印を使い（仮の尺なし、音声あり、1865フレーム）、renderは映像と音声のある62.17秒のMP4を書き出した。motionの欄の無い.jsonでは、そのシーンが仮の尺になり、「原稿が変わったので音声が古いシーン」の注意が出た。1文を直してからssmlと台本をもう一度動かすと、そのシーンだけを作り直し、ほかは飛ばした。

SHA-256: `e1f8b484d4a26de230e9d0aeb66740017ffd2938b525e6c8e521a14fade39cfb` / verification

#### detailed-design/research.md の207行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の207行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 結果（試し）：中核の代わりの台本でmotionの欄を足すと、timelineは6シーンとも印を使い（仮の尺なし、音声あり、1865フレーム）、renderは…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="S012"></a>
### detailed-design/research.md の208行目

[research.md 208行目](../app/research.md#L208)

> - 未確認：本物のVOICEVOX ENGINEと、voxcpm2・omnivoiceの声で同じ道が通るか。印の記録はエンジンによらない処理なので通ると見ている（推測）。本物のVOICEVOX ENGINEとvoxcpm2で通すことは未決U006に残し、確認方法の「プロジェクトの声の参照がvoicevox:3の動画があり…」（詳細設計（声）のC013）と、#48の実装の確認で確かめる。

SHA-256: `e1f8b484d4a26de230e9d0aeb66740017ffd2938b525e6c8e521a14fade39cfb` / verification

#### detailed-design/research.md の208行目

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["detailed-design/research.md の208行目"]
  n1["資料のパス: docs/detailed-design/research.md"]
  n2["区分: verification"]
  n3["引用: - 未確認：本物のVOICEVOX ENGINEと、voxcpm2・omnivoiceの声で同じ道が通るか。印の記録はエンジンによらない処理なので通ると見ている…"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 未決事項

<a id="U002"></a>
### WindowsのWebView2で、窓のPermissionsで…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】WindowsのWebView2で、窓のPermissionsでマイクを使えるか。macOSは、.appにまとめたPCアプリで学習者が録音を試して確かめた（根拠「detailed-design/research.md の171行目」）。 |
| 検証内容・状態 | WindowsのPCでPCアプリを動かし、人が「録音する」を押して許可の問いと録音の長さを確かめる。拒んだときに「ファイルを選ぶ」へ案内されるかも、macOSとWindowsで確かめる。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。macOSで拒んだときの案内だけを確かめる。 |
| 採用できる結果 | 許可の問いが出て、許すと5〜30秒の録音が登録に使え、拒むと理由と代わりの操作が示される。 |
| 独立して進める範囲 | ファイルを選ぶ登録は、この調査を待たずに作れる。 |
| 確認する担当 | 開発者（試作。人の操作が要る） |
| 影響する設計 | [録音から声を登録する](features.md#F003) — 学習者が、自分の声か許可を得た声を、PCの中だけで登録できるようにする。<br>[声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア…](common.md#D002) — 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホアプリと公開ページには置かない。録音はPCの中だけで扱い、取り次ぎ役に流さない（学習者が決めた）。画面はマイクで録音するか音声のファイルを選ばせ、中核が録音をFFmpegで24kHzのモノラルの16ビットのWAVにし、長さが5秒以上30秒以下のものだけを受ける（local-ttsの録音の目安）。学習者が「この録音は自分の声か、本人から使う許可を得た声です」を確かめたときだけ、同意をvoice_registrationsに記録してから、local-ttsのvoice addに録音と文字起こしのファイルと--no-previewと--engineを渡す。確認の文のWAVを画面に返して試聴させる。録音の大きさは20MiBまで、文字起こしは1〜500文字、声の名前は英数字・-・_の1〜40文字とする（追加の提案）。 / 採用: accepted / 検証: passed<br>[設定 › 声（PCアプリ）](ui.md#UI001) — 登録中は「声「名前」を作っています。約1分かかります。作っている間も、ほかの画面を使えます」を示す。登録が終わると「確認の文を聞く」「既定の声にする」「別の声を作る」を示す。失敗は何が起きたかの日本語の文を示し、入力を残す。local-ttsの出力の末尾は登録の行のerrorとログに残し、画面には出さない。 / 声を作れないPCでは知らせを注意の色と記号と文で示し、VoxCPM2とOmniVoiceを「このPCでは使えません」として選べなくし、「録音から声を作る」の区画を出さない。状態は色だけでなく記号と文で示す（晴天の決まり）。 |

#### WindowsのWebView2で、窓のPermissionsで…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["WindowsのWebView2で、窓のPermissionsで…"]
  n1["未決の内容: 【技術調査】WindowsのWebView2で、窓のPermissionsでマイクを使えるか。macOSは、.appにまとめたPCアプリで学習者が録音を試して確かめた（根拠「de…"]
  n2["検証内容・状態: WindowsのPCでPCアプリを動かし、人が「録音する」を押して許可の問いと録音の長さを確かめる。拒んだときに「ファイルを選ぶ」へ案内されるかも、macOSとWindows…"]
  n3["採用できる結果: 許可の問いが出て、許すと5〜30秒の録音が登録に使え、拒むと理由と代わりの操作が示される。"]
  n4["影響する設計: 「録音から声を登録する」 学習者が、自分の声か許可を得た声を、PCの中だけで登録できるようにする。 / 判断「声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア……"]
  n5["独立して進める範囲: ファイルを選ぶ登録は、この調査を待たずに作れる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U003"></a>
### 作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモリが足りない）。別のエンジンが同時に動くとメモリはいくつ要るか。 |
| 検証内容・状態 | voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこのMac（メモリ32GiB）で試した結果: voxcpm2で12文の長い原稿を作っている途中の25秒目に、voxcpm2の1文とomnivoiceの1文を同時に頼んだ。どちらも失敗せず、omnivoiceは51秒（エンジンの起動を含む）、voxcpm2は63秒で終わった。同じエンジンへの頼みは断られず、前の作業を待って作られたと見られる。空きメモリの割合は最も低いときで23%だった。この間、別のプロジェクトも同じvoxcpm2のサーバーで声を作っていたため、時間は参考の値である。声の登録（voice add）の重なりは試していない。 |
| 採用できる結果 | 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったときも待つだけで失敗しないかと、そのときのメモリが確かめられること。 |
| 独立して進める範囲 | 重ならない使い方の設計と実装は進められる。 |
| 確認する担当 | 開発者（試作） |
| 影響する設計 | [作成のAIに声の道具を渡す](features.md#F001) — 作成のAIが、local-ttsのスキルを読まずに、この依頼の声を確かめ、読みを試せるようにする。<br>[録音から声を登録する](features.md#F003) — 学習者が、自分の声か許可を得た声を、PCの中だけで登録できるようにする。<br>[声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホア…](common.md#D002) — 声の登録はPCアプリの「設定 › 声」の画面だけで行い、スマホアプリと公開ページには置かない。録音はPCの中だけで扱い、取り次ぎ役に流さない（学習者が決めた）。画面はマイクで録音するか音声のファイルを選ばせ、中核が録音をFFmpegで24kHzのモノラルの16ビットのWAVにし、長さが5秒以上30秒以下のものだけを受ける（local-ttsの録音の目安）。学習者が「この録音は自分の声か、本人から使う許可を得た声です」を確かめたときだけ、同意をvoice_registrationsに記録してから、local-ttsのvoice addに録音と文字起こしのファイルと--no-previewと--engineを渡す。確認の文のWAVを画面に返して試聴させる。録音の大きさは20MiBまで、文字起こしは1〜500文字、声の名前は英数字・-・_の1〜40文字とする（追加の提案）。 / 採用: accepted / 検証: passed<br>[local-ttsのエンジンのサーバー](common.md#P003) — 同じエンジンへの頼みは、エンジンのサーバーが前の作業を終えてから作り、断らない（2026-11-16にこのMacで、voxcpm2の長い原稿の途中に頼んだ1文が失敗せず、待って作られた）。違うエンジンは並んで動く。画面は試しの文を読ませている間いつも「試しの文を読ませています。ほかの声を作っているときは、終わるまで待ちます。」と示す。声の登録が重なったときは未決「作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…」で確かめる。 / アプリは排他しない。local-ttsとエンジンのサーバーに任せる。 |

#### 作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["作成キューの声の作成と、画面の試しの読み上げや声の登録、voic…"]
  n1["未決の内容: 【技術調査】作成キューの声の作成と、画面の試しの読み上げや声の登録、voice_speakが重なったとき、local-ttsのエンジンのサーバーはどう振る舞うか（待つ・断る・メモ…"]
  n2["検証内容・状態: voxcpm2で長い原稿のspeakを動かしながら、同じエンジンとomnivoiceで試しの読み上げと声の登録を行い、時間・エラー・メモリを測る。 2026-11-16にこの…"]
  n3["採用できる結果: 声の作成と試しの読み上げが重なったときは待たせると決めた（並行制御「local-ttsのエンジンのサーバー」）。残りは、声の登録（voice add）が声の作成と重なったとき…"]
  n4["影響する設計: 「作成のAIに声の道具を渡す」 作成のAIが、local-ttsのスキルを読まずに、この依頼の声を確かめ、読みを試せるようにする。 / 「録音から声を登録する」 学習者が、自分…"]
  n5["独立して進める範囲: 重ならない使い方の設計と実装は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U004"></a>
### VOICEVOXのキャラクターごとの利用規約で、表記「VOICE…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】VOICEVOXのキャラクターごとの利用規約で、表記「VOICEVOX:キャラクター名」をYouTubeの説明に入れることで足りるか。キャラクターごとに追加の条件（商用・クレジットの位置）があるか。 |
| 検証内容・状態 | VOICEVOXの公式の利用規約と、各キャラクターの規約を読み、限定公開のYouTubeの動画と公開ページでの使い方に当てはめる。 2026-11-16に公式の規約を読んだ結果: ソフトの規約（https://voicevox.hiroshiba.jp/term/）はVOICEVOXを使ったと分かる表記を求める。キャラクターの多くは「VOICEVOX:キャラクター名」で営利・非営利とも使える。表記が名前と違うキャラクターがある（「VOICEVOX:もち子(cv 明日葉よもぎ)」「VOICEVOX:Voidoll(CV:丹下桜)」「VOICEVOX:ユーレイちゃん(CV:神崎零)」「VOICEVOX:里石ユカ（つぼみ）」）。No.7とユーレイちゃんは非営利だけで使える。ずんだもん・四国めたんなどの規約（https://zunko.jp/con_ongen_kiyaku.html）は、動画では説明欄か動画の中の分かる場所に書けばよいとする。Webページへの表記の決まりは読んだ規約に無い。政治・宗教の活動や、嘘を広める使い方は禁止である。 |
| 採用できる結果 | 表記の文と置き場と、画面に示す注意が決まる。 表記は話者の名前から作らず、キャラクターごとの表記の表から作る。 |
| 独立して進める範囲 | VOICEVOX ENGINEとのつなぎと話者の選び方は進められる。 |
| 確認する担当 | 開発者（調査） |
| 影響する設計 | [VOICEVOXは、学習者がこのPCで起動したVOICEVOX …](common.md#D004) — VOICEVOXは、学習者がこのPCで起動したVOICEVOX ENGINEを使う。アプリは入れず、起動もしない。場所は既定でhttp://127.0.0.1:50021とし、127.0.0.1かlocalhostのhttpだけを受ける。話者の一覧は/versionと/speakersで読み、stylesのtypeがtalkか無いものだけを使う。local-ttsはVOICEVOXの話者を設定のspeakerからだけ読むため、中核は合成のたびに一時のフォルダに設定（engine=voicevox、speaker、[engines.voicevox]のurl）を書き、local-ttsの--configで渡す。VOICEVOXの話者で作った動画は、YouTubeに上げるときに説明の最後へ「VOICEVOX:キャラクター名」の表記を自動で足す（追加の提案）。 / 採用: proposed / 検証: passed<br>[VOICEVOXの話者でナレーションを作り、表記を入れる](features.md#F005) — 録音から声を作れないPCでも、動画のナレーションを作れるようにする。 |

#### VOICEVOXのキャラクターごとの利用規約で、表記「VOICE…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["VOICEVOXのキャラクターごとの利用規約で、表記「VOICE…"]
  n1["未決の内容: 【技術調査】VOICEVOXのキャラクターごとの利用規約で、表記「VOICEVOX:キャラクター名」をYouTubeの説明に入れることで足りるか。キャラクターごとに追加の条件（商…"]
  n2["検証内容・状態: VOICEVOXの公式の利用規約と、各キャラクターの規約を読み、限定公開のYouTubeの動画と公開ページでの使い方に当てはめる。 2026-11-16に公式の規約を読んだ結…"]
  n3["採用できる結果: 表記の文と置き場と、画面に示す注意が決まる。 表記は話者の名前から作らず、キャラクターごとの表記の表から作る。"]
  n4["影響する設計: 判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」 VOICEVOXは、学習者がこのPCで起動したVOICEVOX ENGINEを使う。アプリは入れず、…"]
  n5["独立して進める範囲: VOICEVOX ENGINEとのつなぎと話者の選び方は進められる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U005"></a>
### 勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】勧めるエンジンの閾値（Macのメモリ24GiBと16GiB、WindowsのGPUのメモリ10GiBと6GiB）は、書き出し（ChromeとFFmpeg）と同時に動かしても足りるか。 |
| 検証内容・状態 | メモリの違うMacとGPUの違うWindowsで、声の作成と書き出しを同時に行い、メモリの不足と時間を測る。 学習者はWindowsの実機の確認をしないと決めた（2026-11-16）。Macのメモリの閾値だけを測る。 |
| 採用できる結果 | 閾値が測った値で決まる。 |
| 独立して進める範囲 | 性能の調べ方と画面は、この閾値のまま作れる。 |
| 確認する担当 | 開発者（試作） |
| 影響する設計 | [PCアプリは起動のときにPCの性能を調べ、エンジンを勧める](common.md#D003) — PCアプリは起動のときにPCの性能を調べ、エンジンを勧める（学習者が決めた）。macOSはsysctlのhw.memsizeとmachdep.cpu.brand_string、Windowsはnvidia-smiの1枚目のGPUの名前とメモリで調べる。Apple Siliconでメモリが24GiB以上ならvoxcpm2、16GiB以上ならomnivoice、WindowsでNVIDIAのGPUのメモリが10GiB以上ならvoxcpm2、6GiB以上ならomnivoice、それ以外（IntelのMac、NVIDIAのGPUの無いWindowsを含む）はvoicevoxを勧め、録音から声を作れないPCとする（閾値は追加の提案）。等号は上の段に入れる。学習者は画面で使うエンジンを変えられるが、声を作れないPCではvoxcpm2とomnivoiceを選べない。性能はPCアプリが動いている間は変わらないものとして、起動のときに1回だけ調べる。 / 採用: accepted / 検証: unverified<br>[PCの性能を調べてエンジンを勧める](features.md#F004) — 録音から声を作れるPCかを学習者が調べなくてよいようにする。<br>[メモリが8GiB・16GiB・24GiBのApple Silic…](verification.md#C011) — メモリが8GiB・16GiB・24GiBのApple SiliconのMacと、IntelのMacと、GPUのメモリが4GiB・6GiB・10GiBのNVIDIAのGPUのあるWindowsと、NVIDIAのGPUの無いWindowsがある（性能の値を差し替えて試す）。 / PCアプリを起動し、声の画面を開く。 / 勧めるエンジンは順にvoicevox・omnivoice・voxcpm2・voicevox・voicevox・omnivoice・voxcpm2・voicevoxになり、voicevoxのPCではVoxCPM2とOmniVoiceを選べず、「録音から声を作る」が出ない。 |

#### 勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["勧めるエンジンの閾値は、書き出しと同時に動かしても足りるか"]
  n1["未決の内容: 【技術調査】勧めるエンジンの閾値（Macのメモリ24GiBと16GiB、WindowsのGPUのメモリ10GiBと6GiB）は、書き出し（ChromeとFFmpeg）と同時に動か…"]
  n2["検証内容・状態: メモリの違うMacとGPUの違うWindowsで、声の作成と書き出しを同時に行い、メモリの不足と時間を測る。 学習者はWindowsの実機の確認をしないと決めた（2026-1…"]
  n3["採用できる結果: 閾値が測った値で決まる。"]
  n4["影響する設計: 判断「PCアプリは起動のときにPCの性能を調べ、エンジンを勧める」 PCアプリは起動のときにPCの性能を調べ、エンジンを勧める（学習者が決めた）。macOSはsysctlのhw…"]
  n5["独立して進める範囲: 性能の調べ方と画面は、この閾値のまま作れる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="U006"></a>
### 中核がシーンごとにlocal-ttsのspeakで作ったWAVと…

| 項目 | 内容 |
| --- | --- |
| 未決の内容 | 【技術調査】deck_voiceで、本物のVOICEVOX ENGINEの話者とvoxcpm2の声のそれぞれで、シーンごとのWAVと全ての文の印ができ、見本のデッキの時間軸とMP4の書き出しまで通るか。 |
| 検証内容・状態 | 基盤のコードでdeck_voiceを作り、2つのシーンの見本のデッキで、voxcpm2の声と本物のVOICEVOX ENGINEの話者のそれぞれで声と時間軸を作り、MP4に書き出す。 2026-12-07に、同梱するmotion-deckとlocal-ttsの源を読み、偽のVOICEVOX ENGINEと中核の代わりの台本で、6シーンの見本のデッキの声・時間軸・MP4の書き出しが通ることを確かめた。分かったmotion-deckの決まりは判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」に書いた。残りは、deck_voiceを作り、本物のVOICEVOX ENGINEとvoxcpm2で通すことである。 |
| 採用できる結果 | 両方のエンジンで、シーンごとのWAVと全ての文の印ができ、時間軸と書き出しが通る。 |
| 独立して進める範囲 | 声の道具・声の画面・声の登録・性能の勧めは、この調査を待たずに作れる。 |
| 確認する担当 | 開発者（試作） |
| 影響する設計 | [デッキのナレーションは、アプリの道具deck_voiceの中で中…](common.md#D007) — デッキのナレーションは、アプリの道具deck_voiceの中で中核が作り、motion-deckのsynthは使わない（学習者が決めた。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具はアプリのものとして新しく作る）。中核はシーンごとにSSMLを作り、依頼の声の参照から作ったlocal-ttsの指定（voxcpm2とomnivoiceは--voiceと--engine、voicevoxは判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」の一時の設定の--config）でspeakを呼ぶ。できたWAVと時刻の印（各文の始めと終わり）をシーンごとに置き、続けて時間軸を作る。どのエンジンでも同じ道を通すため、VOICEVOXの話者だけの別の道を作らない。 / 採用: accepted / 検証: unverified<br>[VOICEVOXの話者でナレーションを作り、表記を入れる](features.md#F005) — 録音から声を作れないPCでも、動画のナレーションを作れるようにする。<br>[プロジェクトの声の参照がvoicevox:3の動画があり、VOI…](verification.md#C013) — プロジェクトの声の参照がvoicevox:3（表記はVOICEVOX:話者A）の動画があり、VOICEVOX ENGINEが起動している。 / voice_speakで読ませ、deck_voiceで2つのシーンの見本のデッキのナレーションを作り、その動画をYouTubeに上げる。 / local-ttsは話者3で/synthesisを呼び、WAVができる。deck_voiceはシーンごとのWAVと各文の始めと終わりの時刻の印と時間軸を作る。YouTubeの説明の最後に「VOICEVOX:話者A」が1回だけ入る。 |

#### 中核がシーンごとにlocal-ttsのspeakで作ったWAVと…

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["中核がシーンごとにlocal-ttsのspeakで作ったWAVと…"]
  n1["未決の内容: 【技術調査】deck_voiceで、本物のVOICEVOX ENGINEの話者とvoxcpm2の声のそれぞれで、シーンごとのWAVと全ての文の印ができ、見本のデッキの時間軸とMP…"]
  n2["検証内容・状態: 基盤のコードでdeck_voiceを作り、2つのシーンの見本のデッキで、voxcpm2の声と本物のVOICEVOX ENGINEの話者のそれぞれで声と時間軸を作り、MP4に書…"]
  n3["採用できる結果: 両方のエンジンで、シーンごとのWAVと全ての文の印ができ、時間軸と書き出しが通る。"]
  n4["影響する設計: 判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」 デッキのナレーションは、アプリの道具deck_voiceの中で中核が作り、motion-deckのs…"]
  n5["独立して進める範囲: 声の道具・声の画面・声の登録・性能の勧めは、この調査を待たずに作れる。"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

## 変更

<a id="CH001"></a>
### 声の扱い（要件定義の「ナレーションの声は、local-ttsに登録した声で作る案がある」と、本体の詳細設計の声の扱い）

| 項目 | 内容 |
| --- | --- |
| 変更対象 | 声の扱い（要件定義の「ナレーションの声は、local-ttsに登録した声で作る案がある」と、本体の詳細設計の声の扱い） |
| 変更前 | ナレーションの声はlocal-ttsに学習者が登録した声で作る。声の登録とエンジンの選び方は、アプリの外で学習者がlocal-ttsで行う。 |
| 変更後 | 作成のAIは声をアプリの声の道具で扱い、学習者はPCアプリの「設定 › 声」で録音から声を登録し、エンジンと既定の声を選ぶ。声を作れない性能のPCではVOICEVOXの話者を使う。 |
| 理由 | 学習者が、local-ttsのスキルではなくアプリの道具にすること、ボイスクローンのページを作ること、性能の足りないPCではVOICEVOXを使うことを求めた（2026-11-15の会話）。 |
| 影響 | 本体の詳細設計の、作成のAIにアプリの道具を提供する境界（道具の一覧）、表projectsの声とapp_settingsの項目、設定の画面、アプリの道具の説明の節。 |
| 根拠 | [detailed-design/research.md の167行目](evidence.md#S003) — - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。<br>[requirement/requirement-document.md の931行目](evidence.md#S001) — - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)） |
| 採用判断 | accepted |

[detailed-design/research.md の167行目](evidence.md#S003)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。

出典: [docs/detailed-design/research.md 167行目](../app/research.md#L167)

[requirement/requirement-document.md の931行目](evidence.md#S001)

> - ナレーションの声は、local-ttsに登録した声で作る案がある（キャンバスのツリーの「声を作る」）。採用は未決。（根拠: [学習ツリーのキャンバス ツリー 新しい動画を作る（キャンバス · ツリー › 動画を作る）](#src-29)）

出典: [docs/requirement/requirement-document.md 931行目](../../requirement/requirement-document.md#L931)

#### 声の扱い（要件定義の「ナレーションの声は、local-ttsに登録した声で作る案がある」と、本体の詳細設計の声の扱い）

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["声の扱い（要件定義の「ナレーションの声は、local-ttsに登録した声で作る案がある」と、本体の詳細設計の声の扱い）"]
  n1["変更前: ナレーションの声はlocal-ttsに学習者が登録した声で作る。声の登録とエンジンの選び方は、アプリの外で学習者がlocal-ttsで行う。"]
  n2["変更後: 作成のAIは声をアプリの声の道具で扱い、学習者はPCアプリの「設定 › 声」で録音から声を登録し、エンジンと既定の声を選ぶ。声を作れない性能のPCではVOICEVOXの話者を使う。"]
  n3["理由: 学習者が、local-ttsのスキルではなくアプリの道具にすること、ボイスクローンのページを作ること、性能の足りないPCではVOICEVOXを使うことを求めた（2026-11-15の会…"]
  n4["影響: 本体の詳細設計の、作成のAIにアプリの道具を提供する境界（道具の一覧）、表projectsの声とapp_settingsの項目、設定の画面、アプリの道具の説明の節。"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<a id="CH002"></a>
### デッキのナレーションの作り方（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」、「VOICEVOXの話者でナレーションを作り、表記を入れる」、確認条件「プロジェクトの声の参照がvoicevox:3の動画があり、VOI…」）と、未決だった話者の渡し方

| 項目 | 内容 |
| --- | --- |
| 変更対象 | デッキのナレーションの作り方（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」、「VOICEVOXの話者でナレーションを作り、表記を入れる」、確認条件「プロジェクトの声の参照がvoicevox:3の動画があり、VOI…」）と、未決だった話者の渡し方 |
| 変更前 | デッキのナレーションはmotion-deckのsynthで作る。synthはlocal-ttsに話者を渡せないため、話者を渡す口を利用者のスキルに足すかを利用者に聞く未決とし、それまでVOICEVOXの話者のナレーションを失敗にする。 |
| 変更後 | デッキのナレーションは、アプリの道具deck_voiceの中で中核がシーンごとにlocal-ttsで作る。VOICEVOXの話者も一時の設定で渡すため、未決は無くなった。 |
| 理由 | 利用者が、motion-deckとlocal-ttsのスキルは参考であり、アプリの道具は新しく作ると決めた（2026-11-15の会話）。 |
| 影響 | 判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」と「VOICEVOXの話者でナレーションを作り、表記を入れる」の未決、確認条件確認条件「プロジェクトの声の参照がvoicevox:3の動画があり、VOI…」、本体の詳細設計の声の作り直し（本体の判断「手直しは、場面の文字とナレーションの文を画面で直接直すことと、指…」・本体の「motion-deck・local-ttsの命令を実行する」・本体の「作成のAIにアプリの道具を提供する」）。 |
| 根拠 | [detailed-design/research.md の170行目](evidence.md#S007) — - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。 |
| 採用判断 | accepted |

[detailed-design/research.md の170行目](evidence.md#S007)

> - 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。

出典: [docs/detailed-design/research.md 170行目](../app/research.md#L170)

#### デッキのナレーションの作り方（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」、「VOICEVOXの話者でナレーションを作り、表記を入れる」、確認条件「プロジェクトの声の参照がvoicevox:3の動画があり、VOI…」）と、未決だった話者の渡し方

矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["デッキのナレーションの作り方（判断「デッキのナレーションは、アプリの道具deck_voiceの中で中…」、「VOICEVOXの話者でナレーションを作り、表記を入れる」、確認条件「プロジェクトの…"]
  n1["変更前: デッキのナレーションはmotion-deckのsynthで作る。synthはlocal-ttsに話者を渡せないため、話者を渡す口を利用者のスキルに足すかを利用者に聞く未決とし、それま…"]
  n2["変更後: デッキのナレーションは、アプリの道具deck_voiceの中で中核がシーンごとにlocal-ttsで作る。VOICEVOXの話者も一時の設定で渡すため、未決は無くなった。"]
  n3["理由: 利用者が、motion-deckとlocal-ttsのスキルは参考であり、アプリの道具は新しく作ると決めた（2026-11-15の会話）。"]
  n4["影響: 判断「VOICEVOXは、学習者がこのPCで起動したVOICEVOX …」と「VOICEVOXの話者でナレーションを作り、表記を入れる」の未決、確認条件確認条件「プロジェクトの声の参照…"]
  n5["採用判断: accepted"]
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
```

</details>


矢印は項目と条件の対応を示す。実行順序ではない。厳密な全文は同じ項目の表にある。
