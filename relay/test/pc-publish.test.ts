import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
const base = "https://relay.test";
const maxImageBytes = 204_800;

// key が null なら鍵を付けない。省けば正しい鍵を付ける
function authHeaders(key: string | null = pcKey): Record<string, string> {
  return key === null ? {} : { Authorization: `Bearer ${key}` };
}

async function sha256Hex(bytes: Uint8Array): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

// テストごとに別の slug を使い、置いた表が他のテストに響かないようにする
let slugCounter = 0;
function newSlug(): string {
  slugCounter += 1;
  return `s${String(slugCounter).padStart(11, "0")}`;
}

function video(startImageHash: string | null): Record<string, unknown> {
  return {
    id: "11111111-2222-4333-8444-555555555555",
    title: "Go の chan",
    parent_video_id: null,
    cut_time_ms: null,
    term: null,
    duration_ms: 60_000,
    youtube_video_id: "abcdefghijk",
    start_image_hash: startImageHash,
    cut_image_hash: null,
  };
}

function mapBody(revision: number, startImageHash: string | null = null): Record<string, unknown> {
  return { revision, viewer: "link", passphrase: null, map: { name: "Go", videos: [video(startImageHash)] } };
}

function putMap(slug: string, body: unknown, key?: string | null): Promise<Response> {
  return exports.default.fetch(`${base}/pc/maps/${slug}`, {
    method: "PUT",
    headers: authHeaders(key),
    body: JSON.stringify(body),
  });
}

function deleteMap(slug: string, revision: string, key?: string): Promise<Response> {
  return exports.default.fetch(`${base}/pc/maps/${slug}?revision=${revision}`, {
    method: "DELETE",
    headers: authHeaders(key),
  });
}

async function putImage(
  slug: string,
  bytes: Uint8Array,
  options: { hash?: string; contentType?: string; key?: string } = {},
): Promise<Response> {
  const hash = options.hash ?? (await sha256Hex(bytes));
  return exports.default.fetch(`${base}/pc/images/${slug}/${hash}`, {
    method: "PUT",
    headers: { ...authHeaders(options.key), "Content-Type": options.contentType ?? "image/jpeg" },
    body: bytes,
  });
}

