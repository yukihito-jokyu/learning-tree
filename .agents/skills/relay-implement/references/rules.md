# relay のルール

relay（取り次ぎ役。Cloudflare Workers と Durable Objects、TypeScript）のコードが守るルールの全文である。このファイルだけで判断できるように、ルールと、ルールが「この形で書く」と決めているコードのひな形を載せる。

- 例は、窓口「コードでスマホをつなぐ」（`POST /api/pair`）と、表 `relay_pairing_codes` で示す
- 「lint で止まる」と書いたルールは、`task check` の oxlint か tsc が検出する
- 値（経路・項目・上限・検査順・エラーのコード・表）は、設計書 `docs/detailed/app/interfaces.md`・`data.md` と `docs/detailed/publish/interfaces.md` が正である。設計書とこのファイルが食い違ったら、作る前にユーザーに聞く

---

## 1 構成

### 1.1 ディレクトリ

```
relay/
  wrangler.jsonc               Worker の設定（10 章）
  worker-configuration.d.ts    wrangler types が作る（手で直さない）
  vitest.config.ts             テストの設定（初めてのテストで作る。11 章）
  src/
    index.ts                   入口。route.ts の答え（窓口の範囲）で api・pc・pub に振り分けるだけ
    route.ts                   経路・方法から窓口を決める純粋な関数と、窓口の表（経路と許す方法）
    api.ts                     /api/ の窓口（スマホアプリ）
    pc.ts                      /pc/ の窓口（PC）
    pub.ts                     /pub/ の窓口（公開ページ）
    hub.ts                     PcRelay（Durable Object）。保管を渡すのはここだけ
    op-waits.ts                op を PC へ送って op_result を待つ処理（OpWaits）。hub.ts から使う
    notify.ts                  notify を受けて FCM で送り notify_result を返す処理（Notifier）。hub.ts から使う
    fcm.ts                     FCM の HTTP v1 で1通送る（サービスアカウントの JWT・アクセストークンの使い回し・送信）。notify.ts から使う
    store/<表>.ts               表ごとの読み書きの関数（4.2）。呼ぶのは hub.ts と、表をまたぐ store/ のファイルだけ
    store/pairing.ts・publish.ts   表をまたぐ処理（つなぐ・公開の情報を置く）。呼ぶのは hub.ts だけ
    store/notify.ts            表をまたぐ処理（知らせを送るか決める・送った記録）。呼ぶのは notify.ts だけ
    migrations.ts              表を作る SQL の並びと、それを順に流す migrate
    http.ts                    JSON の答え・エラーの答え・本文の読み取り
    auth.ts                    鍵の確かめ
    log.ts                     ログ（console を使うのはここだけ）
    schemas/api.ts・pc.ts・pub.ts   zod の形（窓口ごとに1つ）
  test/
    tsconfig.json
    api.test.ts・pc.test.ts・pub.test.ts
    notify-fixture.ts          知らせのテストの用意（Google の OAuth と FCM の fetch の差し替え、テストの中で作る鍵）
```

- ファイルは、中身を入れるときに作る
- 上の表にないファイルとフォルダを作らない。処理が長くなったら、同じファイルの中で関数に分ける（1ファイル 300 行まで。lint で止まる）
- ファイル名は kebab-case（lint で止まる）

### 1.2 依存の向き

- `index.ts` → `route.ts`・`http.ts`・`api.ts`・`pc.ts`・`pub.ts`、`api.ts`・`pc.ts`・`pub.ts` → `hub.ts`・`http.ts`・`auth.ts`・`log.ts`・`schemas/` の一方向。逆向きの import をしない
- `route.ts` は何も import しない（Workers に依らない純粋な関数にし、Workers の外でもテストできるようにする）
- `hub.ts` は `store/`・`migrations.ts`・`op-waits.ts`・`notify.ts`・`schemas/`・`http.ts` の型・`log.ts` だけを import する。窓口のファイルを import しない
- `op-waits.ts` は `log.ts` と、`hub.ts`・`schemas/` の型だけを import する
- `notify.ts` は `fcm.ts`・`log.ts`・`store/notify.ts` と `schemas/` の型だけを、`fcm.ts` は zod だけを import する。`notify.ts` は保管（`ctx.storage`）を触らず、`hub.ts` が渡す `transact`（`ctx.storage.transactionSync` で `sql` を渡す関数）で `store/notify.ts` を呼ぶ。hub.ts を oxlint の max-lines に収めるため、#83 で op-waits.ts と同じく外に置いた（作業役の案、#83）
- `store/<表>.ts` は何も import しない（`SqlStorage` は Workers の型）。表をまたぐ `store/pairing.ts`・`store/publish.ts`・`store/notify.ts` は、ほかの `store/` と、`hub.ts`・`schemas/` の型だけを import する（`store/notify.ts` は届け先の JSON を読むために zod も使う）
- 1.1 の op-waits.ts・store/publish.ts・migrations.ts の migrate は、hub.ts を oxlint の max-lines と max-dependencies に収めるために #78 で外へ出した（人が決めた（2026-12-09、PR #260 の質問で答えた））
- `ctx.storage` を触るのは `hub.ts` の中だけ。表の読み書きは `store/` の関数に `ctx.storage.sql` を渡して行う。窓口は Durable Object のメソッドを呼ぶ
- import は循環させない（lint で止まる）

