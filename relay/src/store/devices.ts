// 表 relay_devices（つないだスマホ）の読み書き。呼ぶのは hub.ts だけ
export type DeviceRow = {
  device_id: string;
  pc_id: string;
  token_hash: string;
  name: string;
  state: string;
  push_subscription_json: string | null;
  notify_done: number;
  notify_failed: number;
  paired_at: number;
};

// PC のスマホを、つないだ順に全て取る（paired と revoked の両方）
export function listDevice(sql: SqlStorage, pcId: string): DeviceRow[] {
  const q = `
    SELECT
      device_id,
      pc_id,
      token_hash,
      name,
      state,
      push_subscription_json,
      notify_done,
      notify_failed,
      paired_at
    FROM relay_devices
    WHERE pc_id = ?
    ORDER BY paired_at, device_id
  `;
  return sql.exec<DeviceRow>(q, pcId).toArray();
}

// 鍵のハッシュからスマホを取る（token_hash は一意）
export function findDevice(sql: SqlStorage, tokenHash: string): DeviceRow | undefined {
  const q = `
    SELECT
      device_id,
      pc_id,
      token_hash,
      name,
      state,
      push_subscription_json,
      notify_done,
      notify_failed,
      paired_at
    FROM relay_devices
    WHERE token_hash = ?
  `;
  return sql.exec<DeviceRow>(q, tokenHash).toArray()[0];
}

export function insertDevice(sql: SqlStorage, row: DeviceRow): void {
  const q = `
    INSERT INTO relay_devices (
      device_id,
      pc_id,
      token_hash,
      name,
      state,
      push_subscription_json,
      notify_done,
      notify_failed,
      paired_at
    )
    VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
  `;
  sql.exec(
    q,
    row.device_id,
    row.pc_id,
    row.token_hash,
    row.name,
    row.state,
    row.push_subscription_json,
    row.notify_done,
    row.notify_failed,
    row.paired_at,
  );
}

// この PC のスマホを外す。外したら知らせの届け先を消し、行は残す（設計書 data.md の relay_devices）。
// 既に外した行と、無い行（ほかの PC のスマホを含む）は変えない
export function updateDevice(sql: SqlStorage, pcId: string, deviceId: string): void {
  const q = `
    UPDATE relay_devices
    SET
      state = 'revoked',
      push_subscription_json = NULL
    WHERE device_id = ?
      AND pc_id = ?
  `;
  sql.exec(q, deviceId, pcId);
}
