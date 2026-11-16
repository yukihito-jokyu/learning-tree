// つなぎ込み・操作の取り次ぎ・公開の情報・知らせの登録の試験（IF027・IF030・IF031・IF033・IF034・IF036）。
import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

const SELF = exports.default;
const PC_KEY = "test-pc-key";
type Json = Record<string, unknown>;

/** PC の代わりに WebSocket でつなぎ、届いた 1 通ずつを順に取り出せるようにする。 */
async function connectPc() {
  const r = await SELF.fetch("http://localhost/pc/connect", {
    headers: { Upgrade: "websocket", Authorization: `Bearer ${PC_KEY}` },
  });
  const ws = r.webSocket!;
  ws.accept();
  const queue: Json[] = [];
  const waiters: ((m: Json) => void)[] = [];
  ws.addEventListener("message", (e) => {
    const m = JSON.parse(String(e.data)) as Json;
    const w = waiters.shift();
    if (w) w(m);
    else queue.push(m);
  });
  const next = () => new Promise<Json>((res) => (queue.length ? res(queue.shift()!) : waiters.push(res)));
  const send = (m: Json) => ws.send(JSON.stringify(m));
  send({ type: "hello", pc_id: "pc-test", protocol_version: 1 });
  const hello = await next();
  return { ws, next, send, hello };
}

const pair = (body: unknown) => SELF.fetch("http://localhost/api/pair", { method: "POST", body: JSON.stringify(body) });

describe("つなぎ込みと操作の取り次ぎ", () => {
  it("PC がコードを作り、スマホがつなぎ、操作が PC へ届いて答えが返る", async () => {
    const pc = await connectPc();
    expect(pc.hello.type).toBe("hello_ok");

    pc.send({ type: "issue_code", id: "c1" });
    const issued = await pc.next();
    expect(issued.type).toBe("issue_code_result");
    expect(String(issued.code)).toMatch(/^[0-9]{6}$/);

    // 形の誤りは数えず、違うコードは数える。
    expect((await pair({ code: "12a456", device_name: "Android" })).status).toBe(400);
    const wrong = String(issued.code) === "000000" ? "000001" : "000000";
    expect(await (await pair({ code: wrong, device_name: "Android" })).json()).toEqual({ code: "CODE_INVALID" });

    const ok = await pair({ code: issued.code, device_name: "Android（Chrome）" });
    expect(ok.status).toBe(200);
    const { device_id, device_token } = (await ok.json()) as { device_id: string; device_token: string };
    const paired = await pc.next();
    expect(paired).toMatchObject({ type: "paired", device_id, name: "Android（Chrome）" });
    // 使ったコードは二度と使えない。
    expect(await (await pair({ code: issued.code, device_name: "x" })).json()).toEqual({ code: "CODE_INVALID" });

    const op = (body: unknown, tok = device_token) =>
      SELF.fetch("http://localhost/api/op", {
        method: "POST",
        headers: { Authorization: `Bearer ${tok}` },
        body: JSON.stringify(body),
      });
    expect((await op({ op: "ping", payload: {} }, "wrong")).status).toBe(401);
    expect((await op({ op: "nope", payload: {} })).status).toBe(400);
    expect((await op({ op: "create_request", payload: {} })).status).toBe(400); // client_request_id が要る

    const pending = op({ op: "list_projects", payload: {} });
    const asked = await pc.next();
    expect(asked).toMatchObject({ type: "op", op: "list_projects", device_id });
    pc.send({ type: "op_result", id: asked.id, outcome: "success", result: { projects: [{ name: "Go" }] } });
    const answered = await pending;
    expect(answered.status).toBe(200);
    expect(await answered.json()).toEqual({ result: { projects: [{ name: "Go" }] } });

    const rejected = op({ op: "cancel_request", payload: { id: "x" } });
    const asked2 = await pc.next();
    pc.send({ type: "op_result", id: asked2.id, outcome: "rejected", code: "NOT_FOUND" });
    expect(await (await rejected).json()).toEqual({ code: "NOT_FOUND", detail: null });

    // 知らせの受け取りの登録。
    const push = (body: unknown) =>
      SELF.fetch("http://localhost/api/push", {
        method: "PUT",
        headers: { Authorization: `Bearer ${device_token}` },
        body: JSON.stringify(body),
      });
    expect((await push({ fcm_token: null, notify_done: true, notify_failed: false })).status).toBe(200);
    expect(
      (await push({ fcm_token: "fcm-token-0123456789abcdef", notify_done: true, notify_failed: true })).status,
    ).toBe(200);
    // 形の違うトークンと、Web Push の購読（もう受けない）は断る。
    expect((await push({ fcm_token: "short", notify_done: true, notify_failed: true })).status).toBe(400);
    expect(
      (await push({ subscription: { endpoint: "https://x" }, notify_done: true, notify_failed: true })).status,
    ).toBe(400);

    // 外したスマホの鍵は使えない。
    pc.send({ type: "revoke_device", id: "r1", device_id });
    expect(await pc.next()).toMatchObject({ type: "device_revoked", device_id });
    expect((await op({ op: "ping", payload: {} })).status).toBe(401);
    pc.ws.close();
  });

  it("コードを 5 回間違えるとそのコードは使えない", async () => {
    const pc = await connectPc();
    pc.send({ type: "issue_code", id: "c2" });
    const { code } = (await pc.next()) as { code: string };
    const wrong = code === "000000" ? "000001" : "000000";
    for (let i = 0; i < 5; i++) await pair({ code: wrong, device_name: "x" });
    expect(await (await pair({ code, device_name: "x" })).json()).toEqual({ code: "CODE_INVALID" });
    pc.ws.close();
  });

  it("スマホから外すと、取り次ぎ役もそのスマホを外す（TR029）", async () => {
    const pc = await connectPc();
    pc.send({ type: "issue_code", id: "c4" });
    const { code } = (await pc.next()) as { code: string };
    const { device_token } = (await (await pair({ code, device_name: "x" })).json()) as { device_token: string };
    await pc.next(); // paired
    const op = () =>
      SELF.fetch("http://localhost/api/op", {
        method: "POST",
        headers: { Authorization: `Bearer ${device_token}` },
        body: JSON.stringify({ op: "unpair_self", payload: {} }),
      });
    const pending = op();
    const asked = await pc.next();
    pc.send({ type: "op_result", id: asked.id, outcome: "unpaired_self" });
    expect((await pending).status).toBe(200);
    expect((await op()).status).toBe(401);
    pc.ws.close();
  });

  it("新しい PC の接続は hello が通ってから古い接続を閉じる（運用 P002）", async () => {
    const old = await connectPc();
    const closed = new Promise<number>((r) => old.ws.addEventListener("close", (e) => r(e.code)));
    const fresh = await connectPc();
    expect(fresh.hello.type).toBe("hello_ok");
    expect(await closed).toBe(1012);
    fresh.ws.close();
  });

  it("PC がつながっていなければ PC_OFFLINE", async () => {
    // つないだスマホが要るので、つないでから PC を閉じる。
    const pc = await connectPc();
    pc.send({ type: "issue_code", id: "c3" });
    const { code } = (await pc.next()) as { code: string };
    const { device_token } = (await (await pair({ code, device_name: "x" })).json()) as { device_token: string };
    await pc.next(); // paired
    pc.ws.close();
    await new Promise((r) => setTimeout(r, 50));
    const r = await SELF.fetch("http://localhost/api/op", {
      method: "POST",
      headers: { Authorization: `Bearer ${device_token}` },
      body: JSON.stringify({ op: "ping", payload: {} }),
    });
    expect(await r.json()).toEqual({ code: "PC_OFFLINE" });
  });
});

