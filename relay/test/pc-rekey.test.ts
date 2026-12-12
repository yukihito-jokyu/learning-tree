import { runDurableObjectAlarm, runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

import { verifiedKeyHashHeader } from "../src/hub";

// 鍵を作り直した後に、古い鍵でつながったままの接続を取り次ぎ役が alarm で閉じる（設計書「取り次ぎ役との常時の接続（PC）」の
// エラーと終了値。#67）。pc.test.ts は行の上限に近いので分けた

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
// --rekey の前の鍵のハッシュの代わり（今の PC_KEY_SHA256 と違う値）
const oldKeyHash = "f".repeat(64);
// hub.ts の見直しの間隔（30秒）と、PC が replaced として60秒待つ番号
const keyCheckIntervalMs = 30_000;
const closeReplaced = 1012;
const closeKeyChanged = 1008;
// hub.ts の hello を待つ上限（30秒）と、それを過ぎた接続を閉じる番号
const helloTimeoutMs = 30_000;
const closeHelloTimeout = 1008;

type Connection = { ws: WebSocket; next: () => Promise<string>; closed: Promise<number> };

function relay(): DurableObjectStub {
  return env.RELAY.getByName(env.PC_ID);
}

// 開いた WebSocket の1通を順に受け、閉じた番号を待てるようにする
async function listen(fetched: Promise<Response>): Promise<Connection> {
  const response = await fetched;
  expect(response.status).toBe(101);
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
  return { ws, next, closed };
}

// PC の接続を Worker から開く。hello を送るかは呼ぶ側が決める
function connect(headers: Record<string, string> = {}): Promise<Connection> {
  return listen(
    exports.default.fetch("https://relay.test/pc/connect", {
      headers: { ...headers, Authorization: `Bearer ${pcKey}`, Upgrade: "websocket" },
    }),
  );
}

// Worker を通さずに Durable Object へ直に渡す。Worker が別の版で、違う鍵のハッシュや見出しの無い要求を渡した場合の代わり
function connectToRelay(headers: Record<string, string>): Promise<Connection> {
  return listen(relay().fetch("https://relay.test/pc/connect", { headers: { ...headers, Upgrade: "websocket" } }));
}

async function helloed(connection: Promise<Connection> = connect()): Promise<Connection> {
  const opened = await connection;
  opened.ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
  expect(JSON.parse(await opened.next())).toMatchObject({ type: "hello_ok" });
  return opened;
}

// 今つながっている全ての接続の添え書きを置き換える（--rekey の前に受けた接続や、直しの前に受けた接続の代わり）
function replaceAttachments(attachment: Record<string, unknown>): Promise<void> {
  return runInDurableObject(relay(), (_instance, state) => {
    for (const ws of state.getWebSockets()) {
      ws.serializeAttachment(attachment);
    }
  });
}

function alarmAt(): Promise<number | null> {
  return runInDurableObject(relay(), (_instance, state) => state.storage.getAlarm());
}

// 空白入りの ping は Durable Object が答えるので、pong が返れば接続は開いていて、Durable Object も受けている
async function expectOpen(opened: Connection): Promise<void> {
  opened.ws.send('{ "type": "ping" }');
  expect(await opened.next()).toBe('{"type":"pong"}');
}

describe("鍵が変わった接続を alarm で閉じる", () => {
  it("接続を受けると、alarm を30秒後に置く", async () => {
    const before = Date.now();
    const opened = await connect();
    const after = Date.now();
    const at = await alarmAt();
    expect(at).toBeGreaterThanOrEqual(before + keyCheckIntervalMs);
    expect(at).toBeLessThanOrEqual(after + keyCheckIntervalMs);
    opened.ws.close(1000, "done");
  });

  it("hello の後も、受けた時と同じ鍵の接続は alarm で閉じず、30秒後に alarm を置き直す", async () => {
    const opened = await helloed();
    const before = Date.now();
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    const after = Date.now();
    await expectOpen(opened);
    const at = await alarmAt();
    expect(at).toBeGreaterThanOrEqual(before + keyCheckIntervalMs);
    expect(at).toBeLessThanOrEqual(after + keyCheckIntervalMs);
    opened.ws.close(1000, "done");
  });

  it.each([
    { name: "受けた時の鍵が今の鍵と違う", attachment: { hello: true, keyHash: oldKeyHash } },
    { name: "添え書きに鍵が無い（直しの前に受けた）", attachment: { hello: true } },
  ])("$name 接続は alarm で 1012 でない番号で閉じ、残りが無ければ alarm を置かない", async ({ attachment }) => {
    const opened = await helloed();
    await replaceAttachments(attachment);
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    const code = await opened.closed;
    expect(code).toBe(closeKeyChanged);
    expect(code).not.toBe(closeReplaced);
    expect(await alarmAt()).toBeNull();
  });

  it("古い鍵の接続を閉じた後も今の鍵の接続が残れば、それは閉じずに alarm を置き直す", async () => {
    const old = await helloed();
    await replaceAttachments({ hello: true, keyHash: oldKeyHash });
    // 新しい接続は hello を送らない（hello が通ると古い接続を 1012 で閉じてしまい、alarm の働きを確かめられない）
    const fresh = await connect();
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    expect(await old.closed).toBe(closeKeyChanged);
    expect(await alarmAt()).not.toBeNull();
    // 残った接続はまだ hello を送れる
    fresh.ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
    expect(JSON.parse(await fresh.next())).toMatchObject({ type: "hello_ok" });
    fresh.ws.close(1000, "done");
  });

  it.each<{ name: string; headers: Record<string, string> }>([
    {
      name: "Durable Object の env と違う鍵のハッシュで通った（Worker が古い版だった）",
      headers: { [verifiedKeyHashHeader]: oldKeyHash },
    },
    { name: "確かめた鍵のハッシュの見出しが無い", headers: {} },
  ])("$name 接続は、alarm で閉じる", async ({ headers }) => {
    const opened = await helloed(connectToRelay(headers));
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    expect(await opened.closed).toBe(closeKeyChanged);
    expect(await alarmAt()).toBeNull();
  });

  it("PC が確かめた鍵のハッシュの見出しを送ってきても、Worker が上書きするので alarm で閉じない", async () => {
    const opened = await helloed(connect({ [verifiedKeyHashHeader]: oldKeyHash }));
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    await expectOpen(opened);
    opened.ws.close(1000, "done");
  });
});

describe("hello の無い接続を alarm で閉じる", () => {
  it.each([
    {
      name: "hello が無く30秒たった接続は閉じ、alarm を置かない",
      hello: false,
      elapsedMs: helloTimeoutMs,
      closed: true,
    },
    {
      name: "hello が無く30秒たっていない接続は閉じず、alarm を置き直す",
      hello: false,
      elapsedMs: helloTimeoutMs - 10_000,
      closed: false,
    },
    { name: "hello のある接続は時間がたっても閉じない", hello: true, elapsedMs: helloTimeoutMs * 2, closed: false },
  ])("$name", async ({ hello, elapsedMs, closed }) => {
    const opened = hello ? await helloed() : await connect();
    // 受けた時刻を elapsedMs 前にする（時間がたった接続の代わり）
    await replaceAttachments({ hello, keyHash: env.PC_KEY_SHA256, acceptedAt: Date.now() - elapsedMs });
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    if (closed) {
      expect(await opened.closed).toBe(closeHelloTimeout);
      expect(await alarmAt()).toBeNull();
      return;
    }
    expect(await alarmAt()).not.toBeNull();
    if (hello) {
      await expectOpen(opened);
    } else {
      // 残った接続はまだ hello を送れる
      opened.ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
      expect(JSON.parse(await opened.next())).toMatchObject({ type: "hello_ok" });
    }
    opened.ws.close(1000, "done");
  });

  it("受けた時刻の無い（直しの前に受けた）hello の無い接続は、alarm で閉じる", async () => {
    const opened = await connect();
    await replaceAttachments({ hello: false, keyHash: env.PC_KEY_SHA256 });
    expect(await runDurableObjectAlarm(relay())).toBe(true);
    expect(await opened.closed).toBe(closeHelloTimeout);
    expect(await alarmAt()).toBeNull();
  });
});
