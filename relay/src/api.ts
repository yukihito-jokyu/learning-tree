import { deviceKeyHash, newDeviceToken } from "./auth";
import { errorResponse, fieldOf, jsonResponse, readJson, rejectedResponse } from "./http";
import {
  fcmTokenPattern,
  opRequestSchema,
  pairRequestSchema,
  pairingCodePattern,
  pushRequestSchema,
} from "./schemas/api";

// 本文は1KiB以下（設計書「コードでスマホをつなぐ」の最大サイズ）
const maxPairBytes = 1024;
// 1通は1MiB以下（設計書「スマホの操作を取り次ぐ」の最大サイズ）
const maxOpBytes = 1_048_576;
// 本文は4KiB以下（設計書「知らせの受け取りを登録する」の最大サイズ）
const maxPushBytes = 4096;
// スマホアプリの取り決めの版（設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目。今は1）。PC の hello の版（hub.ts）とは
// 上げる時が違う（PC は同じ版だけ、スマホは1つ前まで受ける）ので分ける（人が決めた（2026-12-10、PR #266 の質問で答えた））
const phoneProtocolVersion = 1;
const versionPattern = /^(0|[1-9][0-9]{0,8})$/u;

// 見出し LT-Protocol の値が、受けられる版（今の版と1つ前）か。見出しの無い要求は、版を付ける前のアプリ（版0）として扱う
// （人が決めた（2026-12-10、PR #266 の質問で答えた））。形の違う値は受けない
function acceptsPhoneProtocol(value: string | null): boolean {
  if (value !== null && !versionPattern.test(value)) {
    return false;
  }
  const version = value === null ? 0 : Number(value);
  return version === phoneProtocolVersion || version === phoneProtocolVersion - 1;
}

// POST /api/pair。検査順は設計書のとおり、JSON の形、コードが6けたの数字か、の順に見て、
// コードの有無と状態・期限・台数は Durable Object が見る
async function handlePair(request: Request, env: Env): Promise<Response> {
  // 上限を超えた本文は、形の誤り（INVALID_INPUT）として断る
  const read = await readJson(request, maxPairBytes);
  const parsed = pairRequestSchema.safeParse(read.tooLarge ? undefined : read.value);
  if (!parsed.success) {
    return errorResponse("INVALID_INPUT", { field: fieldOf(parsed.error) });
  }
  if (!pairingCodePattern.test(parsed.data.code)) {
    return errorResponse("INVALID_INPUT", { field: "code" });
  }
  // スマホの鍵は1度だけ返し、取り次ぎ役にはハッシュだけを渡す
  const { token, tokenHash } = await newDeviceToken();
  const input = { code: parsed.data.code, name: parsed.data.device_name, tokenHash };
  const result = await env.RELAY.getByName(env.PC_ID).pair(input, Date.now());
  if (!result.ok) {
    return errorResponse(result.code);
  }
  return jsonResponse({ device_id: result.value.device_id, device_token: token });
}

// スマホの鍵（Authorization: Bearer <鍵>）が、この PC の paired のスマホのものなら、そのスマホの ID を返す。違えば null
async function pairedDeviceId(request: Request, env: Env): Promise<string | null> {
  const hash = await deviceKeyHash(request);
  return hash === undefined ? null : env.RELAY.getByName(env.PC_ID).pairedDeviceId(hash);
}

// POST /api/op（設計書「スマホの操作を取り次ぐ」）。検査順は設計書のとおり、スマホの鍵、PC がつながっているか、op の形の順に見て、
// PC へ渡す。鍵が無いか、この PC の paired のスマホの鍵でなければ 401 の UNAUTHORIZED（確認方法 C052）。
// 本文は先に読むが、形の誤りは PC がつながっているかを見た後に返す
async function handleOp(request: Request, env: Env): Promise<Response> {
  const deviceId = await pairedDeviceId(request, env);
  if (deviceId === null) {
    return errorResponse("UNAUTHORIZED");
  }
  const hub = env.RELAY.getByName(env.PC_ID);
  if (!(await hub.isPcConnected())) {
    return errorResponse("PC_OFFLINE");
  }
  const read = await readJson(request, maxOpBytes);
  const parsed = opRequestSchema.safeParse(read.tooLarge ? undefined : read.value);
  if (!parsed.success) {
    return errorResponse("INVALID_INPUT", { field: fieldOf(parsed.error) });
  }
  const result = await hub.sendOp({
    deviceId,
    op: parsed.data.op,
    payload: parsed.data.payload,
    clientRequestId: parsed.data.client_request_id ?? null,
  });
  if (!result.ok) {
    return errorResponse(result.code);
  }
  const answer = result.value;
  if (answer.outcome === "success") {
    return jsonResponse({ result: answer.result });
  }
  if (answer.outcome === "rejected") {
    return rejectedResponse(answer.code, answer.detail);
  }
  // PC の鍵の確かめ（検査順の4つ目）で、paired のスマホでなかった
  return errorResponse("UNAUTHORIZED");
}

// PUT /api/push（設計書「知らせの受け取りを登録する」）。見出し LT-Protocol の版は handleApi が先に見たので、検査順の残りの
// 鍵、JSON の形（4KiB 以下・未知のキーは拒否）、トークンの形の順に見る。鍵が無いか、この PC の paired のスマホの鍵でなければ
// 401 の UNAUTHORIZED。トークンが null なら届け先を消す。保存できたら saved（200。項目なし）を返す
async function handlePush(request: Request, env: Env): Promise<Response> {
  const deviceId = await pairedDeviceId(request, env);
  if (deviceId === null) {
    return errorResponse("UNAUTHORIZED");
  }
  // 上限を超えた本文は、形の誤り（INVALID_INPUT）として断る
  const read = await readJson(request, maxPushBytes);
  const parsed = pushRequestSchema.safeParse(read.tooLarge ? undefined : read.value);
  if (!parsed.success) {
    return errorResponse("INVALID_INPUT", { field: fieldOf(parsed.error) });
  }
  if (parsed.data.fcm_token !== null && !fcmTokenPattern.test(parsed.data.fcm_token)) {
    return errorResponse("INVALID_INPUT", { field: "fcm_token" });
  }
  const result = await env.RELAY.getByName(env.PC_ID).registerPush(deviceId, parsed.data);
  if (!result.ok) {
    return errorResponse(result.code);
  }
  return jsonResponse(result.value);
}

// 版は、スマホの窓口の全てで鍵や本文より先に見る（人が決めた（2026-12-10、PR #266 の質問で答えた））
export function handleApi(request: Request, env: Env): Response | Promise<Response> {
  if (!acceptsPhoneProtocol(request.headers.get("LT-Protocol"))) {
    return errorResponse("APP_UPDATE_REQUIRED");
  }
  const { pathname } = new URL(request.url);
  switch (`${request.method} ${pathname}`) {
    case "POST /api/pair": {
      return handlePair(request, env);
    }
    case "POST /api/op": {
      return handleOp(request, env);
    }
    case "PUT /api/push": {
      return handlePush(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
