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

1. 設計書の「知らせを送る（PCから取り次ぎ役へ）」を読む
2. `env.FCM_SERVICE_ACCOUNT` が空の文字列なら、送らずに設計書の `failed` を返す（rules 10）
3. FCM の HTTP v1 の送り方（サービスアカウントの鍵からアクセストークンを作る手順と、使う URL）は、**初めて書くときに Firebase の公式の資料で確かめ、根拠の URL を示してユーザーの承認を得てから書く**。外の部品は足さず、`crypto.subtle` と `fetch` で書く
4. 送った記録は設計書の `relay_sent_notifications` に従う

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
