import type { HubResult } from "../hub";
import { findDevice, insertDevice, listDevice, updateDevice } from "./devices";
import { findPairingCode, updatePairingCodeFailedAttempts, updatePairingCodeState } from "./pairing-codes";

// paired のスマホは5台まで、コードは5回間違えると無効にする（設計書「スマホとPCをつなぐ・外す」）
const maxPairedDevices = 5;
const maxFailedAttempts = 5;

export type DeviceInput = { code: string; pcId: string; deviceId: string; tokenHash: string; name: string };

// この PC の paired のスマホが5台より少ないか（つなぐときとコードを作るときの DEVICE_LIMIT の検査）
export function hasDeviceRoom(sql: SqlStorage, pcId: string): boolean {
  return listDevice(sql, pcId).filter((device) => device.state === "paired").length < maxPairedDevices;
}

// スマホの鍵のハッシュが、この PC の paired のスマホのものか（外した revoked の鍵は使えない）
export function isPairedToken(sql: SqlStorage, pcId: string, tokenHash: string): boolean {
  const row = findDevice(sql, tokenHash);
  return row?.pc_id === pcId && row.state === "paired";
}

// この PC のスマホを外す（PC からの revoke_device）。外した後は isPairedToken が false になり、鍵を断る。
// 既に外したスマホと知らないスマホは何も変えない
export function revokeDevice(sql: SqlStorage, pcId: string, deviceId: string): void {
  updateDevice(sql, pcId, deviceId);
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
