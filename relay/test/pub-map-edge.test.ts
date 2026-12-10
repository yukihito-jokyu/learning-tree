import { env, exports } from "cloudflare:workers";
import { runInDurableObject } from "cloudflare:test";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const base = "https://relay.test";

// 合言葉を、塩 00112233…ff・1,000回の PBKDF2（SHA-256）にした値（pub-map.test.ts と同じ）
const passphrase = {
  salt: "00112233445566778899aabbccddeeff",
  iterations: 1000,
  hash: "8b117fec8777190566c5fe62f00a3aa8c1e0e34da578d9b1a749d9b637421722",
};

const map = { name: "Go標準パッケージ", videos: [] };

// テストごとに別の slug を使い、置いた表と数えた間違いが他のテストに響かないようにする
let slugCounter = 0;
function newSlug(): string {
  slugCounter += 1;
  return `e${String(slugCounter).padStart(11, "0")}`;
}

async function putMap(slug: string, viewer: "link" | "passphrase"): Promise<void> {
  const response = await exports.default.fetch(`${base}/pc/maps/${slug}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${pcKey}` },
    body: JSON.stringify({ revision: 1, viewer, passphrase: viewer === "link" ? null : passphrase, map }),
  });
  expect(response.status).toBe(200);
}

// 見る人の住所は CF-Connecting-IP で渡す（Cloudflare が付ける見出し）
function getMap(slug: string, body: unknown, ip = "192.0.2.1"): Promise<Response> {
  return exports.default.fetch(`${base}/pub/maps/${slug}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "CF-Connecting-IP": ip },
    body: typeof body === "string" ? body : JSON.stringify(body),
  });
}

function countAttempts(slug: string): Promise<number> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    const [row] = state.storage.sql
      .exec<{ n: number }>("SELECT count(*) AS n FROM relay_passphrase_attempts WHERE slug = ?", slug)
      .toArray();
    return row?.n ?? 0;
  });
}

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

function attemptRow(slug: string) {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    return state.storage.sql
      .exec<{ client_key: string; failed_count: number }>(
        "SELECT client_key, failed_count FROM relay_passphrase_attempts WHERE slug = ?",
        slug,
      )
      .toArray();
  });
}

describe("POST /pub/maps/{slug} の境目", () => {
  it("止める期限と同じ時刻は期限切れとして扱い、照合を通す", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const clientKey = await sha256Hex("192.0.2.9");
    const lockedUntil = 1_000_000;
    const answers = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance, state) => {
      state.storage.sql.exec(
        "INSERT INTO relay_passphrase_attempts (slug, client_key, failed_count, locked_until, updated_at) VALUES (?, ?, 5, ?, 0)",
        slug,
        clientKey,
        lockedUntil,
      );
      const before = instance.findViewerMap(slug, clientKey, lockedUntil - 1);
      const atLimit = instance.findViewerMap(slug, clientKey, lockedUntil);
      const recorded = instance.recordPassphraseAttempt({
        slug,
        clientKey,
        passphraseJson: JSON.stringify(passphrase),
        matched: true,
        now: lockedUntil,
      });
      return { before, atLimit, recorded };
    });
    expect(answers.before).toMatchObject({ ok: true, value: { locked: true } });
    expect(answers.atLimit).toMatchObject({ ok: true, value: { locked: false } });
    expect(answers.recorded.ok).toBe(true);
  });

  it.each([
    { name: "本文がちょうど1KiBなら照合して間違いに数える", bytes: 1024, wantStatus: 403, wantCount: 1 },
    { name: "本文が1KiBを1バイト超えるなら INVALID_INPUT で数えない", bytes: 1025, wantStatus: 400, wantCount: 0 },
  ])("$name", async ({ bytes, wantStatus, wantCount }) => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const json = JSON.stringify({ passphrase: "wrongwrong22" });
    const response = await getMap(slug, json + " ".repeat(bytes - json.length));
    expect(response.status).toBe(wantStatus);
    expect(await countAttempts(slug)).toBe(wantCount);
  });

  it("CF-Connecting-IP が無ければ、空の文字列のハッシュを1つの住所として数える", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const response = await exports.default.fetch(`${base}/pub/maps/${slug}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ passphrase: "wrongwrong22" }),
    });
    expect(response.status).toBe(403);
    expect(await attemptRow(slug)).toStrictEqual([{ client_key: await sha256Hex(""), failed_count: 1 }]);
  });

  it("照合の間に公開をやめたら NOT_FOUND を返し、間違いの行を残さない", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const clientKey = await sha256Hex("192.0.2.10");
    const recorded = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance) => {
      instance.deleteMap(slug, 2);
      return instance.recordPassphraseAttempt({
        slug,
        clientKey,
        passphraseJson: JSON.stringify(passphrase),
        matched: false,
        now: Date.now(),
      });
    });
    expect(recorded).toStrictEqual({ ok: false, code: "NOT_FOUND" });
    expect(await countAttempts(slug)).toBe(0);
  });

  it("照合の間に見る人を link に変えたら、間違えていても数えずに今のマップを返す", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const clientKey = await sha256Hex("192.0.2.12");
    const recorded = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance) => {
      instance.putMap(slug, { revision: 2, viewer: "link", passphrase: null, map }, Date.now());
      return instance.recordPassphraseAttempt({
        slug,
        clientKey,
        passphraseJson: JSON.stringify(passphrase),
        matched: false,
        now: Date.now(),
      });
    });
    expect(recorded).toStrictEqual({ ok: true, value: { mapJson: JSON.stringify(map) } });
    expect(await countAttempts(slug)).toBe(0);
  });

  it("照合の間に合言葉を作り直したら、古い合言葉では通さず、間違いにも数えない", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const clientKey = await sha256Hex("192.0.2.11");
    const recorded = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance) => {
      return instance.recordPassphraseAttempt({
        slug,
        clientKey,
        passphraseJson: JSON.stringify({ ...passphrase, salt: "f".repeat(32) }),
        matched: true,
        now: Date.now(),
      });
    });
    expect(recorded).toStrictEqual({ ok: false, code: "WRONG_PASSPHRASE" });
    expect(await countAttempts(slug)).toBe(0);
  });
});

