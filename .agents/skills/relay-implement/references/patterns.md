# relay のパターンごとの手順

依頼をこのファイルの節に振り分け、その節の手順を上から順に行う。ルールの全文とひな形は [rules.md](rules.md) にあり、「rules 3.2」のように番号で示す。

---

## 1 HTTPS の窓口を足す（例：コードでスマホをつなぐ `POST /api/pair`）

1. 設計書の窓口の節で、経路・方法・入力の項目・最大サイズ・検査順・エラーと終了値・状態の変化を書き出す
2. 使う表がまだなければ、2 節を先に行う
3. **形**：`schemas/<窓口>.ts` に `<名前>RequestSchema` と型を書く（rules 6）
4. **エラー**：設計書のコードが `http.ts` の `statusByCode` になければ足す（rules 8）
5. **Durable Object**：`hub.ts` にメソッドを足す。検査のうち保管を見るもの（コードの有無・期限・台数）はここで、設計書の検査順のとおりに書き、`HubResult` で返す（rules 4）
6. **窓口**：`<窓口>.ts` の `switch` に経路を足し、`handle<動詞><名詞>` を書く。保管を見ない検査（鍵・本文の形）はここで書く（rules 3）
7. **入口**：新しい経路の先頭（`/api/` など以外）を足すときだけ `index.ts` を直す。足すなら `wrangler.jsonc` の `run_worker_first` にも足し、型を作り直す
8. **テスト**：`test/<窓口>.test.ts` に、正常・エラーのコードごと・上限の前後・検査順のケースを足す（rules 11）

---

## 2 表を足す・変える

1. 設計書 `docs/detailed/app/data.md`（公開は `docs/detailed/publish/data.md`）の `relay_` の表の列・キー・制約・削除の単位を書き出す
2. `migrations.ts` の最後に、1文を足す（rules 4.4）。表の変更は `ALTER TABLE` の新しい文で足し、入れた文は直さない
3. `store/<表>.ts` に行の型と、読み書きの関数を書く（rules 4.2）
4. 期限で消す表（「期限の1日後に消す」など）は、消す処理をその表を読むメソッドの先頭で行う。消す時刻の判定は `now >= expires_at + <猶予>` とし、猶予は名前の付いた定数にする

---

## 3 PC への操作の取り次ぎ（スマホ → 取り次ぎ役 → PC）

例：`POST /api/op`。設計書の「スマホの操作を取り次ぐ」「スマホの操作がPCへ届き答えが返る順序」が正である。

1. 窓口（`api.ts`）で鍵と本文の形を確かめ、`hub.sendOp(…)` を呼ぶ
2. `hub.ts` の `sendOp` は、PC の接続（`this.ctx.getWebSockets()` のうち hello を受けたもの）がなければ `PC_OFFLINE` を返す
3. 対応付けの `id` を `crypto.randomUUID()` で作り、`pending` の `Map<string, (result) => void>` に入れてから、PC へ `type: "op"` の1通を送る
4. `webSocketMessage` で `type: "op_result"` を受けたら、同じ `id` の `pending` を取り出して答えを渡す
5. 待つ時間の上限（設計書は15秒）は名前の付いた定数にし、過ぎたら `pending` から消して `RESULT_UNKNOWN` を返す
6. 接続が切れたら（`webSocketClose`）、その接続の `pending` を全部 `RESULT_UNKNOWN` で終える
7. #78 では、3〜6 の `pending` と送る処理を `op-waits.ts` の `OpWaits`（`send`・`answer`・`endSocket`）に置き、`hub.ts` の `sendOp` は接続を選んで `OpWaits.send` を呼ぶだけにした。`hub.ts` を oxlint の max-lines と max-dependencies に収めるため（人が決めた（2026-12-09、PR #260 の質問で答えた））。下の例は形の説明として残す

```ts
// hub.ts のファイルの先頭
const opTimeoutMs = 15_000;

// PcRelay の中
private readonly pending = new Map<string, (result: HubResult<OpResult>) => void>();

private waitForResult(id: string): Promise<HubResult<OpResult>> {
  return new Promise((resolve) => {
    this.pending.set(id, resolve);
    setTimeout(() => {
      if (this.pending.delete(id)) {
        resolve({ ok: false, code: "RESULT_UNKNOWN" });
      }
    }, opTimeoutMs);
  });
}
```

---

## 4 PC から取り次ぎ役への1通を足す（例：`notify`・`revoke_device`）

1. 設計書の「取り次ぎ役との常時の接続（PC）」の「許可状態と権利と副作用」で、1通の `type`・項目・答えの `type` を書き出す
2. `schemas/pc.ts` の `pcMessageSchema`（`z.discriminatedUnion("type", […])`）に1つ足す（rules 6）
3. `hub.ts` の `webSocketMessage` の `switch (message.type)` に `case` を足し、処理は `handle<Type>` のメソッドに分ける
4. 答えは同じ `id` を付けて `ws.send(JSON.stringify(…))` で返す
5. PC 側（pc の `adapter/relay`）と項目の名前が同じであることを、設計書と突き合わせて確かめる
6. テストは `test/pc.test.ts` に、WebSocket を開いて1通を送り、答えを確かめる形で足す