### 1.3 コマンド

| 目的 | コマンド |
|---|---|
| 検証一式（完了前に必須） | `task check`（リポジトリの直下で） |
| テスト | `pnpm --filter @learning-tree/relay test` |
| 型を作り直す（`wrangler.jsonc` を直したら必ず） | `pnpm --filter @learning-tree/relay types` |
| 手元で動かす | `cd relay && pnpm dev` |
| 配備の確かめ（送らない） | `cd relay && pnpm exec wrangler deploy --dry-run` |

---

## 2 入口（`index.ts`）と振り分け（`route.ts`）

- 経路・方法から窓口を決めるのは `route.ts` の `routeRequest` だけにする。設計書「住所と経路で静的ファイルと窓口に振り分ける」の検査順のとおり、経路 → 方法の順に確かめ、`{ kind: "endpoint", area }`・`{ kind: "not_found" }`・`{ kind: "method_not_allowed" }` のどれかを返す
- 窓口の経路と許す方法は、`route.ts` の窓口の表（`endpoints`）に1行ずつ書く。窓口を足すときは、この表に行を足す
- `index.ts` は `routeRequest` の答えで分けるだけにする。ほかの判断を書かない
  - `not_found` は `404` と `NOT_FOUND`、`method_not_allowed` は `405` と `METHOD_NOT_ALLOWED` を返す
  - `endpoint` は `area`（`api`・`pc`・`pub`）で窓口の関数に渡す。窓口のファイルがまだ無い `area` は `NOT_FOUND` を返す
- `PcRelay` をここから書き出す（wrangler の決まり）

窓口がそろったときの形：

```ts
import { handleApi } from "./api";
import { errorResponse } from "./http";
import { handlePc } from "./pc";
import { handlePub } from "./pub";
import { routeRequest } from "./route";

export { PcRelay } from "./hub";

const handlers = { api: handleApi, pc: handlePc, pub: handlePub } as const;

export default {
  fetch(request, env): Response | Promise<Response> {
    const { pathname } = new URL(request.url);
    const route = routeRequest({ pathname, method: request.method });
    if (route.kind === "not_found") {
      return errorResponse("NOT_FOUND");
    }
    if (route.kind === "method_not_allowed") {
      return errorResponse("METHOD_NOT_ALLOWED");
    }
    return handlers[route.area](request, env);
  },
} satisfies ExportedHandler<Env>;
```

---

## 3 窓口（`api.ts`・`pc.ts`・`pub.ts`）

### 3.1 形

- 書き出すのは `handle<窓口>(request: Request, env: Env): Response | Promise<Response>` の1つだけ。`await` のない関数に `async` を付けない（lint で止まる）
- ファイルの中は、使われる関数を先に、書き出す `handle<窓口>` を最後に書く（定義より前に使うと lint で止まる）
- 中で `` `${request.method} ${pathname}` `` を `switch` で分け、経路ごとの関数 `handle<動詞><名詞>`（例：`handlePair`）を呼ぶ。当たらなければ `NOT_FOUND`。表に無い経路（404）と方法の違い（405）は入口の `routeRequest` で先に断るので、ここの既定は窓口の表にある経路の取りこぼしとして `NOT_FOUND` のままでよい
- 住所の中の値（`/pub/maps/{slug}`）は、`switch` の前に `URLPattern` で取り出す
- 経路ごとの関数は、**設計書の「検査順」の順に**検査を書く。順を入れ替えない
- Durable Object は `env.RELAY.getByName(env.PC_ID)` で取り、メソッドを直接呼ぶ（RPC）。`fetch` を使うのは WebSocket の受け渡し（5.3）だけ
- Durable Object の答え（`HubResult`。4.3）が `ok: false` なら `errorResponse(result.code)` を返す

