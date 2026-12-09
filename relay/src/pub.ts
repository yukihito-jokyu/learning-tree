import type { HubResult, PublicMapSummaryRow } from "./hub";
import { errorResponse, jsonResponse } from "./http";
import { logEvent } from "./log";

// 応答は1MiB以下（設計書「公開中のプロジェクトの一覧を取る」の最大サイズ）
const maxListBytes = 1_048_576;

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
  switch (`${request.method} ${pathname}`) {
    case "GET /pub/projects": {
      return handleListProjects(env);
    }
    default: {
      // マップと画像（POST /pub/maps/{slug}・GET /pub/images/{slug}/{image_hash}）は #89 で足す
      return errorResponse("NOT_FOUND");
    }
  }
}
