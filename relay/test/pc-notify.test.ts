import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";

import type { Call } from "./notify-fixture";
import {
  exec,
  fakeGoogle,
  fcmUrl,
  helloed,
  insertDevice,
  json,
  notify,
  resetTables,
  serviceAccount,
  tokenOk,
  useServiceAccount,
} from "./notify-fixture";

// 知らせを送る（設計書「知らせを送る（PCから取り次ぎ役へ）」）の検査順・記録・重複・形。
// FCM の答えごとの扱いとアクセストークンは pc-notify-fcm.test.ts

const id = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee";
const dayMs = 86_400_000;

let account: Awaited<ReturnType<typeof serviceAccount>>;
let calls: Call[];

beforeAll(async () => {
  account = await serviceAccount();
});

beforeEach(async () => {
  await resetTables();
  await useServiceAccount(account.json(`${crypto.randomUUID()}@test.iam.gserviceaccount.com`));
  calls = fakeGoogle({ oauth: tokenOk, fcm: () => json({ name: "projects/x/messages/1" }) });
});

afterEach(() => {
  vi.restoreAllMocks();
});

function sentRows(): Promise<Array<{ id: string; outcome: string }>> {
  return exec((sql) =>
    sql.exec<{ id: string; outcome: string }>("SELECT id, outcome FROM relay_sent_notifications ORDER BY id").toArray(),
  );
}

describe("notify の検査順", () => {
  it.each([
    { name: "外したスマホ", device: { state: "revoked" }, kind: "done", reason: "revoked" },
    {
      name: "ほかの PC のスマホ",
      device: { pcId: "99999999-2222-4333-8444-555555555555" },
      kind: "done",
      reason: "revoked",
    },
    { name: "完了の知らせを止めた", device: { notifyDone: 0 }, kind: "done", reason: "disabled" },
    { name: "失敗の知らせを止めた", device: { notifyFailed: 0 }, kind: "failed", reason: "disabled" },
    { name: "届け先が無い", device: { fcmToken: null }, kind: "done", reason: "no_subscription" },
    {
      name: "外して、知らせも止めた（paired の検査が先）",
      device: { state: "revoked", notifyDone: 0 },
      kind: "done",
      reason: "revoked",
    },
    {
      name: "知らせを止めて、届け先も無い（種類の検査が先）",
      device: { notifyDone: 0, fcmToken: null },
      kind: "done",
      reason: "disabled",
    },
  ])("$name なら送らずに skipped（$reason）を返し、記録する", async ({ device, kind, reason }) => {
    const deviceId = await insertDevice(device);
    const pc = await helloed();
    notify(pc, { id, deviceId, kind });
    const answer = { type: "notify_result", id, outcome: "skipped", reason };
    expect(await pc.next()).toStrictEqual(answer);
    expect(calls).toStrictEqual([]);
    expect(await sentRows()).toStrictEqual([{ id, outcome: JSON.stringify(answer) }]);
  });

  it("relay_devices に無い device_id は skipped（revoked）を返す", async () => {
    const pc = await helloed();
    notify(pc, { id, deviceId: crypto.randomUUID() });
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "skipped", reason: "revoked" });
  });

  it("届けられるなら FCM で送り、sent を返して記録する", async () => {
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id, deviceId, kind: "failed" });
    const answer = { type: "notify_result", id, outcome: "sent" };
    expect(await pc.next()).toStrictEqual(answer);
    expect(calls.map((call) => call.url)).toStrictEqual(["https://oauth2.test/token", fcmUrl]);
    expect(await sentRows()).toStrictEqual([{ id, outcome: JSON.stringify(answer) }]);
  });
});

