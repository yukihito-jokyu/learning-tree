import type { HubResult } from "../hub";
import type { PushRequest } from "../schemas/api";
import type { OpResult, RevokeDevice } from "../schemas/pc";
import { findDevice, insertDevice, listDevice, updateDevice, updateDevicePush } from "./devices";
import {
  deletePairingCode,
  findPairingCode,
  insertPairingCode,
  updatePairingCode,
  updatePairingCodeFailedAttempts,
  updatePairingCodeState,
} from "./pairing-codes";

// paired のスマホは5台まで、コードは5回間違えると無効にする（設計書「スマホとPCをつなぐ・外す」）
const maxPairedDevices = 5;
const maxFailedAttempts = 5;
// つなぎ込みのコードの期限（作った時刻 + 10分）（設計書の表 relay_pairing_codes）
const pairingCodeLifetimeMs = 600_000;
// つなぎ込みのコードの期限の後に行を残す長さ（1日）（設計書の表 relay_pairing_codes）
const pairingCodeRetentionMs = 86_400_000;
// コードは 000000〜999999 の6けた
const pairingCodeSpace = 1_000_000;
const pairingCodeDigits = 6;
// 32ビットの乱数のうち、pairingCodeSpace の倍数に収まる範囲。超えた値を引き直して、数字ごとの偏りをなくす
const uint32Range = 0x1_00_00_00_00;
const pairingCodeAcceptBelow = Math.floor(uint32Range / pairingCodeSpace) * pairingCodeSpace;

export type { PushRequest };

export type DeviceInput = { code: string; pcId: string; deviceId: string; tokenHash: string; name: string };

// この PC の paired のスマホが5台より少ないか（つなぐときとコードを作るときの DEVICE_LIMIT の検査）
export function hasDeviceRoom(sql: SqlStorage, pcId: string): boolean {
  return listDevice(sql, pcId).filter((device) => device.state === "paired").length < maxPairedDevices;
}

// スマホの鍵のハッシュが、この PC の paired のスマホのものなら、そのスマホの ID を返す（外した revoked の鍵は使えない）。
// 違えば null（RPC を越えるので undefined ではなく null にする）
export function pairedDeviceId(sql: SqlStorage, pcId: string, tokenHash: string): string | null {
  const row = findDevice(sql, tokenHash);
  return row?.pc_id === pcId && row.state === "paired" ? row.device_id : null;
}

// スマホを外し、PC へ返す device_revoked の1通を返す（設計書「スマホを外す・名前を変える（PCから）」）。この PC の行だけを
// revoked にして届け先を消し、行は残す。外した後は、そのスマホの鍵を /api/op と /api/push で断る。既に外したスマホと
// 知らないスマホにも同じ答えを返し、PC が送り直しをやめられるようにする（人が決めた（2026-12-09、PR #258 の質問で答えた））
export function revokeDevice(sql: SqlStorage, pcId: string, message: RevokeDevice): string {
  updateDevice(sql, pcId, message.device_id);
  return JSON.stringify({ type: "device_revoked", id: message.id, device_id: message.device_id });
}

// スマホが自分を外す op（unpair_self）に PC が success で答えたら、取り次ぎ役でもそのスマホを外す（設計書「スマホとPCをつなぐ・外す」の4。
// PC へは何も送らない）。行は残して届け先を消し、外した後はそのスマホの鍵を断る。PC が断ったとき・答えなかったときは外さない
// （PC の記録と食い違わないようにする。作業役の案（人の確認待ち、#261））
export function revokeSelf(
  sql: SqlStorage,
  pcId: string,
  input: { op: string; deviceId: string },
  result: HubResult<OpResult>,
): void {
  if (input.op === "unpair_self" && result.ok && result.value.outcome === "success") {
    updateDevice(sql, pcId, input.deviceId);
  }
}

