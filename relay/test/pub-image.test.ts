import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const base = "https://relay.test";
const maxImageBytes = 204_800;

async function sha256Hex(bytes: Uint8Array): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

async function putImage(slug: string, bytes: Uint8Array): Promise<string> {
  const hash = await sha256Hex(bytes);
  const response = await exports.default.fetch(`${base}/pc/images/${slug}/${hash}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${pcKey}`, "Content-Type": "image/jpeg" },
    body: bytes,
  });
  expect(response.status).toBe(200);
  return hash;
}

function getImage(slug: string, hash: string, query = ""): Promise<Response> {
  return exports.default.fetch(`${base}/pub/images/${slug}/${hash}${query}`);
}

// slug に、始まりの画面の画像が startHash、切り出し点の画像が cutHash の動画1本のマップを、誰でも見られる形で置く
async function putMap(slug: string, startHash: string, cutHash: string | null = null): Promise<void> {
  const response = await exports.default.fetch(`${base}/pc/maps/${slug}`, {
    method: "PUT",
    headers: { Authorization: `Bearer ${pcKey}` },
    body: JSON.stringify({
      revision: 1,
      viewer: "link",
      passphrase: null,
      map: {
        name: "Go",
        videos: [
          {
            id: "11111111-2222-4333-8444-555555555555",
            title: "Go の chan",
            parent_video_id: null,
            cut_time_ms: null,
            term: null,
            duration_ms: 60_000,
            youtube_video_id: "abcdefghijk",
            start_image_hash: startHash,
            cut_image_hash: cutHash,
          },
        ],
      },
    }),
  });
  expect(response.status).toBe(200);
}

describe("GET /pub/images/{slug}/{image_hash}", () => {
  it("今のマップが指す画像を JPEG のまま返し、長く覚えてよい印と noindex を付ける。問い合わせの文字列は無視する", async () => {
    const bytes = new Uint8Array(maxImageBytes).fill(7);
    const hash = await putImage("iaaaaaaaaaaa", bytes);
    await putMap("iaaaaaaaaaaa", hash);
    const response = await getImage("iaaaaaaaaaaa", hash, "?v=1");
    expect(response.status).toBe(200);
    expect(response.headers.get("Content-Type")).toBe("image/jpeg");
    expect(response.headers.get("Cache-Control")).toBe("public, max-age=31536000, immutable");
    expect(response.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
    expect(response.headers.get("X-Content-Type-Options")).toBe("nosniff");
    expect(new Uint8Array(await response.arrayBuffer())).toStrictEqual(bytes);
  });

  it.each([
    { name: "置いていないハッシュ", slug: "iaaaaaaaaaaa", hash: "a".repeat(64) },
    { name: "別の slug に置いたハッシュ", slug: "ibbbbbbbbbbb", hash: "" },
    { name: "形の違う slug", slug: "I", hash: "" },
    { name: "形の違うハッシュ", slug: "iaaaaaaaaaaa", hash: "A".repeat(64) },
  ])("$name ときは NOT_FOUND を返す", async ({ slug, hash }) => {
    const placed = await putImage("iaaaaaaaaaaa", new Uint8Array(maxImageBytes).fill(7));
    const response = await getImage(slug, hash === "" ? placed : hash);
    expect(response.status).toBe(404);
    expect(response.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
    expect(await response.json()).toStrictEqual({ code: "NOT_FOUND" });
  });

  it("切り出し点の画像（cut_image_hash）としてだけ指す画像も返す", async () => {
    const start = await putImage("ieeeeeeeeee1", new Uint8Array([1, 1, 1]));
    const cut = await putImage("ieeeeeeeeee1", new Uint8Array([2, 2, 2]));
    await putMap("ieeeeeeeeee1", start, cut);
    const response = await getImage("ieeeeeeeeee1", cut);
    expect(response.status).toBe(200);
    expect(new Uint8Array(await response.arrayBuffer())).toStrictEqual(new Uint8Array([2, 2, 2]));
  });

  it("画像は置いたが今のマップが指していなければ NOT_FOUND を返す（確認条件 C042）", async () => {
    const shown = await putImage("icccccccccc1", new Uint8Array([1, 2, 3]));
    await putMap("icccccccccc1", shown);
    // 次の公開の前に置いた、まだマップが指さない画像
    const next = await putImage("icccccccccc1", new Uint8Array([4, 5, 6]));
    const response = await getImage("icccccccccc1", next);
    expect(response.status).toBe(404);
    expect(await response.json()).toStrictEqual({ code: "NOT_FOUND" });
  });

  it("公開の情報が無い slug の画像は NOT_FOUND を返す（初めての公開でマップを置く前）", async () => {
    const hash = await putImage("idddddddddd1", new Uint8Array([7, 8, 9]));
    const response = await getImage("idddddddddd1", hash);
    expect(response.status).toBe(404);
    expect(await response.json()).toStrictEqual({ code: "NOT_FOUND" });
  });
});
