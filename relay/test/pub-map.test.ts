import { env, exports } from "cloudflare:workers";
import { runInDurableObject } from "cloudflare:test";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const base = "https://relay.test";

// 合言葉「abcdefgh2345」を、塩 00112233…ff・1,000回の PBKDF2（SHA-256）にした値（Python の hashlib.pbkdf2_hmac で作った。
// PC の publication.NewPassphrase と同じ計算）
const plain = "abcdefgh2345";
const passphrase = {
  salt: "00112233445566778899aabbccddeeff",
  iterations: 1000,
  hash: "8b117fec8777190566c5fe62f00a3aa8c1e0e34da578d9b1a749d9b637421722",
};
// 同じ合言葉と塩で、PC が使う 100,000 回（設計書の判断「合言葉はPCアプリが自動で作る」）
const passphrase100k = {
  ...passphrase,
  iterations: 100_000,
  hash: "02eb88dc8ab1cb3ad21a90e1acc8cae1020eae5ca7782177487dc1a23e88d0cc",
};

// 5回目の間違いで、今 + 900000 ミリ秒まで止める（設計書「マップの情報を取る」の検査順）
const lockMs = 900_000;

const map = {
  name: "Go標準パッケージ",
  videos: [
    {
      id: "11111111-2222-4333-8444-555555555551",
      title: "第3回 io",
      parent_video_id: null,
      cut_time_ms: null,
      term: null,
      duration_ms: 504_000,
      youtube_video_id: "abcdefghijk",
      start_image_hash: null,
      cut_image_hash: null,
    },
  ],
};

// テストごとに別の slug を使い、置いた表と数えた間違いが他のテストに響かないようにする
let slugCounter = 0;
function newSlug(): string {
  slugCounter += 1;
  return `m${String(slugCounter).padStart(11, "0")}`;
}

async function putMap(slug: string, viewer: "link" | "passphrase", phrase = passphrase): Promise<void> {
  const response = await exports.default.fetch(`${base}/pc/maps/${slug}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${pcKey}` },
    body: JSON.stringify({ revision: 1, viewer, passphrase: viewer === "link" ? null : phrase, map }),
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

async function expectAnswer(response: Response, wantStatus: number, wantBody: unknown): Promise<void> {
  expect(response.status).toBe(wantStatus);
  expect(response.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
  expect(await response.json()).toStrictEqual(wantBody);
}

// 窓口を通さずに、数えた間違いの止める期限を過去にする（15分を待たずに、期限の後を確かめるため）
async function expireLocks(slug: string): Promise<void> {
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    state.storage.sql.exec(
      "UPDATE relay_passphrase_attempts SET locked_until = ? WHERE slug = ? AND locked_until IS NOT NULL",
      Date.now() - 1,
      slug,
    );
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

// 同じ住所から違う合言葉を times 回、1回ずつ順に送り、答えの状態の番号を返す（数える順を確かめるので並べて送らない）
async function sendWrong(slug: string, times: number): Promise<number[]> {
  if (times === 0) {
    return [];
  }
  const response = await getMap(slug, { passphrase: "wrongwrong22" });
  return [response.status, ...(await sendWrong(slug, times - 1))];
}

describe("POST /pub/maps/{slug}", () => {
  it("誰でも見られるプロジェクトは、合言葉を送っても送らなくても置いた map を返す", async () => {
    const slug = newSlug();
    await putMap(slug, "link");
    await expectAnswer(await getMap(slug, {}), 200, { map });
    await expectAnswer(await getMap(slug, { passphrase: "なんでも" }), 200, { map });
    await expectAnswer(await getMap(slug, { passphrase: null }), 200, { map });
  });

  it.each([
    { name: "合言葉を送らない", body: {} },
    { name: "合言葉が null", body: { passphrase: null } },
    { name: "合言葉が空", body: { passphrase: "" } },
  ])("合言葉の要るプロジェクトで、$name ときは PASSPHRASE_REQUIRED を返す", async ({ body }) => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await expectAnswer(await getMap(slug, body), 401, { code: "PASSPHRASE_REQUIRED" });
  });

  it("合言葉なし、違う合言葉、正しい合言葉の順に送ると、PASSPHRASE_REQUIRED・WRONG_PASSPHRASE・map を返す（確認条件 C024）", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await expectAnswer(await getMap(slug, {}), 401, { code: "PASSPHRASE_REQUIRED" });
    await expectAnswer(await getMap(slug, { passphrase: "wrongwrong22" }), 403, { code: "WRONG_PASSPHRASE" });
    await expectAnswer(await getMap(slug, { passphrase: plain }), 200, { map });
  });

  it("PC と同じ 100,000 回の PBKDF2 の合言葉も照合できる", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase", passphrase100k);
    await expectAnswer(await getMap(slug, { passphrase: plain }), 200, { map });
  });

  it("同じ住所から5回間違えると15分の間は正しくても RATE_LIMITED にし、別の住所はすぐ見られ、期限の後は数え直す（確認条件 C043）", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    expect(await sendWrong(slug, 4)).toStrictEqual([403, 403, 403, 403]);
    await expectAnswer(await getMap(slug, { passphrase: "wrongwrong22" }), 429, { code: "RATE_LIMITED" });
    await expectAnswer(await getMap(slug, { passphrase: plain }), 429, { code: "RATE_LIMITED" });
    await expectAnswer(await getMap(slug, { passphrase: plain }, "192.0.2.2"), 200, { map });

    await expireLocks(slug);
    // 期限の後は0から数え直すので、1回間違えても止めない
    await expectAnswer(await getMap(slug, { passphrase: "wrongwrong22" }), 403, { code: "WRONG_PASSPHRASE" });
    await expectAnswer(await getMap(slug, { passphrase: plain }), 200, { map });
  });
});

