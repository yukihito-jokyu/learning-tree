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

describe("GET /pub/images/{slug}/{image_hash}", () => {
  it("置いた画像を JPEG のまま返し、長く覚えてよい印と noindex を付ける。問い合わせの文字列は無視する", async () => {
    const bytes = new Uint8Array(maxImageBytes).fill(7);
    const hash = await putImage("iaaaaaaaaaaa", bytes);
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
    const placed = await putImage("iaaaaaaaaaaa", new Uint8Array([1, 2, 3]));
    const response = await getImage(slug, hash === "" ? placed : hash);
    expect(response.status).toBe(404);
    expect(response.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
    expect(await response.json()).toStrictEqual({ code: "NOT_FOUND" });
  });
});
