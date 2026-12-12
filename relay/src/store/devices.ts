// 表 relay_devices（つないだスマホ）の読み書き。呼ぶのは表をまたぐ store/pairing.ts と store/notify.ts だけ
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

// この PC のスマホを device_id で取る（知らせを送るときの検査。ほかの PC のスマホは取らない）
export function findDeviceOfPc(sql: SqlStorage, pcId: string, deviceId: string): DeviceRow | undefined {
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
    WHERE device_id = ?
      AND pc_id = ?
  `;
  return sql.exec<DeviceRow>(q, deviceId, pcId).toArray()[0];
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

// この PC の paired のスマホの知らせの届け先と、知らせの有効・無効を書き換え、書き換えたかを返す（設計書「知らせの受け取りを登録する」）。
// 届け先は {"fcm_token": <トークン>} の JSON で、トークンが null なら消す（data.md の relay_devices の push_subscription_json）。
// revoked の行と、無い行（ほかの PC のスマホを含む）は変えずに false を返す
export function updateDevicePush(
  sql: SqlStorage,
  pcId: string,
  deviceId: string,
  push: { pushSubscriptionJson: string | null; notifyDone: number; notifyFailed: number },
): boolean {
  const q = `
    UPDATE relay_devices
    SET
      push_subscription_json = ?,
      notify_done = ?,
      notify_failed = ?
    WHERE device_id = ?
      AND pc_id = ?
      AND state = 'paired'
    RETURNING device_id
  `;
  const rows = sql.exec(q, push.pushSubscriptionJson, push.notifyDone, push.notifyFailed, deviceId, pcId).toArray();
  return rows.length > 0;
}

// FCM がトークンを無効と答えたので、知らせの届け先を消す（設計書「知らせを送る（PCから取り次ぎ役へ）」）。
// 送った時の届け先のままの行だけを消す。送っている間にスマホが新しいトークンを登録していたら、それは残す
export function updateDevicePushSubscription(
  sql: SqlStorage,
  pcId: string,
  deviceId: string,
  sentPushSubscriptionJson: string,
): void {
  const q = `
    UPDATE relay_devices
    SET
      push_subscription_json = NULL
    WHERE device_id = ?
      AND pc_id = ?
      AND push_subscription_json = ?
  `;
  sql.exec(q, deviceId, pcId, sentPushSubscriptionJson);
}
