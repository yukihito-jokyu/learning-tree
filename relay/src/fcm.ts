// Android のアプリへ Firebase Cloud Messaging（HTTP v1）で知らせを送る（IF032）。
// サービスアカウントの鍵（秘密の値 FCM_SERVICE_ACCOUNT の JSON）で RS256 の JWT を作り、Google の OAuth 2.0 で
// 短い期限のアクセストークンに換えてから送る。アクセストークンは期限の 5 分前まで、この Worker の実体の中で使い回す。
// 参照: https://firebase.google.com/docs/cloud-messaging/auth-server

export type ServiceAccount = { client_email: string; private_key: string; project_id: string; token_uri?: string };

const SCOPE = "https://www.googleapis.com/auth/firebase.messaging";
const TOKEN_URI = "https://oauth2.googleapis.com/token";

const b64url = (b: ArrayBuffer | Uint8Array | string) => {
  const bytes = typeof b === "string" ? new TextEncoder().encode(b) : b instanceof Uint8Array ? b : new Uint8Array(b);
  let s = "";
  for (const x of bytes) s += String.fromCharCode(x);
  return btoa(s).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
};

/** JSON の文字列を読み、必要な 3 つの項目があるときだけ返す。 */
export function parseServiceAccount(json: string | undefined): ServiceAccount | null {
  if (!json) return null;
  try {
    const a = JSON.parse(json) as Partial<ServiceAccount>;
    if (typeof a.client_email !== "string" || typeof a.private_key !== "string" || typeof a.project_id !== "string")
      return null;
    return a as ServiceAccount;
  } catch {
    return null;
  }
}

function pemToPkcs8(pem: string): Uint8Array<ArrayBuffer> {
  const body = pem.replace(/-----(BEGIN|END) PRIVATE KEY-----/g, "").replace(/\s+/g, "");
  return Uint8Array.from(atob(body), (c) => c.charCodeAt(0));
}

/** Google の OAuth 2.0 に出す、署名した JWT（有効 1 時間）を作る。 */
export async function signedAssertion(a: ServiceAccount, nowSec: number): Promise<string> {
  const head = b64url(JSON.stringify({ alg: "RS256", typ: "JWT" }));
  const claims = b64url(
    JSON.stringify({
      iss: a.client_email,
      scope: SCOPE,
      aud: a.token_uri ?? TOKEN_URI,
      iat: nowSec,
      exp: nowSec + 3600,
    }),
  );
  const key = await crypto.subtle.importKey(
    "pkcs8",
    pemToPkcs8(a.private_key),
    { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const sig = await crypto.subtle.sign("RSASSA-PKCS1-v1_5", key, new TextEncoder().encode(`${head}.${claims}`));
  return `${head}.${claims}.${b64url(sig)}`;
}

let cached: { email: string; token: string; until: number } | null = null;

async function accessToken(a: ServiceAccount): Promise<string> {
  const now = Date.now();
  if (cached && cached.email === a.client_email && cached.until > now) return cached.token;
  const assertion = await signedAssertion(a, Math.floor(now / 1000));
  const res = await fetch(a.token_uri ?? TOKEN_URI, {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({ grant_type: "urn:ietf:params:oauth:grant-type:jwt-bearer", assertion }),
  });
  if (!res.ok) throw new Error(`OAuth ${res.status}`);
  const t = (await res.json()) as { access_token: string; expires_in: number };
  cached = { email: a.client_email, token: t.access_token, until: now + (t.expires_in - 300) * 1000 };
  return t.access_token;
}

export type FcmResult = { status: number; unregistered: boolean };

/** 1 台へ送る。題は通知の本文に、種類と依頼の ID はアプリが読むデータに入れる。 */
export async function sendFcm(
  a: ServiceAccount,
  token: string,
  p: { kind: "done" | "failed"; title: string; request_id: string },
  base = "https://fcm.googleapis.com",
): Promise<FcmResult> {
  let bearer: string;
  try {
    bearer = await accessToken(a);
  } catch {
    return { status: 0, unregistered: false };
  }
  let res: Response;
  try {
    res = await fetch(`${base}/v1/projects/${a.project_id}/messages:send`, {
      method: "POST",
      headers: { Authorization: `Bearer ${bearer}`, "Content-Type": "application/json" },
      body: JSON.stringify({
        message: {
          token,
          notification: { title: p.kind === "done" ? "作成が終わりました" : "作成に失敗しました", body: p.title },
          data: { kind: p.kind, request_id: p.request_id },
          android: { priority: "high", notification: { channel_id: "creation" } },
        },
      }),
    });
  } catch {
    // つながらない・答えが壊れているときも、PC へ failed を返して送り直してもらう（運用 IF004）。
    return { status: 0, unregistered: false };
  }
  let unregistered = res.status === 404;
  if (res.status === 400 || res.status === 404) {
    const e = (await res.json().catch(() => ({}))) as { error?: { details?: { errorCode?: string }[] } };
    unregistered ||= (e.error?.details ?? []).some((d) => d.errorCode === "UNREGISTERED");
  }
  return { status: res.status, unregistered };
}
