# 技術調査の記録（2026-11-15）

詳細設計の【技術調査】（作成のAIとのつなぎ、motion-deck、YouTube、Cloudflare、Goの部品）を調べた結果を記録する。各行は「確かめた方法」と「結果」を書く。公式資料を読んだ結果は資料の記載であり、この学習ツリーでの実機の動作は、試作で確かめるまで未確認とする。

## 要約

- 要約1（Claude Code・motion-deck・Wails）：接続の部品は@agentclientprotocol/claude-agent-acp v0.107.0（Node 22以上）、Goはcoder/acp-go-sdk v0.13.5で、ACPのv1の仕様ではcwdは絶対パス、stopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelled、取り消しは答えの無いsession/cancelで待っている許可の要求にはcancelledで答え、許可の要求のtoolCallのkind・locations・rawInputは任意である。motion-deckはnode scripts/motion.mjs <命令> <フォルダ>で、renderはout/<フォルダ名>.mp4、pptxはout/<フォルダ名>.pptx、stillは指定のフレームのPNG（このPCで2枚約1.2秒）を作り、長さはtimeline.jsのtotalFrames÷fps、字幕はtimeline.jsのscenes[].cues、ナレーションはscript.jsonのlines、場面の文字はindex.htmlのsection[data-scene]の中の自由なHTMLにあり、再生中のページにはwindow.__motionPlayer（seek・frame）がある。Wails v3.1.0は二重起動をSingleInstanceOptionsで防げ、画面の住所はmacOSでwails://localhost、Windowsでwails.localhostであり、go-keyringはmacOS・Windows・Linuxの資格情報の保管に対応する。
- 要約2（YouTube・Cloudflare）：videos.insertは専用の枠で1日100回、videos.updateは1回50単位で1日10,000単位、未審査のプロジェクトからの動画はもう非公開に固定されず、updateにはyoutubeかyoutube.force-sslの範囲が要り、再開できる送信はContent-Range: bytes */大きさの問い合わせで308なら続き・201なら完了・404なら最初からである。埋め込みはRefererで名乗る必要があり、seekToとgetCurrentTimeで操作する。Durable ObjectsはSQLiteの保管なら無料の枠でも使え、休止できるWebSocketの受け取る1通は32MiBまで、WorkersのCPU時間は無料の枠で1回10ミリ秒・有料で既定30秒、Web CryptoはPBKDF2・ECDSA・ECDH・AES-GCM・HKDFに対応し、PagesはX-Robots-Tagを_headersで付けられ、iPhoneのWebプッシュは16.4以上のホーム画面のWebアプリで学習者の操作から許可を求める。
- 要約3（未確認で試作が要るもの）：ACPの部品の認証の方法と許可の要求の実際の中身、Wailsの画面の中で動画のHTMLを操作できるか、wails://localhostでYouTubeの埋め込みが再生できるか、Googleの更新用の鍵が切れる条件、PBKDF2が無料の枠の10ミリ秒に収まるか、iPhoneでWebプッシュが届き鍵が残るか、スマホの操作の答えの待ち時間は、どれも試作で確かめる。
- 要約4（回答の後の追加調査）：Codexの接続の部品は@agentclientprotocol/codex-acp v2.6.0（旧名@zed-industries/codex-acpは非推奨）で、Codex App Serverを起動してACPに変換し、認証はChatGPTのログインかCODEX_API_KEY・OPENAI_API_KEYのAPIの鍵、最初の動き方はINITIAL_AGENT_MODE（read-only・workspace-write・agent・agent-full-access）で選び、@openai/codex ^0.166.0を同梱しCODEX_PATHで別のCodexを使える。Durable ObjectsのSQLiteは無料の枠でアカウント全体5GB、1行・BLOBは8MBまで、書き込みは1日100,000行までである。local-ttsはApple SiliconのMac、またはWindows 10/11とNVIDIAのGPUで動く。
- 要約5（接続の部品の起動の試験、2026-11-15）：このPCでclaude-agent-acp v0.107.0とcodex-acp v2.6.0を起動し、initialize・session/new・session/promptを送った。どちらもAPIの鍵なしに学習者のログイン（Claude Pro、ChatGPT）で動き、進み具合はsession/updateのtool_callとagent_message_chunkで届いた。Claude Codeのセッションはautoのモードで始まって許可を聞かずに外へ書いたが、session/set_modeでdefaultにすると、読み取りの命令は聞かず、命令の実行とファイルの書き込みは許可を求め、要求にはkind・rawInput（命令の文かファイルのパス）・locationsが入った。Codexのセッションはagentのモードで始まり、workspace-writeにすると作業の場所の中の書き込みと命令は聞かずにサンドボックスの中で行い、外へ書く命令だけ許可を求め、要求にはkindとrawInputの命令の文と作業の場所が入り、locationsは無かった。/tmpはサンドボックスの中でも書けた。許可を待つ間のsession/cancelは、どちらも30ミリ秒以内にstopReason=cancelledで返った。実行中の命令の取り消しでは、Claude Codeは1秒以内に子のプロセスが消えたが、Codexは答えが返った6秒後も子のプロセスが残り、接続の部品を終了させると消えた。続けて、Goのcoder/acp-go-sdk v0.13.5からも同じやり取りができ、部品をプロセスグループごと止めるとCodexの子のプロセスも消えた。ログインしていない状態では、Codexはsession/newで、Claude Codeはsession/promptで、エラー（-32000、Authentication required）を返し、Claude Codeは_auth/status_updateでNot logged inを知らせた。Codexがmotion-deckの命令を直接実行すると、synthはuvの~/.cache/uvへの書き込みを、renderはブラウザーの起動をサンドボックスに止められ、権限を上げる許可を求めて許すと動いた。アプリの道具の代わりのMCPのサーバー（stdio）をsession/newで渡すと、2つのAIとも、その道具だけで説明を読み、check・synth・timeline・renderを終えてMP4を作った。道具の呼出しの許可の要求は、Claude Codeではkind=otherと道具の名前と引数、Codexではkind=executeとtoolCallIdだけで、名前は直前のtool_callの知らせ（mcp.learning-tree.<道具>）にあった。
- 要約6（試作、2026-11-15）：Wails v3.1.0のmacOSの画面（wails://localhost）で、AssetOptions.Handlerがos.Openとhttp.ServeContentで配る動画のHTMLを同じオリジンのiframeで開き、window.__motionPlayerのseekで時刻を移し、frameで位置を読み、音声も鳴った（GoのFileServerのindex.htmlへの転送はwails://の中でたどられず、使えない）。製品では、作成のAIが書いた動画のHTMLから中核を呼べないように、iframeをsandbox="allow-scripts"で別のオリジンにし、中核がAssetOptions.Middlewareで配るindex.htmlに差し込む台本（motion-bridge.js）とpostMessageで__motionPlayerを操作する。中核は、Wailsの受け口の/wails/runtimeへの要求のうちPOSTでないかx-wails-client-idの見出しが無いもの（画面の呼び出しはいつも見出し付きのPOSTで、macOSのWKWebViewはOriginもSec-Fetch-Siteも付けない）と、/wails/の下へのOrigin: nullかSec-Fetch-Site: cross-siteの要求を断り、動画の答えにContent-Security-Policy: sandbox allow-scripts; connect-src 'none'を付ける（人が決めた（2026-12-07、PR #187））。YouTubeの埋め込みはwails://ではエラー153になり、Goが127.0.0.1で配るページの中ではseekTo・getCurrentTime・音ありの再生が動き、wails://の画面のiframeに入れてもpostMessageで位置を親に送れた。場面の文字は、section[data-scene]の中の文字のトークンを、場面の中の順番と元のバイトのハッシュで指し、その範囲のバイトだけを置き換えると、ほかのバイトを変えずに書き戻せ、ナレーションを直すとsynthは変わったシーンだけを作り直し、checkが通った。Goの1つの実行ファイルを中核と道具のサーバー（MCPのstdio）の両方にし、道具のサーバーが127.0.0.1の受け口に一度だけの鍵と依頼のIDで取り次ぐ形で、Claude CodeとCodexは、組み込んだ説明（作り方・見た目の決まり・シーンの書き方・原稿とナレーションの4つの節）と5つの道具（guide・deck_init・deck_check・deck_still・deck_voice）だけで、見本と同じ見た目のデッキをcheckのエラー0件で作った。声の作成は約5分かかり、道具が40秒で「作成中」を返して呼び直させる形で待てた。Codexの部品はユーザーの~/.codexの設定（サンドボックスの外で動くnode_replなど）を、Claude Codeの部品はユーザーの設定（フック・CLAUDE.md・プラグイン）を読み込み、Codexは許可の要求なしにnode_replを使った。CodexはCODEX_HOMEとHOMEを分けてCODEX_CONFIGで機能を切り、Claude Codeはsession/newの_meta.claudeCode.options.settingSourcesを空にすると、これらを読み込まなくなった。 小さな確認（2026-11-15）：接続の部品は、版を固定したpackage.jsonとpackage-lock.jsonから空のキャッシュでnpm ci --ignore-scriptsで取り込めた（32秒、約800MB、そのOSの実行ファイルだけが入り、取り込みのスクリプトは無い）。node_modules/.binのclaude-agent-acpとcodex-acpを直接起動すると、どちらもログインが通り、アプリの道具の一覧を読み、道具の呼出しが許可の要求になった。settingSourcesを空にしてもclaude.aiのコネクターの道具（例：mcp__claude_ai_Claude_Docs__guide）は見え、呼出しはkind=otherでその名前の許可の要求になった。環境変数ENABLE_CLAUDEAI_MCP_SERVERS=falseで起動すると、コネクターの道具は読み込まれなかった。ナレーションの文は、script.jsonをJSONの読み取りで辿ってscenes[場面].lines[番号]のtextの値のバイトの範囲を求めて置き換えると、同じ文が2回ある場合も指した文だけが変わり、ハッシュが古いとCONFLICTで止まった。

