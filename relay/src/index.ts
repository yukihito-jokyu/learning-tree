import { errorResponse } from "./http";
import { routeRequest } from "./route";

export { PcRelay } from "./hub";

export default {
  fetch(request): Response {
    const { pathname } = new URL(request.url);
    const route = routeRequest({ pathname, method: request.method });
    if (route.kind === "method_not_allowed") {
      return errorResponse("METHOD_NOT_ALLOWED");
    }
    // 窓口（api.ts・pc.ts・pub.ts）は、それぞれの issue で route.area ごとに足す。それまでは無い窓口として断る
    return errorResponse("NOT_FOUND");
  },
} satisfies ExportedHandler<Env>;
