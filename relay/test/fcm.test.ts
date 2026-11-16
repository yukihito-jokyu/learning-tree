import { describe, expect, it } from "vitest";
import { parseServiceAccount, signedAssertion } from "../src/fcm";

const pem = (der: ArrayBuffer) =>
  `-----BEGIN PRIVATE KEY-----\n${btoa(String.fromCharCode(...new Uint8Array(der)))
    .match(/.{1,64}/g)!
    .join("\n")}\n-----END PRIVATE KEY-----\n`;

const unb64url = (s: string) =>
  Uint8Array.from(atob(s.replaceAll("-", "+").replaceAll("_", "/")), (c) => c.charCodeAt(0));

describe("FCM の鍵", () => {
  it("サービスアカウントの鍵で署名した JWT を、対の公開鍵で確かめられる", async () => {
    const k = (await crypto.subtle.generateKey(
      { name: "RSASSA-PKCS1-v1_5", modulusLength: 2048, publicExponent: new Uint8Array([1, 0, 1]), hash: "SHA-256" },
      true,
      ["sign", "verify"],
    )) as CryptoKeyPair;
    const der = (await crypto.subtle.exportKey("pkcs8", k.privateKey)) as ArrayBuffer;
    const sa = parseServiceAccount(
      JSON.stringify({ client_email: "fcm-sender@p.iam.gserviceaccount.com", private_key: pem(der), project_id: "p" }),
    );
    expect(sa).not.toBeNull();
    const jwt = await signedAssertion(sa!, 1_800_000_000);
    const [h, c, s] = jwt.split(".");
    const claims = JSON.parse(new TextDecoder().decode(unb64url(c!))) as Record<string, unknown>;
    expect(claims).toMatchObject({
      iss: "fcm-sender@p.iam.gserviceaccount.com",
      scope: "https://www.googleapis.com/auth/firebase.messaging",
      aud: "https://oauth2.googleapis.com/token",
      exp: 1_800_003_600,
    });
    const ok = await crypto.subtle.verify(
      "RSASSA-PKCS1-v1_5",
      k.publicKey,
      unb64url(s!),
      new TextEncoder().encode(`${h}.${c}`),
    );
    expect(ok).toBe(true);
  });

  it("項目の欠けた鍵や壊れた JSON は使わない", () => {
    expect(parseServiceAccount(undefined)).toBeNull();
    expect(parseServiceAccount("{")).toBeNull();
    expect(parseServiceAccount(JSON.stringify({ client_email: "a", project_id: "p" }))).toBeNull();
  });
});