### 3.2 外から来た値の検査

- 本文は `readJson(request, <上限>)` で読む。上限は設計書の「最大サイズ」の値を、ファイルの先頭に `max<名前>Bytes` の定数で書く
- 読んだ値は `schemas/<窓口>.ts` の形で `safeParse` する。失敗したら `invalidInput(parsed.error)` を返す（400 と `{code: "INVALID_INPUT", field}`）
- 住所の中の値・ヘッダーも、使う前に zod の形で確かめる
- 確かめていない値（`unknown`）を Durable Object に渡さない。`as` で型を決めつけない

```ts
// api.ts
import { errorResponse, invalidInput, jsonResponse, readJson } from "./http";
import { pairRequestSchema } from "./schemas/api";

const maxPairBytes = 1024;

async function handlePair(request: Request, env: Env): Promise<Response> {
  const parsed = pairRequestSchema.safeParse(await readJson(request, maxPairBytes));
  if (!parsed.success) {
    return invalidInput(parsed.error);
  }
  const result = await env.RELAY.getByName(env.PC_ID).pair(parsed.data, Date.now());
  if (!result.ok) {
    return errorResponse(result.code);
  }
  return jsonResponse(result.value);
}

export function handleApi(request: Request, env: Env): Response | Promise<Response> {
  const { pathname } = new URL(request.url);
  switch (`${request.method} ${pathname}`) {
    case "POST /api/pair": {
      return handlePair(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
```

---

## 4 Durable Object（`hub.ts`）

### 4.1 形

- クラスは `PcRelay` の1つだけ。名前は `pc_id` の1つ（`env.PC_ID`）から作る（設計書の決まり）
- 窓口から呼ぶメソッドは公開にし、名前は設計書の窓口の英語の動詞にする（`pair`・`registerPush`・`sendOp`）。返す型は `Promise<HubResult<T>>`
- 現在時刻は窓口で `Date.now()` を取り、メソッドの最後の引数 `now: number` で渡す。期限の判定は `now >= expiresAt` を期限切れとする（設計書の「等しいときは期限切れ」）
- ID は `crypto.randomUUID()`、コードと鍵の乱数は `crypto.getRandomValues` で作る。`Math.random` を使わない
- 接続ごとの値（hello を受けたかなど）は `ws.serializeAttachment` に置き、クラスのフィールドに置かない（休止で消えるため）。フィールドに置いてよいのは、答えを待っている操作（`pending`。patterns 3）と、知らせの FCM のアクセストークンと FCM の答えを待っている知らせの id（`Notifier`。patterns 6）だけ。どちらも休止で消えてよい値である

### 4.2 保管（SQLite。`store/<表>.ts`）

- 表を読み書きする関数は、表ごとに `src/store/<表の名前から relay_ を除いて kebab-case にしたもの>.ts` に置く（`relay_pairing_codes` → `store/pairing-codes.ts`）。`hub.ts` が大きくなって 300 行を超えないようにするため
- `store/` の関数は、第1引数に `sql: SqlStorage` を受け、`sql.exec<行の型>(q, ...値)` で読み書きする。KV の保管（`storage.get`・`put`）は使わない
- `store/` の関数を呼ぶのは `hub.ts` だけ。`hub.ts` は `this.ctx.storage.sql` を渡す。例外は `notify.ts` で、`hub.ts` が渡す `transact` の中で `store/notify.ts` を呼ぶ（1.2）
- 関数の名前は `<動詞><表の単数形の PascalCase>`。動詞は `find`（1行を取る）・`list`（何行か取る）・`insert`・`update`・`delete` から選ぶ（`findPairingCode`）
- 行の型は `export type <表の単数形の PascalCase>Row = { 列: string | number | null }` の形で、同じ `store/` のファイルに書く。列の名前は表と同じ snake_case
- SQL は関数の中に `const q = ...` で書く。キーワードは大文字、値は `?` で渡す。テンプレートリテラルで SQL を組み立てない
- 書き込みが2つ以上あるときは、`hub.ts` が `this.ctx.storage.transactionSync(() => { … })` で囲んで `store/` の関数を呼ぶ（`store/` の関数の中でトランザクションを始めない）
- 1行を取るのは `.toArray()` の `[0]` で受け、`undefined` を「無い」として扱う（`.one()` は無いときに例外を投げるので使わない）

