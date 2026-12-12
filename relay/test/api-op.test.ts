import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";
import { z } from "zod";

// POST /api/op（設計書「スマホの操作を取り次ぐ」）。偽の PC を /pc/connect でつなぎ、スマホの1通が PC へ渡り、
// PC の答えが状態値とともにスマホへ返ることを確かめる
const pcKey = "0".repeat(64);
const deviceKey = "paired-device-key";
const deviceId = "aaaaaaaa-1111-4222-8333-444444444444";
const clientRequestId = "bbbbbbbb-1111-4222-8333-444444444444";
// hub.ts の答えを待つ上限（15秒）と、1通の上限（1MiB）
const opTimeoutMs = 15_000;
const maxOpBytes = 1_048_576;

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

type FakePc = { ws: WebSocket; next: () => Promise<string>; closed: Promise<number> };

// 偽の PC をつなぐ。hello を送るなら hello_ok まで受けてから返す
async function connectPc(sendHello = true): Promise<FakePc> {
  const response = await exports.default.fetch("https://relay.test/pc/connect", {
    headers: { Authorization: `Bearer ${pcKey}`, Upgrade: "websocket" },
  });
  const ws = response.webSocket;
  if (ws === null) {
    throw new Error("no websocket");
  }
  const queue: string[] = [];
  const waiters: Array<(message: string) => void> = [];
  const closed = new Promise<number>((resolve) => {
    ws.addEventListener("close", (event) => {
      resolve(event.code);
    });
  });
  ws.addEventListener("message", (event) => {
    const message = typeof event.data === "string" ? event.data : "";
    const waiter = waiters.shift();
    if (waiter === undefined) {
      queue.push(message);
    } else {
      waiter(message);
    }
  });
  const next = (): Promise<string> => {
    const message = queue.shift();
    if (message !== undefined) {
      return Promise.resolve(message);
    }
    return new Promise((resolve) => {
      waiters.push(resolve);
    });
  };
  ws.accept();
  if (sendHello) {
    ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
    await next();
  }
  return { ws, next, closed };
}

// key が null なら鍵を付けない
function postOp(body: unknown, key: string | null = deviceKey): Promise<Response> {
  return exports.default.fetch("https://relay.test/api/op", {
    method: "POST",
    headers: key === null ? {} : { Authorization: `Bearer ${key}` },
    body: typeof body === "string" ? body : JSON.stringify(body),
  });
}

// PC が受ける op の1通の形（設計書「取り次ぎ役との常時の接続（PC）」の op。id・device_id・op・payload・client_request_id）
const opMessageSchema = z.strictObject({
  type: z.literal("op"),
  id: z.uuid(),
  device_id: z.string(),
  op: z.string(),
  payload: z.record(z.string(), z.unknown()),
  client_request_id: z.string().nullable(),
});

// スマホの1通を送り、PC が受けた op を読んで answer を返し、スマホへの答えを返す
async function roundTrip(
  pc: FakePc,
  body: unknown,
  answer: (op: z.infer<typeof opMessageSchema>) => Record<string, unknown>,
): Promise<{ response: Response; op: z.infer<typeof opMessageSchema> }> {
  const pending = postOp(body);
  const op = opMessageSchema.parse(JSON.parse(await pc.next()));
  pc.ws.send(JSON.stringify({ type: "op_result", id: op.id, ...answer(op) }));
  return { response: await pending, op };
}

beforeEach(async () => {
  const hash = await sha256Hex(deviceKey);
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    const { sql } = state.storage;
    sql.exec("DELETE FROM relay_devices");
    sql.exec(
      "INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, paired_at) VALUES (?, ?, ?, ?, ?, ?)",
      deviceId,
      env.PC_ID,
      hash,
      "スマホ",
      "paired",
      1,
    );
  });
});