---

## 5 公開ページの窓口（`/pub/`）

1. 設計書 `docs/detailed/publish/interfaces.md` の窓口の節を読む（公開中の一覧・マップ・画像）
2. 1 節と同じ順に作る。公開ページは鍵を持たないので、鍵の検査はない。合言葉が要るマップは、本文で受けた合言葉を設計書の決まりで確かめる
3. 画像のように JSON でない答えは、`hub.ts` から `ArrayBuffer` と種類を返し、`pub.ts` で `new Response(body, { headers: { "Content-Type": … } })` を返す。これだけは `http.ts` の外で `new Response` を書いてよい
4. 合言葉を間違えた回数などの記録は、設計書の表と遷移に従う

---

## 6 知らせを送る（FCM）

1. 設計書の「知らせを送る（PCから取り次ぎ役へ）」と、運用の設計書 IF004「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」を読む
2. 1通 `notify` の形は `schemas/pc.ts` の `notifySchema`（strictObject。題はコードポイントで100文字に切る）。形が違えば revoke_device と同じく記録して無視し、答えない
3. 検査と記録は `store/notify.ts` の `planNotifyInTransaction`：7日以内の同じ id の記録があれば前の答え（記録した JSON）をそのまま返す → paired か（relay_devices に無い device_id も `revoked`）→ 種類が有効か（done は notify_done、failed は notify_failed）→ 届け先（push_subscription_json の fcm_token）があるか。skipped は記録してから返す。記録は加えるたびに7日より古い行を消す
4. 送るのは `notify.ts` の `Notifier`。FCM の答えを待つ間に同じ id がもう1通来たら、メモリの「送っている id」の集合で見て記録だけして答えない。この集合への追加は、最初の `await` より前に行う。sent は PC へ返す前に記録する。failed は記録しない
5. `fcm.ts`：`env.FCM_SERVICE_ACCOUNT` が無い・空の文字列・形が違えば送らずに status 0 を返す（rules 10）。client_email・private_key・project_id・token_uri から RS256 の JWT を `crypto.subtle` で作り、token_uri へ `grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer` で換える。アクセストークンは期限の5分前まで使い回す。送る本文は IF004 の6項目だけで、`channel_id` は入れない（スマホの manifest の既定のチャンネル creation_high に出す）。OAuth の失敗と送信の例外は status 0
6. FCM の 404 と、400 で details の `google.firebase.fcm.v1.FcmError` の errorCode が UNREGISTERED のときだけ、届け先を消す。消すのは送った時の届け先のままの行だけ（送っている間に登録し直したトークンは残す）。ほかの 400 は消さない
7. 外の部品は足さず、`crypto.subtle` と `fetch` で書く。根拠の資料（#83 で確かめた）：サービスアカウントの JWT とトークンの交換は https://developers.google.com/identity/protocols/oauth2/service-account 、送り方は https://firebase.google.com/docs/cloud-messaging/send/v1-api と https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages 、エラーは https://firebase.google.com/docs/reference/fcm/rest/v1/ErrorCode と https://firebase.google.com/docs/cloud-messaging/manage-tokens 。送り方を変えるときは、もう一度公式の資料で確かめて URL を示し、ユーザーの承認を得てから書く。#83 の送り方は、設計書の IF004 に従って書き、人が承認した（2026-12-12、#83 の質問で答えた。記録：https://github.com/yukihito-jokyu/learning-tree/issues/83#issuecomment-7649355369 ）
8. テスト（`test/pc-notify.test.ts`・`test/pc-notify-fcm.test.ts`）は `vi.spyOn(globalThis, "fetch")` で Google の OAuth と FCM を差し替える。差し替えの答えは呼ばれた中で作る（ほかの Durable Object の I/O は使えない）。RSA の鍵はテストの中で `crypto.subtle.generateKey` で作り、PEM をコミットしない。アクセストークンの使い回しがテストの間で漏れないよう、テストごとに client_email を変える

---

## 7 lint と型で止まったとき

設定を変えず、コードを直す。

| 指摘 | 直し方 |
|---|---|
| `no-use-before-define` | 使われる関数を、使う関数より上に動かす |
| `require-await` | `await` がなければ `async` を外し、戻り値の型を `Response \| Promise<Response>` にする |
| `no-magic-numbers` | 名前の付いた定数にする（状態値は `statusByCode`、上限は `max<名前>Bytes`） |
| `no-unsafe-*`・`no-explicit-any` | `unknown` で受け、zod の `safeParse` で型を付ける |
| `no-console` | `logEvent` を使う（rules 9） |
| `strict-boolean-expressions` | `if (x)` ではなく `if (x !== undefined)` のように比べる |
| `noUncheckedIndexedAccess` の `undefined` | `[0]` の結果を `undefined` と比べてから使う |
| `Env` に秘密の値の型がない | `wrangler.jsonc` の `secrets.required` に足して型を作り直す（rules 10） |
