import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";
import { z } from "zod";

import type { PcRelay } from "../src/hub";

const pairUrl = "https://relay.test/api/pair";
// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
// hub.ts のつなぎ込みのコードの期限（10分）
const pairingCodeLifetimeMs = 600_000;
const code = "123456";
const otherCode = "654321";
const uuidV4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

type CodeRow = { state: string; failed_attempts: number };
type DeviceRow = { device_id: string; token_hash: string; name: string; state: string; paired_at: number };

function hub(): DurableObjectStub<PcRelay> {
  return env.RELAY.getByName(env.PC_ID);
}

function exec<T>(fn: (sql: SqlStorage) => T): Promise<T> {
  return runInDurableObject(hub(), (_instance, state) => fn(state.storage.sql));
}

const insertCodeSql = "INSERT INTO relay_pairing_codes (code, pc_id, state, expires_at) VALUES (?, ?, ?, ?)";
const insertDeviceSql =
  "INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, paired_at) VALUES (?, ?, ?, ?, ?, ?)";

function insertCode(value: string, state = "active", expiresAt = Date.now() + pairingCodeLifetimeMs): Promise<void> {
  return exec((sql) => void sql.exec(insertCodeSql, value, env.PC_ID, state, expiresAt));
}

// 鍵のハッシュは重ならなければよいので device_id と同じ UUID で代える。paired_at はつないだ順の並びになるよう番号にする
function insertDevices(count: number, state = "paired", firstPairedAt = 0): Promise<void> {
  return exec((sql) => {
    for (let index = 0; index < count; index += 1) {
      const id = crypto.randomUUID();
      sql.exec(insertDeviceSql, id, env.PC_ID, id, `スマホ${String(index)}`, state, firstPairedAt + index);
    }
  });
}

function codeRow(value: string): Promise<CodeRow | undefined> {
  return exec(
    (sql) =>
      sql.exec<CodeRow>("SELECT state, failed_attempts FROM relay_pairing_codes WHERE code = ?", value).toArray()[0],
  );
}

function deviceRows(): Promise<DeviceRow[]> {
  return exec((sql) =>
    sql.exec<DeviceRow>("SELECT device_id, token_hash, name, state, paired_at FROM relay_devices").toArray(),
  );
}

function post(body: unknown): Promise<Response> {
  return exports.default.fetch(pairUrl, {
    method: "POST",
    body: typeof body === "string" ? body : JSON.stringify(body),
  });
}

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

// hello を受けた PC の接続を開き、hello_ok の後に受ける1通を順に読めるようにする（test/pc.test.ts の connect と同じ受け方）
async function helloed(): Promise<{ ws: WebSocket; helloOk: unknown; next: () => Promise<unknown> }> {
  const response = await exports.default.fetch("https://relay.test/pc/connect", {
    headers: { Authorization: `Bearer ${pcKey}`, Upgrade: "websocket" },
  });
  const ws = response.webSocket;
  if (ws === null) {
    throw new Error("no websocket");
  }
  const queue: string[] = [];
  const waiters: Array<(message: string) => void> = [];
  ws.addEventListener("message", (event) => {
    const message = typeof event.data === "string" ? event.data : "";
    const waiter = waiters.shift();
    if (waiter === undefined) {
      queue.push(message);
    } else {
      waiter(message);
    }
  });
  const next = async (): Promise<unknown> => {
    const message =
      queue.shift() ??
      (await new Promise<string>((resolve) => {
        waiters.push(resolve);
      }));
    return JSON.parse(message);
  };
  ws.accept();
  ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
  return { ws, helloOk: await next(), next };
}

// 未知のキーは拒否されるので、正しい本文の後ろに空白を足して、本文を bytes バイトちょうどにする
function padded(bytes: number): string {
  const base = JSON.stringify({ code, device_name: "スマホ" });
  const body = `${base}${" ".repeat(bytes - new TextEncoder().encode(base).byteLength)}`;
  expect(new TextEncoder().encode(body).byteLength).toBe(bytes);
  return body;
}

const pairedSchema = z.strictObject({ device_id: z.string(), device_token: z.string() });

beforeEach(async () => {
  await exec((sql) => {
    sql.exec("DELETE FROM relay_devices");
    sql.exec("DELETE FROM relay_pairing_codes");
  });
});

