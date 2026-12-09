import { deviceKeyHash, newDeviceToken } from "./auth";
import { errorResponse, fieldOf, jsonResponse, readJson } from "./http";
import { pairRequestSchema, pairingCodePattern } from "./schemas/api";

// 本文は1KiB以下（設計書「コードでスマホをつなぐ」の最大サイズ）
const maxPairBytes = 1024;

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

// POST /api/op と PUT /api/push。検査順の1つ目のスマホの鍵だけを確かめ、鍵が無いか、この PC の paired のスマホの鍵で
// なければ 401 の UNAUTHORIZED を返す（確認方法 C052）。鍵が合った後の取り次ぎ（#77・#78）と知らせの登録（#82）はまだ無いので、
// 鍵が合えば無い窓口として NOT_FOUND を返す（人が決めた（2026-12-09、PR #254 の質問で答えた））
async function handleDeviceEndpoint(request: Request, env: Env): Promise<Response> {
  const hash = await deviceKeyHash(request);
  if (hash === undefined || !(await env.RELAY.getByName(env.PC_ID).isPairedDevice(hash))) {
    return errorResponse("UNAUTHORIZED");
  }
  return errorResponse("NOT_FOUND");
}

export function handleApi(request: Request, env: Env): Response | Promise<Response> {
  const { pathname } = new URL(request.url);
  switch (`${request.method} ${pathname}`) {
    case "POST /api/pair": {
      return handlePair(request, env);
    }
    case "POST /api/op":
    case "PUT /api/push": {
      return handleDeviceEndpoint(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
