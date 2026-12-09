import { evictDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const connectUrl = "https://relay.test/pc/connect";

// messages は受けた全部、next は次に受ける1通（受けてあればそれ）、closed は閉じた理由の番号
type Received = { messages: string[]; next: () => Promise<string>; closed: Promise<number> };

function headers(key: string | undefined, upgrade = true): Record<string, string> {
  return {
    ...(key === undefined ? {} : { Authorization: `Bearer ${key}` }),
    ...(upgrade ? { Upgrade: "websocket" } : {}),
  };
}

async function connect(): Promise<{ ws: WebSocket; received: Received }> {
  const response = await exports.default.fetch(connectUrl, { headers: headers(pcKey) });
  expect(response.status).toBe(101);
  const ws = response.webSocket;
  if (ws === null) {
    throw new Error("no websocket");
  }
  const messages: string[] = [];
  const queue: string[] = [];
  const waiters: Array<(message: string) => void> = [];
  const closed = new Promise<number>((resolve) => {
    ws.addEventListener("close", (event) => {
      resolve(event.code);
    });
  });
  ws.addEventListener("message", (event) => {
    const message = typeof event.data === "string" ? event.data : "";
    messages.push(message);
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
  return { ws, received: { messages, next, closed } };
}

function hello(overrides: Record<string, unknown> = {}): string {
  return JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1, ...overrides });
}

describe("GET /pc/connect", () => {
  it.each([
    { name: "鍵が無い", key: undefined, upgrade: true, wantStatus: 401, wantBody: { code: "UNAUTHORIZED" } },
    { name: "鍵が違う", key: "1".repeat(64), upgrade: true, wantStatus: 401, wantBody: { code: "UNAUTHORIZED" } },
    {
      name: "鍵が違い Upgrade も無いときは、先の検査の鍵で断る",
      key: "wrong",
      upgrade: false,
      wantStatus: 401,
      wantBody: { code: "UNAUTHORIZED" },
    },
    {
      name: "鍵は合うが WebSocket でない",
      key: pcKey,
      upgrade: false,
      wantStatus: 400,
      wantBody: { code: "INVALID_INPUT", field: "upgrade" },
    },
  ])("$name", async ({ key, upgrade, wantStatus, wantBody }) => {
    const response = await exports.default.fetch(connectUrl, { headers: headers(key, upgrade) });
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(wantBody);
  });

  it("hello を送ると hello_ok と空のスマホの一覧が返る", async () => {
    const { ws, received } = await connect();
    ws.send(hello());
    expect(JSON.parse(await received.next())).toStrictEqual({ type: "hello_ok", devices: [] });
    ws.close(1000, "done");
  });

  it.each([
    { name: "pc_id が違う", message: hello({ pc_id: "other" }), want: { type: "rejected", code: "UNAUTHORIZED" } },
    { name: "版が違う", message: hello({ protocol_version: 2 }), want: { type: "rejected", code: "VERSION_MISMATCH" } },
    {
      name: "pc_id と版が両方違うときは、先の検査の pc_id で断る",
      message: hello({ pc_id: "other", protocol_version: 2 }),
      want: { type: "rejected", code: "UNAUTHORIZED" },
    },
  ])("$name と rejected を返してから閉じる", async ({ message, want }) => {
    const { ws, received } = await connect();
    ws.send(message);
    expect(JSON.parse(await received.next())).toStrictEqual(want);
    expect(await received.closed).toBe(1008);
  });

  it.each([
    { name: "hello より前にほかの1通が来た", message: '{"type":"op_result","id":"x"}' },
    { name: "hello の形が違う", message: '{"type":"hello","pc_id":1,"protocol_version":1}' },
    { name: "JSON でない", message: "hello" },
  ])("$name ときは閉じる", async ({ message }) => {
    const { ws, received } = await connect();
    ws.send(message);
    expect(await received.closed).toBe(1008);
    expect(received.messages).toStrictEqual([]);
  });

  it("1MiB を超える1通では閉じる", async () => {
    const { ws, received } = await connect();
    ws.send(hello({ pad: "x".repeat(1024 * 1024) }));
    expect(await received.closed).toBe(1009);
  });

  it("新しい接続の hello が通ったら、前の接続を 1012 で閉じる", async () => {
    const first = await connect();
    first.ws.send(hello());
    await first.received.next();
    const second = await connect();
    second.ws.send(hello());
    expect(JSON.parse(await second.received.next())).toStrictEqual({ type: "hello_ok", devices: [] });
    expect(await first.received.closed).toBe(1012);
    second.ws.close(1000, "done");
  });

  it("空白のない ping には pong が返り、Durable Object を休止させても接続と自動の応答が続く", async () => {
    const { ws, received } = await connect();
    ws.send(hello());
    await received.next();
    await evictDurableObject(env.RELAY.getByName(env.PC_ID));
    ws.send('{"type":"ping"}');
    expect(await received.next()).toBe('{"type":"pong"}');
    ws.send('{"type":"unknown"}');
    ws.send('{ "type": "ping" }');
    expect(await received.next()).toBe('{"type":"pong"}');
    ws.close(1000, "done");
  });
});
