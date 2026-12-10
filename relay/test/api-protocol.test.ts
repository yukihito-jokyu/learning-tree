import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

// スマホの取り決めの版（設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目）。受けるのは今の版（1）と1つ前で、
// 見出しの無い要求は版を付ける前のアプリ（版0）として扱う。版はスマホの窓口（/api/）の全てで鍵より先に見て、
// /pc/ と /pub/ には掛けない（人が決めた（2026-12-10、PR #266 の質問で答えた））
describe("スマホの窓口の版の確かめ", () => {
  it.each([
    { name: "受けない版の /api/pair", method: "POST", path: "/api/pair", protocol: "2", wantStatus: 426 },
    { name: "受けない版の鍵の無い /api/op", method: "POST", path: "/api/op", protocol: "2", wantStatus: 426 },
    { name: "版の形が違う /api/push", method: "PUT", path: "/api/push", protocol: "abc", wantStatus: 426 },
    { name: "空の版の /api/op", method: "POST", path: "/api/op", protocol: "", wantStatus: 426 },
    { name: "0で始まる版の /api/op", method: "POST", path: "/api/op", protocol: "01", wantStatus: 426 },
    { name: "小数の版の /api/op", method: "POST", path: "/api/op", protocol: "1.0", wantStatus: 426 },
    { name: "負の版の /api/op", method: "POST", path: "/api/op", protocol: "-1", wantStatus: 426 },
    { name: "版1の鍵の無い /api/op", method: "POST", path: "/api/op", protocol: "1", wantStatus: 401 },
    { name: "版0の鍵の無い /api/op", method: "POST", path: "/api/op", protocol: "0", wantStatus: 401 },
    // 確認方法 C052「鍵の無い /api/op は 401 の UNAUTHORIZED」は、見出しを付けずに送っても変わらない
    { name: "見出しの無い鍵の無い /api/op", method: "POST", path: "/api/op", protocol: undefined, wantStatus: 401 },
    { name: "受けない版の鍵の無い /pc/connect", method: "GET", path: "/pc/connect", protocol: "2", wantStatus: 401 },
  ])("$name は $wantStatus", async ({ method, path, protocol, wantStatus }) => {
    const headers: Record<string, string> = protocol === undefined ? {} : { "LT-Protocol": protocol };
    const body = method === "GET" ? undefined : "{}";
    const response = await exports.default.fetch(`https://relay.test${path}`, { method, headers, body });
    expect(response.status).toBe(wantStatus);
    const wantCode = { 401: "UNAUTHORIZED", 426: "APP_UPDATE_REQUIRED" }[wantStatus];
    expect(await response.json()).toStrictEqual({ code: wantCode });
  });

  it("公開ページの窓口は版を見ない", async () => {
    const response = await exports.default.fetch("https://relay.test/pub/projects", {
      headers: { "LT-Protocol": "2" },
    });
    expect(response.status).not.toBe(426);
  });
});
