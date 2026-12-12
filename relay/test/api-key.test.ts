import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";

// スマホの鍵の確かめ（確認方法 C052「鍵の無い /api/op は 401 の UNAUTHORIZED」）。api.test.ts は行の上限に近いので分けた。
// つないだ鍵の /api/push の保存は api-push.test.ts で確かめる
const pairedKey = "paired-device-key";
const revokedKey = "revoked-device-key";

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

beforeEach(async () => {
  const paired = await sha256Hex(pairedKey);
  const revoked = await sha256Hex(revokedKey);
  await runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => {
    const { sql } = state.storage;
    sql.exec("DELETE FROM relay_devices");
    const insert =
      "INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, paired_at) VALUES (?, ?, ?, ?, ?, ?)";
    sql.exec(insert, crypto.randomUUID(), env.PC_ID, paired, "スマホ", "paired", 1);
    sql.exec(insert, crypto.randomUUID(), env.PC_ID, revoked, "スマホ", "revoked", 2);
  });
});

describe("スマホの鍵の確かめ（/api/op・/api/push）", () => {
  it.each([
    { name: "鍵の無い /api/op", method: "POST", path: "/api/op", key: undefined, wantStatus: 401 },
    { name: "違う鍵の /api/op", method: "POST", path: "/api/op", key: "other", wantStatus: 401 },
    { name: "外した鍵の /api/op", method: "POST", path: "/api/op", key: revokedKey, wantStatus: 401 },
    { name: "鍵の無い /api/push", method: "PUT", path: "/api/push", key: undefined, wantStatus: 401 },
    {
      name: "つないだ鍵の /api/op（PC がつながっていない）",
      method: "POST",
      path: "/api/op",
      key: pairedKey,
      wantStatus: 503,
    },
    { name: "違う鍵の /api/push", method: "PUT", path: "/api/push", key: "other", wantStatus: 401 },
    { name: "外した鍵の /api/push", method: "PUT", path: "/api/push", key: revokedKey, wantStatus: 401 },
  ])("$name は $wantStatus", async ({ method, path, key, wantStatus }) => {
    const headers: Record<string, string> = key === undefined ? {} : { Authorization: `Bearer ${key}` };
    const response = await exports.default.fetch(`https://relay.test${path}`, { method, headers, body: "{}" });
    expect(response.status).toBe(wantStatus);
    const wantCode = { 401: "UNAUTHORIZED", 503: "PC_OFFLINE" }[wantStatus];
    expect(await response.json()).toStrictEqual({ code: wantCode });
  });
});
