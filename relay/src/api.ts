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
  const result = await env.RELAY.getByName(env.PC_ID).pair(parsed.data, Date.now());
  if (!result.ok) {
    return errorResponse(result.code);
  }
  return jsonResponse(result.value);
}

export function handleApi(request: Request, env: Env): Response | Promise<Response> {
  const { pathname } = new URL(request.url);
  switch (`${request.method} ${pathname}`) {
    case "POST /api/pair": {
      return handlePair(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