describe("PUT /pc/maps/{slug}", () => {
  it("置いた revision を返し、同じ revision の再送も同じ結果にする", async () => {
    const slug = newSlug();
    const first = await putMap(slug, mapBody(1));
    const second = await putMap(slug, mapBody(1));
    expect([first.status, second.status]).toStrictEqual([200, 200]);
    expect([await first.json(), await second.json()]).toStrictEqual([{ revision: 1 }, { revision: 1 }]);
  });

  it("置いてある revision より古ければ STALE で無視し、置いてある revision を返す", async () => {
    const slug = newSlug();
    expect((await putMap(slug, mapBody(2))).status).toBe(200);
    const response = await putMap(slug, mapBody(1));
    expect(response.status).toBe(409);
    expect(await response.json()).toStrictEqual({ code: "STALE", revision: 2 });
  });

  it.each([
    {
      name: "鍵が無い",
      slug: "abcdefghijkl",
      body: mapBody(1),
      key: null,
      wantStatus: 401,
      want: { code: "UNAUTHORIZED" },
    },
    {
      name: "鍵と slug の両方が違えば、先の鍵で断る",
      slug: "ABC",
      body: mapBody(1),
      key: "1".repeat(64),
      wantStatus: 401,
      want: { code: "UNAUTHORIZED" },
    },
    {
      name: "slug が12文字でない",
      slug: "abc",
      body: mapBody(1),
      wantStatus: 400,
      want: { code: "FAILED", field: "slug" },
    },
    {
      name: "revision が無い",
      slug: "abcdefghijkl",
      body: { viewer: "link" },
      wantStatus: 400,
      want: { code: "FAILED", field: "revision" },
    },
    {
      name: "未知のキーを断る",
      slug: "abcdefghijkl",
      body: { ...mapBody(1), extra: 1 },
      wantStatus: 400,
      want: { code: "FAILED", field: "" },
    },
    {
      name: "viewer=passphrase なのに合言葉が無い",
      slug: "abcdefghijkl",
      body: { ...mapBody(1), viewer: "passphrase" },
      wantStatus: 400,
      want: { code: "FAILED", field: "passphrase" },
    },
    {
      name: "反復回数が 100,000 回を超える",
      slug: "abcdefghijkl",
      body: {
        ...mapBody(1),
        viewer: "passphrase",
        passphrase: { salt: "0".repeat(32), iterations: 100_001, hash: "0".repeat(64) },
      },
      wantStatus: 400,
      want: { code: "FAILED", field: "passphrase.iterations" },
    },
  ])("$name", async ({ slug, body, key, wantStatus, want }) => {
    const response = await putMap(slug, body, key);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(want);
  });

  it("1MiB + 1 バイトの本文は、公開の情報（map）の誤りとして断る", async () => {
    const limit = 1_048_576;
    const empty = { ...mapBody(1), map: { name: "Go", videos: [], pad: "" } };
    const big = { ...empty, map: { ...empty.map, pad: "x".repeat(limit + 1 - JSON.stringify(empty).length) } };
    expect(new TextEncoder().encode(JSON.stringify(big)).length).toBe(limit + 1);
    const response = await putMap(newSlug(), big);
    expect(response.status).toBe(400);
    expect(await response.json()).toStrictEqual({ code: "FAILED", field: "map" });
  });

  it("項目が違っても、より新しい revision があれば先に STALE を返す", async () => {
    const slug = newSlug();
    expect((await putMap(slug, mapBody(3))).status).toBe(200);
    const response = await putMap(slug, { ...mapBody(2), extra: 1 });
    expect(await response.json()).toStrictEqual({ code: "STALE", revision: 3 });
  });

  it("合言葉の要る公開の情報を置ける", async () => {
    const response = await putMap(newSlug(), {
      ...mapBody(1),
      viewer: "passphrase",
      passphrase: { salt: "a".repeat(32), iterations: 100_000, hash: "b".repeat(64) },
    });
    expect(response.status).toBe(200);
  });

  it("置いていない画像を指すマップを断り、置いた後なら置ける", async () => {
    const slug = newSlug();
    const image = new Uint8Array([255, 216, 255, 217]);
    const hash = await sha256Hex(image);
    const refused = await putMap(slug, mapBody(1, hash));
    expect(refused.status).toBe(400);
    expect(await refused.json()).toStrictEqual({ code: "FAILED", field: "map" });
    expect((await putImage(slug, image)).status).toBe(200);
    expect((await putMap(slug, mapBody(1, hash))).status).toBe(200);
  });

  it("新しいマップが指さなくなった画像を消す", async () => {
    const slug = newSlug();
    const image = new Uint8Array([1, 2, 3]);
    const hash = await sha256Hex(image);
    await putImage(slug, image);
    expect((await putMap(slug, mapBody(1, hash))).status).toBe(200);
    // 画像を指さないマップを置くと、その画像は消える。消えた画像を指すマップは置けない
    expect((await putMap(slug, mapBody(2))).status).toBe(200);
    const response = await putMap(slug, mapBody(3, hash));
    expect(await response.json()).toStrictEqual({ code: "FAILED", field: "map" });
  });
});

