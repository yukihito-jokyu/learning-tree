import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { vi } from "vitest";

// 知らせのテスト（pc-notify.test.ts・pc-notify-fcm.test.ts）で使う用意。Google の OAuth と FCM への fetch を差し替え、
// サービスアカウントの鍵はテストの中で作る（PEM をコミットしない）

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
export const tokenUri = "https://oauth2.test/token";
export const projectId = "learning-tree-test";
export const fcmUrl = `https://fcm.googleapis.com/v1/projects/${projectId}/messages:send`;

export type Connection = { ws: WebSocket; next: () => Promise<unknown> };
export type Call = { url: string; authorization: string | null; body: string };
// 差し替えた Google の答え。呼ばれた中（Durable Object）で Response を作る（ほかの Durable Object の I/O は使えないため）
export type Google = { oauth: () => Response; fcm: () => Response | Promise<Response> };

export function exec<T>(fn: (sql: SqlStorage) => T): Promise<T> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => fn(state.storage.sql));
}

// Durable Object の env の FCM_SERVICE_ACCOUNT を差し替える（undefined なら無くす）。
// 秘密の値は配備ごとに決まり、テストの設定の bindings は1つなので、ここで変える
export async function useServiceAccount(value: string | undefined): Promise<void> {
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (instance) => {
    Object.defineProperty(instance, "env", {
      value: { ...env, FCM_SERVICE_ACCOUNT: value },
      configurable: true,
      writable: true,
    });
  });
}

function pem(der: ArrayBuffer): string {
  const base64 = btoa(String.fromCodePoint(...new Uint8Array(der)));
  return `-----BEGIN PRIVATE KEY-----\n${base64.replaceAll(/(.{64})/gu, "$1\n")}\n-----END PRIVATE KEY-----\n`;
}

// RSA の鍵を作り、サービスアカウントの鍵の JSON の形にする。client_email を変えると、取り次ぎ役は別の鍵として
// アクセストークンを取り直す（テストの間で使い回しが漏れないように、テストごとに変える）
export async function serviceAccount(): Promise<{ json: (email: string) => string; publicKey: CryptoKey }> {
  const pair = await crypto.subtle.generateKey(
    { name: "RSASSA-PKCS1-v1_5", modulusLength: 2048, publicExponent: new Uint8Array([1, 0, 1]), hash: "SHA-256" },
    true,
    ["sign", "verify"],
  );
  if (!("privateKey" in pair)) {
    throw new Error("no key pair");
  }
  const der = await crypto.subtle.exportKey("pkcs8", pair.privateKey);
  if (!(der instanceof ArrayBuffer)) {
    throw new TypeError("no pkcs8");
  }
  const privateKey = pem(der);
  return {
    json: (email) =>
      JSON.stringify({
        type: "service_account",
        project_id: projectId,
        private_key: privateKey,
        client_email: email,
        token_uri: tokenUri,
      }),
    publicKey: pair.publicKey,
  };
}

// fetch を差し替え、呼ばれた順に記録する
export function fakeGoogle(google: Google): Call[] {
  const calls: Call[] = [];
  vi.spyOn(globalThis, "fetch").mockImplementation(async (input, init) => {
    const request = new Request(input, init);
    calls.push({
      url: request.url,
      authorization: request.headers.get("Authorization"),
      body: new TextDecoder().decode(await request.arrayBuffer()),
    });
    if (request.url === tokenUri) {
      return google.oauth();
    }
    if (request.url === fcmUrl) {
      return google.fcm();
    }
    return new Response("unexpected", { status: 599 });
  });
  return calls;
}

export function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

export const tokenOk = (): Response => json({ access_token: "access-1", expires_in: 3600, token_type: "Bearer" });

// hello を受けた PC の接続を開き、hello_ok の後に受ける1通を順に読めるようにする
export async function helloed(): Promise<Connection> {
  const response = await exports.default.fetch("https://relay.test/pc/connect", {
    headers: { Authorization: `Bearer ${pcKey}`, Upgrade: "websocket" },
  });
  const ws = response.webSocket;
  if (ws === null) {
    throw new Error("no websocket");
  }
  const queue: string[] = [];
  const waiters: Array<(message: string) => void> = [];
  ws.addEventListener("message", (event) => {
    const message = typeof event.data === "string" ? event.data : "";
    const waiter = waiters.shift();
    if (waiter === undefined) {
      queue.push(message);
    } else {
      waiter(message);
    }
  });
  const next = async (): Promise<unknown> => {
    const message =
      queue.shift() ??
      (await new Promise<string>((resolve) => {
        waiters.push(resolve);
      }));
    return JSON.parse(message);
  };
  ws.accept();
  ws.send(JSON.stringify({ type: "hello", pc_id: env.PC_ID, protocol_version: 1 }));
  await next();
  return { ws, next };
}

type Device = { state?: string; fcmToken?: string | null; notifyDone?: number; notifyFailed?: number; pcId?: string };

// スマホの行を入れ、device_id を返す
export async function insertDevice(device: Device = {}): Promise<string> {
  const deviceId = crypto.randomUUID();
  const fcmToken = device.fcmToken === undefined ? "fcm-token-1" : device.fcmToken;
  await exec(
    (sql) =>
      void sql.exec(
        `INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, push_subscription_json, notify_done, notify_failed, paired_at)
         VALUES (?, ?, ?, 'スマホ', ?, ?, ?, ?, 1)`,
        deviceId,
        device.pcId ?? env.PC_ID,
        deviceId,
        device.state ?? "paired",
        fcmToken === null ? null : JSON.stringify({ fcm_token: fcmToken }),
        device.notifyDone ?? 1,
        device.notifyFailed ?? 1,
      ),
  );
  return deviceId;
}

export function pushSubscription(deviceId: string): Promise<string | null | undefined> {
  return exec(
    (sql) =>
      sql
        .exec<{
          push_subscription_json: string | null;
        }>("SELECT push_subscription_json FROM relay_devices WHERE device_id = ?", deviceId)
        .toArray()[0]?.push_subscription_json,
  );
}

export function notify(pc: Connection, fields: { id: string; deviceId: string; kind?: string; title?: string }): void {
  pc.ws.send(
    JSON.stringify({
      type: "notify",
      id: fields.id,
      device_id: fields.deviceId,
      kind: fields.kind ?? "done",
      title: fields.title ?? "Go の入門",
      request_id: "cccccccc-dddd-4eee-8fff-000000000000",
    }),
  );
}

export async function resetTables(): Promise<void> {
  await exec((sql) => {
    sql.exec("DELETE FROM relay_devices");
    sql.exec("DELETE FROM relay_sent_notifications");
  });
}
