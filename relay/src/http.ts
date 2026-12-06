const statusByCode = {
  NOT_FOUND: 404,
  METHOD_NOT_ALLOWED: 405,
} as const;

export type ErrorCode = keyof typeof statusByCode;

// 窓口の答えの見出し。静的ファイルの見出し（web/public/public/_headers）と同じ値に Cache-Control: no-store を足す
// （設計書「住所と経路で静的ファイルと窓口に振り分ける」の出力）
const responseHeaders = {
  "Content-Type": "application/json; charset=utf-8",
  "Cache-Control": "no-store",
  "Strict-Transport-Security": "max-age=31536000",
  "X-Content-Type-Options": "nosniff",
  "Referrer-Policy": "strict-origin-when-cross-origin",
  "X-Robots-Tag": "noindex, nofollow",
  "Content-Security-Policy":
    "default-src 'self'; script-src 'self' https://www.youtube.com; frame-src https://www.youtube.com; img-src 'self' https://i.ytimg.com data:; connect-src 'self'; style-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
};

export function errorResponse(code: ErrorCode): Response {
  return new Response(JSON.stringify({ code }), { status: statusByCode[code], headers: responseHeaders });
}
