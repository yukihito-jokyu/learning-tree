import { authorizePc } from "./auth";
import type { HubResult } from "./hub";
import { verifiedKeyHashHeader } from "./hub";
import { errorResponse, fieldOf, jsonResponse, readJson } from "./http";
import {
  imageHashSchema,
  putMapRequestSchema,
  revisionOnlySchema,
  revisionSchema,
  slugSchema,
} from "./schemas/pc-publish";

// 1回の公開の情報は1MiB以下、画像は1枚204800バイト以下の JPEG（設計書「公開の情報を置く・消す」の最大サイズ）
const maxMapBytes = 1_048_576;
const maxImageBytes = 204_800;
const imageContentType = "image/jpeg";
const hexRadix = 16;
const hexDigitsPerByte = 2;

const mapPattern = new URLPattern({ pathname: "/pc/maps/:slug" });
const imagePattern = new URLPattern({ pathname: "/pc/images/:slug/:image_hash" });

function hubResponse<T>(result: HubResult<T>): Response {
  if (!result.ok) {
    return errorResponse(result.code, {
      ...(result.field === undefined ? {} : { field: result.field }),
      ...(result.revision === undefined ? {} : { revision: result.revision }),
    });
  }
  return jsonResponse(result.value);
}

async function sha256Hex(bytes: ArrayBuffer): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return [...new Uint8Array(digest)].map((byte) => byte.toString(hexRadix).padStart(hexDigitsPerByte, "0")).join("");
}

// GET /pc/connect は、WebSocket にする前に PC の鍵を確かめ、合えば Durable Object に渡す（設計書の検査順）。
// 確かめた鍵のハッシュは見出しに載せて渡す。PC が同じ名前の見出しを送ってきても、ここで上書きする
async function handleConnect(request: Request, env: Env): Promise<Response> {
  if (!(await authorizePc(request, env))) {
    return errorResponse("UNAUTHORIZED");
  }
  if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket") {
    return errorResponse("INVALID_INPUT", { field: "upgrade" });
  }
  const headers = new Headers(request.headers);
  headers.set(verifiedKeyHashHeader, env.PC_KEY_SHA256);
  return env.RELAY.getByName(env.PC_ID).fetch(new Request(request, { headers }));
}

// PUT /pc/maps/{slug}。検査順は設計書のとおり、PC の鍵、slug の形、revision の大小、項目の順にする
async function handlePutMap(request: Request, env: Env, rawSlug: string): Promise<Response> {
  if (!(await authorizePc(request, env))) {
    return errorResponse("UNAUTHORIZED");
  }
  const slug = slugSchema.safeParse(rawSlug);
  if (!slug.success) {
    return errorResponse("FAILED", { field: "slug" });
  }
  const read = await readJson(request, maxMapBytes);
  if (read.tooLarge) {
    // 1回の公開の情報は1MiB以下（設計書の最大サイズ）。大きすぎるのは公開の情報の中身なので map の誤りにする
    return errorResponse("FAILED", { field: "map" });
  }
  const body = read.value;
  const revision = revisionOnlySchema.safeParse(body);
  if (!revision.success) {
    return errorResponse("FAILED", { field: "revision" });
  }
  const hub = env.RELAY.getByName(env.PC_ID);
  const parsed = putMapRequestSchema.safeParse(body);
  if (!parsed.success) {
    // 項目が違っても、より新しい revision があれば STALE を先に返す（検査順）
    const stale = await hub.staleRevision(slug.data, revision.data.revision);
    if (stale !== undefined) {
      return errorResponse("STALE", { revision: stale });
    }
    return errorResponse("FAILED", { field: fieldOf(parsed.error) });
  }
  return hubResponse(await hub.putMap(slug.data, parsed.data, Date.now()));
}

const decimalRevisionPattern = /^(?:0|[1-9]\d*)$/u;

// DELETE /pc/maps/{slug}?revision=<n>。revision は本文の無い DELETE なので住所の問い合わせで受ける
async function handleDeleteMap(request: Request, env: Env, rawSlug: string): Promise<Response> {
  if (!(await authorizePc(request, env))) {
    return errorResponse("UNAUTHORIZED");
  }
  const slug = slugSchema.safeParse(rawSlug);
  if (!slug.success) {
    return errorResponse("FAILED", { field: "slug" });
  }
  // 十進の0以上の整数だけを受ける（PUT の revision と同じ範囲。Number は空・16進・指数・前後の空白も数にするので、先に形を見る）
  const rawRevision = new URL(request.url).searchParams.get("revision");
  const revision = revisionSchema.safeParse(
    rawRevision !== null && decimalRevisionPattern.test(rawRevision) ? Number(rawRevision) : undefined,
  );
  if (!revision.success) {
    return errorResponse("FAILED", { field: "revision" });
  }
  return hubResponse(await env.RELAY.getByName(env.PC_ID).deleteMap(slug.data, revision.data));
}

// PUT /pc/images/{slug}/{image_hash}。本文は JPEG そのもので、SHA-256 が住所のハッシュと合わなければ FAILED
async function handlePutImage(request: Request, env: Env, rawSlug: string, rawHash: string): Promise<Response> {
  if (!(await authorizePc(request, env))) {
    return errorResponse("UNAUTHORIZED");
  }
  const slug = slugSchema.safeParse(rawSlug);
  if (!slug.success) {
    return errorResponse("FAILED", { field: "slug" });
  }
  const imageHash = imageHashSchema.safeParse(rawHash);
  if (!imageHash.success) {
    return errorResponse("FAILED", { field: "image_hash" });
  }
  if (request.headers.get("Content-Type") !== imageContentType) {
    return errorResponse("FAILED", { field: "image" });
  }
  const bytes = await request.arrayBuffer();
  if (bytes.byteLength === 0 || bytes.byteLength > maxImageBytes) {
    return errorResponse("FAILED", { field: "image" });
  }
  if ((await sha256Hex(bytes)) !== imageHash.data) {
    return errorResponse("FAILED", { field: "image_hash" });
  }
  return hubResponse(await env.RELAY.getByName(env.PC_ID).putImage(slug.data, imageHash.data, bytes, Date.now()));
}

export function handlePc(request: Request, env: Env): Response | Promise<Response> {
  const url = new URL(request.url);
  const map = mapPattern.exec({ pathname: url.pathname });
  if (map !== null) {
    const slug = map.pathname.groups.slug ?? "";
    switch (request.method) {
      case "PUT": {
        return handlePutMap(request, env, slug);
      }
      case "DELETE": {
        return handleDeleteMap(request, env, slug);
      }
      default: {
        return errorResponse("NOT_FOUND");
      }
    }
  }
  const image = imagePattern.exec({ pathname: url.pathname });
  if (image !== null && request.method === "PUT") {
    return handlePutImage(request, env, image.pathname.groups.slug ?? "", image.pathname.groups.image_hash ?? "");
  }
  switch (`${request.method} ${url.pathname}`) {
    case "GET /pc/connect": {
      return handleConnect(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
