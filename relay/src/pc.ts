import { authorizePc } from "./auth";
import { errorResponse } from "./http";

// GET /pc/connect は、WebSocket にする前に PC の鍵を確かめ、合えば Durable Object に渡す（設計書の検査順）
async function handleConnect(request: Request, env: Env): Promise<Response> {
  if (!(await authorizePc(request, env))) {
    return errorResponse("UNAUTHORIZED");
  }
  if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket") {
    return errorResponse("INVALID_INPUT", { field: "upgrade" });
  }
  return env.RELAY.getByName(env.PC_ID).fetch(request);
}

export function handlePc(request: Request, env: Env): Response | Promise<Response> {
  const { pathname } = new URL(request.url);
  switch (`${request.method} ${pathname}`) {
    case "GET /pc/connect": {
      return handleConnect(request, env);
    }
    default: {
      return errorResponse("NOT_FOUND");
    }
  }
}
