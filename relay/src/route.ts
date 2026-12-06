// 住所と経路と方法から、どの窓口に渡すかを決める（設計書「住所と経路で静的ファイルと窓口に振り分ける」）。
// Workers に依らない純粋な関数にして、Workers の外でもテストできるようにする

export type EndpointArea = "api" | "pc" | "pub";

export type RouteResult =
  { kind: "endpoint"; area: EndpointArea } | { kind: "not_found" } | { kind: "method_not_allowed" };

export type RouteRequest = { hostname: string; pathname: string; method: string };

type Endpoint = { area: EndpointArea; pattern: URLPattern; methods: readonly string[] };

function endpoint(area: EndpointArea, pathname: string, methods: readonly string[]): Endpoint {
  return { area, pattern: new URLPattern({ pathname }), methods };
}

// 設計書の窓口の表。経路ごとに許す方法を持つ
const endpoints: readonly Endpoint[] = [
  endpoint("api", "/api/op", ["POST"]),
  endpoint("api", "/api/pair", ["POST"]),
  endpoint("api", "/api/push", ["PUT"]),
  endpoint("pc", "/pc/connect", ["GET"]),
  endpoint("pc", "/pc/maps/:slug", ["PUT", "DELETE"]),
  endpoint("pc", "/pc/images/:slug/:image_hash", ["PUT"]),
  endpoint("pub", "/pub/projects", ["GET"]),
  endpoint("pub", "/pub/maps/:slug", ["POST"]),
  endpoint("pub", "/pub/images/:slug/:image_hash", ["GET"]),
];

// 検査は設計書の「検査順」のとおり、住所、経路、方法の順にする
export function routeRequest(request: RouteRequest, publicHost: string): RouteResult {
  if (request.hostname.toLowerCase() !== publicHost.toLowerCase()) {
    return { kind: "not_found" };
  }
  const found = endpoints.find((candidate) => candidate.pattern.test({ pathname: request.pathname }));
  if (found === undefined) {
    return { kind: "not_found" };
  }
  if (!found.methods.includes(request.method)) {
    return { kind: "method_not_allowed" };
  }
  return { kind: "endpoint", area: found.area };
}