// 設計書「コードでスマホをつなぐ」の検査順の1つ目と2つ目。不合格では記録を変えない
describe("POST /api/pair の入力の検査", () => {
  it.each([
    { name: "JSON でない", body: "{", field: "" },
    { name: "code が無い", body: { device_name: "スマホ" }, field: "code" },
    { name: "code が文字列でない", body: { code: 123_456, device_name: "スマホ" }, field: "code" },
    { name: "device_name が無い", body: { code }, field: "device_name" },
    { name: "未知のキーがある", body: { code, device_name: "スマホ", extra: 1 }, field: "" },
    { name: "device_name が0文字", body: { code, device_name: "" }, field: "device_name" },
    { name: "device_name が41文字", body: { code, device_name: "あ".repeat(41) }, field: "device_name" },
    { name: "code が5けた", body: { code: "12345", device_name: "スマホ" }, field: "code" },
    { name: "code が7けた", body: { code: "1234567", device_name: "スマホ" }, field: "code" },
    { name: "code が英字を含む", body: { code: "12345a", device_name: "スマホ" }, field: "code" },
    { name: "code が全角の数字", body: { code: "１２３４５６", device_name: "スマホ" }, field: "code" },
    {
      name: "形と code が両方違うときは、先の検査の形で断る",
      body: { code: "12345", device_name: "" },
      field: "device_name",
    },
    {
      name: "本文が1025バイト",
      body: padded(1025),
      field: "",
    },
  ])("$name ときは 400 の INVALID_INPUT を返し、記録を変えない", async ({ body, field }) => {
    await insertCode(code);
    const response = await post(body);
    expect(response.status).toBe(400);
    expect(response.headers.get("Cache-Control")).toBe("no-store");
    expect(await response.json()).toStrictEqual({ code: "INVALID_INPUT", field });
    expect(await codeRow(code)).toStrictEqual({ state: "active", failed_attempts: 0 });
    expect(await deviceRows()).toStrictEqual([]);
  });

  it.each([
    { name: "device_name が40文字ちょうど", body: JSON.stringify({ code, device_name: "あ".repeat(40) }) },
    // 絵文字は UTF-16 では2つ分だが、1文字と数える
    { name: "device_name が絵文字40文字", body: JSON.stringify({ code, device_name: "📱".repeat(40) }) },
    {
      name: "本文が1024バイトちょうど",
      body: padded(1024),
    },
  ])("$name ときはつなぐ", async ({ body }) => {
    await insertCode(code);
    const response = await post(body);
    expect(response.status).toBe(200);
  });
});

describe("POST /api/pair でつなぐ", () => {
  it("正しいコードでは、UUID 版4と43文字の base64url の鍵を返し、コードを使用済みにしてスマホの行を加える", async () => {
    await insertCode(code);
    const before = Date.now();
    const response = await post({ code, device_name: "Android（アプリ）" });
    const after = Date.now();
    expect(response.status).toBe(200);
    expect(response.headers.get("Content-Security-Policy")).not.toBeNull();
    const answer = pairedSchema.parse(await response.json());
    expect(answer.device_id).toMatch(uuidV4);
    expect(answer.device_token).toMatch(/^[A-Za-z0-9_-]{43}$/u);
    expect(await codeRow(code)).toStrictEqual({ state: "used", failed_attempts: 0 });
    const [device] = await deviceRows();
    expect(device).toMatchObject({
      device_id: answer.device_id,
      token_hash: await sha256Hex(answer.device_token),
      name: "Android（アプリ）",
      state: "paired",
    });
    expect(device?.paired_at).toBeGreaterThanOrEqual(before);
    expect(device?.paired_at).toBeLessThanOrEqual(after);
  });

  it("使用済みのコードの再送は 409 の CODE_INVALID になり、行は増えない", async () => {
    await insertCode(code);
    expect((await post({ code, device_name: "スマホ" })).status).toBe(200);
    const response = await post({ code, device_name: "スマホ" });
    expect(response.status).toBe(409);
    expect(await response.json()).toStrictEqual({ code: "CODE_INVALID" });
    expect(await deviceRows()).toHaveLength(1);
  });

  it.each([
    { name: "無い", state: undefined },
    { name: "使用済みの", state: "used" },
    { name: "無効の", state: "invalid" },
  ])("$name コードは 409 の CODE_INVALID になり、この PC の有効なコードの間違いを1増やす", async ({ state }) => {
    await insertCode(otherCode);
    if (state !== undefined) {
      await insertCode(code, state);
    }
    const response = await post({ code, device_name: "スマホ" });
    expect(response.status).toBe(409);
    expect(await response.json()).toStrictEqual({ code: "CODE_INVALID" });
    expect(await codeRow(otherCode)).toStrictEqual({ state: "active", failed_attempts: 1 });
    expect(await deviceRows()).toStrictEqual([]);
  });

  // 確認条件「期限がEのコードがある」。時刻を決めるため、Durable Object のメソッドを直接呼ぶ
  it.each([
    { name: "E-1 はつなげる", offset: -1, want: { ok: true }, wantRow: { state: "used", failed_attempts: 0 } },
    {
      name: "E は CODE_INVALID で、コードを無効にし、間違いには数えない",
      offset: 0,
      want: { ok: false, code: "CODE_INVALID" },
      wantRow: { state: "invalid", failed_attempts: 0 },
    },
    {
      name: "E+1 は CODE_INVALID で、コードを無効にし、間違いには数えない",
      offset: 1,
      want: { ok: false, code: "CODE_INVALID" },
      wantRow: { state: "invalid", failed_attempts: 0 },
    },
  ])("期限が E のコードを、今が $name", async ({ offset, want, wantRow }) => {
    const expiresAt = Date.now() + pairingCodeLifetimeMs;
    await insertCode(code, "active", expiresAt);
    const result = await runInDurableObject(hub(), (instance) =>
      instance.pair({ code, name: "スマホ", tokenHash: "hash" }, expiresAt + offset),
    );
    expect(result).toMatchObject(want);
    expect(await codeRow(code)).toStrictEqual(wantRow);
  });

  it("同じコードを2台から同時に送ると、1台だけがつながる", async () => {
    await insertCode(code);
    const responses = await Promise.all([
      post({ code, device_name: "スマホ1" }),
      post({ code, device_name: "スマホ2" }),
    ]);
    const statuses = responses.map((response) => response.status);
    expect(statuses.filter((status) => status === 200)).toHaveLength(1);
    expect(statuses.filter((status) => status === 409)).toHaveLength(1);
    expect(await deviceRows()).toHaveLength(1);
  });
});

