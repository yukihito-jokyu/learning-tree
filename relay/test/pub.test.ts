import { env, exports } from "cloudflare:workers";
import { runInDurableObject } from "cloudflare:test";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const base = "https://relay.test";
// 応答は1MiB以下（設計書「公開中のプロジェクトの一覧を取る」の最大サイズ）
const maxListBytes = 1_048_576;

const passphrase = { salt: "0".repeat(32), iterations: 1000, hash: "0".repeat(64) };

function video(id: string): Record<string, unknown> {
  return {
    id,
    title: "Go の chan",
    parent_video_id: null,
    cut_time_ms: null,
    term: null,
    duration_ms: 60_000,
    youtube_video_id: "abcdefghijk",
    start_image_hash: null,
    cut_image_hash: null,
  };
}

const videoIds = ["11111111-2222-4333-8444-555555555551", "11111111-2222-4333-8444-555555555552"];

function putMap(slug: string, name: string, videoCount: number, viewer: "link" | "passphrase"): Promise<Response> {
  const body = {
    revision: 1,
    viewer,
    passphrase: viewer === "link" ? null : passphrase,
    map: { name, videos: videoIds.slice(0, videoCount).map((id) => video(id)) },
  };
  return exports.default.fetch(`${base}/pc/maps/${slug}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${pcKey}` },
    body: JSON.stringify(body),
  });
}

function deleteMap(slug: string): Promise<Response> {
  return exports.default.fetch(`${base}/pc/maps/${slug}?revision=2`, {
    method: "DELETE",
    headers: { Authorization: `Bearer ${pcKey}` },
  });
}

function listProjects(query = ""): Promise<Response> {
  return exports.default.fetch(`${base}/pub/projects${query}`);
}

// 窓口を通さずに、表の行を全て消してから、誰でも見られる公開の情報を mapJsons の数だけ置く（PC から置くと時間がかかる数と、
// PC からは置けない壊れた map_json を置くため）
function replaceLinkRows(storage: DurableObjectStorage, mapJsons: readonly string[]): void {
  const q = `
    INSERT INTO relay_public_maps (slug, pc_id, revision, viewer, passphrase_json, map_json, updated_at)
    VALUES (?, ?, 1, 'link', NULL, ?, 0)
  `;
  storage.transactionSync(() => {
    storage.sql.exec("DELETE FROM relay_public_maps");
    for (const [index, mapJson] of mapJsons.entries()) {
      storage.sql.exec(q, `z${String(index).padStart(11, "0")}`, env.PC_ID, mapJson);
    }
  });
}

// 答えの全体が bytes バイトになる名前の並び。名前が「あ」100文字の行を並べ、最後の1行の名前の長さで合わせる
function namesForBytes(bytes: number): string[] {
  const names = Array.from({ length: 2990 }, () => "あ".repeat(100));
  const rows = [...names, ""].map((name, index) => ({
    name,
    slug: `z${String(index).padStart(11, "0")}`,
    video_count: 0,
  }));
  const withoutLast = new TextEncoder().encode(JSON.stringify({ projects: rows })).byteLength;
  return [...names, "a".repeat(bytes - withoutLast)];
}

// テストは上から順に動き、同じファイルの中では表を共有する
describe("GET /pub/projects", () => {
  it("公開中のプロジェクトが無ければ空の一覧を返す", async () => {
    const response = await listProjects();
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({ projects: [] });
  });

  it("誰でも見られるプロジェクトだけを、名前・slug・動画の本数で名前の順に返し、合言葉の要るものは載せない", async () => {
    const puts = await Promise.all([
      putMap("bbbbbbbbbbbb", "線形代数", 1, "link"),
      putMap("aaaaaaaaaaaa", "Go標準パッケージ", 2, "link"),
      putMap("cccccccccccc", "合言葉の要るもの", 1, "passphrase"),
      putMap("dddddddddddd", "動画の無いもの", 0, "link"),
    ]);
    expect(puts.map((put) => put.status)).toStrictEqual([200, 200, 200, 200]);

    const response = await listProjects();
    expect(response.status).toBe(200);
    expect(response.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
    expect(await response.json()).toStrictEqual({
      projects: [
        { name: "Go標準パッケージ", slug: "aaaaaaaaaaaa", video_count: 2 },
        { name: "動画の無いもの", slug: "dddddddddddd", video_count: 0 },
        { name: "線形代数", slug: "bbbbbbbbbbbb", video_count: 1 },
      ],
    });
  });

  it("公開をやめたプロジェクトと、合言葉の要るものに変えたプロジェクトは載せない", async () => {
    expect((await deleteMap("dddddddddddd")).status).toBe(200);
    const changed = await exports.default.fetch(`${base}/pc/maps/bbbbbbbbbbbb`, {
      method: "PUT",
      headers: { Authorization: `Bearer ${pcKey}` },
      body: JSON.stringify({ revision: 2, viewer: "passphrase", passphrase, map: { name: "線形代数", videos: [] } }),
    });
    expect(changed.status).toBe(200);

    const response = await listProjects();
    expect(await response.json()).toStrictEqual({
      projects: [{ name: "Go標準パッケージ", slug: "aaaaaaaaaaaa", video_count: 2 }],
    });
  });

  it("クエリの文字列は無視する", async () => {
    const response = await listProjects("?viewer=passphrase&limit=0");
    expect(response.status).toBe(200);
    expect(await response.json()).toStrictEqual({
      projects: [{ name: "Go標準パッケージ", slug: "aaaaaaaaaaaa", video_count: 2 }],
    });
  });

  it("GET でなければ METHOD_NOT_ALLOWED を返す", async () => {
    const response = await exports.default.fetch(`${base}/pub/projects`, { method: "POST" });
    expect(response.status).toBe(405);
    expect(await response.json()).toStrictEqual({ code: "METHOD_NOT_ALLOWED" });
  });

  it.each([
    { name: "答えがちょうど1MiBなら返す", bytes: maxListBytes, wantStatus: 200 },
    { name: "答えが1MiBを1バイト超えるなら FAILED を返す", bytes: maxListBytes + 1, wantStatus: 400 },
  ])("$name", async ({ bytes, wantStatus }) => {
    const mapJsons = namesForBytes(bytes).map((name) => JSON.stringify({ name, videos: [] }));
    await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
      replaceLinkRows(state.storage, mapJsons);
    });
    const response = await listProjects();
    expect(response.status).toBe(wantStatus);
    const body = await response.text();
    if (wantStatus === 200) {
      expect(new TextEncoder().encode(body).byteLength).toBe(bytes);
    } else {
      expect(JSON.parse(body)).toStrictEqual({ code: "FAILED" });
    }
  });

  it("公開の情報を読めなければ、Durable Object は FAILED を返し、窓口は FAILED を返す", async () => {
    const stub = env.RELAY.getByName(env.PC_ID);
    const result = await runInDurableObject(stub, (instance, state) => {
      replaceLinkRows(state.storage, ["壊れた map_json"]);
      return instance.listPublicProjects();
    });
    expect(result).toStrictEqual({ ok: false, code: "FAILED" });
    const response = await listProjects();
    expect(response.status).toBe(400);
    expect(await response.json()).toStrictEqual({ code: "FAILED" });
  });
});