describe("notify の再送", () => {
  it("同じ id の再送には、送らずに前の答えを返す", async () => {
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id, deviceId });
    expect(await pc.next()).toMatchObject({ outcome: "sent" });
    // 前の答えの後に外しても、7日以内なら前の答えを返す
    await exec((sql) => void sql.exec("UPDATE relay_devices SET state = 'revoked' WHERE device_id = ?", deviceId));
    notify(pc, { id, deviceId });
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "sent" });
    expect(calls.filter((call) => call.url === fcmUrl)).toHaveLength(1);
  });

  it("failed は記録しないので、同じ id を送り直すと送る", async () => {
    calls = fakeGoogle({ oauth: tokenOk, fcm: () => json({}, 500) });
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id, deviceId });
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "failed", status: 500 });
    expect(await sentRows()).toStrictEqual([]);
    notify(pc, { id, deviceId });
    expect(await pc.next()).toMatchObject({ outcome: "failed" });
    expect(calls.filter((call) => call.url === fcmUrl)).toHaveLength(2);
  });

  it("加えるときに7日より古い行を消し、7日より古い同じ id には前の答えを返さない", async () => {
    const now = Date.now();
    const keptId = "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee";
    const oldId = "cccccccc-bbbb-4ccc-8ddd-eeeeeeeeeeee";
    await exec((sql) => {
      const insert = "INSERT INTO relay_sent_notifications (id, outcome, at) VALUES (?, ?, ?)";
      sql.exec(insert, id, '{"old":true}', now - 8 * dayMs);
      sql.exec(insert, oldId, "{}", now - 7 * dayMs - 60_000);
      sql.exec(insert, keptId, '{"kept":true}', now - 7 * dayMs + 60_000);
    });
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id, deviceId });
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "sent" });
    expect((await sentRows()).map((row) => row.id)).toStrictEqual([id, keptId]);
    notify(pc, { id: keptId, deviceId });
    expect(await pc.next()).toStrictEqual({ kept: true });
  });

  it("FCM の答えを待つ間に来た同じ id の notify は送らず、答えない", async () => {
    const fcmCalls: number[] = [];
    calls = fakeGoogle({
      oauth: tokenOk,
      fcm: async () => {
        fcmCalls.push(Date.now());
        await new Promise((resolve) => {
          setTimeout(resolve, 300);
        });
        return json({});
      },
    });
    const deviceId = await insertDevice();
    const pc = await helloed();
    notify(pc, { id, deviceId });
    notify(pc, { id, deviceId });
    // 2通目に答えが無いことは、後に送った issue_code の答えが先に来て、notify_result が1通だけであることで確かめる
    pc.ws.send(JSON.stringify({ type: "issue_code", id: crypto.randomUUID() }));
    expect(await pc.next()).toMatchObject({ type: "issue_code_result" });
    expect(await pc.next()).toStrictEqual({ type: "notify_result", id, outcome: "sent" });
    const after = crypto.randomUUID();
    pc.ws.send(JSON.stringify({ type: "issue_code", id: after }));
    expect(await pc.next()).toMatchObject({ type: "issue_code_result", id: after });
    expect(fcmCalls).toHaveLength(1);
  });
});

describe("形の違う notify", () => {
  const deviceIdPlaceholder = "00000000-0000-4000-8000-000000000000";
  it.each([
    { name: "未知のキーがある", patch: { x: 1 } },
    { name: "id が UUID でない", patch: { id: "1" } },
    { name: "device_id が UUID でない", patch: { device_id: "x" } },
    { name: "kind が done でも failed でもない", patch: { kind: "running" } },
    { name: "title が文字列でない", patch: { title: 1 } },
    { name: "request_id が無い", patch: { request_id: undefined } },
  ])("$name なら送らず、答えず、接続を閉じない", async ({ patch }) => {
    const deviceId = await insertDevice();
    const pc = await helloed();
    const message = {
      type: "notify",
      id,
      device_id: deviceId,
      kind: "done",
      title: "題",
      request_id: deviceIdPlaceholder,
      ...patch,
    };
    pc.ws.send(JSON.stringify(message));
    const after = crypto.randomUUID();
    pc.ws.send(JSON.stringify({ type: "issue_code", id: after }));
    expect(await pc.next()).toMatchObject({ type: "issue_code_result", id: after });
    expect(calls).toStrictEqual([]);
    expect(await sentRows()).toStrictEqual([]);
  });
});
