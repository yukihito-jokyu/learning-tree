import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";

// POST /api/pair の device_name の前後の空白（PC の device.New の strings.TrimSpace と同じ空白を除いてから数える。
// 人が決めた（2026-12-09、PR #254 の質問で答えた））。api.test.ts は行の上限に近いので分けた
const code = "123456";
// hub.ts のつなぎ込みのコードの期限（10分）
const pairingCodeLifetimeMs = 600_000;

function exec<T>(fn: (sql: SqlStorage) => T): Promise<T> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => fn(state.storage.sql));
}

function post(body: unknown): Promise<Response> {
  return exports.default.fetch("https://relay.test/api/pair", { method: "POST", body: JSON.stringify(body) });
}

function deviceNames(): Promise<string[]> {
  return exec((sql) =>
    sql
      .exec<{ name: string }>("SELECT name FROM relay_devices")
      .toArray()
      .map((row) => row.name),
  );
}

beforeEach(async () => {
  await exec((sql) => {
    sql.exec("DELETE FROM relay_pairing_codes");
    sql.exec("DELETE FROM relay_devices");
    sql.exec(
      "INSERT INTO relay_pairing_codes (code, pc_id, state, expires_at) VALUES (?, ?, ?, ?)",
      code,
      env.PC_ID,
      "active",
      Date.now() + pairingCodeLifetimeMs,
    );
  });
});

describe("POST /api/pair の device_name の前後の空白", () => {
  it.each([
    { name: "半角の空白だけ", deviceName: " " },
    { name: "全角の空白だけ", deviceName: "\u3000" },
    // Go の unicode.IsSpace は U+0085（NEL）を空白とするが、JS の trim は除かない
    { name: "U+0085 だけ", deviceName: "\u0085" },
    { name: "空白を除くと41文字", deviceName: ` ${"あ".repeat(41)} ` },
  ])("$name の名前は 400 の INVALID_INPUT で断り、スマホの行を加えない", async ({ deviceName }) => {
    const response = await post({ code, device_name: deviceName });
    expect(response.status).toBe(400);
    expect(await response.json()).toStrictEqual({ code: "INVALID_INPUT", field: "device_name" });
    expect(await deviceNames()).toStrictEqual([]);
  });

  it.each([
    { name: "前後に空白がある", deviceName: "  x  ", want: "x" },
    { name: "前後に改行と U+0085 がある", deviceName: "\n\u0085x\u0085\t", want: "x" },
    // JS の trim は U+FEFF を除くが、Go の strings.TrimSpace は除かないので、PC と同じく残す
    { name: "前に U+FEFF がある", deviceName: "\uFEFFx", want: "\uFEFFx" },
    { name: "空白を除くと40文字ちょうど", deviceName: ` ${"あ".repeat(40)}　`, want: "あ".repeat(40) },
  ])("$name 名前は、空白を除いて保存する", async ({ deviceName, want }) => {
    const response = await post({ code, device_name: deviceName });
    expect(response.status).toBe(200);
    expect(await deviceNames()).toStrictEqual([want]);
  });
});
