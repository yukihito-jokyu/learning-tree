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

// スマホの鍵（設計書「スマホの操作を取り次ぐ」「知らせの受け取りを登録する」の検査順の1つ目）。表 relay_devices には鍵の
// SHA-256 の小文字16進だけを置くので、Authorization: Bearer <鍵> の SHA-256 を返す。鍵が無ければ undefined
export async function deviceKeyHash(request: Request): Promise<string | undefined> {
  const token = bearerToken(request);
  if (token === undefined) {
    return undefined;
  }
  const hash = await sha256Hex(token);
  return hash;
}

// スマホの鍵は256ビットの乱数を詰め物なしの base64url（32バイトで43文字）にする（設計書「コードでスマホをつなぐ」の
// device_token）。表には SHA-256 の小文字16進（tokenHash）だけを置く
const deviceTokenBytes = 32;

export async function newDeviceToken(): Promise<{ token: string; tokenHash: string }> {
  const bytes = crypto.getRandomValues(new Uint8Array(deviceTokenBytes));
  const token = btoa(String.fromCodePoint(...bytes))
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
  return { token, tokenHash: await sha256Hex(token) };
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