```ts
// store/pairing-codes.ts
export type PairingCodeRow = {
  code: string;
  pc_id: string;
  state: string;
  expires_at: number;
  failed_attempts: number;
};

export function findPairingCode(sql: SqlStorage, code: string): PairingCodeRow | undefined {
  const q = `
    SELECT
      code,
      pc_id,
      state,
      expires_at,
      failed_attempts
    FROM relay_pairing_codes
    WHERE code = ?
  `;
  return sql.exec<PairingCodeRow>(q, code).toArray()[0];
}
```

```ts
// hub.ts の中
const row = findPairingCode(this.ctx.storage.sql, input.code);
if (row === undefined) {
  return { ok: false, code: "CODE_INVALID" };
}
```

### 4.3 答えの型

- メソッドは例外を投げず、`HubResult<T>` で返す。RPC を越えると例外の型が消えるため
- `code` は `http.ts` の `ErrorCode` の1つにする

```ts
export type HubResult<T> = { ok: true; value: T } | { ok: false; code: ErrorCode };
```

### 4.4 表を作る（`migrations.ts`）

- 表を作る SQL は `migrations.ts` の `migrations` の並びに、1つに1文で足す。足した文は直さず、新しい文を最後に足す
- 版は表 `meta`（`k = 'schema'`、列 `v` が当て終えた版）に持つ。設計書 data.md の relay_devices の移行手順が前から決めているとおり、Durable Object の起動のたびにコンストラクタの `blockConcurrencyWhile` の中で、足りない版だけを順に1つの `transactionSync` でまとめて当てる（`PRAGMA user_version` と `schema_migrations` は使わない）。作れなければ、例外のまま起動を止める（設計書の「作れなければ要求を断る」）。前のコードに戻して版が並びより新しいときは何もしない
- 表と列の名前・制約は `docs/detailed/app/data.md` の `relay_` の表どおりにする。表には `STRICT` を付ける
- 型の対応は pc と同じ：ID は `TEXT`、日時は `INTEGER`（UTC のミリ秒）、状態は `TEXT` と `CHECK (x IN (…))`
- 版1は relay_pairing_codes、`meta` の列は `k`（`TEXT` の主キー）と `v`（`INTEGER`）にする（人が決めた（2026-12-09、PR #251 の質問で答えた））

```ts
// migrations.ts
export const migrations: readonly string[] = [
  `CREATE TABLE relay_pairing_codes (
    code            TEXT    NOT NULL,
    pc_id           TEXT    NOT NULL,
    state           TEXT    NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'used', 'invalid')),
    expires_at      INTEGER NOT NULL,
    failed_attempts INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (code, pc_id)
  ) STRICT`,
];
```

```ts
// hub.ts（migrate はクラスより前に置く）
function migrate(storage: DurableObjectStorage): void {
  storage.transactionSync(() => {
    storage.sql.exec("CREATE TABLE IF NOT EXISTS meta (k TEXT NOT NULL PRIMARY KEY, v INTEGER NOT NULL) STRICT");
    const [row] = storage.sql.exec<{ v: number }>("SELECT v FROM meta WHERE k = 'schema'").toArray();
    const current = row?.v ?? 0;
    if (current >= migrations.length) {
      return;
    }
    for (const statement of migrations.slice(current)) {
      storage.sql.exec(statement);
    }
    storage.sql.exec(
      "INSERT INTO meta (k, v) VALUES ('schema', ?) ON CONFLICT (k) DO UPDATE SET v = excluded.v",
      migrations.length,
    );
  });
}

export class PcRelay extends DurableObject<Env> {
  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    void ctx.blockConcurrencyWhile(() => {
      migrate(ctx.storage);
      return Promise.resolve();
    });
  }
}
```

---

## 5 PC との常時の接続（WebSocket）

### 5.1 受け渡し

