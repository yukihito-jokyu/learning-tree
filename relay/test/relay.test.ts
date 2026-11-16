import { exports } from "cloudflare:workers";

const SELF = exports.default;
import { describe, expect, it } from "vitest";
import { sha256Hex } from "../src/auth";

describe("住所と経路の振り分け（IF041）", () => {
  it("スマホアプリの窓口は公開の住所の /api/ で受け、鍵が無ければ断る", async () => {
    const ok = await SELF.fetch("http://localhost/api/push", { method: "PUT", body: "{}" });
    expect(ok.status).toBe(401);
    expect(ok.headers.get("Cache-Control")).toBe("no-store");
    expect((await SELF.fetch("http://localhost/api/push", { method: "POST", body: "{}" })).status).toBe(405);
  });

  it("PC の窓口は鍵が無ければ断る", async () => {
    expect((await SELF.fetch("http://localhost/pc/connect")).status).toBe(401);
  });

  it("窓口でない経路は Worker では受けない（公開ページの静的ファイルは Cloudflare が Worker を通さずに配る）", async () => {
    const res = await SELF.fetch("http://localhost/", { headers: { Accept: "text/html" } });
    expect(res.status).toBe(404);
  });

  it("知らない住所は断る（前のアプリの住所も受けない）", async () => {
    expect((await SELF.fetch("http://evil.example/")).status).toBe(404);
    expect((await SELF.fetch("http://app.localhost/api/op", { method: "POST", body: "{}" })).status).toBe(404);
  });

  it("全ての答えにセキュリティの見出しを付ける", async () => {
    const res = await SELF.fetch("http://localhost/pub/none");
    expect(res.headers.get("X-Content-Type-Options")).toBe("nosniff");
    expect(res.headers.get("Referrer-Policy")).toBe("strict-origin-when-cross-origin");
    expect(res.headers.get("X-Robots-Tag")).toBe("noindex, nofollow");
  });
});

describe("鍵の比べ方", () => {
  it("SHA-256 の 16 進を作る", async () => {
    expect(await sha256Hex("abc")).toBe("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad");
  });
});