// 確認条件「pairedのスマホが5台ある」
describe("POST /api/pair の間違いと台数", () => {
  it("別のコードを4回間違えても有効のまま、5回で無効になり、正しい数字でも CODE_INVALID になる", async () => {
    await insertCode(code);
    for (let attempt = 1; attempt <= 5; attempt += 1) {
      // oxlint-disable-next-line eslint/no-await-in-loop -- 間違いを1回ずつ順に数えるため、前の答えを待ってから送る
      const response = await post({ code: otherCode, device_name: "スマホ" });
      expect(response.status).toBe(409);
      // oxlint-disable-next-line eslint/no-await-in-loop -- 1回ごとの記録を確かめるため
      expect(await codeRow(code)).toStrictEqual({
        state: attempt < 5 ? "active" : "invalid",
        failed_attempts: attempt,
      });
    }
    const response = await post({ code, device_name: "スマホ" });
    expect(response.status).toBe(409);
    expect(await response.json()).toStrictEqual({ code: "CODE_INVALID" });
    expect(await deviceRows()).toStrictEqual([]);
  });

  it("paired が5台のときは 409 の DEVICE_LIMIT を返し、コードは有効のままで間違いにも数えない", async () => {
    await insertDevices(5);
    await insertCode(code);
    const response = await post({ code, device_name: "スマホ" });
    expect(response.status).toBe(409);
    expect(await response.json()).toStrictEqual({ code: "DEVICE_LIMIT" });
    expect(await codeRow(code)).toStrictEqual({ state: "active", failed_attempts: 0 });
    expect(await deviceRows()).toHaveLength(5);
  });

  it("paired が4台で revoked が1台のときはつなぐ（revoked は数えない）", async () => {
    await insertDevices(4);
    await insertDevices(1, "revoked");
    await insertCode(code);
    expect((await post({ code, device_name: "スマホ" })).status).toBe(200);
  });

  it("コードが無効でも台数が上限のときは、先の検査の CODE_INVALID を返す", async () => {
    await insertDevices(5);
    const response = await post({ code, device_name: "スマホ" });
    expect(await response.json()).toStrictEqual({ code: "CODE_INVALID" });
  });
});

// 設計書「取り次ぎ役との常時の接続（PC）」の paired・hello_ok と「つなぎ込みのコードを作る」の DEVICE_LIMIT
describe("PC の接続", () => {
  it("つないだら、hello を受けた PC の接続へ paired を送る", async () => {
    await insertCode(code);
    const pc = await helloed();
    const answer = pairedSchema.parse(await (await post({ code, device_name: "スマホ" })).json());
    const [device] = await deviceRows();
    expect(await pc.next()).toStrictEqual({
      type: "paired",
      device_id: answer.device_id,
      name: "スマホ",
      paired_at: device?.paired_at,
    });
    pc.ws.close(1000, "done");
  });

  it("hello_ok の devices に、この PC のスマホを paired と revoked の両方とも返す", async () => {
    await insertDevices(1);
    await insertDevices(1, "revoked", 1);
    const pc = await helloed();
    const rows = await deviceRows();
    expect(pc.helloOk).toStrictEqual({
      type: "hello_ok",
      devices: rows.map(({ device_id, name, state }) => ({ device_id, name, state })),
    });
    expect(rows.map((row) => row.state)).toStrictEqual(["paired", "revoked"]);
    pc.ws.close(1000, "done");
  });

  it("paired が5台のときの issue_code は DEVICE_LIMIT を返し、コードを作らず前の有効なコードも残す", async () => {
    await insertDevices(5);
    await insertCode(code);
    const pc = await helloed();
    const id = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee";
    pc.ws.send(JSON.stringify({ type: "issue_code", id }));
    expect(await pc.next()).toStrictEqual({ type: "issue_code_result", id, code: "DEVICE_LIMIT" });
    const codes = await exec((sql) =>
      sql.exec<{ code: string; state: string }>("SELECT code, state FROM relay_pairing_codes").toArray(),
    );
    expect(codes).toStrictEqual([{ code, state: "active" }]);
    pc.ws.close(1000, "done");
  });
});
