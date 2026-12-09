import type { z } from "zod";

const statusByCode = {
  INVALID_INPUT: 400,
  // 公開の情報を置けなかった（設計書「公開の情報を置く・消す」の failed。項目の不合格を含む）
  FAILED: 400,
  UNAUTHORIZED: 401,
  NOT_FOUND: 404,
  METHOD_NOT_ALLOWED: 405,
  // より新しい revision がある（設計書「公開の情報を置く・消す」の stale）
  STALE: 409,
  // コードが無い・期限切れ・使用済み・無効（設計書「コードでスマホをつなぐ」の code_invalid）
  CODE_INVALID: 409,
  // paired のスマホが5台ある（設計書「コードでスマホをつなぐ」の device_limit）
  DEVICE_LIMIT: 409,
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

export function jsonResponse(body: unknown): Response {
  return new Response(JSON.stringify(body), { headers: responseHeaders });
}

// エラーの答えは {"code": "<コード>"} に、設計書が決めた項目（field など）だけを足す
export function errorResponse(code: ErrorCode, extra: Record<string, string | number> = {}): Response {
  return new Response(JSON.stringify({ code, ...extra }), { status: statusByCode[code], headers: responseHeaders });
}

// 形の不合格で、最初の不合格の項目のパスを field にする
export function fieldOf(error: z.ZodError): string {
  return error.issues[0]?.path.map(String).join(".") ?? "";
}

// 本文を上限まで読む。上限を超えたときと JSON でないときは undefined を返す（その後の safeParse で不合格になる）
export async function readJson(
  request: Request,
  maxBytes: number,
): Promise<{ tooLarge: true } | { tooLarge: false; value: unknown }> {
  const body = await request.arrayBuffer();
  if (body.byteLength > maxBytes) {
    return { tooLarge: true };
  }
  try {
    return { tooLarge: false, value: JSON.parse(new TextDecoder().decode(body)) };
  } catch {
    return { tooLarge: false, value: undefined };
  }
}
