# 配備と運用の調査と決定の記録

配備と運用の詳細設計（このフォルダ）の根拠にする。本体の詳細設計（docs/detailed-design）は行数の上限に近いため、配備と運用はここに分ける。

## 決定（学習者）

- ドメインは Cloudflare で取ったものでなくてよい。学習者は既にある yukihi.tokyo を使う（登録先は国内のドメインの登録業者、ネームサーバーは既に Cloudflare）。
- yukihi.tokyo そのものは既存のポートフォリオが使っているため、公開ページは study.yukihi.tokyo、スマホアプリは app.yukihi.tokyo に置く（2026-11-15、選択式の質問への答え）。
- 開発は develop で行い、main への merge で CI が配備する。develop では検査だけを行う。
- Windows は今は試さない。スマホアプリは Android と iPhone の両方に対応し、試すのは Android だけにする。

## 確かめた事実（2026-11-15）

- yukihi.tokyo のネームサーバーは elmo.ns.cloudflare.com と haley.ns.cloudflare.com。MX と TXT の記録は無く、DS の記録（DNSSEC）も無い。study. と app. には記録が無かった（cloudflare-dns.com の DNS over HTTPS で引いた）。
- Cloudflare の説明では、Workers の Custom Domain は「既に CNAME の記録がある住所には作れない」。A・AAAA の記録がある場合の動きは書かれていない（https://developers.cloudflare.com/workers/configuration/routing/custom-domains/ 、2026-11-12 更新）。
- `pc deploy --public-host study.yukihi.tokyo --app-host app.yukihi.tokyo` で配備した。wrangler 4.158.0 が 2 つの住所を custom domain として作り、両方とも 200 を返した。yukihi.tokyo のポートフォリオは変わらず 200 を返した。
- 最初の配備で秘密の値が入らなかった。資格情報の保管に手元の試しの取り次ぎ役（http://localhost:8787）の接続先が残っており、2 回目の配備と見なしたためである。保管の住所と配備の住所が違えば初めての配備として扱うように直し、PC_ID・PC_KEY_SHA256・VAPID_PUBLIC_KEY・VAPID_PRIVATE_KEY・VAPID_SUBJECT の 5 つが入ったことを `wrangler secret list` で確かめた。
- PC アプリの接続も同じ理由で新しい鍵に移れなかった（古い住所につながらないまま再試行を続ける）。relay_next の住所が relay と違えば relay_next を先に使うように直した。
- 本物の取り次ぎ役での往復（この Mac から app.yukihi.tokyo へ、スマホ→取り次ぎ役→PC→取り次ぎ役→スマホ、30 回 × 3 度）：中央値 65〜79ms、最大 121〜184ms。うち取り次ぎ役と PC の間は中央値 24〜26ms、最大 28〜40ms（Server-Timing）。Workers の CPU 時間は 1ms 以下（wrangler tail の cpuTime）。
- Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない。600,000 回は「Pbkdf2 failed: iteration counts above 100000 are not supported (requested 600000).」で失敗した。手元の wrangler dev では 600,000 回が通っていたので、手元の試験では気づけない。
- 合言葉の照合の CPU 時間（wrangler tail の cpuTime）：10,000 回で 1ms、100,000 回で 2ms。無料の枠（1 回 10ms）に収まる。取り次ぎ役の中で performance.now で測った値は、本物では 0 になる（CPU の処理中は時計が進まない）。
- 取り次ぎ役は 100,000 回を超える反復の公開の情報を、置く時点で 400 で断るようにした（置くと見る人の照合が必ず失敗するため）。
- 要約（本物の Cloudflare、2026-11-15）：スマホの操作の往復は中央値 65〜79ms・最大 184ms で、取り次ぎ役と PC の間は最大 45ms だった。Workers の PBKDF2 は 100,000 回までで、100,000 回の照合の CPU 時間は 2ms（無料の枠は 1 回 10ms）だった。

## スマホアプリの作り方の変更（2026-11-15、学習者）