// よそのページは、前の問い合わせ（CORS）なしで text/plain の POST を送らせられる。application/json でなければ断り、数えない
function postWithType(slug: string, contentType: string | undefined): Promise<Response> {
  return exports.default.fetch(`${base}/pub/maps/${slug}`, {
    method: "POST",
    headers:
      contentType === undefined
        ? { "CF-Connecting-IP": "192.0.2.20" }
        : { "Content-Type": contentType, "CF-Connecting-IP": "192.0.2.20" },
    body: JSON.stringify({ passphrase: "wrongwrong22" }),
  });
}

describe("POST /pub/maps/{slug} の Content-Type", () => {
  it.each([
    { name: "text/plain", contentType: "text/plain;charset=UTF-8" },
    { name: "フォームの形", contentType: "application/x-www-form-urlencoded" },
    { name: "Content-Type が無い", contentType: undefined },
    { name: "application/json に似た別の型", contentType: "application/jsonp" },
  ])("$name ときは INVALID_INPUT で断り、間違いに数えない", async ({ contentType }) => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const response = await postWithType(slug, contentType);
    expect(response.status).toBe(400);
    expect(await response.json()).toStrictEqual({ code: "INVALID_INPUT", field: "content_type" });
    expect(await countAttempts(slug)).toBe(0);
  });

  it("誰でも見られるマップでも、application/json でなければ INVALID_INPUT にする", async () => {
    const slug = newSlug();
    await putMap(slug, "link");
    const response = await postWithType(slug, "text/plain");
    expect(response.status).toBe(400);
  });

  it("slug の有無を先に見る。無い slug は Content-Type が違っても NOT_FOUND", async () => {
    const response = await postWithType(newSlug(), "text/plain");
    expect(response.status).toBe(404);
  });

  it("charset などの引数と大文字は許し、照合して数える", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const response = await postWithType(slug, "Application/JSON; charset=utf-8");
    expect(response.status).toBe(403);
    expect(await countAttempts(slug)).toBe(1);
  });
});
