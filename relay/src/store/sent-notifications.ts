// 表 relay_sent_notifications（送った知らせの記録）の読み書き。呼ぶのは store/notify.ts だけ
export type SentNotificationRow = {
  id: string;
  outcome: string;
  at: number;
};

// since 以後に記録した、同じ id の知らせを取る（7日より古い行は、まだ消していなくても見ない）
export function findSentNotification(sql: SqlStorage, id: string, since: number): SentNotificationRow | undefined {
  const q = `
    SELECT
      id,
      outcome,
      at
    FROM relay_sent_notifications
    WHERE id = ?
      AND at >= ?
  `;
  return sql.exec<SentNotificationRow>(q, id, since).toArray()[0];
}

// before より前に記録した行を消す
export function deleteSentNotification(sql: SqlStorage, before: number): void {
  const q = `
    DELETE FROM relay_sent_notifications
    WHERE at < ?
  `;
  sql.exec(q, before);
}

// 1行を加える。同じ id の古い行が残っていれば、今の答えで置き換える
export function insertSentNotification(sql: SqlStorage, row: SentNotificationRow): void {
  const q = `
    INSERT INTO relay_sent_notifications (
      id,
      outcome,
      at
    )
    VALUES (?, ?, ?)
    ON CONFLICT (id) DO UPDATE SET
      outcome = excluded.outcome,
      at = excluded.at
  `;
  sql.exec(q, row.id, row.outcome, row.at);
}
