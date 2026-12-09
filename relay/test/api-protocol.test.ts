import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";
import { acceptsPhoneProtocol } from "../src/api";

// スマホの取り決めの版（設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目）。受けるのは今の版と1つ前で、
// 見出しの無い要求は版を付ける前のアプリ（版0）として扱う（作業役の案（人の確認待ち、#262））
describe("acceptsPhoneProtocol（受けられる版か）", () => {
  it.each([
    { current: 1, value: null, want: true },
    { current: 1, value: "0", want: true },
    { current: 1, value: "1", want: true },
    { current: 1, value: "2", want: false },
    { current: 1, value: "", want: false },
    { current: 1, value: "abc", want: false },
    { current: 1, value: "1.0", want: false },
    { current: 1, value: "01", want: false },
    { current: 1, value: "-1", want: false },
    { current: 2, value: null, want: false },
    { current: 2, value: "1", want: true },
    { current: 2, value: "2", want: true },
    { current: 2, value: "3", want: false },
    { current: 3, value: "1", want: false },
    { current: 3, value: "2", want: true },
    { current: 3, value: "3", want: true },
  ])("今の版 $current で $value は $want", ({ current, value, want }) => {
    expect(acceptsPhoneProtocol(value, current)).toBe(want);
  });
});

// 版はスマホの窓口（/api/）の全てで、鍵より先に見る。/pc/ と /pub/ には掛けない
describe("スマホの窓口の版の確かめ", () => {
  it.each([
    { name: "受けない版の /api/pair", method: "POST", path: "/api/pair", protocol: "2", wantStatus: 426 },
    { name: "受けない版の鍵の無い /api/op", method: "POST", path: "/api/op", protocol: "2", wantStatus: 426 },
    { name: "版の形が違う /api/push", method: "PUT", path: "/api/push", protocol: "abc", wantStatus: 426 },
    { name: "版1の鍵の無い /api/op", method: "POST", path: "/api/op", protocol: "1", wantStatus: 401 },
    // 確認方法 C052「鍵の無い /api/op は 401 の UNAUTHORIZED」は、見出しを付けずに送っても変わらない
    { name: "見出しの無い鍵の無い /api/op", method: "POST", path: "/api/op", protocol: undefined, wantStatus: 401 },
  ])("$name は $wantStatus", async ({ method, path, protocol, wantStatus }) => {
    const headers: Record<string, string> = protocol === undefined ? {} : { "LT-Protocol": protocol };
    const response = await exports.default.fetch(`https://relay.test${path}`, { method, headers, body: "{}" });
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