- `pc.ts` の `GET /pc/connect` が、**WebSocket にする前に** PC の鍵を確かめる（`authorizePc`。7 章）。合わなければ 401 と `UNAUTHORIZED`
- 鍵が合ったら、確かめた鍵のハッシュ（`env.PC_KEY_SHA256`）を内部の見出し `verifiedKeyHashHeader`（`X-Relay-Verified-Key-Hash`）に `set` で上書きした要求を作り、`env.RELAY.getByName(env.PC_ID).fetch(new Request(request, { headers }))` で Durable Object に渡す。Durable Object はこの値を添え書きに残し、鍵を作り直した後に alarm で古い鍵の接続を閉じる。見出しが落ちると、正しい鍵の接続も鍵の無い接続として閉じられる
- Durable Object の `fetch` は `new WebSocketPair()` を作り、`this.ctx.acceptWebSocket(server)`（休止できる受け方）で受け、`new Response(null, { status: 101, webSocket: client })` を返す。`server.accept()` は使わない

### 5.2 1通

- 1通は `type` の付いた JSON。名前は設計書どおり snake_case
- 受けた1通は `webSocketMessage(ws, message)` で受け、`schemas/pc.ts` の `pcMessageSchema`（`type` で分ける `z.discriminatedUnion`）で `safeParse` する
- 形が合わない1通と未知の `type` は、設計書の「要求の欠落と未知項目」に従う（記録して無視する、または閉じる）
- `hello` の前に来たほかの1通では接続を閉じる。`hello` を受けたかは `ws.serializeAttachment` に置く
- 例外：空白のない `{"type":"ping"}` だけは、`hello` の前でも自動の応答（5.3）が `pong` を返し、接続を閉じない。自動の応答は Durable Object を起こさずに答えるので、`hello` を受けたかを見られないため（人が決めた（2026-12-09、PR #244 の質問で答えた））
- 新しい接続の `hello` が通ったら、前の接続を `1012` で閉じる（設計書の決まり）。閉じる理由の番号は名前の付いた定数にする
- 1通の大きさの上限（設計書は 1MiB）は定数にし、超えたら設計書の扱いに従う

### 5.3 ping と pong

- `ping` は Durable Object を起こさずに答える。コンストラクタで `this.ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair('{"type":"ping"}', '{"type":"pong"}'))` を設定する
- この仕組みは文字列がぴったり同じときだけ答えるので、PC は `{"type":"ping"}` を空白なしで送る（pc の `adapter/relay` と合わせる）

---

## 6 形（`schemas/<窓口>.ts`）

- zod（4.6.7）で書く。`import { z } from "zod";`
- 名前は `<名前>Schema`（例：`pairRequestSchema`）、型は `export type PairRequest = z.infer<typeof pairRequestSchema>;`
- 項目の名前は、設計書の1通どおり snake_case にする（変換しない）
- 設計書の「要求の欠落と未知項目」が「断る」なら `z.strictObject`、それ以外は `z.object`
- 制約（6けたの数字・UUID・文字数の上限）は、設計書の値で書く。上限は名前の付いた定数にする
- 答えの形は書かない（取り次ぎ役が作る値なので、型で足りる）。答えの型は `hub.ts` のメソッドの戻り値の型にする

```ts
// schemas/api.ts
import { z } from "zod";

// 設計書の検査順は「JSON の形」→「コードが6けたの数字か」なので、6けたは窓口で形の後に見る（#75 で設計書に合わせた）
export const pairingCodePattern = /^[0-9]{6}$/u;
// 名前は前後の空白を除いてから数え、除いた名前を保存する（人が決めた（2026-12-09、PR #254 の質問で答えた））。
// 除く空白は PC の strings.TrimSpace と同じ Go の unicode.IsSpace の文字にする（JS の trim は U+0085 と U+FEFF で違う）
const maxDeviceNameLength = 40;
const edgeSpaces = /^[\p{Z}\t\n\v\f\r\u0085]+|[\p{Z}\t\n\v\f\r\u0085]+$/gu;

export const pairRequestSchema = z.strictObject({
  code: z.string(),
  device_name: z
    .string()
    .overwrite((value) => value.replaceAll(edgeSpaces, ""))
    .min(1)
    .refine((value) => Array.from(value).length <= maxDeviceNameLength),
});

export type PairRequest = z.infer<typeof pairRequestSchema>;
```

---

## 7 鍵（`auth.ts`）