async function pbkdf2Hex(pass: string, saltHex: string, iterations: number) {
  const salt = new Uint8Array(saltHex.match(/../g)!.map((h) => parseInt(h, 16)));
  const key = await crypto.subtle.importKey("raw", new TextEncoder().encode(pass), "PBKDF2", false, ["deriveBits"]);
  const bits = await crypto.subtle.deriveBits({ name: "PBKDF2", hash: "SHA-256", salt, iterations }, key, 256);
  return [...new Uint8Array(bits)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

const pcPut = (path: string, body: BodyInit, type = "application/json") =>
  SELF.fetch(`http://localhost${path}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${PC_KEY}`, "Content-Type": type },
    body,
  });

describe("公開の情報と合言葉", () => {
  it("link のプロジェクトだけを一覧に出し、合言葉のプロジェクトは照合し、5 回間違えると止める", async () => {
    const map = { name: "Go標準", videos: [{ id: "v1", title: "fmt" }] };
    expect(
      (await pcPut("/pc/maps/aaaaaaaaaaaa", JSON.stringify({ revision: 1, viewer: "link", passphrase: null, map })))
        .status,
    ).toBe(200);
    const salt = "00112233445566778899aabbccddeeff";
    const iterations = 10_000;
    const hash = await pbkdf2Hex("pass-word-123", salt, iterations);
    expect(
      (
        await pcPut(
          "/pc/maps/bbbbbbbbbbbb",
          JSON.stringify({ revision: 3, viewer: "passphrase", passphrase: { salt, iterations, hash }, map }),
        )
      ).status,
    ).toBe(200);
    // Workers が受けない反復回数（100,000 回を超える）は、置く時点で断る。置くと見る人の照合が必ず失敗するため。
    expect(
      (
        await pcPut(
          "/pc/maps/cccccccccccc",
          JSON.stringify({ revision: 1, viewer: "passphrase", passphrase: { salt, iterations: 100_001, hash }, map }),
        )
      ).status,
    ).toBe(400);
    // 古い revision は STALE。
    expect(
      (await pcPut("/pc/maps/bbbbbbbbbbbb", JSON.stringify({ revision: 2, viewer: "link", passphrase: null, map })))
        .status,
    ).toBe(409);
    // PC の鍵が無ければ断る。
    expect((await SELF.fetch("http://localhost/pc/maps/aaaaaaaaaaaa", { method: "PUT", body: "{}" })).status).toBe(401);

    const list = (await (await SELF.fetch("http://localhost/pub/projects")).json()) as { projects: Json[] };
    expect(list.projects).toEqual([{ slug: "aaaaaaaaaaaa", name: "Go標準", video_count: 1 }]);

    const get = (slug: string, body: unknown, ip = "203.0.113.5") =>
      SELF.fetch(`http://localhost/pub/maps/${slug}`, {
        method: "POST",
        headers: { "CF-Connecting-IP": ip },
        body: JSON.stringify(body),
      });
    expect((await get("aaaaaaaaaaaa", {})).status).toBe(200);
    expect(await (await get("bbbbbbbbbbbb", {})).json()).toEqual({ code: "PASSPHRASE_REQUIRED" });
    const right = await get("bbbbbbbbbbbb", { passphrase: "pass-word-123" });
    expect(right.status).toBe(200);
    // 本文の知らないキーは断る。
    expect((await get("bbbbbbbbbbbb", { passphrase: "pass-word-123", extra: 1 })).status).toBe(400);
    for (let i = 0; i < 4; i++)
      expect(await (await get("bbbbbbbbbbbb", { passphrase: "x" })).json()).toEqual({ code: "WRONG_PASSPHRASE" });
    expect(await (await get("bbbbbbbbbbbb", { passphrase: "x" })).json()).toEqual({ code: "RATE_LIMITED" });
    // 止めている間は正しい合言葉も断る。別の住所は止めない。
    expect((await get("bbbbbbbbbbbb", { passphrase: "pass-word-123" })).status).toBe(429);
    expect((await get("bbbbbbbbbbbb", { passphrase: "pass-word-123" }, "198.51.100.7")).status).toBe(200);
  });

  it("map は置いた画像だけを指せ、指さなくなった画像は消す（IF030・T020）", async () => {
    const img = new Uint8Array([0xff, 0xd8, 0x01, 0xff, 0xd9]);
    const h = [...new Uint8Array(await crypto.subtle.digest("SHA-256", img))]
      .map((b) => b.toString(16).padStart(2, "0"))
      .join("");
    const put = (revision: number, videos: Json[]) =>
      pcPut(
        "/pc/maps/dddddddddddd",
        JSON.stringify({ revision, viewer: "link", passphrase: null, map: { name: "x", videos } }),
      );
    expect((await put(1, [{ id: "v1", start_image_hash: h }])).status).toBe(400); // まだ置いていない
    const stored = await pcPut(`/pc/images/dddddddddddd/${h}`, img, "image/jpeg");
    expect(await stored.json()).toEqual({ image_hash: h });
    expect((await put(1, [{ id: "v1", start_image_hash: h, cut_image_hash: null }])).status).toBe(200);
    expect((await SELF.fetch(`http://localhost/pub/images/dddddddddddd/${h}`)).status).toBe(200);
    expect((await put(2, [{ id: "v1" }])).status).toBe(200);
    expect((await SELF.fetch(`http://localhost/pub/images/dddddddddddd/${h}`)).status).toBe(404);
  });

  it("画像は本体のハッシュと合うときだけ置き、長く覚えてよい形で返す", async () => {
    const img = new Uint8Array([0xff, 0xd8, 0xff, 0xd9]);
    const h = [...new Uint8Array(await crypto.subtle.digest("SHA-256", img))]
      .map((b) => b.toString(16).padStart(2, "0"))
      .join("");
    expect((await pcPut(`/pc/images/aaaaaaaaaaaa/${"0".repeat(64)}`, img, "image/jpeg")).status).toBe(400);
    expect((await pcPut(`/pc/images/aaaaaaaaaaaa/${h}`, img, "image/jpeg")).status).toBe(200);
    const got = await SELF.fetch(`http://localhost/pub/images/aaaaaaaaaaaa/${h}`);
    expect(got.headers.get("Cache-Control")).toBe("public, max-age=31536000, immutable");
    expect(new Uint8Array(await got.arrayBuffer())).toEqual(img);
  });
});