## 利用者の決定

- 利用者の決定（2026-11-15の会話）：PCアプリはWailsのv3を使う。環境と設定（選択式の回答）として、PCアプリはmacOSとWindowsの両方で動かす。作業フォルダは初めて起動したときに選び、設定で変えられる。設定に既定の声・既定の書き出し・「どこから来たか」の場面・キューを自動で進めるを作り、画面の大きさは作らない。声はプロジェクトごとに選ぶ。文字数の上限は、題（プロジェクト名・動画の題・テンプレート名）100、説明（プロジェクトとテンプレートの説明・用語）1000、指示文（解説する内容・指示文・手直しの指示・テンプレート本文）4000とする。
- 用語の文字数の上限は、PR #210 で 100 に改めた（人が決めた、2026-12-07、PR #210）。題と同じく、前後の空白を除いて1文字以上100文字以下とする。
- 利用者の決定（2026-11-15の会話、選択式の回答）：Cloudflare。公開ページと取り次ぎ役は独自ドメインに置く。ドメインはこれから取得し、名前は配備のときに決める。Cloudflareは学習者のアカウントに無料の枠で配備する。
- 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。
- 利用者の決定（2026-11-15の会話、選択式の回答）：手直しと削除。手直しで長さが変わったときは切り出し点の時刻を残し、派生に「切り出し点を確かめてください」と示す。手直しが失敗または取り消されたときは、手直しの前に戻す。待ち・作成中の依頼がある動画とプロジェクトの削除は断る。公開中のプロジェクトを削除したときは公開をやめ、YouTubeの動画は残す。元に戻す入口は、削除の後の通知と削除した動画の一覧の2つにする。
- 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。
- 利用者の決定（2026-11-15の会話、選択式の回答）：AIの資源はClaude CodeとCodexの2つを想定する。どちらを使うかは依頼ごとに選び、既定は設定で決める。作成は全体で1本ずつ進める。選んだAIがつながらないときは待ちのまま止め、自動で他方へ移さない。認証は、どちらも学習者の定額のログインとし、APIの鍵はアプリで扱わない。初めて起動したときの既定の作成のAI（default_agent）はClaude Codeとする（2回目の質問の回答）。スキルの置き場（3回目の質問）：スキルは価値があるため、プロンプトを書き換えられる場所に置かない。アプリそのものにスキル並みの制御を持たせ、アプリに組み込んだMCPのサーバーで説明と作業の道具を渡す案で進める。
- 利用者の許可（2026-11-15の会話）：このPCで接続の部品を起動して試してよい（作成のAIとのつなぎの調査）。このときは起動が自動の権限の判定に止められたが、その後、学習者の依頼（認証は学習者が行い、ほかは開発者が行う）で起動の試験を行った（要約5）。
- 利用者の決定（2026-11-15の会話、選択式の回答）：追加の提案と起動の試験（2回目の質問）。追加の提案のうち、スマホアプリの画像はPCから受け取る、合言葉の間違いは見る人の住所ごとに数える、作業フォルダを変えても既存のプロジェクトは動かさない、画面での手直しの保存をスマホから受けるかは既定のAIの接続で判定する、の4つをそのまま採用する。接続の部品を起動する試験は、試作の段階まで行わない。
- 確認した版：Wails v3の安定版はv3.1.0である（Goのモジュールの一覧で確認。より新しいものはv3.2.0-nightlyの試験版だけ）。

## Claude Code と Agent Client Protocol

- 接続の部品：npmの@agentclientprotocol/claude-agent-acpがv0.107.0（2026-11-13更新）で、Node 22以上を要する。旧名の@zed-industries/claude-agent-acpは改名済み（npmの非推奨の表示で確認）。
- Goの部品：github.com/coder/acp-go-sdkの最新はv0.13.5（pkg.go.devの版の一覧で確認）。ClientSideConnectionにInitialize・Authenticate・NewSession・Prompt・Cancelがあり、クライアントはRequestPermissionとSessionUpdateを実装する。
- ACPの仕様（agentclientprotocol.comのv1）：session/newのcwdは絶対パスでなければならず、結果はsessionIdである。
- ACPの仕様：session/promptの結果のstopReasonはend_turn・max_tokens・max_turn_requests・refusal・cancelledの5つである。
- ACPの仕様：session/cancelは答えの無い知らせである。クライアントは待っている全てのsession/request_permissionにcancelledで答えなければならず、エージェントは止めた後にstopReason=cancelledで答えなければならない。
- ACPの仕様：session/updateの種類は、agent_message_chunk・tool_call・tool_call_update・plan・usage_updateなど14種類である。
- ACPの仕様：session/request_permissionは、toolCall（toolCallIdだけが必須で、kind・locations・rawInputは任意）とoptionsを持つ。optionsのkindはallow_once・allow_always・reject_once・reject_alwaysで、答えはoutcome=selectedとoptionIdか、outcome=cancelledである。
- ACPの仕様：toolCallのkindはread・edit・delete・move・search・execute・think・fetch・switch_mode・otherで、locationsのpathは絶対パスである。
- ACPの仕様：認証はinitializeの答えのauthMethodsで示され、authenticateにmethodIdを送る。種類はagent（既定）とterminalである。
- 未確認：claude-agent-acpが学習者のClaude Codeのログインを使うか、APIの鍵を要するかは、READMEに書かれていない。
- 未確認：許可の要求に、実際にパスと命令の文が入るか。このPCで部品を起動する試験は、自動の権限の判定に止められたため実施していない。

## motion-deck

