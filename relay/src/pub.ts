import { clientKey, passphraseMatches } from "./auth";
import type { HubResult, PublicMapSummaryRow, ViewerMap } from "./hub";
import { errorResponse, fieldOf, imageResponse, jsonResponse, readJson } from "./http";
import { logEvent } from "./log";
import { imageHashSchema, slugSchema } from "./schemas/pc-publish";
import { mapRequestSchema } from "./schemas/pub";

// 応答は1MiB以下（設計書「公開中のプロジェクトの一覧を取る」の最大サイズ）
const maxListBytes = 1_048_576;

const maxMapBytes = 1_048_576;
// 要求の本文は合言葉だけなので 1KiB までにする（人が決めた（2026-12-10、PR #267 の質問で答えた））
const maxMapRequestBytes = 1024;

const mapPattern = new URLPattern({ pathname: "/pub/maps/:slug" });
const imagePattern = new URLPattern({ pathname: "/pub/images/:slug/:image_hash" });

// Durable Object を呼ぶ。届かなければ FAILED にする（人が決めた（2026-12-10、PR #267 の質問で答えた））
async function callHub<T>(call: () => Promise<HubResult<T>>): Promise<HubResult<T>> {
  try {
    return await call();
  } catch {
    return { ok: false, code: "FAILED" };
  }
}

// マップの答え。応答は1MiB以下（設計書「マップの情報を取る」の最大サイズ）で、超えれば FAILED（人が決めた（2026-12-10、PR #267 の質問で答えた））
function parseMap(mapJson: string): unknown {
  try {
    return JSON.parse(mapJson);
  } catch {
    return undefined;
  }
}

function mapResponse(mapJson: string): Response {
  const value = parseMap(mapJson);
  if (value === undefined) {
    logEvent({ type: "get_map", code: "FAILED" });
    return errorResponse("FAILED");
  }
  const body = { map: value };
  if (new TextEncoder().encode(JSON.stringify(body)).byteLength > maxMapBytes) {
    logEvent({ type: "get_map", code: "FAILED" });
    return errorResponse("FAILED");
  }
  return jsonResponse(body);
}

// 合言葉の要るプロジェクトの照合（設計書「マップの情報を取る」の検査順の、合言葉の要否・止める期限・照合）。
// 合言葉はログに残さない
async function verifyPassphrase(
  env: Env,
  input: {
    slug: string;
    key: string;
    passphrase: string | null | undefined;
    map: Extract<ViewerMap, { viewer: "passphrase" }>;
  },
): Promise<Response> {
  const { passphrase, map } = input;
  if (passphrase === undefined || passphrase === null || passphrase === "") {
    return errorResponse("PASSPHRASE_REQUIRED");
  }
  if (map.locked) {
    logEvent({ type: "get_map", code: "RATE_LIMITED" });
    return errorResponse("RATE_LIMITED");
  }
  const matched = await passphraseMatches(passphrase, map.passphrase);
  const recorded = await callHub(() =>
    env.RELAY.getByName(env.PC_ID).recordPassphraseAttempt({
      slug: input.slug,
      clientKey: input.key,
      passphraseJson: map.passphraseJson,
      matched,
      now: Date.now(),
    }),
  );
  if (!recorded.ok) {
    logEvent({ type: "get_map", code: recorded.code });
    return errorResponse(recorded.code);
  }
  return mapResponse(recorded.value.mapJson);
}

// 本文が JSON と名乗っているか（引数の charset と大文字小文字は問わない）。よそのページは前の問い合わせ（CORS）なしで
// text/plain などの POST を送らせられるので、application/json でない要求を断る。ブラウザはよその住所への application/json の
// POST に前の問い合わせを出し、取り次ぎ役は CORS を許さないので、よそのページの要求は本文まで届かない
function isJsonRequest(request: Request): boolean {
  const [mediaType = ""] = (request.headers.get("Content-Type") ?? "").split(";");
  return mediaType.trim().toLowerCase() === "application/json";
}