- PC の鍵は、`Authorization: Bearer <鍵>` の鍵の SHA-256（16進の小文字）を、秘密の値 `PC_KEY_SHA256` と `crypto.subtle.timingSafeEqual` で比べる（設計書の「定数時間で比べる」）。`===` で比べない
- スマホの鍵も同じく、SHA-256 にしてから表の値と比べる。鍵そのものを保管しない
- 書き出す関数は `authorizePc(request, env): Promise<boolean>` と `deviceKeyHash(request): Promise<string | undefined>`（鍵がなければ `undefined`）の2つにする

```ts
const encoder = new TextEncoder();
const hexRadix = 16;
const hexDigitsPerByte = 2;

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", encoder.encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(hexRadix).padStart(hexDigitsPerByte, "0")).join("");
}

function bearerToken(request: Request): string | undefined {
  const header = request.headers.get("Authorization");
  if (header === null || !header.startsWith("Bearer ")) {
    return undefined;
  }
  return header.slice("Bearer ".length);
}

export async function authorizePc(request: Request, env: Env): Promise<boolean> {
  const token = bearerToken(request);
  if (token === undefined) {
    return false;
  }
  const actual = encoder.encode(await sha256Hex(token));
  const expected = encoder.encode(env.PC_KEY_SHA256);
  return actual.byteLength === expected.byteLength && crypto.subtle.timingSafeEqual(actual, expected);
}
```

---

## 8 答えとエラー（`http.ts`）

- 答えは JSON だけ。`jsonResponse(body)` と `errorResponse(code, extra?)` と `invalidInput(error)` の3つで作り、窓口で `new Response` を書かない（WebSocket の 101 を除く）
- エラーの答えは `{"code": "<コード>"}` に、設計書が決めた項目（`field`・`detail`）だけを足す
- コードは大文字のスネークケース。`ErrorCode` の型と、コードから HTTP の状態値への表 `statusByCode` を `http.ts` に1つだけ置く。表の値は設計書の「エラーと終了値」と同じにする
- 本文の読み取り `readJson(request, maxBytes)` は、上限を超えたときと JSON でないときに `undefined` を返す（その後の `safeParse` で `INVALID_INPUT` になる）

```ts
// http.ts
import type { z } from "zod";

const statusByCode = {
  INVALID_INPUT: 400,
  UNAUTHORIZED: 401,
  NOT_FOUND: 404,
  CODE_INVALID: 409,
  DEVICE_LIMIT: 409,
  PC_OFFLINE: 503,
  RESULT_UNKNOWN: 504,
} as const;

export type ErrorCode = keyof typeof statusByCode;

const jsonHeaders = { "Content-Type": "application/json; charset=utf-8" };

export function jsonResponse(body: unknown): Response {
  return new Response(JSON.stringify(body), { headers: jsonHeaders });
}

export function errorResponse(code: ErrorCode, extra: Record<string, string> = {}): Response {
  return new Response(JSON.stringify({ code, ...extra }), { status: statusByCode[code], headers: jsonHeaders });
}

export function invalidInput(error: z.ZodError): Response {
  const field = error.issues[0]?.path.map(String).join(".") ?? "";
  return errorResponse("INVALID_INPUT", { field });
}

export async function readJson(request: Request, maxBytes: number): Promise<unknown> {
  const body = await request.arrayBuffer();
  if (body.byteLength > maxBytes) {
    return undefined;
  }
  try {
    return JSON.parse(new TextDecoder().decode(body));
  } catch {
    return undefined;
  }
}
```

---

## 9 ログ（`log.ts`）

- ログは `logEvent({ type, id, code })` の1つだけで出す。残すのは1通の `type`・`id`・`code` だけで、鍵・トークン・本文・合言葉を残さない（設計書の決まり）
- `console` を使うのはこのファイルだけ。lint の `eslint/no-console` は、この1か所だけ理由を書いて外す

```ts
type LogEntry = { type: string; id?: string; code?: string };

export function logEvent(entry: LogEntry): void {
  // oxlint-disable-next-line eslint/no-console -- Workers のログは console でしか出せない。ここだけで出す
  console.log(JSON.stringify(entry));
}
```

---

## 10 設定（`wrangler.jsonc`）と秘密の値