describe("POST /api/op の取り次ぎ", () => {
  it("PC へ op を渡し、PC の success の result を 200 で返す", async () => {
    const pc = await connectPc();
    const { response, op } = await roundTrip(pc, { op: "list_projects", payload: {} }, () => ({
      outcome: "success",
      result: { items: [{ id: "p1", name: "Go" }], next_cursor: null },
    }));
    expect(op).toMatchObject({ device_id: deviceId, op: "list_projects", payload: {}, client_request_id: null });
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({ result: { items: [{ id: "p1", name: "Go" }], next_cursor: null } });
    pc.ws.close(1000, "done");
  });

  it("client_request_id を PC へそのまま渡す", async () => {
    const pc = await connectPc();
    const body = { op: "create_request", payload: { kind: "root" }, client_request_id: clientRequestId };
    const { op } = await roundTrip(pc, body, () => ({ outcome: "success", result: {} }));
    expect(op).toMatchObject({ op: "create_request", payload: { kind: "root" }, client_request_id: clientRequestId });
    pc.ws.close(1000, "done");
  });

  it.each([
    {
      name: "PC の境界が断ったら 409 で code と detail を返す",
      answer: { outcome: "rejected", code: "INVALID_INPUT", detail: { field: "project_id" } },
      wantStatus: 409,
      wantBody: { code: "INVALID_INPUT", detail: { field: "project_id" } },
    },
    {
      name: "PC の NOT_FOUND も 404 ではなく 409 にする",
      answer: { outcome: "rejected", code: "NOT_FOUND", detail: null },
      wantStatus: 409,
      wantBody: { code: "NOT_FOUND", detail: null },
    },
    {
      name: "PC がスマホの鍵を断ったら 401 の UNAUTHORIZED",
      answer: { outcome: "unauthorized" },
      wantStatus: 401,
      wantBody: { code: "UNAUTHORIZED" },
    },
  ])("$name", async ({ answer, wantStatus, wantBody }) => {
    const pc = await connectPc();
    const { response } = await roundTrip(pc, { op: "list_videos", payload: { project_id: "p1" } }, () => answer);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(wantBody);
    pc.ws.close(1000, "done");
  });

  it.each([
    { name: "未知の op", body: { op: "drop_all", payload: {} }, wantField: "op" },
    { name: "設計書から外した ping", body: { op: "ping", payload: {} }, wantField: "op" },
    { name: "設計書から外した get_image", body: { op: "get_image", payload: {} }, wantField: "op" },
    { name: "op が無い", body: { payload: {} }, wantField: "op" },
    { name: "payload が無い", body: { op: "list_projects" }, wantField: "payload" },
    { name: "payload がオブジェクトでない", body: { op: "list_projects", payload: [] }, wantField: "payload" },
    { name: "未知のキー", body: { op: "list_projects", payload: {}, extra: 1 }, wantField: "" },
    {
      name: "create_request に client_request_id が無い",
      body: { op: "create_request", payload: {} },
      wantField: "client_request_id",
    },
    {
      name: "save_fix に client_request_id が無い",
      body: { op: "save_fix", payload: {} },
      wantField: "client_request_id",
    },
    {
      name: "client_request_id が UUID でない",
      body: { op: "list_projects", payload: {}, client_request_id: "x" },
      wantField: "client_request_id",
    },
    { name: "JSON でない", body: "{", wantField: "" },
  ])("PC がつながっていて $name なら、PC へ渡さず 400 の INVALID_INPUT", async ({ body, wantField }) => {
    const pc = await connectPc();
    const response = await postOp(body);
    expect(response.status).toBe(400);
    expect(await response.json()).toStrictEqual({ code: "INVALID_INPUT", field: wantField });
    // PC へ何も渡していない（空白入りの ping の答えが次の1通になる）
    pc.ws.send('{ "type": "ping" }');
    expect(await pc.next()).toBe('{"type":"pong"}');
    pc.ws.close(1000, "done");
  });

  it("1MiB ちょうどの1通は PC へ渡し、1MiB を超える1通は 400 で断る", async () => {
    const pc = await connectPc();
    const base = JSON.stringify({ op: "list_projects", payload: { pad: "" } });
    const exact = JSON.stringify({ op: "list_projects", payload: { pad: "a".repeat(maxOpBytes - base.length) } });
    expect(exact.length).toBe(maxOpBytes);
    const { response } = await roundTrip(pc, exact, () => ({ outcome: "success", result: {} }));
    expect(response.status).toBe(200);
    const over = JSON.stringify({ op: "list_projects", payload: { pad: "a".repeat(maxOpBytes - base.length + 1) } });
    const tooLarge = await postOp(over);
    expect(tooLarge.status).toBe(400);
    expect(await tooLarge.json()).toStrictEqual({ code: "INVALID_INPUT", field: "" });
    pc.ws.close(1000, "done");
  });
});

