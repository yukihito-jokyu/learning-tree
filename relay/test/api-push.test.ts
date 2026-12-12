import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";

import { fcmTokenPattern, pushRequestSchema } from "../src/schemas/api";

// 知らせの受け取りを登録する（設計書「知らせの受け取りを登録する」。PUT /api/push）。検査順は見出し LT-Protocol の版、鍵、
// JSON の形（4KiB 以下・未知のキーは拒否）、トークンの形。paired のスマホの届け先と知らせの有効・無効を保存して saved を返す
const pairedKey = "paired-device-key";
const revokedKey = "revoked-device-key";
const pairedId = "11111111-aaaa-4bbb-8ccc-dddddddddddd";
const revokedId = "22222222-aaaa-4bbb-8ccc-dddddddddddd";
// 本文の上限（設計書の最大サイズ 4KiB）
const maxPushBytes = 4096;
// 前から入っている届け先。失敗の答えでは、この値のまま変わらないことを確かめる
const beforeJson = JSON.stringify({ fcm_token: "before-token_0123456789" });
const token = "fcm:Token-0123456789_abc.def";

type PushRow = { push_subscription_json: string | null; notify_done: number; notify_failed: number };

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

function pushRow(deviceId: string): Promise<PushRow | undefined> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    const q = "SELECT push_subscription_json, notify_done, notify_failed FROM relay_devices WHERE device_id = ?";
    return state.storage.sql.exec<PushRow>(q, deviceId).toArray()[0];
  });
}

// key が null なら Authorization を付けない
function put(body: unknown, key: string | null = pairedKey, protocol = "1"): Promise<Response> {
  const headers: Record<string, string> = { "LT-Protocol": protocol };
  if (key !== null) {
    headers.Authorization = `Bearer ${key}`;
  }
  const text = typeof body === "string" ? body : JSON.stringify(body);
  return exports.default.fetch("https://relay.test/api/push", { method: "PUT", headers, body: text });
}

// 正しい本文の後ろに空白を足して、本文を bytes バイトちょうどにする（未知のキーは拒否されるので空白で埋める）
function bodyOfBytes(bytes: number): string {
  const text = JSON.stringify({ fcm_token: token, notify_done: true, notify_failed: false });
  return text + " ".repeat(bytes - new TextEncoder().encode(text).byteLength);
}

beforeEach(async () => {
  const paired = await sha256Hex(pairedKey);
  const revoked = await sha256Hex(revokedKey);
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    const { sql } = state.storage;
    sql.exec("DELETE FROM relay_devices");
    const insert = `INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, push_subscription_json,
      notify_done, notify_failed, paired_at) VALUES (?, ?, ?, ?, ?, ?, 1, 1, ?)`;
    sql.exec(insert, pairedId, env.PC_ID, paired, "スマホ", "paired", beforeJson, 1);
    sql.exec(insert, revokedId, env.PC_ID, revoked, "スマホ", "revoked", null, 2);
  });
});

describe("PUT /api/push の保存", () => {
  it.each([
    {
      name: "トークンと、終わったときだけ知らせる",
      body: { fcm_token: token, notify_done: true, notify_failed: false },
      want: { push_subscription_json: JSON.stringify({ fcm_token: token }), notify_done: 1, notify_failed: 0 },
    },
    {
      name: "トークンと、失敗したときだけ知らせる",
      body: { fcm_token: token, notify_done: false, notify_failed: true },
      want: { push_subscription_json: JSON.stringify({ fcm_token: token }), notify_done: 0, notify_failed: 1 },
    },
    {
      name: "トークンが null なら届け先を消す",
      body: { fcm_token: null, notify_done: true, notify_failed: true },
      want: { push_subscription_json: null, notify_done: 1, notify_failed: 1 },
    },
    {
      name: "トークンが20文字",
      body: { fcm_token: "a".repeat(20), notify_done: true, notify_failed: true },
      want: { push_subscription_json: JSON.stringify({ fcm_token: "a".repeat(20) }), notify_done: 1, notify_failed: 1 },
    },
    {
      name: "見出しの無い要求（版0）",
      body: { fcm_token: token, notify_done: false, notify_failed: false },
      want: { push_subscription_json: JSON.stringify({ fcm_token: token }), notify_done: 0, notify_failed: 0 },
      protocol: undefined,
    },
  ])("$name は saved", async ({ body, want, ...rest }) => {
    const headers: Record<string, string> = { Authorization: `Bearer ${pairedKey}` };
    if ("protocol" in rest && rest.protocol !== undefined) {
      headers["LT-Protocol"] = rest.protocol;
    }
    const response = await exports.default.fetch("https://relay.test/api/push", {
      method: "PUT",
      headers,
      body: JSON.stringify(body),
    });
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({});
    expect(await pushRow(pairedId)).toStrictEqual(want);
  });

  it("同じ内容の再送は同じ結果になる", async () => {
    const body = { fcm_token: token, notify_done: true, notify_failed: false };
    const first = await put(body);
    const firstRow = await pushRow(pairedId);
    const second = await put(body);
    expect([first.status, second.status]).toStrictEqual([200, 200]);
    expect([await first.json(), await second.json()]).toStrictEqual([{}, {}]);
    expect(await pushRow(pairedId)).toStrictEqual(firstRow);
  });

  it("本文が4KiBちょうどなら saved", async () => {
    const response = await put(bodyOfBytes(maxPushBytes));
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({});
  });
});

