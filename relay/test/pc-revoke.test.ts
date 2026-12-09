import { runInDurableObject } from "cloudflare:test";
import { env, exports } from "cloudflare:workers";
import { beforeEach, describe, expect, it } from "vitest";
import { z } from "zod";

// PC からスマホを外す（設計書「スマホを外す・名前を変える（PCから）」と「取り次ぎ役との常時の接続（PC）」の revoke_device と
// device_revoked）。pc.test.ts と api.test.ts は行の上限に近いので分けた

// vitest.config.ts の PC_KEY_SHA256 になる鍵（"0" を64文字）
const pcKey = "0".repeat(64);
// vitest.config.ts の PC_ID とは別の UUID
const otherPcId = "99999999-2222-4333-8444-555555555555";
const revokeId = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee";
const unknownDeviceId = "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff";

const insertDeviceSql =
  "INSERT INTO relay_devices (device_id, pc_id, token_hash, name, state, paired_at) VALUES (?, ?, ?, ?, ?, ?)";

type Connection = { ws: WebSocket; helloOk: unknown; next: () => Promise<unknown> };
type DeviceRow = { state: string; push_subscription_json: string | null };

function exec<T>(fn: (sql: SqlStorage) => T): Promise<T> {
  return runInDurableObject(env.RELAY.getByName(env.PC_ID), (_instance, state) => fn(state.storage.sql));
}

function deviceRow(deviceId: string): Promise<DeviceRow | undefined> {
  return exec(
    (sql) =>
      sql
        .exec<DeviceRow>("SELECT state, push_subscription_json FROM relay_devices WHERE device_id = ?", deviceId)
        .toArray()[0],
  );
}

// hello を受けた PC の接続を開き、hello_ok の後に受ける1通を順に読めるようにする
async function helloed(): Promise<Connection> {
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
  return { ws, helloOk: await next(), next };
}

const issuedSchema = z.object({ type: z.literal("issue_code_result"), code: z.string() });
const pairedSchema = z.strictObject({ device_id: z.string(), device_token: z.string() });

// PC の接続でコードを作り、スマホとして /api/pair でつなぐ。行を SQL で入れず、窓口だけでつなぐ
async function pairPhone(pc: Connection, name = "スマホ"): Promise<{ deviceId: string; token: string }> {
  pc.ws.send(JSON.stringify({ type: "issue_code", id: crypto.randomUUID() }));
  const { code } = issuedSchema.parse(await pc.next());
  const response = await exports.default.fetch("https://relay.test/api/pair", {
    method: "POST",
    body: JSON.stringify({ code, device_name: name }),
  });
  expect(response.status).toBe(200);
  const { device_id: deviceId, device_token: token } = pairedSchema.parse(await response.json());
  // 取り次ぎ役が PC へ送る paired を読み捨てる
  expect(await pc.next()).toMatchObject({ type: "paired", device_id: deviceId });
  return { deviceId, token };
}

function phoneRequest(method: string, path: string, token: string): Promise<Response> {
  return exports.default.fetch(`https://relay.test${path}`, {
    method,
    headers: { Authorization: `Bearer ${token}` },
    body: "{}",
  });
}

function revoke(pc: Connection, deviceId: string, id = revokeId): void {
  pc.ws.send(JSON.stringify({ type: "revoke_device", id, device_id: deviceId }));
}

beforeEach(async () => {
  await exec((sql) => {
    sql.exec("DELETE FROM relay_devices");
    sql.exec("DELETE FROM relay_pairing_codes");
  });
});