- 学習者の言葉：「私が作りたいのはスマホのアプリケーションであって、スマホ用のwebアプリケーションではないです。wails v3を使って欲しいと言ったのもそれが理由です」。要件定義の選択式の答え（「スマホアプリ=Webアプリをホーム画面に置く」）と基本設計の「スマホアプリは、Webアプリとしてホーム画面に置いて使う」を、Wails v3 で作るスマホのアプリに変える。公開ページは他の人がブラウザーで見るため、Webのままとする。
- Android と iPhone の両方を作る。App Store と Google Play には出さない（学習者の答え：「両方よう作るが、Apple storeでダウンロードできるようにしないので、問題ない」）。
- Android は、Mac で作った APK を直接入れる（選択式の答え）。
- iPhone は、Apple Developer Program に登録せず、無料のアカウントのまま使う（選択式の答え）。Apple の説明では、無料のアカウント（Personal Team）で入れたアプリの許可は 7 日で切れ、作り直して入れ直す（https://developer.apple.com/support/compare-memberships/ ）。無料のアカウントでプッシュ通知を使えるかは、Apple の表（https://developer.apple.com/help/account/reference/supported-capabilities-ios ）の文字から読み取れず、未確認である。Xcode で試し、使えなければ iPhone では開いている間だけ知らせる。登録の料金は Apple の日本語のページでは年 99 ドルで、円の額は書かれていない。
- Android のプッシュ通知は Firebase Cloud Messaging（FCM）で届ける（選択式の答え）。比べた候補と調べた事実：
  - FCM：Firebase の料金の表で Cloud Messaging は Spark で「No-cost」（https://firebase.google.com/pricing ）。端末は Android 7.0 以上で Google Play ストアが入っている必要があり、Google Play で配らなくてもよい（https://firebase.google.com/docs/cloud-messaging/android/client ）。アプリは google-services.json と Google services の Gradle のプラグインと firebase-messaging を使う（https://firebase.google.com/docs/android/setup ）。サーバーからは HTTP v1 の API に、サービスアカウントから作る短い期限の OAuth 2.0 の鍵で送る。Android の Doze の説明は、急ぎの知らせに FCM の優先度の高い通知を勧める（https://developer.android.com/training/monitoring-device-state/doze-standby ）。
  - UnifiedPush：利用者が配達役のアプリ（Sunup・ntfy など）を入れる必要がある。アプリのサーバーは Web Push の規格（RFC 8030・RFC 8291 の aes128gcm・RFC 8292 の VAPID）で送るため、取り次ぎ役の今の Web Push の送る処理を使い回せる（https://unifiedpush.org/developers/intro/ 、https://unifiedpush.org/users/distributors/ ）。Google を使わない点で採らなかったのではなく、眠っている端末への届きやすさと、別のアプリが要らない点で FCM を採った。
  - アプリが自分でつなぎ続ける方法（Wails v3.1.0 には WailsForegroundService がある）と、開いている間だけ知らせる方法も比べた。
  - アプリの中の画面（Android の WebView）で Web Push を受けられるかは、資料で確かめられなかった。
- Wails v3.1.0 のソース：Android と iOS の作り方（build/android の Gradle の一式、NDK、adb）がある。通知の部品（pkg/services/notifications）は iOS では中身の無い仮のもので、Android の実装は無い。閉じたアプリへの知らせは自分で作る。
- この Mac での試し：wails3 init -n hello -t vanilla の見本を task android:package で APK にでき、1 分 43 秒で 12.7MB の bin/hello.apk ができた（Android SDK と NDK 26.3.11579264、OpenJDK 25、Gradle 9.2.1）。実機での動きはまだ見ていない。

## Firebase の用意とスマホアプリの試作（2026-11-15）