describe("POST /api/op で PC に届かないとき", () => {
  it.each([
    { name: "正しい形", body: { op: "list_projects", payload: {} } },
    { name: "形の違う1通", body: { op: "drop_all" } },
  ])("PC がつながっていなければ、形を見る前に 503 の PC_OFFLINE を返す（検査順、$name）", async ({ body }) => {
    const response = await postOp(body);
    expect(response.status).toBe(503);
    expect(await response.json()).toStrictEqual({ code: "PC_OFFLINE" });
  });

  it("hello を済ませていない接続だけなら PC_OFFLINE", async () => {
    const pc = await connectPc(false);
    const response = await postOp({ op: "list_projects", payload: {} });
    expect(response.status).toBe(503);
    expect(await response.json()).toStrictEqual({ code: "PC_OFFLINE" });
    pc.ws.close(1000, "done");
  });

  it("鍵の無い1通は、PC がつながっていなくても 401（検査順の1つ目）", async () => {
    const response = await postOp({ op: "list_projects", payload: {} }, null);
    expect(response.status).toBe(401);
    expect(await response.json()).toStrictEqual({ code: "UNAUTHORIZED" });
  });

  it("答えを待つ間に PC の接続が切れたら 504 の RESULT_UNKNOWN", async () => {
    const pc = await connectPc();
    const pending = postOp({ op: "list_projects", payload: {} });
    await pc.next();
    pc.ws.close(1000, "bye");
    const response = await pending;
    expect(response.status).toBe(504);
    expect(await response.json()).toStrictEqual({ code: "RESULT_UNKNOWN" });
  });

  it("答えを待つ間に新しい PC の接続が前の接続を置き換えたら、前の接続の答え待ちは 504", async () => {
    const first = await connectPc();
    const pending = postOp({ op: "list_projects", payload: {} });
    await first.next();
    const second = await connectPc();
    const response = await pending;
    expect(response.status).toBe(504);
    expect(await response.json()).toStrictEqual({ code: "RESULT_UNKNOWN" });
    expect(await first.closed).toBe(1012);
    second.ws.close(1000, "done");
  });

  it(
    "15秒までに op_result が来なければ 504 の RESULT_UNKNOWN を返し、後から来た答えは捨てて接続を保つ",
    async () => {
      const pc = await connectPc();
      const pending = postOp({ op: "list_projects", payload: {} });
      const op = opMessageSchema.parse(JSON.parse(await pc.next()));
      const response = await pending;
      expect(response.status).toBe(504);
      expect(await response.json()).toStrictEqual({ code: "RESULT_UNKNOWN" });
      pc.ws.send(JSON.stringify({ type: "op_result", id: op.id, outcome: "success", result: {} }));
      pc.ws.send('{ "type": "ping" }');
      expect(await pc.next()).toBe('{"type":"pong"}');
      pc.ws.close(1000, "done");
    },
    opTimeoutMs + 10_000,
  );
});

// この PC のスマホの行の状態と知らせの届け先
function deviceRow(): Promise<{ state: string; push_subscription_json: string | null }> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) =>
    state.storage.sql
      .exec<{ state: string; push_subscription_json: string | null }>(
        "SELECT state, push_subscription_json FROM relay_devices WHERE device_id = ?",
        deviceId,
      )
      .one(),
  );
}

// スマホが自分を外す（設計書「スマホとPCをつなぐ・外す」の4）。取り次ぎ役は PC の答えを見て、自分でもそのスマホを外す
describe("POST /api/op の unpair_self", () => {
  it("PC が success で答えたら、そのスマホを revoked にして届け先を消し、200 で返す。次の操作は 401", async () => {
    await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
      state.storage.sql.exec("UPDATE relay_devices SET push_subscription_json = ?", '{"fcm_token":"t"}');
    });
    const pc = await connectPc();
    const { response, op } = await roundTrip(pc, { op: "unpair_self", payload: {} }, () => ({
      outcome: "success",
      result: {},
    }));
    expect(op).toMatchObject({ device_id: deviceId, op: "unpair_self", payload: {} });
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({ result: {} });
    expect(await deviceRow()).toStrictEqual({ state: "revoked", push_subscription_json: null });
    const next = await postOp({ op: "list_projects", payload: {} });
    expect(next.status).toBe(401);
    expect(await next.json()).toStrictEqual({ code: "UNAUTHORIZED" });
    pc.ws.close(1000, "done");
  });

  it.each([
    {
      name: "PC が断ったら",
      answer: { outcome: "rejected", code: "INTERNAL", detail: null },
      wantStatus: 409,
    },
    { name: "PC がスマホの鍵を断ったら", answer: { outcome: "unauthorized" }, wantStatus: 401 },
  ])("$name、取り次ぎ役では外さない", async ({ answer, wantStatus }) => {
    const pc = await connectPc();
    const { response } = await roundTrip(pc, { op: "unpair_self", payload: {} }, () => answer);
    expect(response.status).toBe(wantStatus);
    expect((await deviceRow()).state).toBe("paired");
    pc.ws.close(1000, "done");
  });

  it("ほかの op の success では外さない", async () => {
    const pc = await connectPc();
    await roundTrip(pc, { op: "list_projects", payload: {} }, () => ({ outcome: "success", result: {} }));
    expect((await deviceRow()).state).toBe("paired");
    pc.ws.close(1000, "done");
  });
});