describe("revoke_device", () => {
  it("外したスマホの鍵は /api/op と /api/push で 401 になり、行は revoked で残る", async () => {
    const pc = await helloed();
    const phone = await pairPhone(pc);
    // 外す前は鍵が通る。/api/op は PC へ取り次いで答えを待つ（#78）ので、待たない /api/push で 401 にならないことを見る
    expect((await phoneRequest("PUT", "/api/push", phone.token)).status).not.toBe(401);
    await exec(
      (sql) =>
        void sql.exec("UPDATE relay_devices SET push_subscription_json = ? WHERE device_id = ?", "{}", phone.deviceId),
    );

    revoke(pc, phone.deviceId);

    expect(await pc.next()).toStrictEqual({ type: "device_revoked", id: revokeId, device_id: phone.deviceId });
    const responses = await Promise.all([
      phoneRequest("POST", "/api/op", phone.token),
      phoneRequest("PUT", "/api/push", phone.token),
    ]);
    const bodies = await Promise.all(responses.map((response) => response.json()));
    expect(responses.map((response) => response.status)).toStrictEqual([401, 401]);
    expect(bodies).toStrictEqual([{ code: "UNAUTHORIZED" }, { code: "UNAUTHORIZED" }]);
    // 外したら届け先を消し、行は残す（設計書 data.md の relay_devices）
    expect(await deviceRow(phone.deviceId)).toStrictEqual({ state: "revoked", push_subscription_json: null });
    // 次の hello_ok の一覧には revoked で出る
    const again = await helloed();
    expect(again.helloOk).toStrictEqual({
      type: "hello_ok",
      devices: [{ device_id: phone.deviceId, name: "スマホ", state: "revoked" }],
    });
  });

  it("外したスマホにもう一度送っても、知らない device_id でも、同じ答えを返す", async () => {
    const pc = await helloed();
    const phone = await pairPhone(pc);
    revoke(pc, phone.deviceId);
    expect(await pc.next()).toMatchObject({ type: "device_revoked", device_id: phone.deviceId });

    const secondId = crypto.randomUUID();
    revoke(pc, phone.deviceId, secondId);
    expect(await pc.next()).toStrictEqual({ type: "device_revoked", id: secondId, device_id: phone.deviceId });
    revoke(pc, unknownDeviceId);
    expect(await pc.next()).toStrictEqual({ type: "device_revoked", id: revokeId, device_id: unknownDeviceId });
    expect(await deviceRow(phone.deviceId)).toMatchObject({ state: "revoked" });
    expect(await deviceRow(unknownDeviceId)).toBeUndefined();
  });

  it("ほかの PC のスマホは外さない", async () => {
    const otherDeviceId = crypto.randomUUID();
    await exec(
      (sql) => void sql.exec(insertDeviceSql, otherDeviceId, otherPcId, otherDeviceId, "ほかのスマホ", "paired", 1),
    );
    const pc = await helloed();
    revoke(pc, otherDeviceId);
    expect(await pc.next()).toMatchObject({ type: "device_revoked", device_id: otherDeviceId });
    expect(await deviceRow(otherDeviceId)).toMatchObject({ state: "paired" });
  });

  it("5台つないだ後に1台外すと、またコードを作れる", async () => {
    // 4台は行を入れ、5台目を窓口でつなぐ
    await exec((sql) => {
      for (let index = 0; index < 4; index += 1) {
        const id = crypto.randomUUID();
        sql.exec(insertDeviceSql, id, env.PC_ID, id, `スマホ${String(index)}`, "paired", index + 1);
      }
    });
    const pc = await helloed();
    const phone = await pairPhone(pc);
    pc.ws.send(JSON.stringify({ type: "issue_code", id: revokeId }));
    expect(await pc.next()).toStrictEqual({ type: "issue_code_result", id: revokeId, code: "DEVICE_LIMIT" });

    revoke(pc, phone.deviceId);
    expect(await pc.next()).toMatchObject({ type: "device_revoked" });

    pc.ws.send(JSON.stringify({ type: "issue_code", id: revokeId }));
    // 期限が付けば、コードを作れた
    expect(issuedSchema.extend({ expires_at: z.number() }).safeParse(await pc.next()).success).toBe(true);
  });

  it.each([
    { name: "未知のキーがある", message: { type: "revoke_device", id: revokeId, device_id: unknownDeviceId, x: 1 } },
    { name: "id が UUID でない", message: { type: "revoke_device", id: "1", device_id: unknownDeviceId } },
    { name: "device_id が無い", message: { type: "revoke_device", id: revokeId } },
    { name: "device_id が UUID でない", message: { type: "revoke_device", id: revokeId, device_id: "x" } },
  ])("形の違う revoke_device（$name）は外さず、答えず、接続を閉じない", async ({ message }) => {
    const pc = await helloed();
    const phone = await pairPhone(pc);
    pc.ws.send(
      JSON.stringify({
        ...message,
        device_id: message.device_id === unknownDeviceId ? phone.deviceId : message.device_id,
      }),
    );
    // 答えが無いことは、後に送った issue_code の答えが先に来ることで確かめる
    pc.ws.send(JSON.stringify({ type: "issue_code", id: revokeId }));
    expect(await pc.next()).toMatchObject({ type: "issue_code_result", id: revokeId });
    expect(await deviceRow(phone.deviceId)).toMatchObject({ state: "paired" });
  });
});
