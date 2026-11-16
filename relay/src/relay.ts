// 取り次ぎ役の Durable Object。pc_id の名前から作る 1 つが、取り次ぎ役の表を全て持つ（M007）。
// Worker の入口（index.ts）が住所と鍵を確かめてから、内側の経路（/do/...）でここへ渡す。
import { DurableObject } from "cloudflare:workers";
import { sha256Hex } from "./auth";
import type { Env } from "./env";
import { parseServiceAccount, sendFcm } from "./fcm";

// 表の版。PRAGMA user_version の代わりに表 meta に持ち、起動のたびに足りない版だけを順に当てる。
const MIGRATIONS: string[] = [
  `CREATE TABLE relay_devices (
     device_id TEXT PRIMARY KEY, pc_id TEXT NOT NULL, token_hash TEXT NOT NULL UNIQUE, name TEXT NOT NULL,
     state TEXT NOT NULL DEFAULT 'paired', push_subscription_json TEXT, notify_done INTEGER NOT NULL DEFAULT 1,
     notify_failed INTEGER NOT NULL DEFAULT 1, paired_at INTEGER NOT NULL)`,
  `CREATE TABLE relay_pairing_codes (
     code TEXT NOT NULL, pc_id TEXT NOT NULL, state TEXT NOT NULL, expires_at INTEGER NOT NULL,
     failed_attempts INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (code, pc_id))`,
  `CREATE TABLE relay_public_maps (
     slug TEXT PRIMARY KEY, pc_id TEXT NOT NULL, revision INTEGER NOT NULL, viewer TEXT NOT NULL,
     passphrase_json TEXT, map_json TEXT NOT NULL, updated_at INTEGER NOT NULL)`,
  `CREATE TABLE relay_public_images (
     slug TEXT NOT NULL, image_hash TEXT NOT NULL, content_type TEXT NOT NULL CHECK(content_type = 'image/jpeg'),
     bytes BLOB NOT NULL, created_at INTEGER NOT NULL, PRIMARY KEY (slug, image_hash))`,
  `CREATE TABLE relay_passphrase_attempts (
     slug TEXT NOT NULL, client_key TEXT NOT NULL, failed_count INTEGER NOT NULL, locked_until INTEGER,
     updated_at INTEGER NOT NULL, PRIMARY KEY (slug, client_key))`,
  // 同じ知らせの id を 1 回だけ送るための記録（IF032 の repeat）。基盤で足した。7 日で消す。
  `CREATE TABLE relay_sent_notifications (id TEXT PRIMARY KEY, outcome TEXT NOT NULL, at INTEGER NOT NULL)`,
];

export const PROTOCOL_VERSION = 1;
export const CODE_TTL_MS = 600_000; // コードの期限（T017）
export const MAX_DEVICES = 5;
// Workers の Web Crypto は PBKDF2 の反復を 100,000 回までしか受けない（本物の Cloudflare で 600,000 回が
// 「iteration counts above 100000 are not supported」で失敗した。手元の wrangler dev では通る）。U029。
export const MAX_PBKDF2_ITERATIONS = 100_000;
export const MAX_FAILED = 5; // コードと合言葉の間違いの上限（D012）
export const LOCK_MS = 900_000; // 合言葉を 5 回間違えたら止める時間（D012）
export const OP_TIMEOUT_MS = 15_000; // スマホの操作の答えの待ち（D011。本物の Cloudflare で往復の中央値 65〜79ms）
const MAX_MESSAGE = 1 << 20; // 1 通 1MiB（IF029）
const MAX_IMAGE = 204_800; // 画像 1 枚（T020）

const OPS = new Set([
  "list_projects",
  "list_videos",
  "list_templates",
  "list_queue",
  "create_request",
  "cancel_request",
  "retry_request",
  "get_fix_content",
  "get_image",
  "save_fix",
  "unpair_self",
  "ping",
]);
const NEEDS_CLIENT_ID = new Set(["create_request", "save_fix"]);
const SLUG = /^[a-z0-9]{12}$/;
const HEX64 = /^[0-9a-f]{64}$/;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