// POST /pub/maps/{slug}。検査順は設計書のとおり、slug の有無、合言葉の要否、見る人の住所の止める期限、合言葉の照合の順にする。
// slug の形が違えば NOT_FOUND。本文の形の誤り（未知のキーを含む）は slug の有無の後に見て、間違いに数えずに INVALID_INPUT を返す
// （人が決めた（2026-12-10、PR #267 の質問で答えた））。Content-Type が application/json でないときも、同じく slug の有無の後に
// INVALID_INPUT（field は content_type）を返して数えない（人が決めた（2026-12-10、PR #267 の見直しの指摘3で答えた））
async function handleGetMap(request: Request, env: Env, rawSlug: string): Promise<Response> {
  const slug = slugSchema.safeParse(rawSlug);
  if (!slug.success) {
    return errorResponse("NOT_FOUND");
  }
  const read = await readJson(request, maxMapRequestBytes);
  const key = await clientKey(request);
  const result = await callHub(() => env.RELAY.getByName(env.PC_ID).findViewerMap(slug.data, key, Date.now()));
  if (!result.ok) {
    return errorResponse(result.code);
  }
  if (!isJsonRequest(request)) {
    return errorResponse("INVALID_INPUT", { field: "content_type" });
  }
  const parsed = mapRequestSchema.safeParse(read.tooLarge ? undefined : read.value);
  if (!parsed.success) {
    return errorResponse("INVALID_INPUT", { field: fieldOf(parsed.error) });
  }
  if (result.value.viewer === "link") {
    return mapResponse(result.value.mapJson);
  }
  return verifyPassphrase(env, { slug: slug.data, key, passphrase: parsed.data.passphrase, map: result.value });
}

// GET /pub/images/{slug}/{image_hash}。検査順は設計書のとおり、slug とハッシュの形、行の有無の順で、どちらも NOT_FOUND にする。
// ハッシュはマップを受け取った人だけが知るので、合言葉の照合を繰り返さない
async function handleGetImage(env: Env, rawSlug: string, rawHash: string): Promise<Response> {
  const slug = slugSchema.safeParse(rawSlug);
  const imageHash = imageHashSchema.safeParse(rawHash);
  if (!slug.success || !imageHash.success) {
    return errorResponse("NOT_FOUND");
  }
  const result = await callHub(() => env.RELAY.getByName(env.PC_ID).findImage(slug.data, imageHash.data));
  if (!result.ok) {
    return errorResponse(result.code);
  }
  return imageResponse(result.value);
}

// GET /pub/projects。入力は無く、クエリの文字列は無視する。読めないとき・Durable Object に届かないとき・上限を超えるときは FAILED
async function handleListProjects(env: Env): Promise<Response> {
  let result: HubResult<PublicMapSummaryRow[]>;
  try {
    result = await env.RELAY.getByName(env.PC_ID).listPublicProjects();
  } catch {
    result = { ok: false, code: "FAILED" };
  }
  if (!result.ok) {
    logEvent({ type: "list_projects", code: result.code });
    return errorResponse(result.code);
  }
  const body = { projects: result.value };
  if (new TextEncoder().encode(JSON.stringify(body)).byteLength > maxListBytes) {
    logEvent({ type: "list_projects", code: "FAILED" });
    return errorResponse("FAILED");
  }
  return jsonResponse(body);
}

export function handlePub(request: Request, env: Env): Response | Promise<Response> {
  const { pathname } = new URL(request.url);
  const map = mapPattern.exec({ pathname });
  if (map !== null && request.method === "POST") {
    return handleGetMap(request, env, map.pathname.groups.slug ?? "");
  }
  const image = imagePattern.exec({ pathname });
  if (image !== null && request.method === "GET") {
    return handleGetImage(env, image.pathname.groups.slug ?? "", image.pathname.groups.image_hash ?? "");
  }
  switch (`${request.method} ${pathname}`) {
    case "GET /pub/projects": {
      return handleListProjects(env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