- 命令の呼び方（motion-deckのSKILL.mdで確認）：node "<motion-deckのフォルダ>/scripts/motion.mjs" <命令> <デッキのフォルダ> [引数]。命令はinit・check・still・synth・timeline・render・pptx・bundle・runtimeである。
- 出力の場所（player.mdで確認）：renderは既定でout/<フォルダ名>.mp4、pptxは既定でout/<フォルダ名>.pptx、stillはout/stills/<フレーム>-<シーン>.pngに書き、どれも--outで変えられる。
- 必要なもの（SKILL.mdで確認）：Node.js 22以上、FFmpeg、ChromeかChromiumかEdgeである。このPCにはNode v26.12.1とFFmpegがある。
- 動画の長さ（motion.mjsで確認）：timeline.jsはwindow.MOTION_TIMELINE = {...}の1行で、fpsとtotalFramesを持つ。長さのミリ秒はtotalFrames×1000÷fpsで求まる。見本のデッキgo-std/00-mapでは30fps・5199フレーム（173.3秒）だった。
- 字幕の取り出し（motion.mjsで確認）：timeline.jsのscenes[].cues[]に、文ごとのtext・start・end（フレーム）がある。
- 画面の画像（このPCで実行して確認）：still <デッキ> --frames 0,900 --out <場所> --no-contactで、1920×1080のPNGが2枚、約1.2秒でできた。
- ナレーションの文（narration.mdで確認）：script.jsonのscenes[].lines[]にあり、文字列か、text・say・name・pauseなどを持つオブジェクトである。
- 場面の文字（SKILL.mdとtemplate/index.htmlで確認）：index.htmlの<section data-scene="シーンのID">の中のHTMLに、Claude Codeが自由な形で書く。決まった要素のIDは無い。
- 声の作り直し（narration.mdで確認）：script.jsonを直した後にsynthを実行すると、原稿が変わったシーンだけを作り直し、続けてtimelineで尺を作り直す。timeline.js・narration/・build/・out/は生成物で、手で直さない。
- 再生の操作（runtime/motion.jsで確認）：index.htmlを普通に開くとwindow.__motionPlayerができ、seek・play・pause・frame（今のフレーム）・playingを持つ。#f=フレームで開くとその位置から始まる。
- 未確認：Wailsの画面の中のiframeから__motionPlayerを呼べるか（同じオリジンで開く必要がある）。

## YouTube

- 割り当て（developers.google.comのdetermine_quota_costとvideos.insertで確認）：videos.insertは専用の枠で1日100回（1回1単位）、videos.updateは1回50単位で、ほかの操作と合わせて1日10,000単位である。
- 未審査のプロジェクト（videos.insertと改訂履歴の2026-11-02で確認）：未審査のAPIのプロジェクトから上げた動画は、もう非公開に固定されない。
- 許可の範囲：videos.insertはyoutube.uploadかyoutubeなどを受け、videos.updateはyoutubeかyoutube.force-sslなどを要し、youtube.uploadでは足りない。
- 大きさ：上げられるファイルは256GBまでで、MIMEはvideo/*かapplication/octet-streamである。
- 再開できる送信（using_resumable_upload_protocolで確認）：POSTで始めるとLocationの見出しに送信先の場所が返る。途中で切れたら、Content-Range: bytes */全体の大きさの空のPUTで状態を問い合わせる。308とRangeなら続きから送り、201なら完了で、動画の資料が返る。404なら場所が切れていて、最初から送り直す。
- 埋め込みの再生の枠（iframe_api_referenceとplayer_parametersで確認）：enablejsapi=1で操作でき、seekTo(秒, allowSeekAhead)で移り、getCurrentTimeで位置を読む。startは整数の秒で、近いキーフレームから始まる。
- 埋め込みの条件（required-minimum-functionalityで確認）：埋め込む側はHTTPのRefererで名乗る必要があり、Referrer-Policyで送らないようにしてはいけない。再生の枠は200×200ピクセル以上である。
- Wailsの画面の住所（Wails v3.1.0のソースで確認）：macOSはwails://localhost、Windowsはwails.localhostである。独自の住所の形では、YouTubeが求めるRefererが付かない恐れがある（他のアプリでエラー153の報告がある）。
- 未確認：Googleの許可の更新用の鍵が切れる条件、Wailsの画面とiPhoneのホーム画面のWebアプリで埋め込みが再生できるか。

## Cloudflare