type Json = Record<string, unknown>;
type Pending = { resolve: (m: Json) => void; timer: ReturnType<typeof setTimeout> };
type Passphrase = { salt: string; iterations: number; hash: string };

const res = (status: number, body: unknown) => Response.json(body, { status });

function onlyKeys(o: Json, allowed: string[]): string | null {
  for (const k of Object.keys(o)) if (!allowed.includes(k)) return k;
  return null;
}

async function readJson(req: Request, max: number): Promise<Json | null> {
  const text = await req.text();
  if (text.length > max) return null;
  try {
    const v = JSON.parse(text) as unknown;
    return typeof v === "object" && v !== null && !Array.isArray(v) ? (v as Json) : null;
  } catch {
    return null;
  }
}

function randomCode(): string {
  // 1,000,000 未満に偏りなく落とす（2^32 を 1e6 で割った余りの偏りを避ける）。
  const lim = Math.floor(0x1_0000_0000 / 1_000_000) * 1_000_000;
  for (;;) {
    const n = crypto.getRandomValues(new Uint32Array(1))[0]!;
    if (n < lim) return String(n % 1_000_000).padStart(6, "0");
  }
}

function token(): string {
  const b = crypto.getRandomValues(new Uint8Array(32));
  return btoa(String.fromCharCode(...b))
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replace(/=+$/, "");
}

function hexToBytes(h: string): Uint8Array<ArrayBuffer> {
  const out = new Uint8Array(h.length / 2);
  for (let i = 0; i < out.length; i++) out[i] = parseInt(h.slice(i * 2, i * 2 + 2), 16);
  return out;
}

/** PBKDF2（SHA-256）で合言葉を照合する（D012）。 */
export async function checkPassphrase(given: string, p: Passphrase): Promise<boolean> {
  const key = await crypto.subtle.importKey("raw", new TextEncoder().encode(given), "PBKDF2", false, ["deriveBits"]);
  const bits = new Uint8Array(
    await crypto.subtle.deriveBits(
      { name: "PBKDF2", hash: "SHA-256", salt: hexToBytes(p.salt), iterations: p.iterations },
      key,
      256,
    ),
  );
  const want = hexToBytes(p.hash);
  const ok = want.length === bits.length && crypto.subtle.timingSafeEqual(bits, want);
  return ok;
}

/** map の動画が指す画像のハッシュを集める。形が違えば null。 */
export function mapImages(map: Json): Set<string> | null {
  const videos = map.videos ?? [];
  if (!Array.isArray(videos)) return null;
  const out = new Set<string>();
  for (const v of videos as Json[]) {
    if (typeof v !== "object" || v === null) return null;
    for (const k of ["start_image_hash", "cut_image_hash"]) {
      const h = v[k];
      if (h === undefined || h === null) continue;
      if (typeof h !== "string" || !HEX64.test(h)) return null;
      out.add(h);
    }
  }
  return out;
}