describe("POST /pub/maps/{slug} の合言葉の間違いの記録", () => {
  it("止める期限は5回目の間違いの時刻 + 900000 ミリ秒にする", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const before = Date.now();
    await sendWrong(slug, 5);
    const after = Date.now();
    const row = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
      return state.storage.sql
        .exec<{ failed_count: number; locked_until: number | null; client_key: string }>(
          "SELECT failed_count, locked_until, client_key FROM relay_passphrase_attempts WHERE slug = ?",
          slug,
        )
        .toArray()[0];
    });
    expect(row?.failed_count).toBe(5);
    expect(row?.locked_until).toBeGreaterThanOrEqual(before + lockMs);
    expect(row?.locked_until).toBeLessThanOrEqual(after + lockMs);
    // 住所そのものは置かず、SHA-256 の16進64文字だけを置く
    expect(row?.client_key).toMatch(/^[0-9a-f]{64}$/u);
    expect(row?.client_key).not.toContain("192.0.2.1");
  });

  it("正しい合言葉で数えた間違いを消す", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await getMap(slug, { passphrase: "wrongwrong22" });
    expect(await countAttempts(slug)).toBe(1);
    await expectAnswer(await getMap(slug, { passphrase: plain }), 200, { map });
    expect(await countAttempts(slug)).toBe(0);
  });

  it("公開をやめると、その slug の数えた間違いを全て消す", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await getMap(slug, { passphrase: "wrongwrong22" });
    await getMap(slug, { passphrase: "wrongwrong22" }, "192.0.2.2");
    expect(await countAttempts(slug)).toBe(2);
    const deleted = await exports.default.fetch(`${base}/pc/maps/${slug}?revision=2`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${pcKey}` },
    });
    expect(deleted.status).toBe(200);
    expect(await countAttempts(slug)).toBe(0);
  });

  it.each([
    { name: "置いていない slug", slug: "zzzzzzzzzzzz" },
    { name: "形の違う slug", slug: "ABC" },
  ])("$name ときは NOT_FOUND を返す", async ({ slug }) => {
    await expectAnswer(await getMap(slug, {}), 404, { code: "NOT_FOUND" });
  });

  it("公開をやめたプロジェクトは NOT_FOUND を返す", async () => {
    const slug = newSlug();
    await putMap(slug, "link");
    await exports.default.fetch(`${base}/pc/maps/${slug}?revision=2`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${pcKey}` },
    });
    await expectAnswer(await getMap(slug, {}), 404, { code: "NOT_FOUND" });
  });

  it("止めている間でも、合言葉を送らなければ先に PASSPHRASE_REQUIRED を返す（検査順は合言葉の要否が先）", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await sendWrong(slug, 5);
    await expectAnswer(await getMap(slug, {}), 401, { code: "PASSPHRASE_REQUIRED" });
  });

  it.each([
    { name: "未知のキー", body: { passphrase: plain, extra: 1 }, field: "" },
    { name: "合言葉が文字列でない", body: { passphrase: 1 }, field: "passphrase" },
    { name: "合言葉が長すぎる", body: { passphrase: "a".repeat(65) }, field: "passphrase" },
    { name: "JSON でない", body: "合言葉", field: "" },
  ])("$name ときは INVALID_INPUT を返し、間違いに数えない", async ({ body, field }) => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    await expectAnswer(await getMap(slug, body), 400, { code: "INVALID_INPUT", field });
    expect(await countAttempts(slug)).toBe(0);
  });

  it("置いていない slug で本文の形も違えば、先の検査の NOT_FOUND を返す（検査順は slug の有無が先）", async () => {
    await expectAnswer(await getMap("yyyyyyyyyyyy", { extra: 1 }), 404, { code: "NOT_FOUND" });
  });

  it("誰でも見られるプロジェクトでも、未知のキーは INVALID_INPUT で断る", async () => {
    const slug = newSlug();
    await putMap(slug, "link");
    await expectAnswer(await getMap(slug, { extra: 1 }), 400, { code: "INVALID_INPUT", field: "" });
  });

  it("POST でなければ METHOD_NOT_ALLOWED を返す", async () => {
    const response = await exports.default.fetch(`${base}/pub/maps/${newSlug()}`);
    expect(response.status).toBe(405);
  });
});