describe("DELETE /pc/maps/{slug}", () => {
  it("公開の情報と画像を消し、無くても成功にする", async () => {
    const slug = newSlug();
    const image = new Uint8Array([4, 5, 6]);
    const hash = await sha256Hex(image);
    await putImage(slug, image);
    await putMap(slug, mapBody(1, hash));
    const first = await deleteMap(slug, "2");
    const second = await deleteMap(slug, "2");
    expect([first.status, second.status]).toStrictEqual([200, 200]);
    expect([await first.json(), await second.json()]).toStrictEqual([{}, {}]);
    // 画像も消えたので、同じ画像を指すマップは置けない
    expect(await (await putMap(slug, mapBody(3, hash))).json()).toStrictEqual({ code: "FAILED", field: "map" });
  });

  it.each([
    {
      name: "鍵が違う",
      slug: "abcdefghijkl",
      revision: "1",
      key: "1".repeat(64),
      wantStatus: 401,
      want: { code: "UNAUTHORIZED" },
    },
    { name: "slug の形が違う", slug: "abc", revision: "1", wantStatus: 400, want: { code: "FAILED", field: "slug" } },
    {
      name: "revision が数でない",
      slug: "abcdefghijkl",
      revision: "x",
      wantStatus: 400,
      want: { code: "FAILED", field: "revision" },
    },
    ...["", "0x10", "1e2", "%201", "01", "-1", "1.5", "99999999999999999999"].map((revision) => ({
      name: `revision が十進の0以上の整数でない（${revision}）`,
      slug: "abcdefghijkl",
      revision,
      wantStatus: 400,
      want: { code: "FAILED", field: "revision" },
    })),
  ])("$name", async ({ slug, revision, key, wantStatus, want }) => {
    const response = await deleteMap(slug, revision, key);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(want);
  });

  it("受ける revision の上限（2^53−1）でも消せる", async () => {
    const slug = newSlug();
    expect((await putMap(slug, mapBody(1))).status).toBe(200);
    const response = await deleteMap(slug, String(Number.MAX_SAFE_INTEGER));
    expect(response.status).toBe(200);
    expect(await (await putMap(slug, mapBody(1))).json()).toStrictEqual({ revision: 1 });
  });

  it("置いてある revision より古い削除は STALE で無視し、置いてある revision を返す", async () => {
    const slug = newSlug();
    await putMap(slug, mapBody(5));
    expect(await (await deleteMap(slug, "4")).json()).toStrictEqual({ code: "STALE", revision: 5 });
    expect((await putMap(slug, mapBody(5))).status).toBe(200);
  });
});

describe("PUT /pc/images/{slug}/{image_hash}", () => {
  it("上限ちょうどの画像を置き、同じハッシュの再送も成功にする", async () => {
    const slug = newSlug();
    const image = new Uint8Array(maxImageBytes).fill(7);
    const hash = await sha256Hex(image);
    const first = await putImage(slug, image);
    const second = await putImage(slug, image);
    expect([first.status, second.status]).toStrictEqual([200, 200]);
    expect([await first.json(), await second.json()]).toStrictEqual([{ image_hash: hash }, { image_hash: hash }]);
  });

  it.each([
    {
      name: "鍵が違う",
      bytes: new Uint8Array([1]),
      key: "1".repeat(64),
      wantStatus: 401,
      want: { code: "UNAUTHORIZED" },
    },
    {
      name: "上限 + 1 バイト",
      bytes: new Uint8Array(maxImageBytes + 1),
      wantStatus: 400,
      want: { code: "FAILED", field: "image" },
    },
    { name: "空の本文", bytes: new Uint8Array(0), wantStatus: 400, want: { code: "FAILED", field: "image" } },
    {
      name: "JPEG でない",
      bytes: new Uint8Array([1]),
      contentType: "image/png",
      wantStatus: 400,
      want: { code: "FAILED", field: "image" },
    },
    {
      name: "本体とハッシュが合わない",
      bytes: new Uint8Array([1]),
      hash: "0".repeat(64),
      wantStatus: 400,
      want: { code: "FAILED", field: "image_hash" },
    },
    {
      name: "ハッシュの形が違う",
      bytes: new Uint8Array([1]),
      hash: "XYZ",
      wantStatus: 400,
      want: { code: "FAILED", field: "image_hash" },
    },
  ])("$name", async ({ bytes, key, hash, contentType, wantStatus, want }) => {
    const options = {
      ...(key === undefined ? {} : { key }),
      ...(hash === undefined ? {} : { hash }),
      ...(contentType === undefined ? {} : { contentType }),
    };
    const response = await putImage(newSlug(), bytes, options);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual(want);
  });
});
