<!-- generated-by: write-detailed-design-document; body-sha256: a8bc76d0e18c2f61906e81ceaa1bfe9a2ba9d4a2f527d8746b2a080312ebc1cc -->
# 機能ごとの詳細

## この文書の略語

- **PC**: パソコン。本書では学習者のMacかWindowsのパソコンを指す。
- **AI**: 人工知能。本書では作成のAI（Claude CodeとCodex）を指す。
- **ID**: 識別子。記録を1件ずつ見分ける値。
- **JSON**: データを文字で書く形式（JavaScript Object Notation）。
- **FCM**: Firebase Cloud Messaging。Googleがスマホへ知らせを届ける仕組み。
- **UUID**: 128ビットの乱数などで作る識別子の形式。
- **MP4**: 動画のファイルの形式。
- **JPEG**: 画像のファイルの形式。
- **PNG**: 画像のファイルの形式。
- **HTML**: Webページを書く言語。
- **CSS**: Webページの見た目を書く言語。
- **OS**: 基本ソフト（macOS・Windows・Android・iOS）。
- **API**: ほかのプログラムから使うための窓口。
- **OAuth**: 利用者の許可を受けて、ほかのサービスを使う取り決め。
- **SHA-256**: データから決まった長さの値（ハッシュ）を作る計算の方式。
- **NULL**: 値が無いことを表す、データベースの値。

[入口に戻る](README.md)

開始条件から保存と結果までを追い、異常時の回復と確認方法へつなぐ。

## 機能

<a id="F009"></a>
## YouTubeに上げる・YouTubeの設定を変える

### 目的と根拠