- 秘密の値は `env` から読み、コードと `wrangler.jsonc` の `vars` に書かない
- 秘密の値の名前は設計書の `relay_secrets` の3つ（`PC_ID`・`PC_KEY_SHA256`・`FCM_SERVICE_ACCOUNT`）。`wrangler.jsonc` の `"secrets": { "required": [...] }` に、Worker が使う名前を入れる。今は `PC_ID` と `PC_KEY_SHA256` の2つ（#73）。直したら `pnpm --filter @learning-tree/relay types` で `Env` の型を作り直す
- `required` にある値は、初めての配備で `--secrets-file` に無いと wrangler が配備を止める（2回目からは Worker にあるものを引き継ぐ）。配備の命令（pc の `relaycredential.Credential.Secrets()`）は `PC_ID` と `PC_KEY_SHA256` だけを送るので、`FCM_SERVICE_ACCOUNT` は `required` に入れない（人が決めた（2026-12-09、PR #244 の質問で答えた））
- `FCM_SERVICE_ACCOUNT` は「無いことがある」値（設計書）。知らせを送る issue で、先に配備の命令が空の文字列を送るようにしてから `required` に足す。コードは空の文字列を「無い」として扱う（人が決めた（2026-12-09、PR #244 の質問で答えた））
  - #83 の取り次ぎ役の作業では `required` に足していない（配備の命令を直してから足す）。生成した `Env` の型に無いので、`fcm.ts` は `env` を `unknown` として zod で `FCM_SERVICE_ACCOUNT?: string` を読む。無い・空の文字列・形の違う値は「鍵が無い」として status 0 の failed にする。テストは bindings に足さず、`test/notify-fixture.ts` の `useServiceAccount` で Durable Object の `env` を差し替える
  - 空の文字列を送るのは、Worker に `FCM_SERVICE_ACCOUNT` が無いときだけにする。Worker にあるときは送らず、Worker にあるものを引き継ぐ。どの配備でも送ると、`--rekey` を含むすべての配備が Worker にある FCM の鍵を空の文字列で上書きする（PR #256 の見直しの指摘で分かり、#81 で直した。設計書の表 `relay_wrangler_config` の `secrets`）。今の配備の命令は送らない（pc の `TestRelayCredentialUsecase_Deploy_KeepsFCMSecret`）
  - 配備の命令には、秘密の値を送らない回（`--secrets-file` を付けない回）がある。relay と同じ住所で relay_next が無く、`--rekey` でないときである（pc の `relaycredential.Plan`）。Worker に値が無ければ、その回でも `FCM_SERVICE_ACCOUNT` を送るようにしてから `required` に足す。そうしないと、もうある Worker には値が無いので、wrangler が `inherit` で引き継ごうとして配備が止まる（PR #244 の2回目の見直しの指摘で直した）
- `required` を変えたら、pc の `adapter/wrangler` の `config()` の `secrets` も合わせる（`TestConfig_MatchesRelay` が突き合わせる）
- 手元で動かすときの秘密の値は `relay/.dev.vars` に置く。初めて作るときに `.gitignore` に `.dev.vars` を足す
- 住所（`routes`）は `wrangler.jsonc` に書かない。配備のときに入れる（`relay/AGENTS.md`）
- `wrangler.jsonc` を直したら、必ず型を作り直す。`worker-configuration.d.ts` は手で直さない
- Durable Object のクラスを足す・名前を変えるときは、`migrations` に新しい `tag` を足す。入れた `tag` は直さない

---

## 11 テスト

### 11.1 何をテストするか

- 窓口ごとに `test/<窓口>.test.ts` を1つ作り、`exports.default.fetch` で Worker の外から呼ぶ（取り次ぎ役の外から見える動きを確かめる）
- ケースは、正常・設計書の「エラーと終了値」のコードごと・上限ちょうどと上限 + 1・「検査順」が入れ替わっていないこと（2つ同時に違うときに、先の検査のコードが返る）を網羅する
- テストの名前は日本語。表で書けるものは `it.each` の表にする

```ts
// test/api.test.ts
import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

describe("POST /api/pair", () => {
  it.each([
    {
      name: "コードが6けたでない",
      body: { code: "12345", device_name: "スマホ" },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "code" },
    },
    {
      name: "コードが無い",
      body: { code: "000000", device_name: "スマホ" },
      wantStatus: 409,
      wantBody: { code: "CODE_INVALID" },
    },
  ])("$name", async ({ body, wantStatus, wantBody }) => {
    const response = await exports.default.fetch("https://relay.test/api/pair", {
      method: "POST",
      body: JSON.stringify(body),
    });
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(wantBody);
  });
});
```

