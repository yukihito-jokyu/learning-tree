import { handleApi } from "./api";
import { errorResponse } from "./http";
import { handlePc } from "./pc";
import { handlePub } from "./pub";
import { routeRequest } from "./route";

export { PcRelay } from "./hub";

export default {
  fetch(request, env): Response | Promise<Response> {
    const { pathname } = new URL(request.url);
    const route = routeRequest({ pathname, method: request.method });
    if (route.kind === "method_not_allowed") {
      return errorResponse("METHOD_NOT_ALLOWED");
    }
    if (route.kind === "endpoint" && route.area === "api") {
      return handleApi(request, env);
    }
    if (route.kind === "endpoint" && route.area === "pc") {
      return handlePc(request, env);
    }
    if (route.kind === "endpoint" && route.area === "pub") {
      return handlePub(request, env);
    }
    return errorResponse("NOT_FOUND");
  },
} satisfies ExportedHandler<Env>;