公開する動画の配信をYouTubeに任せ、どの画面でも同じ動画を見られるようにする。
[requirement/requirement-document.md の822行目](evidence.md#S020) — 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、YouTubeに上げた動画を画面に埋め込んで再生する。<br>[basic-design/basic-design-document.md の383行目](evidence.md#S032) — 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、上げた動画をYouTubeの再生の枠として画面に埋め込んで再生する。<br>[basic-design/basic-design-document.md の834行目](evidence.md#S047) — 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。<br>[detailed-design/research.md の189行目](evidence.md#S073) — - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。
[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：外の命令とのつなぎ](common.md#M004) — 作成のAI（Claude CodeとCodex）とのAgent Client Protocolの接続と、作成のAIへのアプリの道具の提供、motion-deck・local-ttsの命令の実行、YouTube Data APIの呼出しとアカウントの許可の保管を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の822行目](evidence.md#S020)

> 公開と反映のとき、PCアプリは公開する動画をYouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、YouTubeに上げた動画を画面に埋め込んで再生する。

出典: [docs/requirement/requirement-document.md 822行目](../../requirement/requirement-document.md#L822)

[basic-design/basic-design-document.md の383行目](evidence.md#S032)

> 公開と反映のとき、PCアプリは公開する範囲の完了した動画をMP4に書き出し、YouTubeに限定公開（リンクを知っている人だけが見られ、YouTubeの検索に出ない公開の設定）で自動で上げる。公開ページ（PCとスマホ）、PCアプリ、スマホアプリは、上げた動画をYouTubeの再生の枠として画面に埋め込んで再生する。

出典: [docs/basic-design/basic-design-document.md 383行目](../../basic-design/basic-design-document.md#L383)

[basic-design/basic-design-document.md の834行目](evidence.md#S047)

> 学習者はPCアプリの設定で、自分のYouTubeのアカウントの操作をアプリに任せる許可を一度だけ与える。公開と反映のとき、PCアプリは上げる動画ごとに「YouTubeに上げる」依頼を作成キューに入れ、処理役がMP4への書き出しとYouTubeの公式の窓口への送信を1本ずつ行い、YouTubeが返した動画の識別を記録する案とする。

出典: [docs/basic-design/basic-design-document.md 834行目](../../basic-design/basic-design-document.md#L834)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](../app/research.md#L18)

[detailed-design/research.md の189行目](evidence.md#S073)

> - 調査（2026-11-16、Googleの公式資料 https://developers.google.com/youtube/v3/docs/videos ）：snippet.titleは100文字まで、snippet.descriptionは5000バイトまでで、どちらも<と>を含められない。videos.updateでsnippetを変えるときはcategoryIdが要り、送らなかったsnippetの項目（説明文など）は消える。投稿は400のinvalidTitle・invalidDescription・uploadLimitExceededで断られることがある。

出典: [docs/detailed-design/research.md 189行目](../app/research.md#L189)

### 開始条件と入力

YouTubeのアカウントの許可（「YouTubeのアカウントをつなぐ」）が済み、OSの資格情報の保管に更新用の鍵がある。依頼は「公開する・反映する・公開をやめる」の公開の処理が作る。
[YouTubeに動画を上げる](interfaces.md#IF024) — MP4のファイル、題、説明文、限定公開の設定を送る（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。 / YouTubeの動画のIDを返す。 / 認証の失効、1日の上限、送信の失敗、結果の不明、直さないと通らない中身を区別する。201は完了、308は途中、404は送信先の場所の失効、403のquotaExceededと400のuploadLimitExceededは上限（QUOTA_EXCEEDED）、401は認証の失効、400のinvalidTitleとinvalidDescriptionは中身の誤り（INVALID_METADATA。もう一度試しても同じなので、題を直すよう示す）として扱う。 / 入力: file: string 必須 NULL不可, MP4の絶対パス。 / snippet.title: string 必須 NULL不可, videos.titleの<と>を全角の＜と＞に置き換えたもの。100文字以下。YouTubeは<と>を受けない。 / snippet.description: string 必須 NULL不可, プロジェクトの名前と改行と公開ページの住所（https://公開の住所/p/<slug>）。公開していないときは名前だけ。動画の声（本体のvideos.voice）がVOICEVOXの話者なら、最後に話者の表記の行を足す（表記は声の詳細設計の表記の表から作る）。<と>は全角にし、5000バイトを超えるなら、表記の行を残したまま、その前の本文を文字の境で切る。 / status.privacyStatus: string 必須 NULL不可, unlisted固定。 / status.selfDeclaredMadeForKids: boolean 必須 NULL不可, false固定（子ども向けではない）。 / 応答: success: 上げ終えた。 (youtube_video_id: string 必須 NULL不可, YouTubeが返したID。) / quota_exceeded: 1日の上限に当たった。 (code: string 必須 NULL不可, QUOTA_EXCEEDED固定。) / auth_error: 許可が失効した。 (code: string 必須 NULL不可, AUTH_REQUIRED固定。) / failed: 送れなかった。 (detail: string 必須 NULL不可, ログに残す本文。) / unknown: 送った後に答えが届かなかった。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / 最大サイズ: MP4は256GBまでである。<br>[YouTubeの設定を変える](interfaces.md#IF025) — YouTubeの動画のIDと、公開の設定か題を送る。 / 変えた後の値を返す。 / 認証の失効、上限、失敗、不明を区別する。 / 入力: youtube_video_id: string 必須 NULL不可, youtube_uploadsにあるID。 / status.privacyStatus: string 任意 NULL不可, unlistedかprivate。公開の設定を変えるときに送る。 / status.selfDeclaredMadeForKids: boolean 任意 NULL不可, statusを送るときは必ずfalseを送る。 / snippet.title: string 任意 NULL不可, 題を変えるときに送る。<と>は全角にし、100文字以下。 / snippet.description: string 任意 NULL不可, snippetを送るときは、先に読んだ今の説明文を必ず送る。 / snippet.categoryId: string 任意 NULL不可, snippetを送るときは、先に読んだ今の分類を必ず送る（YouTubeの必須）。 / 応答: privacy_changed: 公開の設定を変えた。 (privacy: string 必須 NULL不可, unlistedかprivate。) / title_changed: 題だけを変えた。 () / failed: 変えられなかった。 (code: string 必須 NULL不可, AUTH_REQUIRED・QUOTA_EXCEEDED・NOT_FOUND・INVALID_METADATA・FAILED・RESULT_UNKNOWNのどれか。非公開にする依頼でNOT_FOUNDなら、その依頼はdoneとする（遷移「stopping → unpublished（公開をやめ終えた）」）。) / 最大サイズ: 小さいJSONである。<br>[YouTubeのアカウントをつなぐ](interfaces.md#IF026) — 学習者は先に自分のGoogle Cloudのプロジェクトで、YouTube Data APIを有効にし（gcloudで行える）、同意の画面とデスクトップアプリの種類のOAuthクライアントを管理画面で作り、クライアントのJSONを設定の画面で選ぶ。中核はクライアントのIDと秘密の値をOSの資格情報の保管のyoutube_clientに置く。その後、学習者がブラウザーで許可する。 / つないだチャンネルの名前を返す。 / クライアントのJSONが無いか形が違えばCLIENT_MISSINGとし、ブラウザーを開かない。取りやめ、拒否、失敗を区別する。関数の呼出しであり、終了値は非該当である。 / 入力:  / 応答: connected: 許可を得て、更新用の鍵をOSの資格情報の保管に置いた。 (channel_title: string 必須 NULL不可, チャンネルの名前。) / canceled: 学習者がやめた。 () / failed: 許可を得られなかったか、クライアントのJSONが無い。 (detail: string 必須 NULL不可, 理由。) / 最大サイズ: 非該当。

### 処理の流れ

1. YouTubeに上げる依頼では、videos.mp4_revisionが今の内容の版でなければ、先に本体の「motion-deck・local-ttsの命令を実行する」でMP4を書き出す。
2. 「YouTubeに動画を上げる」で再開できる送信を始め、送信先の場所をrequests.params_jsonに保存してから本体を送る。題は動画の題、説明文はプロジェクトの名前と公開ページの住所と、VOICEVOXの話者で作った動画ならその表記とし、子ども向けではないと申告する（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。YouTubeが受けない<と>は全角にする。
3. 送信が終わりYouTubeの動画のIDを受け取ったら、1つのトランザクションで、youtube_uploadsにprivacy=unlisted・current=1・上げた内容の版の行を加え、同じ動画の前の行のcurrentを0にする。
4. YouTubeの設定を変える依頼では、先にvideos.listで今のsnippetとstatusを読み、題を変えるときはsnippetのtitle・description・categoryIdを、公開の設定を変えるときはstatusのprivacyStatusとselfDeclaredMadeForKids=falseを、全てそろえて「YouTubeの設定を変える」で送る（送らなかった項目をYouTubeが消すため）。成功したらyoutube_uploads.privacyを遷移「unlisted → private（非公開にする）」か遷移「private → unlisted（限定公開に戻す）」で更新する。
5. videos.insertは1日100回までである。上限に当たったらQUOTA_EXCEEDEDで失敗にし、学習者は太平洋時間の0時を過ぎてからもう一度試す。
6. 説明文の話者の表記は、動画の声（videos.voice）で決める。話者の名前は、MP4を書き出す前にVOICEVOX ENGINEの話者の一覧から読み、読めなければ描く前に失敗にして、VOICEVOX ENGINEを起動するよう示す（人が決めた（2026-12-09、PR #246 の質問で答えた））。videos.voiceを書く前に作った動画（NULL）は、プロジェクトの声で代える（人が決めた（2026-12-09、PR #246 の質問で答えた））。
7. 次は人が決めた（2026-12-09、PR #246 の質問で答えた）。公開ページの住所は、公開の処理（#86）ができるまで入れず、説明文はプロジェクトの名前と表記だけにする。YouTubeに上げる依頼を作る処理と画面の入口も#86で足す。videos.mp4_revisionが今の版でもMP4のファイルが無ければ描き直す。送信先の場所は、そこへ送っているMP4の内容の版・大きさ・最後に書いた時刻と一緒に保存し、今のMP4とどれかが違えば（同じ版で描き直したときも）使い直さない。使い直さない場所は、捨てる前に「Content-Range: bytes */大きさ」で1回だけ問い合わせ、届き終えていて、送っていたMP4の版が今の内容の版と同じ（同じ版で描き直しただけ）なら、同じ中身を2本上げないよう、その動画を上げた結果にして新しく上げない。版が古ければ、その動画を送っていたMP4の版でyoutube_uploadsに加え（続けて上げる今の版の動画で今の行でなくなる）、新しく始める。問い合わせられなければ、2本上げないよう新しく始めずに失敗にする。送信先の場所を保存できなければ本体を送らずに失敗にする。本体の送信中に取り消すかPCアプリを止めたら、送信先の場所に10秒まで1回だけ問い合わせ、届き終えていれば、依頼は取り消し済みにしてyoutube_uploadsに行を加える（その動画をどうするかは手順8）。
8. 次は人が決めた（2026-12-09、PR #252 の質問で答えた）。取り消しより先に上げ終えた動画は、その動画を非公開にするYouTubeの設定を変える依頼を待ちの最後に入れる（取り消した学習者は、その動画を出すつもりが無いため）。この依頼はpublish_run_idを持たない（公開の処理のstoppingの判定に入れるかは#86で決める）。YouTubeの設定を変える依頼は、作成キューの段階を書き出し（export）とし、札は「YouTubeに上げる」に合わせて「YouTubeの設定を変える」とする。作成のAIを通さず、終えても画面の画像を撮り直さない。もう同じ公開の設定の行に送り直したときは、送って完了にし、privacy_changed_atは変えない。設定を変える依頼の実行中に取り消しても、YouTubeが変えた後の公開の設定を返していれば、取り消し済みにしてyoutube_uploads.privacyは記録する（YouTubeと記録が食い違わないように）。非公開にする依頼でNOT_FOUNDのときは完了にし、限定公開に戻す依頼と題を変える依頼でNOT_FOUNDのときは失敗にする。videos.listのitemsが空のときもNOT_FOUNDとする。videos.updateが403 forbidden（つないだアカウントが動画の持ち主でない）を返したときは、非公開にする依頼なら完了にし、ほかの依頼では失敗にする。videos.updateで送り返すsnippetとstatusからは、Videoのリソースの資料で「Output only.」の項目（snippetのpublishedAt・channelId・thumbnails・channelTitle・liveBroadcastContent・localized、statusのuploadStatus・failureReason・rejectionReason・madeForKids）を除く（videos.updateの資料に「can't be set」とあるため）。ほかの読んだ項目は、未知の項目も含めてそのまま送り返す（手順9の公開の予約を除く）。videos.updateを送った後に答えが届かなければRESULT_UNKNOWNで失敗にし、もう一度試すと同じ値を送り直す。publication_changedは、公開の状態を持つ処理（#86）で送り、この依頼の完了では作成キューとマップの変化だけを知らせる。題を変える依頼と限定公開に戻す依頼を作る処理は#86で足す。
9. 次は人が決めた（2026-12-09、PR #252 の質問で答えた）。取り消しより先に上げ終えた動画を非公開にする依頼は、取り消し済みにするのと同じトランザクションで入れる。非公開にする依頼でNOT_FOUNDか403 forbiddenのため完了にするときは、youtube_uploadsは変えずに依頼のログに残す。公開の設定を変えるときは、読んだstatusのpublishAt（公開の予約）を送らずに消す（送るのはunlistedかprivateだけで、予約を付ける依頼は無い。読んだ予約を送り返すと、非公開にしても予約の時刻に公開されると見込むため）。
10. 確かめていないこと（本物のAPIで確かめていない見込み）。videos.listのitemsが空になるのは、消された動画か別のアカウントの非公開の動画で、別のアカウントの限定公開の動画はitemsに入って返り、videos.updateで403 forbiddenになると見込む。
11. 次は人が決めた（2026-12-09、PR #253 の質問で答えた）。公開の処理（#86）ができたので、説明文の公開ページの住所は「取り次ぎ役の住所＋/p/＋slug」（本体の基盤の試作の/p/<slug>に合わせた）とし、公開の設定か取り次ぎ役の資格情報が無ければ入れない。YouTubeに上げる依頼は「公開する・反映する」が作り、画面の入口はWeb公開の管理の「公開する」「反映する」とする。準備中・反映中で始め直すときと反映するときは、前のrunの続きの依頼（待ち・作成中・取り消し中・失敗）のうち、載せる範囲の動画のものだけを新しいrunに移す（範囲の外の失敗で新しいrunが止まらないように）。runの依頼の後に完了した動画で限定公開の今の行が無いものは、次の反映まで載せない。まだ撮っていない画像はハッシュをnullにして載せる。置けなかったら1秒から2倍ずつ最大60秒で送り直し（回復「公開の情報を置く答えが届かなかった」のまま）、起動時に1回見直し、1回の答えは30秒まで待つ。30日後の掃除で置き直す公開の情報は、残す動画の題とYouTubeの動画を最後に反映したときのまま、切り出し元・長さ・画像を今の記録から作る。範囲から外れた動画と前のアップロードを非公開にする依頼（5）と題だけの変更（7）と、範囲に戻した動画を限定公開に戻す依頼は、PR #252（#65）のYouTubeの設定を変える依頼で作る。窓口の経路 PUT・DELETE /pc/maps/{slug}・PUT /pc/images/{slug}/{image_hash} と表 relay_public_maps・relay_public_images は、interfaces.md と data.md のままである。次は人が決めた（2026-12-09、PR #253 の質問で答えた）。STALEは409、FAILEDは400で返し、DELETEのrevisionは ?revision= に十進の0以上の整数（0 も受ける）で渡し、画像はrevisionを比べない。1MiBを超える公開の情報はFAILED（field=map）で断る。取り次ぎ役につなぎ直したときの知らせは待たない。公開の処理役・30日後の掃除・プロジェクトの削除は、取り次ぎ役の公開の情報を1本ずつ置く・消す（同じ次のrevisionを取り合わないため。revisionを読んでから記録をコミットするまでを1本の順番の中で行う）。STALEのとき、取り次ぎ役は答えに今のrevisionを入れて返す（{"code":"STALE","revision":N}）。公開の処理役と30日後の掃除が置くときSTALEなら、その revision＋1 で1度だけ置き直す（取り次ぎ役がより新しいrevisionを持つのは、置けた答えが届かずに記録が遅れたときか、PCの記録を前の写しに戻したときで、そのままでは学習者が抜け出せないため。消してから置き直さないので、公開ページは開いたままになる）。プロジェクトの削除では、公開の情報を次のrevisionで消し、STALEなら答えのrevisionで消し直す。公開の処理役が進めなかった理由は、置けたときから後で同じ文を1度だけ、「取り次ぎ役につながったら続けます」の文で知らせ、ログに残す。消した後の確かめ直しで公開の状態かrevisionが変わっていれば、行を消さずにSTATE_CONFLICTを返す。準備中・反映中に範囲・見られる人を変えるか合言葉の作り直しを頼む「公開する・反映する」は、始め直さずにSTATE_CONFLICTで断り、画面は「公開の処理が終わるまで、設定を変えられません。」と示す。反映で非公開にする動画は、前に反映した動画とプロジェクトの今の動画の限定公開の全てのアップロード（今の行でないものを含む）のうち、今回載せなかったものとし、初めての公開（preparing → published）では選ばない。この非公開にする依頼は、取り消しより先に上げ終えた動画を非公開にする依頼（8）と同じくpublish_run_idを持たず、公開をやめるのstoppingの判定にも入れない（公開の情報を置く・消すに関わらないため）。前の非公開にする依頼が待ちか失敗のまま残っている動画には、非公開にする依頼を重ねない。今の内容の版を上げ済みで非公開の動画は、上げ直さずに限定公開に戻す依頼を入れ、公開をやめると最後に反映した一覧が消えてその間の題の変更が分からないので、今の題もそろえる。範囲に戻した動画に、run の外の非公開にする依頼が待ちか失敗で残っていれば、同じトランザクションでその依頼を取り消してから限定公開に戻す依頼を入れる（非公開にする依頼が作成中か取り消し中なら、限定公開の記録のままでも限定公開に戻す依頼を入れ、待ちの並びでその後に動く）。公開を始め直すとき、前の run の続きの依頼（待ち・作成中・取り消し中・失敗）は、YouTubeに上げる依頼に加えて、run に入っていたYouTubeの設定を変える依頼も新しい run の依頼にし、同じ動画の依頼を重ねない。題を変える依頼を入れるかは、最後に反映した題でなく、YouTubeに最後に送った題と比べて決め、最後に反映した題にもYouTubeに送った題を記録する（反映の前に題を変えても見落とさないため）。限定公開に戻す依頼か題を変える依頼で、YouTubeに動画が無ければ（YouTubeで消された）、その動画をYouTubeに上げ直す依頼を同じ run の依頼として待ちの最後に入れ、もとの依頼は完了にする。STALEでない理由で置けずに準備中・反映中のまま進めない場合の抜け出し方は、#87 に引き継ぐ。次も人が決めた（2026-12-09、PR #253 の質問で答えた）。YouTubeに送った題は youtube_uploads.title に、「<」と「>」を全角にした形で、上げ終えたときと題を変え終えたときに書く（記録していない行は題を変える依頼を作らない）。30日後の掃除で置き直す公開の情報の題は、最後に反映した題（YouTubeに送った形）とし、今の題をYouTubeの形にしたものと同じときだけ今の題の形で出す。上げ直しに切り替えるのは、もとの依頼が動画を持ち、その動画が完了のときだけとし、そうでなければこれまでどおり失敗にする。Web公開の管理を開いたとき（一覧を読むとき）に、まだ無いプロジェクトの公開の設定の行（公開していない）とslugを作り、初めて公開する確かめの画面にも公開リンクの行を出す。欄の公開リンクは、公開していないときは出さない（まだ開けないため）。
[youtube_uploads](data.md#T010) — YouTubeに上げた動画を持つ。動画の行が消えても残す。 / currentの切り替えは1つのトランザクションで行う。 / 削除しない（YouTubeの動画を消さない決定に合わせる）。
[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない

#### YouTubeに上げる・YouTubeの設定を変える

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: YouTubeのアカウントの許可（「YouTubeのアカウントをつなぐ」）が済み、OSの資格情報の保管に更新用の鍵がある。依頼は「公開する・反映する・公開をやめる」の公開の処理が作る。"]
  n1["YouTubeに上げる依頼では、videos.mp4_revisionが今の内容の版でなければ、先に本体の「motion-deck・local-ttsの命令を実行する」でMP4を書き出す。"]
  n2["「YouTubeに動画を上げる」で再開できる送信を始め、送信先の場所をrequests.params_jsonに保存してから本体を送る。題は動画の題、説明文はプロジェクトの名前と公開ページの住…"]
  n3["送信が終わりYouTubeの動画のIDを受け取ったら、1つのトランザクションで、youtube_uploadsにprivacy=unlisted・current=1・上げた内容の版の行を加え、…"]
  n4["YouTubeの設定を変える依頼では、先にvideos.listで今のsnippetとstatusを読み、題を変えるときはsnippetのtitle・description・categoryI…"]
  n5["videos.insertは1日100回までである。上限に当たったらQUOTA_EXCEEDEDで失敗にし、学習者は太平洋時間の0時を過ぎてからもう一度試す。"]
  n6["結果: YouTubeの動画のIDと公開の設定を記録し、公開の処理（「公開する・反映する・公開をやめる」）の次の段階へ進める。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

YouTubeの動画のIDと公開の設定を記録し、公開の処理（「公開する・反映する・公開をやめる」）の次の段階へ進める。
なし

### 異常・競合・中断

送信の途中で止まったら失敗にし、もう一度試すときは保存した送信先の場所で続きから送るか、終わっていたかを確かめる（回復「YouTubeへの送信の途中で、接続が切れたかPCアプリが止まっ…」）。設定の変更が失敗したら失敗にし、もう一度試すと同じ値を送り直す（回復「YouTubeの設定を変える依頼で、答えが届かなかった」）。
[YouTubeへの送信の途中で、接続が切れたかPCアプリが止まっ…](recovery.md#RC005) — 起動時は本体の回復「作成中の依頼の実行中に、PCアプリかOSが止まった」に従って失敗にする。 / 作成キューに失敗を示し、もう一度試すと続きから送ることを示す。<br>[YouTubeの設定を変える依頼で、答えが届かなかった](recovery.md#RC006) — 記録は変えない。 / 作成キューに失敗を示す。
[Googleの許可の更新用の鍵が切れる条件と、学習者のアカウント…](evidence.md#U025) — 【試作】Googleの許可の更新用の鍵が切れる条件（アプリの公開の状態による期限など）と、学習者のアカウントで再開できる送信と設定の変更が資料のとおり動くか。 / 更新用の鍵の扱いと、「YouTubeに動画を上げる」・「YouTubeの設定を変える」・「YouTubeのアカウントをつなぐ」の手順が確定する。 / 検証: 公式の資料を読み、学習者のアカウントで送信を途中で切って再開する。

### 確認方法

[readyの動画2本と作成中の動画1本があるプロジェクトが公開し…](verification.md#C020) — readyの動画2本と作成中の動画1本があるプロジェクトが公開していない。 / 範囲をすべてにして公開する。 / YouTubeに上げる依頼が2件入り、2件がdoneになった後に公開の情報が置かれ、publishedになる。公開ページには2本だけが出る。<br>[公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。<br>[YouTubeへの送信が半分まで進んでいる](verification.md#C023) — YouTubeへの送信が半分まで進んでいる。 / 接続を切って依頼を失敗にし、もう一度試す。送信が終わっていた場合も試す。 / 途中なら続きから送り、終わっていたなら新しく送らずに動画のIDを記録する。youtube_uploadsにその動画のcurrentの行が1つだけある。<br>[題が「chan<- と <-ch」の動画と、説明文に日本語のプロ…](verification.md#C055) — 題が「chan<- と <-ch」の動画と、説明文に日本語のプロジェクト名が入った動画がある。 / YouTubeに上げ、後で題だけを変えて反映する。 / 上げた題は「chan＜- と ＜-ch」で、説明文は5000バイト以下である。題の変更の後も説明文と分類は消えずに残る。

<a id="F014"></a>
## 公開する・反映する・公開をやめる

### 目的と根拠

作った動画を見るだけのページで見せつつ、未完成の動画と反映前の動画を見せない。
[requirement/requirement-document.md の684行目](evidence.md#S013) — 学習者は、プロジェクトごとに、見るだけの公開ページを公開し、公開をやめられる。公開する範囲は、プロジェクトのすべての動画か、選んだ元の動画とその派生だけかを選ぶ。見る人は、リンクを知っている人か、合言葉を知っている人かをプロジェクトごとに選ぶ。作成中の動画は載せず、公開後に増えた動画は反映の操作で載せる。<br>[basic-design/basic-design-document.md の696行目](evidence.md#S042) — プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTubeの動画の識別の一覧を持つ。<br>[basic-design/basic-design-document.md の815行目](evidence.md#S046) — 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検索エンジンに載せない印を付けて返し、YouTubeの再生の枠を埋め込んで動画を見せる。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。<br>[detailed-design/research.md の180行目](evidence.md#S071) — - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。
[PCの画面](common.md#M001) — WailsのHTML・CSS・JavaScriptの画面である。中核の結び付けた関数を呼び、中核からの知らせで表示を更新する。作成のAI・取り次ぎ役・YouTubeと直接やり取りしない。<br>[PCの中核：管理](common.md#M002) — プロジェクト・動画・テンプレート・公開・つないだスマホの検査と更新を行う。付け替えの循環の検査、削除と元に戻す、30日後の掃除、公開の処理の進行を担当する。<br>[PCの中核：作成キューと処理役](common.md#M003) — 依頼の受付・並べ替え・取り消し・もう一度、キューの運転、実行枠の確保と解放、依頼の種類ごとの実行の振り分けを担当する。<br>[PCの中核：取り次ぎ役とのつなぎ](common.md#M005) — 取り次ぎ役への外向きの常時の接続、スマホの操作の受付と鍵の確認、知らせの送信、公開の情報の送信を担当する。<br>[アプリの記録](common.md#M006) — SQLiteのファイルとプロジェクトのフォルダへの読み書きを担当する。書込みは1つのトランザクションで確定させる。

[requirement/requirement-document.md の684行目](evidence.md#S013)

> 学習者は、プロジェクトごとに、見るだけの公開ページを公開し、公開をやめられる。公開する範囲は、プロジェクトのすべての動画か、選んだ元の動画とその派生だけかを選ぶ。見る人は、リンクを知っている人か、合言葉を知っている人かをプロジェクトごとに選ぶ。作成中の動画は載せず、公開後に増えた動画は反映の操作で載せる。

出典: [docs/requirement/requirement-document.md 684行目](../../requirement/requirement-document.md#L684)

[basic-design/basic-design-document.md の696行目](evidence.md#S042)

> プロジェクトごとの公開の設定に、公開しているか、公開する範囲（すべてか、選んだ元の動画とその派生か）、見る人（リンクか合言葉か）、公開ページのリンク、最後に反映した動画とそのYouTubeの動画の識別の一覧を持つ。

出典: [docs/basic-design/basic-design-document.md 696行目](../../basic-design/basic-design-document.md#L696)

[basic-design/basic-design-document.md の815行目](evidence.md#S046)

> 公開と反映のとき、PCアプリは公開の範囲に入る完了した動画をYouTubeに上げ終えてから、マップの帯と枝の情報とYouTubeの動画の識別を公開ページの置き場へ送る。公開ページは、検索エンジンに載せない印を付けて返し、YouTubeの再生の枠を埋め込んで動画を見せる。

出典: [docs/basic-design/basic-design-document.md 815行目](../../basic-design/basic-design-document.md#L815)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](../app/research.md#L18)

[detailed-design/research.md の180行目](evidence.md#S071)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：削除した動画を30日後に消す掃除のときに、公開中なら、その動画を公開ページの情報からも外す。反映を待たない（回答は「掃除のときに外す」）。

出典: [docs/detailed-design/research.md 180行目](../app/research.md#L180)

### 開始条件と入力

YouTubeのアカウントの許可が済んでいる。取り次ぎ役とつながっている（公開の情報を送る段階で要る）。
[公開する・反映する](interfaces.md#IF015) — 範囲と見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、公開の処理を始める。 / run_idと作った依頼の本数を返す。 / INVALID_INPUT、NOT_FOUND、STATE_CONFLICT、YOUTUBE_NOT_CONNECTED、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / scope: string 必須 NULL不可, allかselected。 / root_video_ids: array 任意 NULL不可, scope=selectedでは必須で1件以上。元の動画のUUID。 / viewer: string 必須 NULL不可, linkかpassphrase。 / new_passphrase: boolean 任意 NULL不可, trueなら合言葉を新しく作る。viewer=passphraseで合言葉がまだ無いときは、無しでもtrueとして扱う。 / 応答: started: 公開の処理を始めた。 (run_id: string 必須 NULL不可, UUID。; request_count: integer 必須 NULL不可, 作成キューに入れた本数。0なら直ちに公開の情報を置く。; passphrase: string 必須 NULL可, 新しく作った合言葉（31種の文字の12文字）。作らなかったときはnull。PCも保存しないため、画面で1度だけ示す（判断「合言葉はPCアプリが自動で作る」）。) / youtube_not_connected: YouTubeのアカウントの許可が無い。 (code: string 必須 NULL不可, YOUTUBE_NOT_CONNECTED固定。) / invalid: 入力の検査に不合格で、記録を変えていない。 (code: string 必須 NULL不可, INVALID_INPUT固定。; field: string 必須 NULL不可, 不合格の項目のパス。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[公開をやめる](interfaces.md#IF016) — プロジェクトのIDを受ける。画面で確認してから呼ぶ。 / 公開をやめる処理を始めたことを返す。 / NOT_FOUND、STATE_CONFLICT、SAVE_FAILED。関数の呼出しであり、終了値は非該当である。 / 入力: project_id: string 必須 NULL不可, UUID。 / 応答: started: 公開をやめる処理を始めた。待ちの公開の依頼は取り消した。 (run_id: string 必須 NULL不可, UUID。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / conflict: 今の状態かrevisionが操作を許さず、記録を変えていない。 (code: string 必須 NULL不可, STATE_CONFLICTかREVISION_CONFLICT。; current_state: string 必須 NULL可, 今の状態の名前。対象が状態を持たないときはnull。) / failed: トランザクションのロールバックを確かめた。記録は呼出し前のままである。 (code: string 必須 NULL不可, SAVE_FAILED固定。) / 最大サイズ: アプリの中の呼出しで通信の上限はない。文字列の項目の上限は用語の文字数の上限（題100・説明1000・指示文4000文字）とする。<br>[公開の情報を置く・消す](interfaces.md#IF030) — 公開の情報の全体を置き換えるか、消す。画像は公開の情報を置く前に1枚ずつ置く。 / 置いたrevisionを返す。 / UNAUTHORIZED、STALE（より新しいrevisionがある）、FAILED、RESULT_UNKNOWN。 / 入力: method: string 必須 NULL不可, PUT・DELETE・PUT_IMAGEのどれか。 / slug: string 必須 NULL不可, 公開ページの住所の一部。英小文字と数字の12文字の乱数。 / revision: integer 必須 NULL不可, 公開の処理ごとに1増える。 / viewer: string 任意 NULL不可, PUTでは必須。linkかpassphrase。 / passphrase: object 任意 NULL可, viewer=passphraseでは必須（salt・iterations・hash）。linkではnull。 / map: object 任意 NULL不可, PUTでは必須。プロジェクトの名前と、動画の配列（id・title・parent_video_id・cut_time_ms・term・duration_ms・youtube_video_id・start_image_hash・cut_image_hash）。画像のハッシュは先にPUT_IMAGEで置いたものに限る。 / image_hash: string 任意 NULL不可, PUT_IMAGEでは必須。本体のSHA-256の16進数64文字。本体と合わなければFAILED。 / image: string 任意 NULL不可, PUT_IMAGEでは必須。JPEGの本体（Content-Type: image/jpeg、204800バイト以下）。 / 応答: stored: 置いた。 (revision: integer 必須 NULL不可, 置いたrevision。) / image_stored: 画像を置いた。既に同じ画像があっても成功とする。 (image_hash: string 必須 NULL不可, 置いた画像のSHA-256。) / deleted: 消した。無くても成功とする。 () / stale: より新しいrevisionがあり無視した。 (code: string 必須 NULL不可, STALE固定。) / failed: 置けなかった。 (code: string 必須 NULL不可, UNAUTHORIZEDかFAILED。) / unknown: 答えが届かなかった。 (code: string 必須 NULL不可, RESULT_UNKNOWN固定。) / 最大サイズ: 1回の公開の情報は1MiB以下、画像は1枚204800バイト以下のJPEGとする（Durable ObjectsのSQLiteの1つの値の上限は8MB）。 mapが置いていない画像のハッシュを指すとFAILED（field=map）で断り、PUTが成功したら新しいmapが指さない同じslugの画像を消す（根拠「detailed-design/research.md の192行目」）。

### 処理の流れ

1. 公開・反映は「公開する・反映する」で範囲・見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、publicationsを保存し、新しいrun_idを付けて遷移「unpublished → preparing（公開する）」（公開）か遷移「published → updating（反映する）」（反映）へ進める。
2. 載せる動画は、範囲に入るready（削除されていない）動画とする。範囲が選んだ元の動画のときは、その元の動画と子孫に限る。
3. 載せる動画ごとに、今の内容の版のcurrentのアップロードが無ければYouTubeに上げる依頼を、非公開ならYouTubeの設定を変える（限定公開へ）依頼を、publish_run_id付きで作成キューの最後に入れる。
4. このrun_idの依頼が全てdoneになったら、中核は、載せる動画の始まりと切り出し点の画像を「公開の情報を置く・消す」のPUT_IMAGEで1枚ずつ置き、全て置けてから、マップの情報とYouTubeの動画のIDを「公開の情報を置く・消す」で取り次ぎ役へ置く。置けたらpublished_videosを今回の一覧に置き換え、遷移「preparing → published（公開の情報を置けた）」か遷移「updating → published（公開の情報を置けた）」でpublishedにする。
5. 反映では、置いた後に、範囲から外れた動画と、上げ直した動画の前のアップロードを、YouTubeの設定を変える依頼（非公開へ）で非公開にする。
6. 公開をやめるは「公開をやめる」で、遷移「published → stopping（公開をやめる）」・遷移「preparing → stopping（公開をやめる）」・遷移「updating → stopping（公開をやめる）」のどれかでstoppingにし、取り次ぎ役から公開の情報を消し、限定公開の全てのアップロードを非公開にする依頼を入れる。全てdoneになれば遷移「stopping → unpublished（公開をやめ終えた）」でunpublishedにする。依頼が失敗か取り消しになったら、学習者がもう一度「公開をやめる」を押すと作り直す（「公開をやめる」）。stoppingに入ったときに上げている途中だった依頼が後で終わったら、その場で非公開にする依頼を今のrun_idで足す（並行制御「publicationsの状態とrun_id、published…」）。
7. 反映では、題だけを変えた動画（上げた版が今の内容の版で、published_videosの題と今の題が違う）にも、YouTubeの題を変える依頼を入れる。
8. 本体の30日後の掃除（本体の「題を変える・削除する・元に戻す・30日後に消す」）が公開中のプロジェクトの動画を消すときは、その動画を外したマップで「公開の情報を置く・消す」のPUTをrevisionを1増やして送り、published_videosからも外す。反映を待たない（学習者が決めた）。
9. 画像は、本体のマップの画像（本体の「帯のマップを示し、枝を折りたたむ」）と同じ始まりと切り出し点のPNGを、幅480ピクセルのJPEG（204800バイト以下）にして置く。取り次ぎ役は、置いていない画像を指すマップを断り、マップが指さなくなった画像を消す（「公開の情報を置く・消す」）。
10. 途中の依頼が失敗または取り消されても、全ての依頼がdoneになるまで公開の情報を置かない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。失敗した依頼は学習者がもう一度試す。取り消した依頼があるときは、もう一度「公開する」「反映する」を押すと新しいrun_idで足りない依頼を作り直す（「公開する・反映する」）。
11. 準備中・反映中で、runの依頼が失敗のまま残るか、STALEでない理由（FAILEDで断られ続ける、1MiBを超える、など）で公開の情報を置けずに進めなくなったときは、学習者は「公開をやめる」で抜ける（遷移「preparing → stopping（公開をやめる）」・遷移「updating → stopping（公開をやめる）」のとおり。この件を #87 に引き継ぐことは人が決めた（2026-12-09、PR #253 の見直しで答えた））。公開をやめるの細目は次のとおりとする（人が決めた（2026-12-09、PR #257 の質問で答えた））。
    - 「公開をやめる」は、前のrun_idの待ちの依頼に加えて、失敗の依頼も取り消す（公開をやめた後に「もう一度」されて、動画が限定公開に戻らないように）。待ちの非公開にする依頼と作成中の依頼は、新しいrun_idに移す（作成中の依頼が終わるまでやめ終えない）。取り消し中の依頼はそのままにする。
    - 非公開にする依頼は、プロジェクトの限定公開の全てのアップロード（今の行でないものと、動画の行が消えたものを含む）のうち、今のrun_idにまだ非公開にする依頼が無いものに入れる。公開の処理役もstoppingを見るたびに、取り次ぎ役につながるかによらず、DELETEより先に同じ規則で足りない依頼を足す（上げている途中だった依頼が後で終わったとき、6）。今のrun_idに完了した非公開にする依頼があるアップロード（YouTubeに動画が無かった）には重ねない。run_idの外に待ちか作成中の非公開にする依頼があるアップロード（押した後に、上げ終えた後の取り消しや30日後の掃除が入れたもの）にも重ねず、その依頼を今のrun_idに移す。
    - 公開の処理役は、stoppingを見るたびに「公開の情報を置く・消す」のDELETEを送り（同じ結果になるので送り直してよい）、今のrun_idの依頼が全てdoneなら遷移「stopping → unpublished（公開をやめ終えた）」に進める。取り次ぎ役の資格情報が無く、今の公開でまだ公開の情報を置けていない（last_reflected_atが空。一度公開してやめた後の2回目の準備中も当たる）ときは、今回は何も載せていないので消さずに進める。置けていれば、資格情報が戻るまでstoppingのままにする。やめ終えたら、last_reflected_atも空にする（公開していない行に前の日時を出さず、次の公開でまだ置けていないことの目印にする）。消せないときは「「<プロジェクト名>」の公開の情報を取り次ぎ役から消せませんでした。取り次ぎ役につながったら続けます。」と知らせる。
    - 準備中・反映中で公開の情報を置けないときの送り直し（1秒から2倍ずつ、最大60秒）は変えない。抜けるのは学習者の「公開をやめる」に任せる。
    - 取り次ぎ役がPCの鍵が合わない（UNAUTHORIZED）と断ったときは、「取り次ぎ役の鍵が合わないため、「<プロジェクト名>」の公開の情報を送れません。配備の命令で鍵を作り直してください。直したら続けます。」と知らせ、状態を変えずに送り直しを続ける（鍵を直したら続く）。置くときも消すときも同じ文で知らせて待つ（人が決めた（2026-12-09、PR #257 の質問で答えた））。
    - stoppingの間は、画面の「公開をやめる」を、今のrun_idに取り消しか失敗の依頼（非公開にする依頼か、移した上げる依頼）があるときだけ示す。取り消しは元に戻せず、runが全てdoneにならないので、押して新しいrun_idで作り直す（確かめ方 C054。人が決めた（2026-12-09、PR #257 の質問で答えた））。公開をやめている途中で依頼が取り消しか失敗になったら画面の公開の一覧を取り直すため、作成キューの知らせでも取り直す（人が決めた（2026-12-09、PR #257 の質問で答えた））。
    - 公開の処理役は、DELETEを送った後にもう一度同じ規則で足りない非公開にする依頼を見直し、足したらやめ終えずに戻る（消している間に上げ終えた動画のため。人が決めた（2026-12-09、PR #257 の質問で答えた））。
    - 公開中のプロジェクトを削除したときは、限定公開のYouTubeの動画を非公開にし（動画は消さない）、非公開にし終えてから行を消す。それまでは削除中として一覧から隠す。仕組みは上の「公開をやめる」をそのまま使い、失敗した非公開にする依頼は作成キューでやり直す（人が決めた（2026-12-09、#259 の質問で答えた））。細目は次のとおりとする（人が決めた（2026-12-10、PR #264 の質問で答えた））。
        - 本体の「プロジェクトを削除する」は、1つのトランザクションでprojects.deleting_atを付け、遷移「published → stopping（公開をやめる）」で新しいrun_idを付け、プロジェクトの失敗の依頼を種類を問わず取り消し、上と同じ規則で非公開にする依頼を入れる。DELETEは公開の処理役が送る。
        - 公開の処理役は、削除中のプロジェクトの今のrun_idの依頼が全てdoneでDELETEが済んだら、遷移「stopping → unpublished」の代わりに、同じトランザクションでプロジェクトの行を消し（公開の行も一緒に消える）、folder_deletionsに入れてから、コミットの後にフォルダを消す。プロジェクトに待ち・作成中・取り消し中の依頼があれば、消さずに次に起こされるのを待つ。
        - 削除中のプロジェクトは画面の一覧に出ず「公開をやめる」を押せないので、今のrun_idに取り消しの依頼があれば、公開の処理役が「公開をやめる」と同じ規則で新しいrun_idに作り直す。資格情報が無いときと鍵が合わないときは、上と同じ知らせで待つ。

[publications](data.md#T007) — プロジェクトごとの公開の設定と状態を持つ。 / 状態とrun_idは公開の処理の段階ごとに1つのトランザクションで更新する。 / プロジェクトとともに消える。<br>[publication_roots](data.md#T008) — 範囲が選んだ元の動画のときの元の動画の一覧を持つ。 / 「公開する・反映する」で全て置き換える。 / 公開の設定とともに消える。<br>[published_videos](data.md#T009) — 最後に反映した動画の一覧を持つ。 / 公開の情報を置けたときに、1つのトランザクションでプロジェクトの全行を置き換える。 / 公開をやめ終えたら消す。<br>[youtube_uploads](data.md#T010) — YouTubeに上げた動画を持つ。動画の行が消えても残す。 / currentの切り替えは1つのトランザクションで行う。 / 削除しない（YouTubeの動画を消さない決定に合わせる）。
[プロジェクトの公開の状態](common.md#ST005) — unpublished: 公開していない / preparing: 公開の準備中。動画をYouTubeに上げている / published: 公開中。公開ページで見られる / updating: 反映中。追加と変更を上げ、公開の情報を置き直している / stopping: 公開をやめている。公開の情報を消し、動画を非公開にしている<br>[作成の依頼の状態](common.md#ST001) — waiting: 待ち。作成キューで順番を待っている / running: 作成中。実行枠を持ち、処理役が実行している / canceling: 取り消し中。作成中の取り消しが決まり、実行の停止を待っている / done: 完了。結果を保存した / failed: 失敗。ログを見て、もう一度試すか取り消せる / canceled: 取り消し済み。キューから外れ、元に戻せない<br>[YouTubeに上げた動画1本の公開の設定](common.md#ST004) — unlisted: 限定公開。リンクを知っている人が見られる / private: 非公開。持ち主のほかは見られない

#### 公開する・反映する・公開をやめる

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: YouTubeのアカウントの許可が済んでいる。取り次ぎ役とつながっている（公開の情報を送る段階で要る）。"]
  n1["公開・反映は「公開する・反映する」で範囲・見る人を受け（合言葉はviewer=passphraseのとき中核が自動で作る）、publicationsを保存し、新しいrun_idを付けて遷移「u…"]
  n2["載せる動画は、範囲に入るready（削除されていない）動画とする。範囲が選んだ元の動画のときは、その元の動画と子孫に限る。"]
  n3["載せる動画ごとに、今の内容の版のcurrentのアップロードが無ければYouTubeに上げる依頼を、非公開ならYouTubeの設定を変える（限定公開へ）依頼を、publish_run_id付き…"]
  n4["このrun_idの依頼が全てdoneになったら、中核は、載せる動画の始まりと切り出し点の画像を「公開の情報を置く・消す」のPUT_IMAGEで1枚ずつ置き、全て置けてから、マップの情報とYou…"]
  n5["反映では、置いた後に、範囲から外れた動画と、上げ直した動画の前のアップロードを、YouTubeの設定を変える依頼（非公開へ）で非公開にする。"]
  n6["公開をやめるは「公開をやめる」で、遷移「published → stopping（公開をやめる）」・遷移「preparing → stopping（公開をやめる）」・遷移「updating →…"]
  n7["反映では、題だけを変えた動画（上げた版が今の内容の版で、published_videosの題と今の題が違う）にも、YouTubeの題を変える依頼を入れる。"]
  n8["本体の30日後の掃除（本体の「題を変える・削除する・元に戻す・30日後に消す」）が公開中のプロジェクトの動画を消すときは、その動画を外したマップで「公開の情報を置く・消す」のPUTをrevis…"]
  n9["画像は、本体のマップの画像（本体の「帯のマップを示し、枝を折りたたむ」）と同じ始まりと切り出し点のPNGを、幅480ピクセルのJPEG（204800バイト以下）にして置く。取り次ぎ役は、置いて…"]
  n10["途中の依頼が失敗または取り消されても、全ての依頼がdoneになるまで公開の情報を置かない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。失敗した依頼は学習者がも…"]
  n11["結果: 公開ページのリンクを返し、Web公開の管理の画面に状態と「新しい動画n本がまだ載っていません」を示す。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
  n5 --> n6
  n6 --> n7
  n7 --> n8
  n8 --> n9
  n9 --> n10
  n10 --> n11
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<a id="G004"></a>

#### 公開と反映の段階

公開ページに再生できない帯を出さない順を示す。状態の条件は遷移「unpublished → preparing（公開する）」〜遷移「updating → published（公開の情報を置けた）」、失敗と取り消しの扱いは「公開する・反映する・公開をやめる」と判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」にある。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
sequenceDiagram
  participant P as PCの中核
  participant Q as 作成キュー
  participant Y as YouTube
  participant R as 取り次ぎ役
  P->>Q: 上げる依頼と限定公開に戻す依頼
  Q->>Y: 1本ずつ上げる・設定を変える
  Y-->>Q: 動画のID
  Q-->>P: run_idの依頼が全て完了
  P->>R: 画像を1枚ずつ置く（PUT_IMAGE）
  R-->>P: image_stored
  P->>R: 公開の情報を置く
  R-->>P: stored
  P->>Q: 外れた動画と前の版を非公開にする依頼
```

</details>


公開ページに再生できない帯を出さない順を示す。状態の条件は遷移「unpublished → preparing（公開する）」〜遷移「updating → published（公開の情報を置けた）」、失敗と取り消しの扱いは「公開する・反映する・公開をやめる」と判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」にある。

> 「公開する・反映する・公開をやめる」 — 作った動画を見るだけのページで見せつつ、未完成の動画と反映前の動画を見せない。

> 遷移「preparing → published（公開の情報を置けた）」 — run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 / 1つのトランザクションでpublished_videosを置き換え、状態とmap_revisionを保存する。 / publication_changed。

> 遷移「updating → published（公開の情報を置けた）」 — run_idの依頼が全てdoneで、「公開の情報を置く・消す」がstored。 / 1つのトランザクションでpublished_videosを置き換え、範囲から外れた動画と前のアップロードを非公開にする依頼を入れる。 / publication_changed。

### 結果

公開ページのリンクを返し、Web公開の管理の画面に状態と「新しい動画n本がまだ載っていません」を示す。
[Web公開の管理](ui.md#UI009) — YOUTUBE_NOT_CONNECTEDは設定のYouTubeへの移り方を示す。 / 状態「プロジェクトの公開の状態」の状態を、公開していない・公開の準備中・公開中・反映中・公開をやめているの文字で示す。

### 異常・競合・中断

公開の情報を置けなかったときは状態を保ち、同じrevisionで送り直す（回復「公開の情報を置く答えが届かなかった」）。同じプロジェクトで公開の処理が進んでいる間の別の公開・反映はSTATE_CONFLICTで断る。
[公開の情報を置く答えが届かなかった](recovery.md#RC008) — 同じrevisionで送り直す。storedが返れば遷移「preparing → published（公開の情報を置けた）」か遷移「updating → published（公開の情報を置けた）」へ進む。 / Web公開の管理に「公開の情報を送っています」と示す。<br>[公開の処理で、run_idの依頼が全てdoneになった後、画像や…](recovery.md#RC016) — 起動のときと取り次ぎ役につながるたびに、preparingとupdatingでrun_idの依頼が全てdoneなら、画像から置き直して進める。stoppingなら公開の情報の削除を送り直す。 / 公開の管理の画面に今の状態を示し、つながっていなければ「取り次ぎ役につながったら続けます」と示す。
なし

### 確認方法

[readyの動画2本と作成中の動画1本があるプロジェクトが公開し…](verification.md#C020) — readyの動画2本と作成中の動画1本があるプロジェクトが公開していない。 / 範囲をすべてにして公開する。 / YouTubeに上げる依頼が2件入り、2件がdoneになった後に公開の情報が置かれ、publishedになる。公開ページには2本だけが出る。<br>[公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外…](verification.md#C021) — 公開中のプロジェクトで、新しい動画1本が完了し、範囲から1本が外れ、1本を手直しした。 / 反映する。 / 新しい1本と手直しの1本を上げ、公開の情報を置いた後に、外れた1本と手直し前のアップロードを非公開にする。公開ページに外れた1本は出ない。<br>[公開中のプロジェクトがある](verification.md#C022) — 公開中のプロジェクトがある。 / 公開をやめ、もう一度公開する。 / 公開の情報が消え、限定公開の全てが非公開になりunpublishedになる。もう一度の公開では上げ直さず、設定を変える依頼で限定公開に戻る。<br>[誰でも見られるプロジェクトを公開し、動画が2本ある](verification.md#C042) — 誰でも見られるプロジェクトを公開し、動画が2本ある。 / 公開ページのトップとマップを開き、画像の住所を読む。 / トップに載り、マップに始まりと切り出し点の画像が出る。画像は「公開ページの画像を取る」で204800バイト以下のJPEGとして返り、マップに無いハッシュはNOT_FOUNDになる。合言葉の要るプロジェクトはトップに載らない。<br>[公開中のプロジェクトで公開をやめ、非公開にする依頼の1件が失敗し…](verification.md#C054) — 公開中のプロジェクトで公開をやめ、非公開にする依頼の1件が失敗した。 / もう一度「公開をやめる」を押し、依頼が終わる前にPCアプリを止めて起動し直す。 / 失敗した1件だけが新しいrun_idで作り直され、起動の後に公開の情報の削除が送り直される。全てdoneになるとunpublishedになり、stoppingのまま残らない。

<a id="F015"></a>
## 公開ページで見る

### 目的と根拠

PCアプリのない端末からも、元の動画とのつながりごと見られるようにする。
[requirement/requirement-document.md の706行目](evidence.md#S014) — 公開ページを見る人は、公開中のプロジェクトの一覧から選び、動画の再生と帯のマップを見られる。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を見られる。<br>[basic-design/basic-design-document.md の537行目](evidence.md#S035) — 公開ページは、公開中のプロジェクトの一覧と、YouTubeの動画を埋め込んだ再生の枠とマップの画面だけを持つ。合言葉を知っている人に限ったプロジェクトは、開く前に合言葉を聞く。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を示す。<br>[detailed-design/research.md の18行目](evidence.md#S052) — - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。<br>[detailed-design/research.md の20行目](evidence.md#S054) — - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。<br>[detailed-design/research.md の184行目](evidence.md#S072) — - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。
[取り次ぎ役](common.md#M007) — Cloudflare WorkersとDurable Objectsで動く。PCの接続の保持、スマホの操作の転送、つなぎ込みのコードとスマホの鍵、スマホへの知らせ（FCM）、公開の情報と合言葉の確かめを担当する。 1つのWorkerが公開の住所の1つで窓口の経路（スマホアプリの/api/、PCの/pc/、公開ページの/pub/）を受ける。公開ページの静的ファイルはWorkerを通さずに配る。Durable Objectはpc_idの名前から作る1つで、取り次ぎ役の表を全て持つ。<br>[スマホアプリと公開ページ](common.md#M008) — スマホアプリはWails v3で作るAndroidとiPhoneのアプリで、取り次ぎ役との話と鍵の保管はアプリの中のGoが受け持ち、知らせはFCMで受ける。公開ページは取り次ぎ役と同じWorkerの静的ファイルで公開の住所から配る（本体の変更「画面の置き場（基本設計の全体構成、「スマホアプリと公開ページ」）」）。どちらもTypeScriptとReactで書き、YouTubeの再生の枠を埋め込む。

[requirement/requirement-document.md の706行目](evidence.md#S014)

> 公開ページを見る人は、公開中のプロジェクトの一覧から選び、動画の再生と帯のマップを見られる。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を見られる。

出典: [docs/requirement/requirement-document.md 706行目](../../requirement/requirement-document.md#L706)

[basic-design/basic-design-document.md の537行目](evidence.md#S035)

> 公開ページは、公開中のプロジェクトの一覧と、YouTubeの動画を埋め込んだ再生の枠とマップの画面だけを持つ。合言葉を知っている人に限ったプロジェクトは、開く前に合言葉を聞く。スマホでは、動画と、その動画から切り出した派生と、同じ元から切り出した動画の一覧を示す。

出典: [docs/basic-design/basic-design-document.md 537行目](../../basic-design/basic-design-document.md#L537)

[detailed-design/research.md の18行目](evidence.md#S052)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：公開。公開ページのトップの一覧には誰でも見られるプロジェクトだけを載せる。公開中のプロジェクトの題の変更・削除・付け替え・手直しは、次の「反映する」で反映する。始まりと切り出し点の画面の画像はCloudflareに置く。YouTubeの題は動画の題、説明文にプロジェクト名と公開ページのリンクを入れ、子ども向けではないと申告する。公開・反映の途中で一部が失敗または取り消されたときは、全部が上がるまで公開ページを更新しない。

出典: [docs/detailed-design/research.md 18行目](../app/research.md#L18)

[detailed-design/research.md の20行目](evidence.md#S054)

> - 利用者の決定（2026-11-15の会話、選択式の回答）：スマホ。合言葉は自動で作る。合言葉は5回間違えると15分受付を止め、6けたのコードは5回間違えると無効にする。つなげるスマホは5台まで、名前は端末の種類から自動で付けてPCで変えられる。依頼のAIとつながっていないときは、スマホからの取り消しだけを受け付ける。

出典: [docs/detailed-design/research.md 20行目](../app/research.md#L20)

[detailed-design/research.md の184行目](evidence.md#S072)

> - 利用者の決定（2026-11-16の会話、選択式の回答）：スマホの公開ページの「同じ元から切り出した動画」は、見ている動画と同じ親から切り出したほかの派生とし、切り出し点の時刻の順に並べ、自分を含めない（回答は「同じ親の動画」）。

出典: [docs/detailed-design/research.md 184行目](../app/research.md#L184)

### 開始条件と入力

プロジェクトが公開中で、取り次ぎ役に公開の情報がある。
[公開中のプロジェクトの一覧を取る](interfaces.md#IF035) — 入力は無い。 / 一覧に載せるプロジェクトの名前・slug・動画の本数を返す。見る人がlink（誰でも見られる）のプロジェクトだけを載せ、合言葉の要るプロジェクトは載せない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。名前の順（同じ名前はslugの順）に並べる（人が決めた（2026-12-10、PR #263 の質問で答えた））。 / FAILED。置いた公開の情報を読めないとき・Durable Objectに届かないとき・応答が1MiBを超えるときに返し、状態の番号は「公開の情報を置く・消す」のFAILEDと同じ400にする（人が決めた（2026-12-10、PR #263 の質問で答えた））。 / 入力:  / 応答: success: 一覧を返した。X-Robots-Tag: noindex, nofollowを付ける。 (projects: array 必須 NULL不可, name・slug・video_countの配列。合言葉の要るプロジェクトは載せないため、合言葉の有無は持たない。) / failed: 取れなかった。 (code: string 必須 NULL不可, FAILED固定。) / 最大サイズ: 応答は1MiB以下。<br>[マップの情報を取る](interfaces.md#IF036) — 合言葉の要るプロジェクトは合言葉を送る。 / マップの情報とYouTubeの動画のIDと画像のハッシュを返す。画像は「公開ページの画像を取る」で取る。 / NOT_FOUND、PASSPHRASE_REQUIRED、WRONG_PASSPHRASE、RATE_LIMITED。次は人が決めた（2026-12-10、PR #267 の質問で答えた）。状態の番号はPASSPHRASE_REQUIRED 401、WRONG_PASSPHRASE 403、RATE_LIMITED 429、NOT_FOUND 404にする。5回目の間違いの答えは、確認条件「合言葉の要る公開ページがある」の「5回目から15分の間は正しくてもRATE_LIMITED」に合わせてRATE_LIMITEDにする。slugの形が違えばNOT_FOUNDにする。要求の本文が1KiBを超える・JSONでない・未知のキーがある・合言葉が64文字を超えるときは、slugの有無の後に400のINVALID_INPUT（fieldは不合格の項目のパス）を返し、間違いに数えない。Content-Typeがapplication/json（引数のcharsetと大文字小文字は問わない）でないときも、slugの有無の後に400のINVALID_INPUT（fieldはcontent_type）を返し、間違いに数えない。よそのページが前の問い合わせ（CORS）なしで送らせるtext/plainなどのPOSTで、見る人の住所を止めさせないため（人が決めた（2026-12-10、PR #267 の見直しの指摘3で答えた））。置いた公開の情報を読めないとき・Durable Objectに届かないとき・応答が1MiBを超えるときは400のFAILEDを返す（「公開ページの画像を取る」も、読めないとき・届かないときは同じFAILEDにする）。見る人の住所はCF-Connecting-IPから取り、無いとき（手元で動かすとき）は空の文字列のハッシュを1つの住所として数える。 / 入力: passphrase: string 任意 NULL可, 合言葉の要るプロジェクトでは必須。linkのプロジェクトでは無視する。 / 応答: success: マップの情報を返した。 (map: object 必須 NULL不可, 「公開の情報を置く・消す」で置いたmapと同じ形。) / passphrase_required: 合言葉が要る。 (code: string 必須 NULL不可, PASSPHRASE_REQUIRED固定。) / wrong_passphrase: 合言葉が違う。 (code: string 必須 NULL不可, WRONG_PASSPHRASE固定。) / rate_limited: 試行が多すぎる。 (code: string 必須 NULL不可, RATE_LIMITED固定。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: 応答は1MiB以下である。<br>[公開ページの画像を取る](interfaces.md#IF039) — 「マップの情報を取る」か本体の「スマホの操作を取り次ぐ」で受けたマップの画像のハッシュを住所に入れる。 / JPEGの本体を返す。中身が変わらないため長く覚えてよい（Cache-Control: public, max-age=31536000, immutable）。 / NOT_FOUND。 / 入力: slug: string 必須 NULL不可, 英小文字と数字の12文字。 / image_hash: string 必須 NULL不可, 16進数64文字。 / 応答: success: 画像を返した。 (body: binary 必須 NULL不可, image/jpeg。) / not_found: 対象が無いか削除済みで、記録を変えていない。 (code: string 必須 NULL不可, NOT_FOUND固定。) / 最大サイズ: 応答は204800バイト以下である。

### 処理の流れ

1. トップは「公開中のプロジェクトの一覧を取る」で公開中のプロジェクトの一覧を取る。一覧には誰でも見られる（link）プロジェクトだけを載せ、合言葉の要るプロジェクトは載せない（判断「公開と反映のとき、PCアプリは公開する動画をYouTubeに限定…」）。
2. プロジェクトを開くと「マップの情報を取る」でマップの情報を取る。合言葉の要るプロジェクトでは、合言葉を聞いてから送り、取り次ぎ役が判断「合言葉はPCアプリが自動で作る」の方法で照合する。
3. マップと再生の枠を出す。切り出し点を選ぶと、埋め込んだYouTubeの動画をその時刻から再生する。スマホでは、動画と、その動画の派生と、同じ元から切り出した動画（見ている動画と同じ親から切り出したほかの派生。切り出し点の時刻の順で、自分を含めない。学習者が決めた）の一覧を出す。
4. 全ての応答とページにX-Robots-Tag: noindex, nofollowを付け、ページにもrobotsのmetaを置く。切り出し・作成・名前の変更・削除・付け替えの操作は置かない。
5. 次は人が決めた（2026-12-10、PR #263 の質問で答えた）。一覧の並び順とFAILEDの扱いは「公開中のプロジェクトの一覧を取る」（interfaces.md）に、トップの項目と文は「公開ページ（トップ・合言葉・動画とマップ）」（ui.md）に書く。公開ページのトップの住所は/とし、カードはプロジェクトの公開ページの住所/p/<slug>（住所は「YouTubeに上げる・YouTubeの設定を変える」の処理の流れの11で人が決めた（2026-12-09、PR #253 の質問で答えた））へのリンクにする。その画面は#89で作る。トップの配置はデザイン（WebHome）に合わせる。
[relay_public_maps](data.md#T019) — 取り次ぎ役が持つ公開の情報である。 / 「公開の情報を置く・消す」で1行を置き換える。revisionが小さければ置き換えない。 / 公開をやめると消す。<br>[relay_public_images](data.md#T020) — 取り次ぎ役が持つ公開ページの画像（始まりと切り出し点の画面）である。Durable ObjectsのSQLiteに1枚204800バイト以下で置く（無料の枠はアカウント全体5GB、1行8MBまで）。 / 「公開の情報を置く・消す」のPUT_IMAGEで1行を加える。同じ主キーなら何もしない。 / 「公開の情報を置く・消す」のPUTの後に、新しいmapが指さない同じslugの行を消す。公開をやめるとslugの行を全て消す。<br>[relay_passphrase_attempts](data.md#T021) — 公開ページの合言葉の間違いを、プロジェクトと見る人の住所ごとに数える（判断「合言葉はPCアプリが自動で作る」の追加の提案を学習者が採用した）。 / 「マップの情報を取る」の照合ごとに同じDurable Objectの処理の中で1行を更新する。正しければ行を消す。 / 正しい合言葉で消す。locked_untilを過ぎた行は次の照合で0から数え直す。公開をやめるとslugの行を全て消す。
なし

#### 公開ページで見る

矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

<details><summary>Mermaidの記述を確認する</summary>

```mermaid
flowchart TD
  n0["開始: プロジェクトが公開中で、取り次ぎ役に公開の情報がある。"]
  n1["トップは「公開中のプロジェクトの一覧を取る」で公開中のプロジェクトの一覧を取る。一覧には誰でも見られる（link）プロジェクトだけを載せ、合言葉の要るプロジェクトは載せない（判断「公開と反映の…"]
  n2["プロジェクトを開くと「マップの情報を取る」でマップの情報を取る。合言葉の要るプロジェクトでは、合言葉を聞いてから送り、取り次ぎ役が判断「合言葉はPCアプリが自動で作る」の方法で照合する。"]
  n3["マップと再生の枠を出す。切り出し点を選ぶと、埋め込んだYouTubeの動画をその時刻から再生する。スマホでは、動画と、その動画の派生と、同じ元から切り出した動画（見ている動画と同じ親から切り出…"]
  n4["全ての応答とページにX-Robots-Tag: noindex, nofollowを付け、ページにもrobotsのmetaを置く。切り出し・作成・名前の変更・削除・付け替えの操作は置かない。"]
  n5["結果: 見る人は、再生とマップだけを見られる。"]
  n0 --> n1
  n1 --> n2
  n2 --> n3
  n3 --> n4
  n4 --> n5
```

</details>


矢印はこの機能の処理順を示す。異常・競合の条件は直下の本文で確認する。

### 結果

見る人は、再生とマップだけを見られる。
[公開ページ（トップ・合言葉・動画とマップ）](ui.md#UI014) — WRONG_PASSPHRASEは「合言葉が違います」と示す。 / 「このページは見るだけです。動画の作成と編集は、持ち主のPCアプリで行います。」と示す。切り出し・作成・名前の変更・削除・付け替えの操作を置かない。

### 異常・競合・中断

合言葉が違えばWRONG_PASSPHRASEを返し、マップの情報を返さない。同じ住所から5回間違えると15分の間RATE_LIMITEDを返す（表relay_passphrase_attempts・判断「合言葉はPCアプリが自動で作る」）。公開していないプロジェクトはNOT_FOUNDを返す。
なし
なし

### 確認方法

[合言葉の要る公開中のプロジェクトがある](verification.md#C024) — 合言葉の要る公開中のプロジェクトがある。 / 合言葉なし、違う合言葉、正しい合言葉でマップを取る。 / 1つ目はPASSPHRASE_REQUIRED、2つ目はWRONG_PASSPHRASEでマップを返さず、3つ目でマップを返す。全ての応答にX-Robots-Tag: noindex, nofollowがある。<br>[誰でも見られるプロジェクトを公開し、動画が2本ある](verification.md#C042) — 誰でも見られるプロジェクトを公開し、動画が2本ある。 / 公開ページのトップとマップを開き、画像の住所を読む。 / トップに載り、マップに始まりと切り出し点の画像が出る。画像は「公開ページの画像を取る」で204800バイト以下のJPEGとして返り、マップに無いハッシュはNOT_FOUNDになる。合言葉の要るプロジェクトはトップに載らない。<br>[合言葉の要る公開ページがある](verification.md#C043) — 合言葉の要る公開ページがある。 / 同じ住所から間違った合言葉を5回送り、すぐに正しい合言葉を送る。別の住所から正しい合言葉を送る。15分後に同じ住所から正しい合言葉を送る。 / 4回目まではWRONG_PASSPHRASE、5回目から15分の間は正しくてもRATE_LIMITEDになる。別の住所はすぐに見られる。15分後は見られ、数え直しになる。
