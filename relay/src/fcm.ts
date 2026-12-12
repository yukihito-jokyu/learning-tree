import { z } from "zod";

// FCM の HTTP v1 で知らせを1通送る（運用の設計書 IF004「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」）。
// 外の部品は足さず、crypto.subtle と fetch で書く（relay の patterns 6）。保管を触らず、notify.ts だけが使う。
// 根拠：サービスアカウントの JWT とアクセストークンへの交換は https://developers.google.com/identity/protocols/oauth2/service-account 、
// 送り方は https://firebase.google.com/docs/cloud-messaging/send/v1-api と
// https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages 、エラーの errorCode は
// https://firebase.google.com/docs/reference/fcm/rest/v1/ErrorCode （#83 で確かめた）

const messagingScope = "https://www.googleapis.com/auth/firebase.messaging";
const jwtBearerGrantType = "urn:ietf:params:oauth:grant-type:jwt-bearer";
// JWT の期限は発行から1時間まで（Google の資料）
const assertionLifetimeSeconds = 3600;
// アクセストークンは期限の5分前まで使い回す（設計書の通信経路）
const tokenRefreshMarginMs = 300_000;
const msPerSecond = 1000;
const okMin = 200;
const okMax = 299;
const statusBadRequest = 400;
const statusNotFound = 404;
// OAuth の失敗・鍵が無い・送信の例外は状態値0として扱う（設計書のエラーと終了値）
const statusUnknown = 0;
// FCM のエラーの details のうち、errorCode を持つもの（google.firebase.fcm.v1.FcmError）
const fcmErrorType = "type.googleapis.com/google.firebase.fcm.v1.FcmError";

// 秘密の値 FCM_SERVICE_ACCOUNT（Firebase のサービスアカウントの鍵の JSON）のうち使う項目。
// project_id は送り先の住所の一部になるので、プロジェクトの ID の文字だけを許す
const serviceAccountSchema = z.object({
  client_email: z.string().min(1),
  private_key: z.string().min(1),
  project_id: z.string().regex(/^[a-z0-9-]+$/u),
  token_uri: z.url({ protocol: /^https$/u }),
});

type ServiceAccount = z.infer<typeof serviceAccountSchema>;

// env からは FCM_SERVICE_ACCOUNT だけを読む。生成した Env の型には無いので（wrangler.jsonc の required に入れていない）、
// unknown から形で確かめる
const fcmEnvSchema = z.object({ FCM_SERVICE_ACCOUNT: z.string().optional() });

const tokenResponseSchema = z.object({ access_token: z.string().min(1), expires_in: z.number().positive() });

const fcmErrorDetailSchema = z.object({ "@type": z.literal(fcmErrorType), errorCode: z.string() });
const fcmErrorBodySchema = z.object({ error: z.object({ details: z.array(z.unknown()) }) });

// 送る知らせ（設計書 IF004 の要求の項目の6つ）
export type FcmNotification = { token: string; title: string; body: string; kind: string; requestId: string };

// FCM の答え。status は FCM の HTTP の状態値（送れなければ0）。unregistered はトークンが無効（404 か、errorCode が UNREGISTERED の 400）
export type FcmResult = { status: number; unregistered: boolean };

type CachedToken = { serviceAccount: string; accessToken: string; expiresAt: number };

const encoder = new TextEncoder();

function base64Url(bytes: Uint8Array): string {
  let binary = "";
  for (const byte of bytes) {
    binary += String.fromCodePoint(byte);
  }
  return btoa(binary).replaceAll("+", "-").replaceAll("/", "_").replace(/[=]+$/u, "");
}

// PEM（-----BEGIN PRIVATE KEY----- の PKCS #8）を DER のバイトにする
function pemToDer(pem: string): Uint8Array {
  const body = pem.replaceAll(/-----[A-Z ]+-----/gu, "").replaceAll(/\s/gu, "");
  return Uint8Array.from(atob(body), (char) => char.codePointAt(0) ?? 0);
}

// 無い・空の文字列・形の違う FCM_SERVICE_ACCOUNT は「鍵が無い」として undefined を返す
export function readServiceAccount(env: unknown): { raw: string; account: ServiceAccount } | undefined {
  const raw = fcmEnvSchema.safeParse(env).data?.FCM_SERVICE_ACCOUNT;
  if (raw === undefined || raw === "") {
    return undefined;
  }
  try {
    const parsed = serviceAccountSchema.safeParse(JSON.parse(raw));
    return parsed.success ? { raw, account: parsed.data } : undefined;
  } catch {
    return undefined;
  }
}