describe("PUT /api/push の断り（記録を変えない）", () => {
  const valid = { fcm_token: token, notify_done: false, notify_failed: false };
  it.each([
    {
      name: "受けない版",
      body: valid,
      key: pairedKey,
      protocol: "2",
      wantStatus: 426,
      wantBody: { code: "APP_UPDATE_REQUIRED" },
    },
    { name: "鍵が無い", body: valid, key: null, wantStatus: 401, wantBody: { code: "UNAUTHORIZED" } },
    { name: "違う鍵", body: valid, key: "other-key", wantStatus: 401, wantBody: { code: "UNAUTHORIZED" } },
    { name: "外したスマホの鍵", body: valid, key: revokedKey, wantStatus: 401, wantBody: { code: "UNAUTHORIZED" } },
    { name: "JSON でない", body: "{", wantStatus: 400, wantBody: { code: "INVALID_INPUT", field: "" } },
    {
      name: "未知のキーがある",
      body: { ...valid, extra: 1 },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "" },
    },
    {
      name: "fcm_token が無い",
      body: { notify_done: true, notify_failed: true },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "fcm_token" },
    },
    {
      name: "fcm_token が数",
      body: { ...valid, fcm_token: 1 },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "fcm_token" },
    },
    {
      name: "notify_done が無い",
      body: { fcm_token: token, notify_failed: true },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "notify_done" },
    },
    {
      name: "notify_failed が文字列",
      body: { ...valid, notify_failed: "true" },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "notify_failed" },
    },
    {
      name: "トークンが19文字",
      body: { ...valid, fcm_token: "a".repeat(19) },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "fcm_token" },
    },
    {
      name: "トークンに使えない文字がある",
      body: { ...valid, fcm_token: `${"a".repeat(20)}/` },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "fcm_token" },
    },
    {
      name: "トークンが空",
      body: { ...valid, fcm_token: "" },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "fcm_token" },
    },
    {
      name: "本文が4KiB + 1バイト",
      body: bodyOfBytes(maxPushBytes + 1),
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "" },
    },
    // 検査順：先の検査のコードが返る
    {
      name: "受けない版で鍵が無い",
      body: valid,
      key: null,
      protocol: "2",
      wantStatus: 426,
      wantBody: { code: "APP_UPDATE_REQUIRED" },
    },
    {
      name: "外したスマホの鍵で形が違う",
      body: { extra: 1 },
      key: revokedKey,
      wantStatus: 401,
      wantBody: { code: "UNAUTHORIZED" },
    },
    {
      name: "形が違い、トークンも違う",
      body: { fcm_token: "short", notify_done: true },
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "notify_failed" },
    },
  ])("$name は $wantStatus", async ({ body, wantStatus, wantBody, ...rest }) => {
    const key = "key" in rest ? rest.key : pairedKey;
    const protocol = "protocol" in rest && rest.protocol !== undefined ? rest.protocol : "1";
    const response = await put(body, key, protocol);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(wantBody);
    expect(await pushRow(pairedId)).toStrictEqual({
      push_subscription_json: beforeJson,
      notify_done: 1,
      notify_failed: 1,
    });
    expect(await pushRow(revokedId)).toStrictEqual({ push_subscription_json: null, notify_done: 1, notify_failed: 1 });
  });

  // 窓口が鍵を確かめた後、保存の前に外されたとき。Durable Object は paired の行だけを書き換え、無ければ UNAUTHORIZED を返す
  it("外したスマホへの保存は UNAUTHORIZED で、行を変えない", async () => {
    const result = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance) =>
      instance.registerPush(revokedId, { fcm_token: token, notify_done: false, notify_failed: false }),
    );
    expect(result).toStrictEqual({ ok: false, code: "UNAUTHORIZED" });
    expect(await pushRow(revokedId)).toStrictEqual({ push_subscription_json: null, notify_done: 1, notify_failed: 1 });
  });
});

// 4096文字のトークンは 4KiB の本文に収まらないので、上限の境界は形の検査の単位で確かめる
describe("fcm_token の形", () => {
  it.each([
    { name: "4096文字", value: "a".repeat(4096), want: true },
    { name: "4097文字", value: "a".repeat(4097), want: false },
    { name: "20文字", value: "a".repeat(20), want: true },
    { name: "19文字", value: "a".repeat(19), want: false },
    { name: "英数字と :・.・-・_", value: "AZaz09:.-_AZaz09:.-_", want: true },
    { name: "空白がある", value: `${"a".repeat(20)} `, want: false },
    { name: "改行で終わる", value: `${"a".repeat(20)}\n`, want: false },
  ])("$name は $want", ({ value, want }) => {
    expect(fcmTokenPattern.test(value)).toBe(want);
  });

  it("null を受け、ほかの型は受けない", () => {
    expect(pushRequestSchema.safeParse({ fcm_token: null, notify_done: true, notify_failed: true }).success).toBe(true);
    expect(pushRequestSchema.safeParse({ fcm_token: undefined, notify_done: true, notify_failed: true }).success).toBe(
      false,
    );
  });
});
