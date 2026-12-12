import type { z } from "zod";

const statusByCode = {
  INVALID_INPUT: 400,
  // 公開の情報を置けなかった（設計書「公開の情報を置く・消す」の failed。項目の不合格を含む）
  FAILED: 400,
  UNAUTHORIZED: 401,
  // 合言葉が要る・違う・試行が多すぎる（設計書「マップの情報を取る」。状態の番号は人が決めた（2026-12-10、PR #267 の質問で答えた））
  PASSPHRASE_REQUIRED: 401,
  WRONG_PASSPHRASE: 403,
  RATE_LIMITED: 429,
  NOT_FOUND: 404,
  METHOD_NOT_ALLOWED: 405,
  // スマホアプリの取り決めの版を受けない（設計書「スマホの操作を取り次ぐ」の要求の欠落と未知項目）。Upgrade の見出しは付けない
  // （RFC 9110 の 15.5.22 から外れる理由は同じ節。人が決めた（2026-12-10、PR #266 の質問で答えた））
  APP_UPDATE_REQUIRED: 426,
  // より新しい revision がある（設計書「公開の情報を置く・消す」の stale）
  STALE: 409,
  // コードが無い・期限切れ・使用済み・無効（設計書「コードでスマホをつなぐ」の code_invalid）
  CODE_INVALID: 409,
  // paired のスマホが5台ある（設計書「コードでスマホをつなぐ」の device_limit）
  DEVICE_LIMIT: 409,
  // PC が取り次ぎ役とつながっていない（設計書「スマホの操作を取り次ぐ」の pc_offline）
  PC_OFFLINE: 503,
  // 15秒までに PC の答えが来なかった。PC で処理されたかは分からない（同じ節の unknown）
  RESULT_UNKNOWN: 504,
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

// 公開ページの画像の答え（設計書「公開ページの画像を取る」）。中身が変わらないので長く覚えてよい印を付け、ほかの見出しは窓口の答えと同じにする
export function imageResponse(bytes: ArrayBuffer): Response {
  return new Response(bytes, {
    headers: {
      ...responseHeaders,
      "Content-Type": "image/jpeg",
      "Cache-Control": "public, max-age=31536000, immutable",
    },
  });
}

// エラーの答えは {"code": "<コード>"} に、設計書が決めた項目（field など）だけを足す
export function errorResponse(code: ErrorCode, extra: Record<string, string | number> = {}): Response {
  return new Response(JSON.stringify({ code, ...extra }), { status: statusByCode[code], headers: responseHeaders });
}

// PC の境界が操作を断った答え（設計書「スマホの操作を取り次ぐ」の rejected）。code は PC のコードなので statusByCode を通さず、
// PC の NOT_FOUND も INVALID_INPUT も 409 で code と detail を返す（人が決めた（2026-12-09、PR #260 の質問で答えた））
export function rejectedResponse(code: string, detail: Record<string, unknown> | null): Response {
  return new Response(JSON.stringify({ code, detail }), { status: 409, headers: responseHeaders });
}

// 形の不合格で、最初の不合格の項目のパスを field にする
export function fieldOf(error: z.ZodError): string {
  return error.issues[0]?.path.map(String).join(".") ?? "";
}

// JSON の文字列を読む。JSON でなければ undefined を返す（hub.ts が PC の1通を読むのに使う。hub.ts を oxlint の max-lines に
// 収めるために #82 で hub.ts から移した）
// PC との接続の1通の上限（設計書「取り次ぎ役との常時の接続（PC）」の最大サイズ。1MiB）
const maxMessageBytes = 1_048_576;

// WebSocket の1通を文字列にする。1MiB を超えれば undefined を返す（hub.ts を max-lines に収めるため #83 で移した）
export function messageText(message: string | ArrayBuffer): string | undefined {
  const bytes = typeof message === "string" ? new TextEncoder().encode(message).byteLength : message.byteLength;
  if (bytes > maxMessageBytes) {
    return undefined;
  }
  return typeof message === "string" ? message : new TextDecoder().decode(message);
}

export function parseJson(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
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