export class PcRelay extends DurableObject<Env> {
  private pending = new Map<string, Pending>();

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    ctx.blockConcurrencyWhile(async () => this.migrate());
    // 生存確認は Durable Object を起こさずに答える（休止を保ち、時間を数えない）。
    ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair('{"type":"ping"}', '{"type":"pong"}'));
  }

  private get sql() {
    return this.ctx.storage.sql;
  }

  schemaVersion(): number {
    const row = this.sql.exec("SELECT v FROM meta WHERE k = 'schema'").toArray()[0];
    return row ? Number(row.v) : 0;
  }

  private migrate(): void {
    this.sql.exec("CREATE TABLE IF NOT EXISTS meta (k TEXT PRIMARY KEY, v TEXT NOT NULL)");
    let v = this.schemaVersion();
    this.ctx.storage.transactionSync(() => {
      for (; v < MIGRATIONS.length; v++) this.sql.exec(MIGRATIONS[v]!);
      this.sql.exec(
        "INSERT INTO meta (k, v) VALUES ('schema', ?) ON CONFLICT(k) DO UPDATE SET v = excluded.v",
        String(v),
      );
    });
  }

  /** hello が済んだ PC の接続（受け付ける PC は 1 台だけ）。 */
  private pc(): WebSocket | null {
    for (const ws of this.ctx.getWebSockets("pc")) {
      const a = ws.deserializeAttachment() as { hello?: boolean } | null;
      if (a?.hello) return ws;
    }
    return null;
  }

  private send(ws: WebSocket, m: Json): void {
    ws.send(JSON.stringify(m));
  }

  private devices(): Json[] {
    return this.sql
      .exec("SELECT device_id, name, state FROM relay_devices WHERE pc_id = ? ORDER BY paired_at", this.env.PC_ID)
      .toArray();
  }

  /** スマホの鍵から paired のスマホを引く。 */
  private async device(req: Request): Promise<Json | null> {
    const h = req.headers.get("Authorization");
    if (!h?.startsWith("Bearer ")) return null;
    const hash = await sha256Hex(h.slice(7));
    return (
      this.sql
        .exec(
          "SELECT * FROM relay_devices WHERE token_hash = ? AND state = 'paired' AND pc_id = ?",
          hash,
          this.env.PC_ID,
        )
        .toArray()[0] ?? null
    );
  }

  override async fetch(req: Request): Promise<Response> {
    const url = new URL(req.url);
    const p = url.pathname;
    if (p === "/pc/connect") {
      // 古い PC の接続は、新しい接続の hello が通ったときに閉じる（運用 P002）。ここでは閉じない。
      const pair = new WebSocketPair();
      this.ctx.acceptWebSocket(pair[1], ["pc"]);
      return new Response(null, { status: 101, webSocket: pair[0] });
    }
    if (p === "/__schema") return res(200, { schema: this.schemaVersion() });
    if (p === "/do/pair" && req.method === "POST") return this.pairDevice(req);
    if (p === "/do/op" && req.method === "POST") return this.op(req);
    if (p === "/do/push" && req.method === "PUT") return this.savePush(req);
    let m = /^\/do\/pc\/maps\/([^/]+)$/.exec(p);
    if (m && (req.method === "PUT" || req.method === "DELETE")) return this.putMap(req, m[1]!);
    m = /^\/do\/pc\/images\/([^/]+)\/([^/]+)$/.exec(p);
    if (m && req.method === "PUT") return this.putImage(req, m[1]!, m[2]!);
    if (p === "/do/pub/projects" && req.method === "GET") return this.listPublic();
    m = /^\/do\/pub\/maps\/([^/]+)$/.exec(p);
    if (m && req.method === "POST") return this.getMap(req, m[1]!);
    m = /^\/do\/pub\/images\/([^/]+)\/([^/]+)$/.exec(p);
    if (m && req.method === "GET") return this.getImage(m[1]!, m[2]!);
    return res(404, { code: "NOT_FOUND" });
  }

  // ---- つなぎ込み（IF027・IF033） ----

  private issueCode(): Json {
    const paired = Number(
      this.sql
        .exec("SELECT COUNT(*) AS n FROM relay_devices WHERE pc_id = ? AND state = 'paired'", this.env.PC_ID)
        .one().n,
    );
    if (paired >= MAX_DEVICES) return { code: "DEVICE_LIMIT" };
    const code = randomCode();
    const expires = Date.now() + CODE_TTL_MS;
    this.ctx.storage.transactionSync(() => {
      // 作り直したら前のコードを無効にする（IF027 の repeat）。
      this.sql.exec(
        "UPDATE relay_pairing_codes SET state = 'invalid' WHERE pc_id = ? AND state = 'active'",
        this.env.PC_ID,
      );
      this.sql.exec(
        "DELETE FROM relay_pairing_codes WHERE pc_id = ? AND state <> 'active' AND expires_at < ?",
        this.env.PC_ID,
        Date.now() - 86_400_000,
      );
      this.sql.exec(
        "INSERT INTO relay_pairing_codes (code, pc_id, state, expires_at, failed_attempts) VALUES (?, ?, 'active', ?, 0) ON CONFLICT(code, pc_id) DO UPDATE SET state = 'active', expires_at = excluded.expires_at, failed_attempts = 0",
        code,
        this.env.PC_ID,
        expires,
      );
    });
    return { code, expires_at: expires };
  }

  private async pairDevice(req: Request): Promise<Response> {
    const b = await readJson(req, 1024);
    if (!b) return res(400, { code: "INVALID_INPUT", field: "" });
    const extra = onlyKeys(b, ["code", "device_name"]);
    if (extra) return res(400, { code: "INVALID_INPUT", field: extra });
    if (typeof b.code !== "string" || !/^[0-9]{6}$/.test(b.code))
      return res(400, { code: "INVALID_INPUT", field: "code" });
    const name = typeof b.device_name === "string" ? b.device_name.trim() : "";
    if (name.length < 1 || [...name].length > 40) return res(400, { code: "INVALID_INPUT", field: "device_name" });
    const now = Date.now();
    const active = this.sql
      .exec(
        "SELECT code, expires_at, failed_attempts FROM relay_pairing_codes WHERE pc_id = ? AND state = 'active'",
        this.env.PC_ID,
      )
      .toArray()[0];
    if (!active || Number(active.expires_at) <= now) return res(400, { code: "CODE_INVALID" }); // 期限ちょうどは切れている
    if (active.code !== b.code) {
      const n = Number(active.failed_attempts) + 1;
      this.sql.exec(
        "UPDATE relay_pairing_codes SET failed_attempts = ?, state = CASE WHEN ? >= ? THEN 'invalid' ELSE state END WHERE code = ? AND pc_id = ?",
        n,
        n,
        MAX_FAILED,
        active.code,
        this.env.PC_ID,
      );
      return res(400, { code: "CODE_INVALID" });
    }
    const paired = Number(
      this.sql
        .exec("SELECT COUNT(*) AS n FROM relay_devices WHERE pc_id = ? AND state = 'paired'", this.env.PC_ID)
        .one().n,
    );
    if (paired >= MAX_DEVICES) return res(409, { code: "DEVICE_LIMIT" });
    const deviceId = crypto.randomUUID();
    const tok = token();
    const hash = await sha256Hex(tok);
    this.ctx.storage.transactionSync(() => {
      this.sql.exec(
        "UPDATE relay_pairing_codes SET state = 'used' WHERE code = ? AND pc_id = ?",
        active.code,
        this.env.PC_ID,
      );
      this.sql.exec(
        "INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, paired_at) VALUES (?, ?, ?, ?, 'paired', ?)",
        deviceId,
        this.env.PC_ID,
        hash,
        name,
        now,
      );
    });
    const pc = this.pc();
    if (pc) this.send(pc, { type: "paired", device_id: deviceId, name, paired_at: now });
    return res(200, { device_id: deviceId, device_token: tok });
  }

  // ---- スマホの操作の取り次ぎ（IF031） ----

  private async op(req: Request): Promise<Response> {
    const dev = await this.device(req);
    if (!dev) return res(401, { code: "UNAUTHORIZED" });
    const pc = this.pc();
    if (!pc) return res(503, { code: "PC_OFFLINE" });
    const b = await readJson(req, MAX_MESSAGE);
    if (!b) return res(400, { code: "INVALID_INPUT", field: "" });
    const extra = onlyKeys(b, ["op", "payload", "client_request_id"]);
    if (extra) return res(400, { code: "INVALID_INPUT", field: extra });
    if (typeof b.op !== "string" || !OPS.has(b.op)) return res(400, { code: "INVALID_INPUT", field: "op" });
    if (typeof b.payload !== "object" || b.payload === null || Array.isArray(b.payload)) {
      return res(400, { code: "INVALID_INPUT", field: "payload" });
    }
    if (NEEDS_CLIENT_ID.has(b.op) && (typeof b.client_request_id !== "string" || !UUID.test(b.client_request_id))) {
      return res(400, { code: "INVALID_INPUT", field: "client_request_id" });
    }
    const id = crypto.randomUUID();
    const answer = new Promise<Json | null>((resolve) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        resolve(null);
      }, OP_TIMEOUT_MS);
      this.pending.set(id, { resolve, timer });
    });
    this.send(pc, {
      type: "op",
      id,
      device_id: dev.device_id,
      op: b.op,
      payload: b.payload,
      client_request_id: b.client_request_id ?? null,
    });
    const m = await answer;
    if (!m) return res(504, { code: "RESULT_UNKNOWN" });
    if (m.outcome === "success") return res(200, { result: m.result });
    if (m.outcome === "unpaired_self") {
      // スマホから外したときは、取り次ぎ役が自分でこのスマホを外す（TR029）。PC は自分の devices を外し済み。
      this.revoke(String(dev.device_id));
      return res(200, {});
    }
    return res(409, { code: m.code ?? "FAILED", detail: m.detail ?? null });
  }

  /** スマホを外す。鍵はもう通らず、知らせの届け先も消す。 */
  private revoke(deviceId: string): void {
    this.sql.exec(
      "UPDATE relay_devices SET state = 'revoked', push_subscription_json = NULL WHERE device_id = ? AND pc_id = ?",
      deviceId,
      this.env.PC_ID,
    );
  }

  // ---- 知らせ（IF032・IF034） ----

  private async savePush(req: Request): Promise<Response> {
    const dev = await this.device(req);
    if (!dev) return res(401, { code: "UNAUTHORIZED" });
    const b = await readJson(req, 4096);
    if (!b) return res(400, { code: "INVALID_INPUT", field: "" });
    // 届け先は Android のアプリの FCM のトークン（IF034）。null は届け先を消す。
    const extra = onlyKeys(b, ["fcm_token", "notify_done", "notify_failed"]);
    if (extra) return res(400, { code: "INVALID_INPUT", field: extra });
    const fcm = b.fcm_token;
    if (fcm !== null && (typeof fcm !== "string" || !/^[\w:.-]{20,4096}$/.test(fcm))) {
      return res(400, { code: "INVALID_INPUT", field: "fcm_token" });
    }
    if (typeof b.notify_done !== "boolean") return res(400, { code: "INVALID_INPUT", field: "notify_done" });
    if (typeof b.notify_failed !== "boolean") return res(400, { code: "INVALID_INPUT", field: "notify_failed" });
    this.sql.exec(
      "UPDATE relay_devices SET push_subscription_json = ?, notify_done = ?, notify_failed = ? WHERE device_id = ?",
      typeof fcm === "string" ? JSON.stringify({ fcm_token: fcm }) : null,
      b.notify_done ? 1 : 0,
      b.notify_failed ? 1 : 0,
      dev.device_id,
    );
    return res(200, {});
  }

  private async notify(m: Json): Promise<Json> {
    const extra = onlyKeys(m, ["type", "id", "device_id", "kind", "title", "request_id"]);
    if (
      extra ||
      typeof m.id !== "string" ||
      typeof m.device_id !== "string" ||
      typeof m.title !== "string" ||
      typeof m.request_id !== "string"
    ) {
      return { outcome: "failed", status: 0 };
    }
    if (m.kind !== "done" && m.kind !== "failed") return { outcome: "failed", status: 0 };
    const seen = this.sql.exec("SELECT outcome FROM relay_sent_notifications WHERE id = ?", m.id).toArray()[0];
    if (seen) return JSON.parse(String(seen.outcome)) as Json; // 同じ id は 1 回だけ送る
    const dev = this.sql
      .exec("SELECT * FROM relay_devices WHERE device_id = ? AND pc_id = ?", m.device_id, this.env.PC_ID)
      .toArray()[0];
    let out: Json;
    if (!dev || dev.state !== "paired") out = { outcome: "skipped", reason: "revoked" };
    else if ((m.kind === "done" ? dev.notify_done : dev.notify_failed) !== 1)
      out = { outcome: "skipped", reason: "disabled" };
    else if (!dev.push_subscription_json) out = { outcome: "skipped", reason: "no_subscription" };
    else {
      const sa = parseServiceAccount(this.env.FCM_SERVICE_ACCOUNT);
      const fcmToken = String((JSON.parse(String(dev.push_subscription_json)) as Json).fcm_token);
      const title = [...m.title].slice(0, 100).join(""); // 題は 100 文字で切る
      // 手元の試験（DEV_REPORT=1）だけ、FCM の送り先を偽の受け口に変えられる。
      const base = this.env.DEV_REPORT === "1" && this.env.FCM_BASE ? this.env.FCM_BASE : undefined;
      const r = sa
        ? await sendFcm(sa, fcmToken, { kind: m.kind, title, request_id: m.request_id }, base)
        : { status: 0, unregistered: false };
      if (r.unregistered) {
        this.sql.exec("UPDATE relay_devices SET push_subscription_json = NULL WHERE device_id = ?", m.device_id);
      }
      out = r.status >= 200 && r.status < 300 ? { outcome: "sent" } : { outcome: "failed", status: r.status };
    }
    // 送れなかったものは記録せず、PC が pending_notifications から送り直せるようにする。
    if (out.outcome !== "failed") {
      this.sql.exec("DELETE FROM relay_sent_notifications WHERE at < ?", Date.now() - 7 * 86_400_000);
      this.sql.exec(
        "INSERT OR REPLACE INTO relay_sent_notifications (id, outcome, at) VALUES (?, ?, ?)",
        m.id,
        JSON.stringify(out),
        Date.now(),
      );
    }
    return out;
  }

  // ---- 公開の情報（IF030・IF035・IF036・IF039） ----

  private async putMap(req: Request, slug: string): Promise<Response> {
    if (!SLUG.test(slug)) return res(400, { code: "FAILED", field: "slug" });
    if (req.method === "DELETE") {
      this.ctx.storage.transactionSync(() => {
        for (const t of ["relay_public_images", "relay_passphrase_attempts", "relay_public_maps"])
          this.sql.exec(`DELETE FROM ${t} WHERE slug = ?`, slug);
      });
      return res(200, {});
    }
    const b = await readJson(req, MAX_MESSAGE);
    if (!b) return res(400, { code: "FAILED", field: "" });
    const extra = onlyKeys(b, ["revision", "viewer", "passphrase", "map"]);
    if (extra) return res(400, { code: "FAILED", field: extra });
    if (!Number.isSafeInteger(b.revision) || (b.revision as number) < 1)
      return res(400, { code: "FAILED", field: "revision" });
    const cur = this.sql.exec("SELECT revision FROM relay_public_maps WHERE slug = ?", slug).toArray()[0];
    if (cur && Number(cur.revision) > (b.revision as number))
      return res(409, { code: "STALE", revision: Number(cur.revision) });
    if (b.viewer !== "link" && b.viewer !== "passphrase") return res(400, { code: "FAILED", field: "viewer" });
    let pass: string | null = null;
    if (b.viewer === "passphrase") {
      const p = b.passphrase as Passphrase | null;
      if (
        !p ||
        !/^[0-9a-f]{32}$/.test(p.salt) ||
        !HEX64.test(p.hash) ||
        !Number.isSafeInteger(p.iterations) ||
        p.iterations < 1000 ||
        p.iterations > MAX_PBKDF2_ITERATIONS
      ) {
        return res(400, { code: "FAILED", field: "passphrase" });
      }
      pass = JSON.stringify({ salt: p.salt, iterations: p.iterations, hash: p.hash });
    } else if (b.passphrase !== null && b.passphrase !== undefined)
      return res(400, { code: "FAILED", field: "passphrase" });
    if (typeof b.map !== "object" || b.map === null) return res(400, { code: "FAILED", field: "map" });
    const wanted = mapImages(b.map as Json);
    if (!wanted) return res(400, { code: "FAILED", field: "map" });
    const have = new Set(
      this.sql
        .exec("SELECT image_hash FROM relay_public_images WHERE slug = ?", slug)
        .toArray()
        .map((r) => String(r.image_hash)),
    );
    // 画像は先に PUT_IMAGE で置いたものに限る（IF030）。
    const missing = [...wanted].find((h) => !have.has(h));
    if (missing) return res(400, { code: "FAILED", field: "map", image_hash: missing });
    this.ctx.storage.transactionSync(() => {
      this.sql.exec(
        "INSERT INTO relay_public_maps (slug, pc_id, revision, viewer, passphrase_json, map_json, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(slug) DO UPDATE SET revision = excluded.revision, viewer = excluded.viewer, passphrase_json = excluded.passphrase_json, map_json = excluded.map_json, updated_at = excluded.updated_at",
        slug,
        this.env.PC_ID,
        b.revision,
        b.viewer,
        pass,
        JSON.stringify(b.map),
        Date.now(),
      );
      // 新しい map が指さない画像を消す（T020）。消さないと Durable Object の保管を使い続ける。
      for (const h of have)
        if (!wanted.has(h)) this.sql.exec("DELETE FROM relay_public_images WHERE slug = ? AND image_hash = ?", slug, h);
    });
    return res(200, { revision: b.revision });
  }

  private async putImage(req: Request, slug: string, hash: string): Promise<Response> {
    if (!SLUG.test(slug) || !HEX64.test(hash)) return res(400, { code: "FAILED" });
    if (req.headers.get("Content-Type") !== "image/jpeg") return res(400, { code: "FAILED", field: "content_type" });
    const bytes = new Uint8Array(await req.arrayBuffer());
    if (bytes.length < 1 || bytes.length > MAX_IMAGE) return res(400, { code: "FAILED", field: "image" });
    const got = [...new Uint8Array(await crypto.subtle.digest("SHA-256", bytes))]
      .map((x) => x.toString(16).padStart(2, "0"))
      .join("");
    if (got !== hash) return res(400, { code: "FAILED", field: "image_hash" });
    this.sql.exec(
      "INSERT OR IGNORE INTO relay_public_images (slug, image_hash, content_type, bytes, created_at) VALUES (?, ?, 'image/jpeg', ?, ?)",
      slug,
      hash,
      bytes,
      Date.now(),
    );
    return res(200, { image_hash: hash });
  }

  private listPublic(): Response {
    const rows = this.sql
      .exec("SELECT slug, map_json FROM relay_public_maps WHERE viewer = 'link' ORDER BY updated_at DESC")
      .toArray();
    return res(200, {
      projects: rows.map((r) => {
        const m = JSON.parse(String(r.map_json)) as { name?: string; videos?: unknown[] };
        return { slug: r.slug, name: m.name ?? "", video_count: m.videos?.length ?? 0 };
      }),
    });
  }

  private async getMap(req: Request, slug: string): Promise<Response> {
    if (!SLUG.test(slug)) return res(404, { code: "NOT_FOUND" });
    const row = this.sql.exec("SELECT * FROM relay_public_maps WHERE slug = ?", slug).toArray()[0];
    if (!row) return res(404, { code: "NOT_FOUND" });
    if (row.viewer === "link") return res(200, { map: JSON.parse(String(row.map_json)) });
    const b = (await readJson(req, 1024)) ?? {};
    const extra = onlyKeys(b, ["passphrase"]);
    if (extra) return res(400, { code: "INVALID_INPUT", field: extra });
    if (typeof b.passphrase !== "string" || b.passphrase === "") return res(401, { code: "PASSPHRASE_REQUIRED" });
    const client = await sha256Hex(req.headers.get("CF-Connecting-IP") ?? "unknown");
    const now = Date.now();
    const att = this.sql
      .exec("SELECT * FROM relay_passphrase_attempts WHERE slug = ? AND client_key = ?", slug, client)
      .toArray()[0];
    if (att?.locked_until && Number(att.locked_until) > now)
      return res(429, { code: "RATE_LIMITED", retry_at: Number(att.locked_until) });
    const ok = await checkPassphrase(b.passphrase, JSON.parse(String(row.passphrase_json)) as Passphrase);
    if (ok) {
      this.sql.exec("DELETE FROM relay_passphrase_attempts WHERE slug = ? AND client_key = ?", slug, client);
      return res(200, { map: JSON.parse(String(row.map_json)) });
    }
    // 止める期限が過ぎていたら数え直す。5 回目の間違いで今から 15 分止める（D012）。
    const prev = att && !(att.locked_until && Number(att.locked_until) <= now) ? Number(att.failed_count) : 0;
    const n = prev + 1;
    const lockedUntil = n >= MAX_FAILED ? now + LOCK_MS : null;
    this.sql.exec(
      "INSERT INTO relay_passphrase_attempts (slug, client_key, failed_count, locked_until, updated_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT(slug, client_key) DO UPDATE SET failed_count = excluded.failed_count, locked_until = excluded.locked_until, updated_at = excluded.updated_at",
      slug,
      client,
      Math.min(n, MAX_FAILED),
      lockedUntil,
      now,
    );
    return Response.json(
      { code: lockedUntil ? "RATE_LIMITED" : "WRONG_PASSPHRASE" },
      { status: lockedUntil ? 429 : 401 },
    );
  }

  private getImage(slug: string, hash: string): Response {
    if (!SLUG.test(slug) || !HEX64.test(hash)) return res(404, { code: "NOT_FOUND" });
    const row = this.sql
      .exec("SELECT bytes FROM relay_public_images WHERE slug = ? AND image_hash = ?", slug, hash)
      .toArray()[0];
    if (!row) return res(404, { code: "NOT_FOUND" });
    return new Response(row.bytes as ArrayBuffer, {
      headers: { "Content-Type": "image/jpeg", "Cache-Control": "public, max-age=31536000, immutable" },
    });
  }

  // ---- PC との接続（IF029） ----

  override async webSocketMessage(ws: WebSocket, raw: string | ArrayBuffer): Promise<void> {
    const size = typeof raw === "string" ? raw.length : raw.byteLength;
    if (size > MAX_MESSAGE) return void ws.close(1009, "too big");
    let msg: Json;
    try {
      msg = JSON.parse(typeof raw === "string" ? raw : new TextDecoder().decode(raw)) as Json;
    } catch {
      return void ws.close(1007, "bad json");
    }
    const attached = ws.deserializeAttachment() as { hello?: boolean } | null;
    if (!attached?.hello) {
      if (msg.type !== "hello") return void ws.close(1008, "hello first");
      if (msg.pc_id !== this.env.PC_ID) {
        this.send(ws, { type: "rejected", code: "UNAUTHORIZED" });
        return void ws.close(1008, "unauthorized");
      }
      if (msg.protocol_version !== PROTOCOL_VERSION) {
        this.send(ws, { type: "rejected", code: "VERSION_MISMATCH" });
        return void ws.close(1008, "version");
      }
      ws.serializeAttachment({ hello: true });
      // 同じ鍵の前の接続を閉じる（運用 P002）。新しい接続が hello を通してから閉じるので、形の違う接続では切れない。
      for (const old of this.ctx.getWebSockets("pc")) if (old !== ws) old.close(1012, "replaced");
      this.send(ws, { type: "hello_ok", protocol_version: PROTOCOL_VERSION, devices: this.devices() });
      return;
    }
    switch (msg.type) {
      case "op_result": {
        const p = this.pending.get(String(msg.id));
        if (p) {
          clearTimeout(p.timer);
          this.pending.delete(String(msg.id));
          p.resolve(msg);
        }
        return;
      }
      case "issue_code":
        return this.send(ws, { type: "issue_code_result", id: msg.id, ...this.issueCode() });
      case "revoke_device":
        this.revoke(String(msg.device_id));
        return this.send(ws, { type: "device_revoked", id: msg.id, device_id: msg.device_id });
      case "notify":
        return this.send(ws, { type: "notify_result", id: msg.id, ...(await this.notify(msg)) });
      default:
        console.log("未知の type を無視した", msg.type); // 未知の type は記録して無視する（IF029）
    }
  }

  override async webSocketClose(ws: WebSocket, code: number): Promise<void> {
    // 1005（番号なし）・1006（異常な切断）は送り返せない番号なので、1000 で閉じる。
    ws.close(code === 1005 || code === 1006 ? 1000 : code, "closing");
  }
}