### 11.2 初めてテストを書くときの用意

次をそのとおりに行う。2・5 は lint の設定を変えるので、行う前にユーザーに示して承認を得る。

1. 部品を入れる：`pnpm --filter @learning-tree/relay add --save-exact --save-dev vitest@5.1.0 @cloudflare/vitest-plugin@1.6.0`
2. `.oxlintrc.json` の `overrides` の、`no-default-export` を外す組の `files` に `relay/vitest.config.ts` を足す
3. `relay/vitest.config.ts` を作る

   ```ts
   import { cloudflareTest } from "@cloudflare/vitest-plugin";
   import { defineConfig } from "vitest/config";

   export default defineConfig({
     plugins: [
       cloudflareTest({
         wrangler: { configPath: "./wrangler.jsonc" },
         miniflare: { bindings: { PC_ID: "<テスト用の UUID>", PC_KEY_SHA256: "<テスト用の鍵の SHA-256>" } },
       }),
     ],
   });
   ```

   `bindings` には、10 章の `required` にある秘密の値を入れる。`FCM_SERVICE_ACCOUNT` は `required` に足すときに `FCM_SERVICE_ACCOUNT: ""` を足す

4. `relay/test/tsconfig.json` を作る

   ```json
   {
     "extends": "../tsconfig.json",
     "compilerOptions": { "types": ["@cloudflare/vitest-plugin/types"] },
     "include": ["./**/*.ts", "../worker-configuration.d.ts"]
   }
   ```

5. `.oxlintrc.json` の `overrides` に、`relay/test/**` で `eslint/no-magic-numbers` を off にする1組を足す（理由のコメント：期待する状態値と上限の値を、表にそのまま書くため）
6. `relay/package.json` の `scripts` に `"test": "vitest run"` を足し、`typecheck` を `"tsc && tsc -p test"` にする

---

## 12 部品と lint

- 使ってよい npm の部品は wrangler・zod・vitest・@cloudflare/vitest-plugin だけ。足すときはユーザーの承認を得て、`pnpm add --save-exact` で公開から7日以上たった版を入れる
- zod は初めて使うときに `pnpm --filter @learning-tree/relay add --save-exact zod@4.6.7` で入れる
- `.oxlintrc.json` を変えて lint を黙らせない。変えてよいのは 11.2 の手順だけ
- `oxlint-disable` は、ルールの名前と理由を書いたときだけ使う（9 章の1か所と、決まった場面だけ）

---

## 13 配備の命令

配備の命令（初めての配備と鍵の作り直し）は、運用の設計書 `docs/detailed/ops/` と本体の設計書の「取り次ぎ役と画面を配備する（配備の命令）」が正である。設計書どおり PC アプリの実行ファイルの命令（`learning-tree deploy`）とし、pc-implement の手順で `pc/deploy.go`・`pc/internal/adapter/wrangler` に作る。`relay/` には置かない（人が決めた（2026-12-09、#69 の質問で答えた））。PC のアプリは `relay/` を `task build:deploy` で `wrangler deploy --dry-run --outdir` でまとめたものを同梱する。`wrangler.jsonc` の値を変えたら `pc/internal/adapter/wrangler/deploy.go` の雛形も同じに直す。

---

## 14 完了前チェックリスト

1. `task check` と `pnpm --filter @learning-tree/relay test` が通る
2. 窓口を足したら、`route.ts` の窓口の表・窓口の `switch`・`schemas/<窓口>.ts`・`test/<窓口>.test.ts` の4か所に足した
3. 検査は、設計書の「検査順」と同じ順に書いた
4. エラーのコードを足したら、`http.ts` の `statusByCode` に設計書と同じ状態値で足した
5. 表を変えたら、`migrations.ts` の最後に新しい文を足し、`store/<表>.ts` の行の型を合わせた（入れた文は直していない）
6. `wrangler.jsonc` を直したら、`pnpm --filter @learning-tree/relay types` で型を作り直した
7. ログに鍵・トークン・本文・合言葉を残していない
8. 1通の名前は設計書どおり snake_case で、PC・スマホ・公開ページの側と同じ名前になっている
