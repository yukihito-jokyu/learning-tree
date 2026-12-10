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

// 見る人の住所（Cloudflare が付ける CF-Connecting-IP）の SHA-256 の小文字16進。表 relay_passphrase_attempts の client_key で、
// 住所そのものは置かない（設計書）。見出しが無い（手元で動かすとき）なら、空の文字列のハッシュを1つの住所として数える
// （人が決めた（2026-12-10、PR #267 の質問で答えた））
export function clientKey(request: Request): Promise<string> {
  return sha256Hex(request.headers.get("CF-Connecting-IP") ?? "");
}

function hexBytes(hex: string): Uint8Array {
  return Uint8Array.from(hex.match(/../gu) ?? [], (pair) => Number.parseInt(pair, hexRadix));
}

// 合言葉の照合（設計書の判断「合言葉はPCアプリが自動で作る」）。PC と同じく、合言葉の UTF-8 を塩付きの PBKDF2（SHA-256）で
// 32バイトにし、置いたハッシュと定数時間で比べる
const passphraseHashBits = 256;

export async function passphraseMatches(
  passphrase: string,
  stored: { salt: string; iterations: number; hash: string },
): Promise<boolean> {
  const key = await crypto.subtle.importKey("raw", encoder.encode(passphrase), "PBKDF2", false, ["deriveBits"]);
  const derived = await crypto.subtle.deriveBits(
    { name: "PBKDF2", hash: "SHA-256", salt: hexBytes(stored.salt), iterations: stored.iterations },
    key,
    passphraseHashBits,
  );
  const expected = hexBytes(stored.hash);
  return derived.byteLength === expected.byteLength && crypto.subtle.timingSafeEqual(derived, expected);
}
