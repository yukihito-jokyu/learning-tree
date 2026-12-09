// 鍵の確かめ（設計書「取り次ぎ役との常時の接続（PC）」の検査順の1つ目）。
// PC の鍵は Authorization: Bearer <鍵> で受け、その文字列の SHA-256 の16進を秘密の値 PC_KEY_SHA256 と定数時間で比べる

const encoder = new TextEncoder();
const hexRadix = 16;
const hexDigitsPerByte = 2;
const bearerPrefix = "Bearer ";

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", encoder.encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(hexRadix).padStart(hexDigitsPerByte, "0")).join("");
}

function bearerToken(request: Request): string | undefined {
  const header = request.headers.get("Authorization");
  if (header === null || !header.startsWith(bearerPrefix)) {
    return undefined;
  }
  return header.slice(bearerPrefix.length);
}

export async function authorizePc(request: Request, env: Env): Promise<boolean> {
  const token = bearerToken(request);
  if (token === undefined) {
    return false;
  }
  const actual = encoder.encode(await sha256Hex(token));
  const expected = encoder.encode(env.PC_KEY_SHA256);
  return actual.byteLength === expected.byteLength && crypto.subtle.timingSafeEqual(actual, expected);
}
