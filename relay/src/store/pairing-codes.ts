// 表 relay_pairing_codes（つなぎ込みのコード）の読み書き。呼ぶのは hub.ts だけ
export type PairingCodeRow = {
  code: string;
  pc_id: string;
  state: string;
  expires_at: number;
  failed_attempts: number;
};

export function findPairingCode(sql: SqlStorage, code: string, pcId: string): PairingCodeRow | undefined {
  const q = `
    SELECT
      code,
      pc_id,
      state,
      expires_at,
      failed_attempts
    FROM relay_pairing_codes
    WHERE code = ? AND pc_id = ?
  `;
  return sql.exec<PairingCodeRow>(q, code, pcId).toArray()[0];
}

export function insertPairingCode(sql: SqlStorage, row: PairingCodeRow): void {
  const q = `
    INSERT INTO relay_pairing_codes (code, pc_id, state, expires_at, failed_attempts)
    VALUES (?, ?, ?, ?, ?)
  `;
  sql.exec(q, row.code, row.pc_id, row.state, row.expires_at, row.failed_attempts);
}

// PC の有効なコードを全て無効にする（遷移「active → invalid」の、作り直したとき）
export function updatePairingCode(sql: SqlStorage, pcId: string): void {
  const q = `
    UPDATE relay_pairing_codes
    SET state = 'invalid'
    WHERE pc_id = ? AND state = 'active'
  `;
  sql.exec(q, pcId);
}

// 期限から猶予が過ぎた行を、状態によらず消す（設計書の「期限の1日後に消す」）。deleteBefore 以下の期限の行が対象
export function deletePairingCode(sql: SqlStorage, deleteBefore: number): void {
  const q = `
    DELETE FROM relay_pairing_codes
    WHERE expires_at <= ?
  `;
  sql.exec(q, deleteBefore);
}