// 窓口を通さずに、誰でも見られる公開の情報を map_json のまま置く（PC からは置けない大きさと壊れた値を置くため）
async function putRawLinkMap(slug: string, mapJson: string): Promise<void> {
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    state.storage.sql.exec(
      `INSERT INTO relay_public_maps (slug, pc_id, revision, viewer, passphrase_json, map_json, updated_at)
       VALUES (?, ?, 1, 'link', NULL, ?, 0)`,
      slug,
      env.PC_ID,
      mapJson,
    );
  });
}

// 答えの全体（{"map":…}）が bytes バイトになる map_json
function mapJsonForBytes(bytes: number): string {
  const empty = JSON.stringify({ map: { name: "", videos: [] } });
  return JSON.stringify({ name: "a".repeat(bytes - new TextEncoder().encode(empty).byteLength), videos: [] });
}

describe("POST /pub/maps/{slug} の答えの上限と並べて送ったとき", () => {
  it.each([
    { name: "答えがちょうど1MiBなら返す", bytes: 1_048_576, wantStatus: 200 },
    { name: "答えが1MiBを1バイト超えるなら FAILED を返す", bytes: 1_048_577, wantStatus: 400 },
  ])("$name", async ({ bytes, wantStatus }) => {
    const slug = newSlug();
    await putRawLinkMap(slug, mapJsonForBytes(bytes));
    const response = await getMap(slug, {});
    expect(response.status).toBe(wantStatus);
    const body = await response.text();
    if (wantStatus === 200) {
      expect(new TextEncoder().encode(body).byteLength).toBe(bytes);
    } else {
      expect(JSON.parse(body)).toStrictEqual({ code: "FAILED" });
    }
  });

  it("置いた map_json を読めなければ FAILED を返す", async () => {
    const slug = newSlug();
    await putRawLinkMap(slug, "壊れた map_json");
    await expectAnswer(await getMap(slug, {}), 400, { code: "FAILED" });
  });

  it("同じ住所から違う合言葉を10回並べて送っても、通る間違いは4回までで、5回目で止める", async () => {
    const slug = newSlug();
    await putMap(slug, "passphrase");
    const responses = await Promise.all(Array.from({ length: 10 }, () => getMap(slug, { passphrase: "wrongwrong22" })));
    const statuses = responses.map((response) => response.status);
    expect(statuses.filter((status) => status === 403)).toHaveLength(4);
    expect(statuses.filter((status) => status === 429)).toHaveLength(6);
    const row = await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
      return state.storage.sql
        .exec<{ failed_count: number }>("SELECT failed_count FROM relay_passphrase_attempts WHERE slug = ?", slug)
        .toArray()[0];
    });
    expect(row?.failed_count).toBe(5);
  });
});
