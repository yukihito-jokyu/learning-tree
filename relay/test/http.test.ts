import { describe, expect, it } from "vitest";

import staticHeadersFile from "../../web/public/public/_headers?raw";
import { errorResponse } from "../src/http";

const notFoundStatus = 404;
const methodNotAllowedStatus = 405;

describe("errorResponse", () => {
  it.each([
    { code: "NOT_FOUND", wantStatus: notFoundStatus },
    { code: "METHOD_NOT_ALLOWED", wantStatus: methodNotAllowedStatus },
  ] as const)("$code は状態値と JSON のコードを返す", async ({ code, wantStatus }) => {
    const response = errorResponse(code);
    expect(response.status).toBe(wantStatus);
    expect(await response.json()).toStrictEqual({ code });
  });

  it("窓口の答えに静的ファイルと同じ見出しと Cache-Control: no-store を付ける", () => {
    const { headers } = errorResponse("NOT_FOUND");
    expect(Object.fromEntries(headers)).toStrictEqual({
      "content-type": "application/json; charset=utf-8",
      "cache-control": "no-store",
      "strict-transport-security": "max-age=31536000",
      "x-content-type-options": "nosniff",
      "referrer-policy": "strict-origin-when-cross-origin",
      "x-robots-tag": "noindex, nofollow",
      "content-security-policy":
        "default-src 'self'; script-src 'self' https://www.youtube.com; frame-src https://www.youtube.com; img-src 'self' https://i.ytimg.com data:; connect-src 'self'; style-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
    });
  });

  // 静的ファイルの見出しは web/public/public/_headers に、窓口の答えの見出しは http.ts に別々に書いてあるので、
  // 片方だけ変えてずれないよう突き合わせる（設計書「住所と経路で静的ファイルと窓口に振り分ける」：窓口の答えには同じ見出しと no-store）
  it("窓口の答えの見出しは、静的ファイルの _headers の見出しに Content-Type と Cache-Control を足したものと同じ", () => {
    const staticHeaders = Object.fromEntries(
      staticHeadersFile
        .split("\n")
        .filter((line) => /^\s+\S/u.test(line))
        .map((line) => {
          const separator = line.indexOf(":");
          return [line.slice(0, separator).trim().toLowerCase(), line.slice(separator + 1).trim()];
        }),
    );
    const {
      "content-type": _contentType,
      "cache-control": _cacheControl,
      ...endpointHeaders
    } = Object.fromEntries(errorResponse("NOT_FOUND").headers);
    expect(staticHeaders).toStrictEqual(endpointHeaders);
  });
});
