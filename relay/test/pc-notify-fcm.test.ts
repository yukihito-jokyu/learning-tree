import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { z } from "zod";

import type { Call, Google } from "./notify-fixture";
import {
  exec,
  fakeGoogle,
  fcmUrl,
  helloed,
  insertDevice,
  json,
  notify,
  projectId,
  pushSubscription,
  resetTables,
  serviceAccount,
  tokenOk,
  tokenUri,
  useServiceAccount,
} from "./notify-fixture";

// 知らせを FCM の HTTP v1 で送る（運用の設計書 IF004「GoogleのOAuthとFCMへの送信（取り次ぎ役から）」）。
// Google の OAuth と FCM への fetch を差し替え、送る中身・アクセストークン・FCM の答えごとの扱いを確かめる

const fcmErrorType = "type.googleapis.com/google.firebase.fcm.v1.FcmError";
const subscription = JSON.stringify({ fcm_token: "fcm-token-1" });

let account: Awaited<ReturnType<typeof serviceAccount>>;
let email: string;

beforeAll(async () => {
  account = await serviceAccount();
});

beforeEach(async () => {
  await resetTables();
  email = `${crypto.randomUUID()}@test.iam.gserviceaccount.com`;
  await useServiceAccount(account.json(email));
});

afterEach(() => {
  vi.restoreAllMocks();
});

function base64UrlDecode(text: string): Uint8Array {
  const base64 = text.replaceAll("-", "+").replaceAll("_", "/");
  return Uint8Array.from(atob(base64), (char) => char.codePointAt(0) ?? 0);
}

function callTo(calls: Call[], url: string): Call {
  const call = calls.find((each) => each.url === url);
  if (call === undefined) {
    throw new Error(`no call to ${url}`);
  }
  return call;
}

function decodePart(part: string): unknown {
  return JSON.parse(new TextDecoder().decode(base64UrlDecode(part)));
}

// JWT の見出しが RS256 で、署名がテストの鍵の公開鍵で通ることを確かめ、クレームを返す
async function verifiedClaims(assertion: string): Promise<{ iat: number } & Record<string, unknown>> {
  const [header = "", claims = "", signature = ""] = assertion.split(".");
  expect(decodePart(header)).toStrictEqual({ alg: "RS256", typ: "JWT" });
  const valid = await crypto.subtle.verify(
    "RSASSA-PKCS1-v1_5",
    account.publicKey,
    base64UrlDecode(signature),
    new TextEncoder().encode(`${header}.${claims}`),
  );
  expect(valid).toBe(true);
  return z.object({ iat: z.number() }).loose().parse(decodePart(claims));
}

function fcmCalled(calls: Call[]): boolean {
  return calls.some((call) => call.url === fcmUrl);
}

// notify を1通送り、答えと fetch の記録を返す
async function send(
  google: Google,
  fields: { kind?: string; title?: string } = {},
): Promise<{ answer: unknown; calls: Call[]; deviceId: string }> {
  const calls = fakeGoogle(google);
  const deviceId = await insertDevice();
  const pc = await helloed();
  const id = crypto.randomUUID();
  notify(pc, { id, deviceId, ...fields });
  const answer = await pc.next();
  return { answer: { ...z.object({ id: z.string() }).loose().parse(answer), id: "id" }, calls, deviceId };
}

describe("FCM へ送る中身", () => {
  it("RS256 の JWT をアクセストークンに換え、設計書の6項目だけを送る", async () => {
    const { answer, calls } = await send({ oauth: tokenOk, fcm: () => json({}) }, { kind: "failed" });
    expect(answer).toStrictEqual({ type: "notify_result", id: "id", outcome: "sent" });
    expect(calls.map((call) => call.url)).toStrictEqual([tokenUri, fcmUrl]);
    const form = new URLSearchParams(callTo(calls, tokenUri).body);
    expect(form.get("grant_type")).toBe("urn:ietf:params:oauth:grant-type:jwt-bearer");
    const claims = await verifiedClaims(form.get("assertion") ?? "");
    expect(claims).toStrictEqual({
      iss: email,
      scope: "https://www.googleapis.com/auth/firebase.messaging",
      aud: tokenUri,
      iat: claims.iat,
      exp: claims.iat + 3600,
    });
    const fcm = callTo(calls, fcmUrl);
    expect(fcm.url).toContain(projectId);
    expect(fcm.authorization).toBe("Bearer access-1");
    expect(JSON.parse(fcm.body)).toStrictEqual({
      message: {
        token: "fcm-token-1",
        notification: { title: "作成に失敗しました", body: "Go の入門" },
        data: { kind: "failed", request_id: "cccccccc-dddd-4eee-8fff-000000000000" },
        android: { priority: "high" },
      },
    });
  });

  it("完了の題は「作成が終わりました」で、本文の題は100文字（コードポイント）で切る", async () => {
    const title = `${"あ".repeat(98)}😀😀😀`;
    const { calls } = await send({ oauth: tokenOk, fcm: () => json({}) }, { kind: "done", title });
    const body = z
      .object({ message: z.object({ notification: z.object({ title: z.string(), body: z.string() }) }) })
      .parse(JSON.parse(calls[1]?.body ?? ""));
    expect(body.message.notification).toStrictEqual({ title: "作成が終わりました", body: `${"あ".repeat(98)}😀😀` });
  });
});