- Firebase は CLI でできた（学習者の問い「firebaseのプロジェクトもcliで操作できないか？」）。学習者が `firebase login` と `gcloud auth login` をし、残りを CLI で行った：`firebase projects:create <プロジェクトのID> -n learning-tree`、`firebase apps:create ANDROID learning-tree -a tokyo.yukihi.learningtree`、`firebase apps:sdkconfig ANDROID <アプリのID> -o mobile/build/android/app/google-services.json`。初めての利用の同意の画面は出なかった。fcm.googleapis.com は作った時点で有効だった。
- 取り次ぎ役が送るためのサービスアカウント fcm-sender を作り、役割 roles/firebasecloudmessaging.admin だけを付けた。鍵は `gcloud iam service-accounts keys create -` の出力を `wrangler secret put FCM_SERVICE_ACCOUNT` へ直接渡し、ファイルに残していない。
- 取り次ぎ役は、鍵で RS256 の JWT を作って Google の OAuth 2.0 でアクセストークンに換え、FCM の HTTP v1 で送る。本物の取り次ぎ役で、形だけのトークンへ送ると FCM が 400 を返した（OAuth が通ったことを示す。OAuth が通らなければ 0 になる作り）。実機への到着はまだ確かめていない。
- スマホアプリは mobile フォルダ（Wails v3.1.0、パッケージ名 tokyo.yukihi.learningtree、最小 Android 7.0）。画面は React（@lt/mobile-ui）で、取り次ぎ役との話と鍵の保管は Go（PhoneService、Android の暗号化した保管 application.Mobile.SecureSet）が受け持つ。Java の LtMessagingService と MainActivity が、知らせの許可を求め、FCM のトークンを Go の知らせ push:token で渡す。APK は 21.5MB。
- app.yukihi.tokyo は /api/ だけを受け、画面を配らない（404）ようにした。
- ルートの Taskfile の macOS 向けの cgo の設定（-mmacosx-version-min=13.0）は、Android の NDK の clang では誤りになるため、Android の作成では外す。
- 実機（Android 12、Google Play 開発者サービスあり、2026-11-15）：adb で APK を入れて起動し、学習者が PC アプリのコードでつないだ（PC のログ「phone paired」、名前「Android（アプリ）」）。「PC に確かめる」の往復はスマホから 90ms、うち取り次ぎ役と PC の間 23ms。起動時に FCM のトークンが Go に渡り、取り次ぎ役に置かれた（画面の「知らせ: 受け取る」）。Android 12 では知らせの許可の問いは出ない（実行時の許可は 13 以上）。
- アプリを裏にした（ホームに戻した）状態で、本物の取り次ぎ役から試しの知らせを送ると outcome は sent で、端末の通知の一覧に、チャンネル creation で「作成が終わりました／試しの知らせ（Go の標準パッケージ fmt）」が出た（dumpsys notification で確認）。アプリを最近の一覧から消した後と、眠っている端末（Doze）への到着はまだ確かめていない。この端末の作り手の独自の OS は、最近の一覧から消したアプリを止めることがあると言われており、確かめる。
- 最近の一覧から消した後（2026-11-15）：この端末はこのときアプリの処理を止めなかった（同じ pid のまま）。この状態で送った「作成に失敗しました」の知らせが届き、学習者も「通知が来た」と確かめた。続けて adb の am kill で処理を止め（システムがメモリのために止めたのと同じ形）、送った「作成が終わりました」も届いた。FCM が処理を起こした（新しい pid）。学習者も「通知が来た」と確かめた。設定からの「強制停止」の後は、Android の決まりで次に開くまで届かない（試していない）。長く眠っている端末（Doze）への到着はまだ確かめていない。
- iPhone は試さない（学習者、2026-11-15：「iphoneは試す必要はないです。」）。iPhone のアプリは Android と同じ画面と Go で作れる形を保つが、実機での確かめ（無料のアカウントでの入れ方と知らせ）は行わない。

## 開発に移る前の基盤の決定（2026-11-16、学習者）

- 開発基盤の講座の25の領域に当てはめて、決まっていない基盤を洗い出した。決める必要があった4つを、選択式の質問で学習者が決めた。
- リポジトリは、作る順番の最初のまとまり（最初の形）ができてから作る（選択式の答え「最初の形ができてから」）。それまで foundation は git の管理に入れない。
- スマホアプリの署名は、このアプリ専用の鍵を作る（選択式の答え「専用の鍵を作る」）。鍵のパスワードは PC の資格情報の保管に置き、鍵の控えを取る。切り替えのときに一度だけ入れ直しとつなぎ直しが要る。
- 作ったプロジェクト、アプリの記録、登録した声の控えは、Mac の Time Machine に任せる（選択式の答え「Time Machineに任せる」）。アプリは控えを取る途中でも壊れない書き方にし、戻す手順を運用の設計に書く。
- 使っている部品（Go・npm・Wails・Firebase）の版は、月に1度まとめて上げる（選択式の答え「月に1度まとめて」）。上げたら手元の検査と実機の知らせで確かめ、Wails は変更の記録を読んでから上げる。
- 組織と責任、人の育成、引き継ぎと終わらせ方は、作る人も使う人も学習者1人なので対象外にする。人に渡すときか公開するときに見直す。

## 基盤の事実（2026-11-16）

- 今の APK は、この Mac の開発用の鍵（~/.android/debug.keystore）で署名している。mobile/build/android/app/build.gradle の27行目は環境変数 ANDROID_KEYSTORE_FILE があるときだけその鍵を使い、無ければ開発用の鍵を使う（同じフォルダの Taskfile.yml の195行目の説明も同じ）。
- この Mac の Time Machine には控えの先が無い（tmutil destinationinfo が「No destinations configured.」を返した）。~/Library/Application Support、~/.local/share/local-tts、~/.android は控えから外されていない（tmutil isexcluded が Included を返した）。
- アプリの記録（learning-tree.db）は SQLite の WAL の形で書く（本体の詳細設計）。WAL の形では、本体のファイルと -wal のファイルを別の時刻に写すと、写しが食い違うことがある。

## データの控えの変更（2026-11-16、学習者）

- Time Machine は使わない（学習者の言葉：「Time Machineはなかったことにして」）。代わりの控えを選択式で聞き、「控えは取らない」を選んだ。アプリの記録の写しも作らない。動画は YouTube に、絵は公開ページに残り、記録が壊れたら作り直す。