// 知らせの受け取りを保存する（設計書「知らせの受け取りを登録する」）。この PC の paired のスマホの行だけを書き換え、届け先は
// {"fcm_token": <トークン>} の JSON にし、トークンが null なら消す。窓口が鍵を確かめた後に外されていて書き換える行が無ければ
// UNAUTHORIZED を返す。同じ内容を2回送っても、行と答えは同じになる
export function savePush(
  sql: SqlStorage,
  pcId: string,
  deviceId: string,
  input: PushRequest,
): HubResult<Record<string, never>> {
  const saved = updateDevicePush(sql, pcId, deviceId, {
    pushSubscriptionJson: input.fcm_token === null ? null : JSON.stringify({ fcm_token: input.fcm_token }),
    notifyDone: input.notify_done ? 1 : 0,
    notifyFailed: input.notify_failed ? 1 : 0,
  });
  return saved ? { ok: true, value: {} } : { ok: false, code: "UNAUTHORIZED" };
}

// hello_ok の devices。この PC の表 relay_devices の全ての行（paired と revoked）を、鍵のハッシュを除いて返す
export function deviceSummaries(
  sql: SqlStorage,
  pcId: string,
): Array<{ device_id: string; name: string; state: string }> {
  return listDevice(sql, pcId).map(({ device_id, name, state }) => ({ device_id, name, state }));
}

// コードの有無と状態・期限・台数を検査順に見て、通れば使用済みにしてスマホの行を加える。トランザクションの中で呼ぶ。
// 送られたコードがこの PC の active でなければ（無い・used・invalid）、この PC の active で期限前のコードの間違いを1増やし、
// 5回で無効にする。active で期限切れのコードは無効にするが、間違いには数えない。DEVICE_LIMIT は記録を変えない
// （主キーが (code, pc_id) なので、違う数字はどの行にも当たらない。設計書 C044 に合わせた数え方。人が決めた（2026-12-09、PR #254 の質問で答えた））
export function pairInTransaction(sql: SqlStorage, device: DeviceInput, now: number): HubResult<null> {
  const row = findPairingCode(sql, device.code, device.pcId);
  if (row?.state !== "active") {
    updatePairingCodeFailedAttempts(sql, device.pcId, now, maxFailedAttempts);
    return { ok: false, code: "CODE_INVALID" };
  }
  if (now >= row.expires_at) {
    updatePairingCodeState(sql, device.code, device.pcId, "invalid");
    return { ok: false, code: "CODE_INVALID" };
  }
  if (!hasDeviceRoom(sql, device.pcId)) {
    return { ok: false, code: "DEVICE_LIMIT" };
  }
  updatePairingCodeState(sql, device.code, device.pcId, "used");
  insertDevice(sql, {
    device_id: device.deviceId,
    pc_id: device.pcId,
    token_hash: device.tokenHash,
    name: device.name,
    state: "paired",
    push_subscription_json: null,
    notify_done: 1,
    notify_failed: 1,
    paired_at: now,
  });
  return { ok: true, value: null };
}

function randomPairingCode(): string {
  const buffer = new Uint32Array(1);
  for (;;) {
    crypto.getRandomValues(buffer);
    const [value] = buffer;
    if (value !== undefined && value < pairingCodeAcceptBelow) {
      return String(value % pairingCodeSpace).padStart(pairingCodeDigits, "0");
    }
  }
}

// 期限から1日過ぎた行を消し、前の有効なコードを無効にして、どの行とも重ならない新しいコードを active で作り、コードと期限を返す。
// paired のスマホが5台なら何も書かずに undefined を返す（DEVICE_LIMIT）。トランザクションの中で呼ぶ。
// hub.ts を oxlint の max-lines に収めるために #67 で hub.ts から移し、#261 で台数の検査と期限も移した
export function issueCodeInTransaction(
  sql: SqlStorage,
  pcId: string,
  now: number,
): { code: string; expiresAt: number } | undefined {
  if (!hasDeviceRoom(sql, pcId)) {
    return undefined;
  }
  const expiresAt = now + pairingCodeLifetimeMs;
  deletePairingCode(sql, now - pairingCodeRetentionMs);
  updatePairingCode(sql, pcId);
  // 主キーは (code, pc_id) で、使用済みと無効の行も1日残るので、残っている全ての行と重ならない数字にする
  let candidate = randomPairingCode();
  while (findPairingCode(sql, candidate, pcId) !== undefined) {
    candidate = randomPairingCode();
  }
  insertPairingCode(sql, { code: candidate, pc_id: pcId, state: "active", expires_at: expiresAt, failed_attempts: 0 });
  return { code: candidate, expiresAt };
}
