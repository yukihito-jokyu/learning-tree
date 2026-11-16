// 取り次ぎ役の入口：住所と経路で窓口に振り分ける（IF041）。
// Worker が受けるのは窓口（/api/・/pc/・/pub/）だけで、公開ページの静的ファイルは Cloudflare が Worker を通さずに配る
// （wrangler.jsonc の run_worker_first。静的ファイルの要求は無料で、Worker の 1 日 10 万件を使わない）。
// 静的ファイルの見出しは web/public/public/_headers が付ける。窓口は公開の住所の 1 つで受ける（スマホアプリは /api/、PC は /pc/、公開ページは /pub/）。
import { bearer, keyMatches } from "./auth";
import type { Env } from "./env";
import { json, withSecurity } from "./headers";

export { PcRelay } from "./relay";

/** 住所は公開の住所の 1 つだけ（学習者が決めた）。ほかの住所は受けない。 */
function known(host: string, env: Env): boolean {
  return host === env.PUBLIC_HOST;
}

function relayStub(env: Env): DurableObjectStub {
  return env.RELAY.get(env.RELAY.idFromName(env.PC_ID));
}

// 窓口を Durable Object の内側の経路（/do/...）へ渡す。本文はそのまま渡す。
function toDo(req: Request, env: Env, path: string): Promise<Response> {
  const url = new URL(req.url);
  url.pathname = `/do${path}`;
  return relayStub(env).fetch(new Request(url, req));
}

async function api(req: Request, env: Env, path: string): Promise<Response | null> {
  if (path.startsWith("/api/")) {
    if (path === "/api/pair" || path === "/api/op") {
      if (req.method !== "POST") return json(405, { code: "METHOD_NOT_ALLOWED" });
      return withSecurity(await toDo(req, env, path.slice(4)), { cache: "no-store" });
    }
    if (path === "/api/push") {
      if (req.method !== "PUT") return json(405, { code: "METHOD_NOT_ALLOWED" });
      return withSecurity(await toDo(req, env, "/push"), { cache: "no-store" });
    }
    return json(404, { code: "NOT_FOUND" });
  }
  if (path.startsWith("/pc/")) {
    if (!(await keyMatches(bearer(req), env.PC_KEY_SHA256))) return json(401, { code: "UNAUTHORIZED" });
    if (path === "/pc/connect") {
      if (req.headers.get("Upgrade") !== "websocket") return json(426, { code: "UPGRADE_REQUIRED" });
      return relayStub(env).fetch(req);
    }
    if (path === "/pc/__schema") return relayStub(env).fetch(new Request(new URL("/__schema", req.url)));
    if (path.startsWith("/pc/maps/") || path.startsWith("/pc/images/")) {
      return withSecurity(await toDo(req, env, path), { cache: "no-store" });
    }
    return json(404, { code: "NOT_FOUND" });
  }
  if (path.startsWith("/pub/")) {
    if (path === "/pub/__report" && env.DEV_REPORT === "1" && req.method === "POST") {
      console.log("REPORT", await req.text()); // 手元の試験でブラウザーの結果を受ける
      return json(200, {});
    }
    if (path === "/pub/projects" || path.startsWith("/pub/maps/")) {
      return withSecurity(await toDo(req, env, path), { cache: "no-store" });
    }
    if (path.startsWith("/pub/images/")) {
      const r = await toDo(req, env, path);
      return withSecurity(r, { cache: r.ok ? "public, max-age=31536000, immutable" : "no-store" });
    }
    return json(404, { code: "NOT_FOUND" });
  }
  return null;
}

export default {
  async fetch(req: Request, env: Env): Promise<Response> {
    const url = new URL(req.url);
    if (!known(url.hostname, env)) return json(404, { code: "NOT_FOUND" });
    const r = await api(req, env, url.pathname);
    return r ?? json(404, { code: "NOT_FOUND" }); // 窓口でない経路は静的ファイルが受けるので、ここへは来ない
  },
} satisfies ExportedHandler<Env>;