// RS256 で署名した JWT（Google の資料の「Preparing to make an authorized API call」）
async function signedAssertion(account: ServiceAccount, now: number): Promise<string> {
  const issuedAt = Math.floor(now / msPerSecond);
  const header = { alg: "RS256", typ: "JWT" };
  const claims = {
    iss: account.client_email,
    scope: messagingScope,
    aud: account.token_uri,
    iat: issuedAt,
    exp: issuedAt + assertionLifetimeSeconds,
  };
  const input = `${base64Url(encoder.encode(JSON.stringify(header)))}.${base64Url(encoder.encode(JSON.stringify(claims)))}`;
  const key = await crypto.subtle.importKey(
    "pkcs8",
    pemToDer(account.private_key),
    { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const signature = await crypto.subtle.sign("RSASSA-PKCS1-v1_5", key, encoder.encode(input));
  return `${input}.${base64Url(new Uint8Array(signature))}`;
}

// FCM の答えがトークンの無効を示すか（404 か、details の FcmError の errorCode が UNREGISTERED の 400）。
// ほかの 400 は中身の誤りとして扱い、届け先を消さない（FCM の資料は INVALID_ARGUMENT が中身の誤りでも返るとする）
async function isUnregistered(response: Response): Promise<boolean> {
  if (response.status === statusNotFound) {
    return true;
  }
  if (response.status !== statusBadRequest) {
    return false;
  }
  try {
    const body = fcmErrorBodySchema.safeParse(await response.json());
    return (body.data?.error.details ?? []).some(
      (detail) => fcmErrorDetailSchema.safeParse(detail).data?.errorCode === "UNREGISTERED",
    );
  } catch {
    return false;
  }
}

// アクセストークンを持ち、期限の5分前まで使い回す。Durable Object のメモリに置く（休止で消えれば、次に取り直す）
export class FcmClient {
  private cached: CachedToken | undefined;

  // 知らせを1通送る。例外を投げず、送れなければ状態値0で返す（設計書の切断後の扱い）
  async send(env: unknown, notification: FcmNotification, now: number): Promise<FcmResult> {
    const serviceAccount = readServiceAccount(env);
    if (serviceAccount === undefined) {
      return { status: statusUnknown, unregistered: false };
    }
    try {
      const accessToken = await this.accessToken(serviceAccount, now);
      if (accessToken === undefined) {
        return { status: statusUnknown, unregistered: false };
      }
      const response = await fetch(
        `https://fcm.googleapis.com/v1/projects/${serviceAccount.account.project_id}/messages:send`,
        {
          method: "POST",
          headers: { Authorization: `Bearer ${accessToken}`, "Content-Type": "application/json; charset=utf-8" },
          body: JSON.stringify({
            message: {
              token: notification.token,
              notification: { title: notification.title, body: notification.body },
              data: { kind: notification.kind, request_id: notification.requestId },
              android: { priority: "high" },
            },
          }),
        },
      );
      const ok = response.status >= okMin && response.status <= okMax;
      return { status: response.status, unregistered: !ok && (await isUnregistered(response)) };
    } catch {
      return { status: statusUnknown, unregistered: false };
    }
  }

  // 同じ鍵で取った、期限の5分前より前のアクセストークンがあれば使い回し、無ければ token_uri で JWT と換える。
  // 換えられなければ undefined を返す
  private async accessToken(
    serviceAccount: { raw: string; account: ServiceAccount },
    now: number,
  ): Promise<string | undefined> {
    const { cached } = this;
    if (cached?.serviceAccount === serviceAccount.raw && now < cached.expiresAt - tokenRefreshMarginMs) {
      return cached.accessToken;
    }
    const response = await fetch(serviceAccount.account.token_uri, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: new URLSearchParams({
        grant_type: jwtBearerGrantType,
        assertion: await signedAssertion(serviceAccount.account, now),
      }),
    });
    if (!response.ok) {
      return undefined;
    }
    const parsed = tokenResponseSchema.safeParse(await response.json());
    if (!parsed.success) {
      return undefined;
    }
    this.cached = {
      serviceAccount: serviceAccount.raw,
      accessToken: parsed.data.access_token,
      expiresAt: now + parsed.data.expires_in * msPerSecond,
    };
    return parsed.data.access_token;
  }
}
