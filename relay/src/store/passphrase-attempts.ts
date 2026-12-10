// 表 relay_passphrase_attempts（公開ページの合言葉の間違い）の読み書き。呼ぶのは store/publish.ts だけ
export type PassphraseAttemptRow = {
  slug: string;
  client_key: string;
  failed_count: number;
  locked_until: number | null;
  updated_at: number;
};

export function findPassphraseAttempt(
  sql: SqlStorage,
  slug: string,
  clientKey: string,
): PassphraseAttemptRow | undefined {
  const q = `
    SELECT
      slug,
      client_key,
      failed_count,
      locked_until,
      updated_at
    FROM relay_passphrase_attempts
    WHERE slug = ? AND client_key = ?
  `;
  return sql.exec<PassphraseAttemptRow>(q, slug, clientKey).toArray()[0];
}

// 1行を置き換える（設計書の更新の単位「照合ごとに1行を更新する」）
export function insertPassphraseAttempt(sql: SqlStorage, row: PassphraseAttemptRow): void {
  const q = `
    INSERT INTO relay_passphrase_attempts (slug, client_key, failed_count, locked_until, updated_at)
    VALUES (?, ?, ?, ?, ?)
    ON CONFLICT (slug, client_key) DO UPDATE SET
      failed_count = excluded.failed_count,
      locked_until = excluded.locked_until,
      updated_at = excluded.updated_at
  `;
  sql.exec(q, row.slug, row.client_key, row.failed_count, row.locked_until, row.updated_at);
}

// 1行を消す（正しい合言葉のとき）。clientKey が無ければ slug の行を全て消す（公開をやめるとき）
export function deletePassphraseAttempt(sql: SqlStorage, slug: string, clientKey?: string): void {
  if (clientKey === undefined) {
    const q = `
      DELETE FROM relay_passphrase_attempts
      WHERE slug = ?
    `;
    sql.exec(q, slug);
    return;
  }
  const q = `
    DELETE FROM relay_passphrase_attempts
    WHERE slug = ? AND client_key = ?
  `;
  sql.exec(q, slug, clientKey);
}