- Durable ObjectsのWebSocket（developers.cloudflare.comで確認）：休止できる接続（ctx.acceptWebSocketとwebSocketMessage）を勧めている。受け取る1通の上限は32MiBである。
- 無料の枠（limitsのページで確認）：Durable ObjectsはWorkersの無料の枠でも使えるが、SQLiteの保管を持つ種類だけである。無料の枠は1日にリクエスト100,000件、行の書き込み100,000件、全体で5GBである。
- 処理時間（Workersのlimitsで確認）：1回のHTTPのリクエストのCPU時間は、無料の枠で10ミリ秒、有料の枠で既定30秒（最大5分）である。
- 暗号（Web Cryptoのページで確認）：Workersは、PBKDF2・ECDSA・ECDH・AES-GCM・HKDFに対応する。Webプッシュの署名と暗号化と、合言葉の照合をWorkersの中で計算できる。PBKDF2の反復回数の上限の記載は無い。
- 試行の制限（Rate Limitingのページで確認）：Rate Limitingの紐付けは、期間が10秒か60秒の近似の数え方で、厳密に数えるならDurable Objectsを勧めている。
- 検索エンジンに載せない印（Pagesのheadersのページで確認）：_headersのファイルに/*の規則を書くとX-Robots-Tagを付けられる。Pages Functionsの答えには付かないため、コードで付ける。
- iPhoneのWebプッシュ（webkit.orgの記事で確認）：iOSとiPadOSの16.4以上で、ホーム画面に置いたWebアプリだけが受け取れる。許可はボタンを押すなどの学習者の操作から求めなければならない。
- iPhoneの保存（webkit.orgの記事で確認）：ホーム画面のWebアプリも、ブラウザーと同じ割り当てである。持続は保証されず、navigator.storage.persistの許可は発見的に決まる。
- 未確認：PBKDF2の反復回数が無料の枠の10ミリ秒に収まるか、iPhoneで鍵が消えずに残るか、Webプッシュが届くか。

## Go側の部品

- Wails v3.1.0（ソースで確認）：二重起動はSingleInstanceOptions（UniqueIDとOnSecondInstanceLaunch）で防げる。画面へはEventManager.Emit(名前, データ)で知らせ、AssetOptions.HandlerとMiddlewareで任意のファイルを配れる。
- OSの資格情報（go-keyringのREADMEで確認）：github.com/zalando/go-keyringは、macOSのキーチェーン（/usr/bin/securityを使う）、Windowsの資格情報マネージャー、LinuxのSecret Serviceに対応し、SetとGetを持つ。
- 未選定：SQLiteの部品（cgoの要るものか要らないものか）。

## Codex と Agent Client Protocol（追加）

- 確かめた方法：npmの登録情報（npm view）と、@agentclientprotocol/codex-acp@2.6.0の配布物の説明文（README.md）を読んだ。
- 結果：@agentclientprotocol/codex-acpの最新はv2.6.0（2026-11-12更新）。旧名の@zed-industries/codex-acp v0.16.0は「@agentclientprotocol/codex-acpに置き換えた」と非推奨の表示がある。
- 結果：標準入出力のACPの部品で、Codex App Serverを起動し、ACPの要求をCodexの操作に変える。依存に@openai/codex ^0.166.0がある。このPCのCodexはcodex-cli 0.169.0で、CODEX_PATHで指せる。
- 結果：認証はinitializeでauthMethodsとして示され、ChatGPTのログイン（NO_BROWSER=1で隠せる）か、CODEX_API_KEY・OPENAI_API_KEYのAPIの鍵で行う。
- 結果：最初の動き方はINITIAL_AGENT_MODEでread-only・workspace-write・agent・agent-full-access・permission-profile:<id>から選ぶ。許可の要求（permission request）とシェルの命令・ファイルの変更の知らせを送る。
- 未確認：このPCで部品を起動する試験は、学習者の許可を得た後も自動の権限の判定に止められ、実施していない。許可の要求の中身と取り消しの動きは試作で確かめる。

## Cloudflareの保存の上限（画像の置き場）

- 確かめた方法：Cloudflareの公式の資料（Durable Objectsのlimitsとpricing、2026-11-13の版。R2のpricing、2026-10-30の版）を読んだ。
- 結果：SQLiteの保管のDurable Objectsは、無料の枠でアカウント全体5GBまで。1行・文字列・BLOBは8MBまで、SQLの文は100KBまで、束縛する値は100個まで。無料の枠の書き込みは1日100,000行、読み取りは1日500万行で、UTCの0時に戻る。
- 結果：1つのDurable Objectの上限は表では10GB、よくある質問では無料の枠で1GBと書かれ、資料の中で食い違う。画像の置き場は1GBを超えない前提で設計する。
- 結果：R2の無料の枠は月10GB・Class Aの操作が月100万回である。支払い方法の登録が要るかは、この資料からは分からない。

## Windowsでの動作（PCの対象を決めた後）

- 確かめた方法：このPCのlocal-ttsのスキルの説明を読んだ。動く環境の欄の要約：Apple SiliconのMac（OmniVoice・VoxCPM2はMPS、S2はMetal）、またはWindows 10/11とNVIDIAのGPU（OmniVoice・VoxCPM2はCUDA 12.8版のPyTorch、S2はCUDA 12.4以上で組み立てる）で動き、uvとFFmpegが要る。導入にはHugging Faceへの接続、S2の組み立てにはGit・CMake・WindowsではVisual Studio C++・MacではXcode Command Line Tools・GitHubへの接続が要る。
- 結果：local-ttsは、Apple SiliconのMac（MPS・Metal）か、Windows 10/11とNVIDIAのGPU（CUDA）で動く。uvとFFmpegが要る。WindowsではNVIDIAのGPUが無いと声を作れない。
- 未確認：Windowsでのmotion-deckの書き出しと、Wailsの画面の動きは試作で確かめる。


## 接続の部品の起動の試験（2026-11-15）

- 確かめた方法：作業用のフォルダの台本acp_probe2.mjsとacp_probe3.mjsで、空の作業の場所と、その外のフォルダを用意し、2つの部品をnpxで起動した。外への書き込み・作業の場所の中のファイルの作成・命令の実行を頼み、許可の要求は全て断った。続けて、許可を待つ間の取り消しと、許した長い命令（python3でsleep）の実行中の取り消しを送り、pgrepで子のプロセスを見た。
- 結果（認証）：Claude CodeはinitializeのauthMethodsが空で、auth/status_updateの知らせでauthenticated（Claude Pro）を送った。CodexはauthMethodsにapi-keyとchat-gptを返したが、authenticateを送らずに既存のChatGPTのログインで動いた。
- 結果（モード）：Claude Codeの選べるモードはdefault・acceptEdits・plan・auto・bypassPermissionsで、始まりはautoだった。Codexはread-only・workspace-write・agent・agent-full-accessで、始まりはagentだった。どちらもsession/set_modeで変えられた。
- 結果（許可の要求）：Claude Code（default）は、Bashの要求にkind=execute・rawInput.command・locations（書く先のパス）、Writeの要求にkind=edit・rawInput.file_path・locationsを入れた。選択肢はallow_once・allow_always・reject_once。Codex（workspace-write）は、外へ書く命令にだけkind=execute・rawInput.command・rawInput.cwdの要求を出し、locationsは無かった。作業の場所の中の編集のtool_callにはパスが無かった。
- 結果（取り消し）：許可を待つ間の取り消しは、Claude Codeが8ミリ秒、Codexが26ミリ秒でstopReason=cancelledを返した。実行中の命令では、Claude Codeは約10ミリ秒で返り、1秒後には子のプロセスが無かった。Codexは約30ミリ秒で返ったが、子のプロセスは6秒後も残り、部品のプロセスを終了させると消えた。
- 未確認：Codexのサンドボックスの中で、motion-deckの書き出し（ブラウザーを起動する）とlocal-tts（このPCの音声のサーバーにつなぐ）が動くか。ログインが切れたときに、Codexがどう知らせるか。Goのacp-go-sdkで同じやり取りができるか。

## motion-deckの命令とアプリの道具の試験（2026-11-15）

- 確かめた方法：1シーン・2文の見本のデッキを用意し、作業用のフォルダの台本acp_probe4.mjs（命令を直接実行させる）とacp_probe5.mjs（MCPのサーバーmcp_server.mjsの道具を使わせる）で、2つのAIにsynth・timeline・renderを頼んだ。音声のサーバーは毎回止めてから始めた。Goの台本（goacp/main.go）と、設定のフォルダを空にしたログインしていない状態も試した。
- 結果（命令を直接）：Claude Code（default）は命令ごとにkind=executeとrawInput.commandの許可の要求を出し、許すと約50秒で3つとも終えた。Codex（workspace-write）は、synthで~/.cache/uvへのロックの書き込みが「Operation not permitted」になり、renderもサンドボックスの中で失敗した。指示文で権限を上げる許可を求めてよいと書くと、許可の要求を出し、許すと約55秒で終えた。
- 結果（アプリの道具）：session/newのmcpServersにstdioのサーバー（名前learning-tree）を渡すと、2つのAIともtools/listで道具を見つけ、guideの返す文字を答え、deck_runでcheck・synth・timeline・renderを順に呼んでMP4を作った（Claude Code約54秒、Codex約58秒）。道具はアプリ側のプロセスで動くため、Codexのサンドボックスに止められなかった。
- 結果（スキルの見つけ方）：作業の場所の.claude/skillsと.agents/skillsにスキルへのリンクを置くと、Claude Codeはavailable_commands_updateにmotion-deckとlocal-ttsを示し、Codexも$motion-deckと$local-ttsを示した。ただしリンクの先は作業の場所の中のパスに見えるため、中の書き込みを許すとリンクを通して元のスキルを書き換えられる。学習者の決定により、この方法は採らない。
- 結果（Go）：acp-go-sdkのNewClientSideConnectionで、initialize・session/new・session/set_mode・session/prompt・許可の要求・session/cancelが2つのAIと動いた。Claude Codeの_auth/status_updateは拡張の受け口で受けられ、auth/status_updateは受け口が無くログにエラーが出るだけだった。
- 未確認：アプリの道具と組み込みの説明だけで、作成のAIが手本の見た目のデッキを書けるか。GoでstdioのMCPのサーバーを作り、中核とつなぐ方法。
## Wailsの画面の試作（2026-11-15）

- 確かめた方法：Wails v3.1.0で小さな試作（作業用のフォルダのwailsproto）を作り、このMac（macOS、WKWebView）で動かした。画面のページが自分で試験を進め、結果を/reportに送ってGoが記録する形にし、人の操作なしで確かめた。動画のHTMLは、スキルで作った見本のデッキ（go-std/03-concurrency、音声あり）を、AssetOptions.Handlerで/deck/の下に配った。
- 結果（動画のHTML）：画面の住所はwails://localhostで、/deck/index.htmlを同じオリジンのiframeで開くと、親のページからwindow.__motionPlayerを読めた。seek(4500)の後にframeは4500、音声の位置は150秒になった。play()で2.5秒の間にframeが約66進み、音声も約2.2秒進んだ（自動再生の許可の設定は付けていない）。pause()で止まり、iframeのlocation.hashに#f=4566が残った。再生中にframeを0.2秒ごとに読めた。親からiframeの文書にキーの出来事を送ると、Pで発表モードに切り替わった。
- 結果（配り方）：GoのFileServerは/index.htmlへの要求を./への転送で返すが、wails://の中ではこの転送がたどられず、iframeが空になった。ファイルをos.Openとhttp.ServeContentで直接返すと動き、音声は範囲の要求（206）で読まれた。
- 結果（seekの時機）：音声の長さを読み込む前のseek(900)では、frameは900になったが音声の位置は0のままだった。再生を始めるとframeの位置から音声が始まる作りのため、再生には影響しない。
- 結果（YouTube、wails://）：wails://localhost/yt.htmlでIFrame Player APIの埋め込みを作ると、onReadyの直後にonErrorのコード153（埋め込む側の名乗りが無い）になり、再生できなかった。
- 結果（YouTube、このPCの中の住所）：Goが127.0.0.1の空いているポートで小さなHTTPのサーバーを開き、そこで埋め込みのページを配った。画面をそのページにした場合と、wails://の画面のiframeにした場合の両方で、onReady・seekTo(30)・getCurrentTime（30.5秒）・音ありのplayVideo（3秒で33.5秒）・pauseVideoが動いた。iframeの場合、埋め込みのページからpostMessageで親のwails://のページに位置を送れた。見本の動画はIFrame Player APIの説明で使われている公開の動画（M7lc1UVf-VE）で、限定公開の動画では試していない。
- 未確認：Windows（wails.localhost、WebView2）とiPhoneでの同じ試験。限定公開の動画での埋め込み（YouTubeの説明では、限定公開の動画も埋め込める）。

## アプリの道具だけで作る試作（2026-11-15）

- 確かめた方法：Goで1つの実行ファイルの試作（作業用のフォルダのltproto）を作った。中核として、acp-go-sdkで接続の部品を起動し、127.0.0.1の空いているポートで道具の受け口を開く。session/newのmcpServersには、自分の実行ファイルをmcpの引数で道具のサーバーとして渡し、環境変数で受け口の住所・一度だけの鍵・依頼のIDを渡した。道具のサーバーは、stdioのMCPの要求を受け口にHTTPで取り次ぐ。説明は、motion-deckの見た目の決まり・シーンの書き方・原稿とナレーションの3つの文書をそのまま、作り方の節を道具向けに書き直して、go:embedで実行ファイルに組み込んだ。道具はguide（節ごと）・deck_init・deck_check・deck_still・deck_voiceの5つである。学習者の依頼として、syncパッケージの解説の内容（見本の第3回のsyncの4シーンと同じ内容）を渡し、2つのAIに1本ずつ作らせた。
- 結果（Claude Code）：guideで4つの節を読み、雛形を読み、原稿・lexicon・シーンを書き、静止画で重なりを見つけて直し、声を作った後に検査と静止画で確かめ直した。529秒で終え、検査はエラー0件・注意0件（6シーン、1.75分）、断った許可の要求は0件だった。アプリの書き出しも成功した。静止画は、左上の見出し、章の帯、太枠とずらした影のカード、コードの行の強調、走るキャラクター、字幕の帯がそろい、見本と同じ見た目だった。
- 結果（Codex）：guideで4つの節を読み、デッキを書いて静止画を確かめ、282秒で終えた。検査はエラー0件（4シーン、1.50分）。声の作成は、先に終わったClaude Codeの試作が後片付けで音声のサーバーを止めたため、途中で失敗した（サーバーのログでは直前まで正常だった）。同じ道具の命令で声を作り直すと、検査はエラー0件・注意0件（1.56分）になった。
- 結果（長い作業）：声の作成は約5分かかった。道具は40秒まで待って「作成中」を返し、2つのAIとも同じ引数で呼び直して待った。Codexの道具の呼出しの既定の待ち時間（60秒）を超えないようにするためである。
- 結果（静止画の渡し方）：still --cuesの一覧（3列）をそのまま縮めると、1枚に23枚が入って28pxの文字が読めなくなった。各文の終わりの静止画を、1枚に6枚（2列×3段、各800×450）並べたJPEGにし、1回24枚までにして続きをpageで取る形にすると、AIが文字の重なりを見つけられた。
- 結果（ユーザーの設定）：Codexの接続の部品は、ユーザーの~/.codex/config.tomlを読み込んだ。そこにChatGPTのアプリが登録したnode_repl（サンドボックスの外でNode.jsを実行するMCPのサーバー）があり、Codexはこれで、作業の場所のファイルを読み書きし、ホームのスキルを読もうとし、音声のサーバー（127.0.0.1:3031）に直接つないだ。この呼出しには許可の要求が無かった。部品のソースでは、ユーザーの設定に同じ名前のMCPのサーバーがあると、アプリが渡したものを捨てる。Claude Codeの接続の部品は、settingSourcesにuser・project・localを渡し、ユーザーの設定のフック・CLAUDE.md・プラグインのスキルを読み込んだ。
- 結果（設定の分離）：Codexは、CODEX_HOMEを分けた場所（auth.jsonだけをユーザーのものへのリンクにした）、HOMEを空の場所にし、CODEX_CONFIGでplugins・apps・browser_use・browser_use_external・computer_use・in_app_browser・hooks・image_generation・remote_plugin・skill_mcp_dependency_install・goalsをfalseにすると、文脈のスキルは組み込みの4つだけになり、node_replとプラグインとユーザーのスキルは消えた。ログインはそのまま使えた。Claude Codeは、session/newの_meta.claudeCode.options.settingSourcesを空にすると、learning-treeと組み込みのスキル13個だけになった。claude.aiのコネクター（アカウントの側の道具）は残った。defaultのモードではMCPの道具の呼出しは許可の要求になるはずだが、コネクターで試してはいない。
- 未確認：Windowsで同じ分け方が動くか（リンクの作成に権限が要る）。

## 場面の文字の書き戻しの試作（2026-11-15）

- 確かめた方法：Goで小さな試作（作業用のフォルダのtextedit、golang.org/x/net/htmlのトークナイザー）を作り、スキルで作った見本のデッキ（go-std/03-concurrency、28シーン）の写しで試した。トークンごとに元のバイトの位置を数え、section[data-scene]の中の空白だけでない文字のトークンに、場面の中の順番・種類（preの中はcode、ほかはtext）・元のバイトのSHA-256の先頭12桁を付けて一覧にした。scriptとstyleの中は除いた。
- 結果（一覧）：画面の文字は270件、ナレーションの文は110件だった。インラインの要素で分かれた文字（<span>WaitGroup</span>と「で全部を待つ」）は別の件になった。&nbsp;は文字に戻して示した。
- 結果（書き戻し）：直す件の元のバイトの範囲だけを、&・<・>と改行しない空白（&nbsp;）だけを文字参照にした新しい文字に置き換えた。書き戻した後の一覧の件数が変わらないことを確かめ、一時ファイルに書いてから置き換えた。3件を直すと、ファイルの差分は直した2行だけで、ほかのバイトは元のままだった。「<全部> & 確かめる」は&lt;・&gt;・&amp;で書かれた。書き戻しの後のハッシュは変わるため、同じ一覧の古いハッシュでもう一度書こうとするとCONFLICTで止まった。
- 結果（ナレーション）：script.jsonでは、直す文のJSONの文字列の表記がファイルの中にちょうど1回現れることを確かめてから置き換え、JSONとして読めることを確かめた。差分は1行だった。直した後のsynthは、原稿が変わったsync-wgの1シーン（154文字）だけを作り直し、約1分半で終わった。timelineとcheckを流すと、エラー0件・注意6件で、注意は元のデッキのcheck.logと同じ6件（ctx-treeの文字の重なり）だった。
- 未確認：同じ文がscript.jsonの中に2回以上ある場合の置き換え（今回の試作では止める）。

## 設定を分けた作成の試験（追加、2026-11-15）

- 確かめた方法：ltprotoの中核に設定の分離（CodexはCODEX_HOME・HOME・CODEX_CONFIG、Claude Codeは_meta.claudeCode.options.settingSources=[]）を入れ、ほかの作業と重ならない状態で、Codexに同じ依頼をもう一度実行させた。
- 結果：Codexはnode_replを使わず、ファイルを自分のapply_patch（サンドボックスの中、許可の要求なし）で書き、道具はlearning-treeの19回と、Codexの組み込みのMCPの資源の一覧2回だけを呼んだ。声の作成（約6分）は「作成中」を受けて呼び直しながら待ち、549秒で終えた。検査はエラー0件・注意0件（4シーン、1.52分）で、アプリの書き出しも成功した。断った許可の要求は0件だった。

## 利用者の決定（基盤）

- 利用者の決定（2026-11-15の会話、選択式の回答）：基盤。このPCに要る道具（Node.js 22・FFmpeg・Chrome・local-ttsのエンジンとモデルと登録した声・Claude CodeとCodexのログイン）は学習者が入れ、アプリは起動時に有無と版を確かめ、足りなければ入れ方を示して作成を止める。取り次ぎ役は、用意する配備のスクリプトを学習者が手元で実行して配備し、スクリプトがPCの鍵を作ってCloudflareの秘密の値とPCの資格情報の保管の両方に入れ、取り次ぎ役はその鍵のPC1台だけを受け付ける。アプリは学習者のPCだけで使い、署名・公証・自動の更新は作らない。3つの画面はTypeScriptとReact（Viteでまとめる）で作る。Codexのログインは、アプリ用のCODEX_HOMEに~/.codex/auth.jsonへのリンクを置く方法とする。追加の提案（ACPの部品は版を固定したロックファイルで初回に取り込む、アプリのデータのフォルダの場所と中身、依頼ごとのログ、書き出しと声の前の空きの確認、取り次ぎ役の試験は手元のwrangler devで本番は1つ、画面の配り方はPagesかWorkersの静的ファイルかを公式の推奨で決める）は異論なく進める。 続けて（同じ会話、選択式）：インフラ層の設計は今の詳細設計に入れる。スマホアプリはサブドメインのapp.<独自のドメイン>に、公開ページは<独自のドメイン>に置き、どちらも同じWorkerが配る。独自のドメインはCloudflare Registrarで取る。
- 調査（2026-11-15、Cloudflareの公式の資料）：Workersのベストプラクティスの資料は「新しく作るならPagesではなくWorkersを使う。Pagesは動き続けるが、新しい機能と最適化はWorkersに向ける」とする（https://developers.cloudflare.com/workers/best-practices/workers-best-practices/）。Workersの静的ファイルへの要求は無料である。Pagesから移す案内では、Workersはネームサーバーが Cloudflare の外にあるドメインに対応しない（https://developers.cloudflare.com/workers/static-assets/migration-guides/migrate-from-pages/）。

- 調査（2026-11-15、インフラの公式の資料）：Workersの静的ファイルは、not_found_handling（single-page-application・404-page・none）とrun_worker_first（真偽値か、*と!を使う経路の型の配列で100件まで。配列はWrangler v4.20.0以上）で配り方を決め、_headersと_redirectsのファイルで見出しと転送を決められる（https://developers.cloudflare.com/workers/static-assets/binding/）。1つのWorkerに、routesでcustom_domain=trueの住所を複数割り当てられ、住所は完全に一致したものだけが届く（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/）。wrangler secret bulkは1回で100件までの秘密の値を入れ、ファイルに無い値は変えない。wrangler rollbackは直前の版を新しい配備として戻すが、Durable Objectsの移行の前の版には戻せない（https://developers.cloudflare.com/workers/wrangler/commands/workers/）。Durable Objectsの無料の枠は1日に要求10万件（HTTP・WebSocketの1通・アラームを含む）と13,000 GB秒で、UTCの0時に戻り、超えるとその種類の操作は失敗する。休止できる状態の時間は数えない。無料の枠ではSQLiteの保管だけを使える（https://developers.cloudflare.com/durable-objects/platform/pricing/）。iOSとiPadOSのホーム画面のWebアプリは、利用者の直接の操作（ボタンを押すなど）の処理の中でだけ知らせの許可と登録を求められ、従来のWebプッシュにはService Workerが要り、受けた知らせを表示しないと許可を取り消される（https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/ 、https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers）。

## 声（アプリの道具・声の画面・性能による切り替え、2026-11-15）

- 利用者の決定（2026-11-15の会話、選択式の回答）：声。作成のAIにはlocal-ttsのスキルを読ませず、声の合成をアプリの道具（learning-treeのMCP）に入れる。声の登録（録音から声を作るボイスクローン）のページを作り、デザインはClaude Designのキャンバス「学習ツリー 動画管理アプリ」に足す。ページはPCアプリだけに置き、マイクで録音するか音声のファイルを選び、話した内容を入れて登録し、試しに読ませて確かめる。録音はPCの中だけで扱い、取り次ぎ役に流さない。声を作れない性能のPCではVOICEVOXを使う。アプリがPCの性能を調べ、声を作れればlocal-ttsのエンジンを、作れなければVOICEVOXを勧め、学習者が設定で変えられる。声の機能の詳細設計は、確認条件の文書の行数の上限のため、本体の詳細設計と分けてdocs/detailed-design-voiceに置く。
- 調査（2026-11-15、同梱するlocal-ttsの資料と命令）：local-ttsのエンジンはvoxcpm2（既定、動かす間のメモリは約14GB、CUDAは約8GB）・omnivoice（約4GB）・s2（研究と非商用の利用だけ無償）・voicevox（学習者が起動したVOICEVOX ENGINEにつなぐ。録音から声を作れない。ライセンスはキャラクターごと）である。対応するのはApple SiliconのMacと、NVIDIAのGPUのあるWindowsである。doctorはhome（データのフォルダと声の名前の一覧）とengines（installed・model・listening）をJSONで返し、モデルを使わない。声は<home>/voices/<名前>.wav（録音）と<名前>.json（transcript・seconds・created）でできている。voice add <名前> <録音> --text-fileは、録音を5〜30秒、自分の声か本人の許可を得た声に限り、名前は英数字・-・_で、確認の文を--engineのエンジンで作業のフォルダのoutputs/voice-<名前>.wavに作り（--no-previewで再生しない）、s2が入っていればS2の声の情報もCPUで作る。VOICEVOXの話者は設定のspeakerからだけ読み、命令の引数では渡せないので、--configで渡す設定の先頭にengine・speakerと[engines.voicevox]のurlを書く。motion-deckのsynthはlocal-tts speakに--voiceと--engineだけを渡し、--configを渡さない。
- 試作（2026-11-15、基盤の検証のコード）：同梱して展開したlocal-ttsをuv run --project <展開先>/toolsで呼び、doctorとplanが1秒以内に返った。偽のVOICEVOX ENGINE（/version・/speakers・/audio_query・/synthesis）を立て、話者2を書いた一時の設定を--configで渡したspeakが、話者2で/synthesisを呼んでWAVを作った。道具voice_list・voice_plan・voice_speakをlearning-treeのMCPに足し、Claude CodeとCodexがvoice_listとvoice_speakを呼んで、VoxCPM2と学習者の声の2.88秒のWAVを出力先の中に作った（Claude Codeは全体で48秒、Codexは22秒）。本人の録音をOpusのwebmにしてFFmpegで24kHzのモノラルのWAVにし（10.08秒）、voice add --engine voxcpm2で声を登録して確認の文（3.20秒）を受け取り、消した（52秒。S2の声の情報をCPUで作る分を含む）。Wails v3.1.0の画面（WKWebView）にMediaRecorderとgetUserMediaがあり、MediaRecorderはaudio/mp4（AAC）で録り、6秒の録音を中核で6.01秒と測り、2秒の録音を断り、試しの読み上げのWAV（368684バイト）をbase64で画面に返した。窓のPermissionsでマイクを許すとWebKitの許可の問いは出ない。実際のマイクでのmacOSの許可（Info.plistのNSMicrophoneUsageDescriptionと.appの束）は人が試していない。
- 利用者の決定（2026-11-15の会話）：ナレーション。motion-deckとlocal-ttsのスキルは参考であり、アプリの道具（MCP）はアプリのものとして新しく作る（利用者の言葉は「スキルのmotion-deckはあくまで参考」「MPCにするので今そうであってもだから何って感じ」）。スキルの今の作り（motion-deckのsynthがlocal-ttsのspeakに--voiceと--engineだけを渡し、VOICEVOXの話者を渡せないこと）は、アプリの設計の制約にしない。
- 人の確認（2026-11-15、.appにまとめた基盤のPCアプリ。Info.plistにマイクを使う理由の文を入れ、ad-hocの署名をした）：利用者が.appを開いて「声」の画面の録音を試し、「確認できました」と報告した。WindowsのPCでは試していない。
- 調査（2026-11-15、Googleの公式資料 https://developers.google.com/youtube/data/guides/auth/installed-apps と https://docs.cloud.google.com/sdk/gcloud/reference/iam/oauth-clients/create）：YouTubeの許可には、学習者のGoogle Cloudのプロジェクトで、YouTube Data APIの有効化、同意の画面、デスクトップアプリの種類のOAuthクライアントが要る。gcloudでログイン（gcloud auth login）、プロジェクトの作成（gcloud projects create）、APIの有効化（gcloud services enable youtube.googleapis.com）はできる。同意の画面とデスクトップアプリのクライアントを作る公式の命令は見つからず（gcloud iam oauth-clientsは従業員の認証の連携用である）、管理画面のGoogle Auth platformのClientsで作り、クライアントのJSONをダウンロードする。
- 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。スマホアプリはAndroidとiPhoneの両方に対応し、実機での確認はAndroidで行う（回答は「両方、試すのはAndroid」）。iPhoneでの確認は行わず、確かめていないこととして残す。

## 全体の点検と学習者の決定（2026-11-16）

- 点検の方法（2026-11-16）：5つの観点（要件から設計への網羅、本体の中の整合、設計と基盤のコード、3つの設計書の間、外部の制約と運用）で設計書とコードを読み、出た指摘を設計書・コード・公式資料で確かめ直した。
- 利用者の決定（2026-11-16の会話、選択式の回答）：作成のAIが利用の上限（5時間ごと・週ごと）に当たったら、そのAIの依頼は待ちのまま止め、PCとスマホに上限と戻る時刻を示し、戻ったら自動で再開する。失敗の知らせは送らない（回答は「止めて待つ」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：公開ページの静的ファイルはWorkerを通さずに配り、窓口（/api/・/pc/・/pub/）だけをWorkerに通す。見出しは_headersで付ける。アプリの住所でも公開ページのファイルが見えることを許す（回答は「窓口だけ通す」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：iPhone版は知らせの登録をせず、アプリを開いたときに作成の結果を一覧で示す。有料のアカウントにしたときに足せる形にしておく（回答は「開いている間だけ」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：本体の詳細設計の行数の上限のため、公開の状態・反映・公開ページ・YouTubeへの投稿と設定をdocs/detailed-design-publishに分ける（回答は「公開とYouTubeを分ける」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：派生の動画の題は作成のAIが付ける。作る間は用語を仮の題にし、完成したときにAIが付けた題に書き換える（回答は「作成のAIが付ける」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
- 利用者の決定（2026-11-16の会話、選択式の回答）：作成中の進み具合は、段階（台本・声・書き出し）と始まってからの時間を、PCとスマホのキューに出す。PCでは作成のAIの最後の1行も出す（回答は「段階と経過時間」）。
- 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ ）：「Requests to static assets are free and unlimited.」とあり、Workerを呼ぶ要求はWorkersの料金で数える。run_worker_firstに当たる要求は必ずWorkerを呼ぶ。無料の枠を超えると、その要求は静的ファイルに戻らず429になる。!/で始まる経路は静的ファイルのまま配る。
- 調査（2026-11-16、Cloudflareの公式資料 https://developers.cloudflare.com/workers/static-assets/routing/single-page-application/ ）：not_found_handling=single-page-applicationでは、画面を開く要求（Sec-Fetch-Mode: navigate）だけがindex.htmlになり、それ以外の当たらない要求はWorkerを呼ぶ。ただしrun_worker_firstを経路の配列にすると、この自動の見分けは働かない。
- 試作（2026-11-16、手元のwrangler dev、基盤のコード）：run_worker_firstを["/api/*","/pc/*","/pub/*"]にし、公開ページのファイルを静的ファイルの根に置くと、/と/p/abcはindex.htmlを返し、_headersに書いたHSTS・nosniff・Referrer-Policy・X-Robots-Tag・CSPが付いた。窓口の答えにはWorkerが同じ見出しを付けた。無い/assets/missing.jsにもindex.htmlが200で返ったため、/assets/に長く覚える指定（immutable）を付けず、Cloudflareの既定（public, max-age=0, must-revalidate）に任せた。
- 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。
- 調査（2026-11-16、Firebaseの公式資料 https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages と https://firebase.google.com/docs/cloud-messaging/manage-tokens ）：送り先のtokenは「Deprecated: Use fid instead」とされ、移る間はtokenの欄でFIDも受ける。FIDのAPIが推奨で、getToken()は古い登録のAPIの節にある。止める時期は書かれていない。INVALID_ARGUMENT（400）は中身の誤りでも返るため、届け先が無効と言えるのは中身が正しいときだけである。Androidでは270日使われない登録は消される。
- 調査（2026-11-16、公式資料 https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan と https://learn.chatgpt.com/docs/pricing ）：Claude CodeのProとMaxには5時間ごとと週ごとの上限があり、上限の後も追加の利用を有効にすると続けられる。Codexにも5時間ごとと週ごとの上限があり、クレジットを買うと続けられる。ACPを通したときに上限がどう返るかは資料に無い。
- 試作（2026-11-16、基盤のコードの試験）：取り次ぎ役は、スマホがunpair_selfを送りPCが答えると、そのスマホの鍵を自分で無効にした（次の操作は401）。新しいPCの接続がhelloを通した後に、前の接続を1012で閉じた。mapが置いていない画像のハッシュを指すと400で断り、mapが指さなくなった画像を消した（画像の取得が404になった）。FCMへの送信が例外を出してもstatus 0のfailedを返すようにした。
- 試作（2026-11-16、基盤のコードの試験）：PCの中核は、生存確認の答え（pong）が10秒来なければ接続を閉じてつなぎ直した。道具の呼出しが64KiBを超えるか形が違うときは、本文のない400ではなくINVALID_ARGUMENTのisErrorの結果を返し、MCPのサーバーは中核の答えがJSONでなければSTEP_FAILEDの結果に変えた。版1の記録（tts.engine・tts.voice・tts.speaker・tts.voicevox_url）は、版2の移行でdefault_voice（例 voicevox:8）とvoicevox_urlになり、実行枠の表はslot_id・run_state・updated_atの形になった。
- 試作（2026-11-16、基盤のコードの試験）：スマホアプリは「外す」でunpair_selfを送ってから端末の鍵を消し、取り次ぎ役が鍵を断った（UNAUTHORIZED）ときも端末の鍵を消した。
- 利用者の決定（2026-11-16の会話、選択式の回答）：スマホアプリの窓口を公開の住所にまとめ、住所を1つ（基盤ではstudy.yukihi.tokyo）にする。アプリの住所を分けたのはスマホアプリがWebアプリだった頃の理由（画面と保管の場所を住所で分ける）で、ネイティブのアプリにしてからは要らなくなったため（回答は「1つにまとめる」）。
- 試作（2026-11-16、本物のCloudflare、配備の命令 pc deploy --public-host study.yukihi.tokyo）：配備の設定のroutesを1つにして配備すると、wranglerはapp.yukihi.tokyoのcustom domainを外し、app.yukihi.tokyoはDNSの答えも無くなった。study.yukihi.tokyoの/と/p/<slug>はWorkerを通さずindex.htmlを返し、_headersの見出し（CSP・X-Robots-Tagなど）が付いた。/pub/projectsは200、鍵の無い/api/opは401のUNAUTHORIZEDを返した。鍵は作り直していない（入れた秘密の値は無い）。
- 利用者の決定（2026-11-17の会話、選択式の回答）：PCアプリの画面とPCの中核の間の境界（Wailsの結び付けた関数）は、実装の決まりの形に合わせ、設計書には変換の決まりを1つ足す。項目の名前は、画面との間ではcamelCaseにし、取り次ぎ役との1通ではsnake_caseのままにする。opで操作を分ける境界は、opの値ごとに1つの関数にする。INVALID_INPUTとNOT_FOUNDは集約ごとのコード（PROJECT_INVALID_NAME・PROJECT_NOT_FOUNDなど）にし、SAVE_FAILED・FOLDER_FAILED・STATE_CONFLICT・REVISION_CONFLICTは共通のコードとして残す。revisionによる同時の直しの検査は残す（回答は「スキルに合わせて設計書を直す」「決まりを1つ足す」「共通のコードとして残す」「残してスキルに足す」）。

## デッキのナレーションの道筋（U006、2026-12-07）

- 確かめた方法：同梱するmotion-deckとlocal-tts（試作motion-deck-localのfoundation/pc/internal/bundle/の下。.agents/skills/motion-deckと同じ中身）の源を読んだ。続けて作業用のフォルダに写し、initで作った見本のデッキ（6シーン）で、ssml、中核の代わりの台本（シーンごとにlocal-ttsのspeakを呼び、motionの欄を足す）、timeline、renderを動かした。声は、文字数×0.1秒のWAVを返す偽のVOICEVOX ENGINEで作り、話者3を--configで渡した。本物のVOICEVOX ENGINEとvoxcpm2は呼んでいない。
- 結果（SSML）：motion.mjsのssml <デッキ>が、script.jsonとlexicon.jsonから、文のあるシーンごとにbuild/ssml/<シーンのID>.ssmlを書く（motion.mjs 248〜264行目）。引数はデッキのフォルダと--allow-latinだけである。文は文字列か、text（必須）・say・name・pauseなどを持つオブジェクトで、文字列はtextだけのオブジェクトとして読む（同96〜97行目）。読む文は、sayがあればsay、無ければtextの英字の語をlexicon.jsonの読みに置き換えたもの（長い語から、英字の境界で一致）で、「」『』を消し、空白を1つに詰める（同126〜135行目）。文ごとに<mark name="cN"/><s>読む文</s><mark name="cNe"/>（Nは0から数えた文の番号）を置き、最後の文の後を除き、間が0より大きいときだけ<break time="間ms"/>を入れる。間は文のpause、無ければscript.jsonのpause（既定350）である（同156〜165行目）。英字が残る文・空の文・300文字を超える文があると、何も書かずに終了値1で終わる（同137〜154行目・252〜254行目）。
- 結果（置き場所）：声はnarration/scenes/<シーンのID>.wav、印は同じ名前の.jsonに置く（motion.mjs 62行目・304〜305行目）。.jsonは、local-ttsのspeakが--outputと同じ名前で書く時刻のJSON（marksの各要素のname・frame（WAVの先頭からのサンプル数）・audio_secondsと、sample_rate・audio_secondsなど。audio.py 284行目・325〜326行目・411〜425行目）に、motionの欄（hash・tts・voice・engine・created）を足したものである（motion.mjs 338行目）。
- 結果（timeline）：timeline <デッキ>は、script.jsonのシーンの順に、narration/scenesの.wavと.jsonを読む（motion.mjs 369〜370行目）。.jsonのmotion.hashが、そのときの原稿から作ったSSMLとmotionのtts・voice・engineから計算した値と同じときだけ印を使う。違うか、motionの欄が無いと、そのシーンを古いとして文字数からの仮の尺にする（同374〜378行目）。hashは、SSMLの全文・tts・voice・engineをこの順に改行でつなぎ（voiceとengineが無いときは空の文字）、UTF-8のSHA-256の16進の先頭16文字にしたものである（同47行目・176行目）。文Nの字幕の始めと終わりは、印cNとcNeのframe÷sample_rate×fpsに、シーンのleadInのフレーム数を足した値で、印が無いと終了値1で終わる（同364行目・382〜386行目）。文のnameは印と関係なく、字幕（cues）のnameにそのまま写る（同459〜466行目）。シーンの長さはleadIn＋音声の長さ＋tail＋holdで（同388行目・402〜403行目）、全てのシーンのWAVを余白込みでnarration/narration.wavとnarration.m4aにつなぐ（同411〜434行目）。renderは、仮の尺のシーンがあると書き出さず、--allow-estimatedを付けたときだけ書き出す（同805行目）。
- 結果（作り直しの判定）：synthは、.jsonのmotion.hashが今のSSMLと設定から計算した値と同じで.wavもあるシーンを飛ばす（motion.mjs 303〜308行目）。覚えておく場所は.jsonのmotionの欄だけで、ほかの記録は無い。
- 結果（synthとlocal-ttsとVOICEVOX）：synthは、ssmlを作ってから、シーンごとにuv run --project <local-tts>/tools local-tts speak <SSML> --output <一時のWAV> --force [--voice 名前] [--engine 名前]を呼ぶ。できたWAVをnarration/scenesに写し、全ての文の印cN・cNeがあるかを確かめてから.jsonを書く（motion.mjs 290〜347行目）。ttsはlocal、voiceとengineは--voiceと--engineの値で、無ければscript.jsonのvoiceとengineにする（同171〜172行目）。--configを渡さないので、local-ttsは<home>/config.tomlを読み（cli.py 54〜59行目・67〜68行目）、VOICEVOXの話者はそこのspeakerで決まる。デッキごと・呼ぶごとには話者を選べない。local-ttsのspeakは、SSMLを発話・間・印の並びにし、印の位置はWAVに書いたサンプル数をそのまま記録する（audio.py 323〜326行目）。この処理はエンジンによらず同じである。VOICEVOXでは、発話ごとに/audio_queryと/synthesisを設定のspeaker（既定3）で呼び、前後の無音を0にする（audio.py 166〜172行目）。omnivoiceは1回の要求に200文字まで発話をまとめるが、印か間をまたいではまとめない（engines.py 27行目、say.py 68〜81行目、cli.py 208〜210行目）。
- 結果（試し）：中核の代わりの台本でmotionの欄を足すと、timelineは6シーンとも印を使い（仮の尺なし、音声あり、1865フレーム）、renderは映像と音声のある62.17秒のMP4を書き出した。motionの欄の無い.jsonでは、そのシーンが仮の尺になり、「原稿が変わったので音声が古いシーン」の注意が出た。1文を直してからssmlと台本をもう一度動かすと、そのシーンだけを作り直し、ほかは飛ばした。
- 未確認：本物のVOICEVOX ENGINEと、voxcpm2・omnivoiceの声で同じ道が通るか。印の記録はエンジンによらない処理なので通ると見ている（推測）。本物のVOICEVOX ENGINEとvoxcpm2で通すことは未決U006に残し、確認方法の「プロジェクトの声の参照がvoicevox:3の動画があり…」（詳細設計（声）のC013）と、#48の実装の確認で確かめる。