describe("FCM の答え", () => {
  it.each([
    { name: "500", fcm: () => json({}, 500), status: 500, kept: true },
    {
      name: "INVALID_ARGUMENT の 400",
      fcm: () =>
        json({ error: { code: 400, details: [{ "@type": fcmErrorType, errorCode: "INVALID_ARGUMENT" }] } }, 400),
      status: 400,
      kept: true,
    },
    { name: "JSON でない 400", fcm: () => new Response("bad", { status: 400 }), status: 400, kept: true },
    { name: "404", fcm: () => json({ error: { code: 404 } }, 404), status: 404, kept: false },
    {
      name: "UNREGISTERED の 400",
      fcm: () => json({ error: { code: 400, details: [{ "@type": fcmErrorType, errorCode: "UNREGISTERED" }] } }, 400),
      status: 400,
      kept: false,
    },
    {
      name: "送信の例外",
      fcm: () => Promise.reject(new Error("network")),
      status: 0,
      kept: true,
    },
  ])("$name なら failed（$status）を返し、届け先を残すか消す", async ({ fcm, status, kept }) => {
    const { answer, deviceId } = await send({ oauth: tokenOk, fcm });
    expect(answer).toStrictEqual({ type: "notify_result", id: "id", outcome: "failed", status });
    expect(await pushSubscription(deviceId)).toBe(kept ? subscription : null);
  });

  it("送っている間にスマホが新しいトークンを登録したら、無効の答えでも新しい届け先は消さない", async () => {
    const calls = fakeGoogle({
      oauth: tokenOk,
      fcm: async () => {
        await new Promise((resolve) => {
          setTimeout(resolve, 300);
        });
        return json({}, 404);
      },
    });
    const deviceId = await insertDevice();
    const pc = await helloed();
    const id = crypto.randomUUID();
    notify(pc, { id, deviceId });
    // FCM の答えを待つ間に、新しいトークンを登録する
    await vi.waitFor(() => {
      expect(fcmCalled(calls)).toBe(true);
    });
    const renewed = JSON.stringify({ fcm_token: "fcm-token-2" });
    await exec(
      (sql) =>
        void sql.exec("UPDATE relay_devices SET push_subscription_json = ? WHERE device_id = ?", renewed, deviceId),
    );
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "failed", status: 404 });
    expect(await pushSubscription(deviceId)).toBe(renewed);
  });
});

describe("鍵とアクセストークン", () => {
  it.each([
    { name: "鍵が無い", value: undefined },
    { name: "鍵が空の文字列", value: "" },
    { name: "鍵が JSON でない", value: "x" },
  ])("$name なら送らずに failed（0）を返す", async ({ value }) => {
    await useServiceAccount(value);
    const { answer, calls } = await send({ oauth: tokenOk, fcm: () => json({}) });
    expect(answer).toStrictEqual({ type: "notify_result", id: "id", outcome: "failed", status: 0 });
    expect(calls).toStrictEqual([]);
  });

  it.each([
    { name: "OAuth が 400", oauth: () => json({ error: "invalid_grant" }, 400) },
    { name: "OAuth の答えにトークンが無い", oauth: () => json({ expires_in: 3600 }) },
  ])("$name なら FCM へ送らずに failed（0）を返す", async ({ oauth }) => {
    const { answer, calls } = await send({ oauth, fcm: () => json({}) });
    expect(answer).toStrictEqual({ type: "notify_result", id: "id", outcome: "failed", status: 0 });
    expect(calls.map((call) => call.url)).toStrictEqual([tokenUri]);
  });

  it.each([
    { name: "期限まで1時間なら使い回す", expiresIn: 3600, oauthCalls: 1 },
    { name: "期限まで6分なら使い回す", expiresIn: 360, oauthCalls: 1 },
    { name: "期限まで5分ちょうどなら取り直す", expiresIn: 300, oauthCalls: 2 },
  ])("$name", async ({ expiresIn, oauthCalls }) => {
    const calls = fakeGoogle({
      oauth: () => json({ access_token: "access-1", expires_in: expiresIn }),
      fcm: () => json({}),
    });
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id: crypto.randomUUID(), deviceId });
    expect(await pc.next()).toMatchObject({ outcome: "sent" });
    notify(pc, { id: crypto.randomUUID(), deviceId });
    expect(await pc.next()).toMatchObject({ outcome: "sent" });
    expect(calls.filter((call) => call.url === tokenUri)).toHaveLength(oauthCalls);
    expect(calls.filter((call) => call.url === fcmUrl)).toHaveLength(2);
  });
});
