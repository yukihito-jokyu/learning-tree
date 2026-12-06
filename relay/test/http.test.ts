import { describe, expect, it } from "vitest";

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
});
