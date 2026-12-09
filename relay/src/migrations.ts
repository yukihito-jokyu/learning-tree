// 取り次ぎ役の表を作る文の並び（設計書 data.md の relay_ の表）。1つに1文で、番号は並びの順（1から）。
// 足した文は直さず、新しい文を最後に足す。版は足すだけで、列は加えるだけにする（wrangler rollback で前のコードに戻しても読めるように）
export const migrations: readonly string[] = [
  `CREATE TABLE relay_pairing_codes (
    code            TEXT    NOT NULL,
    pc_id           TEXT    NOT NULL,
    state           TEXT    NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'used', 'invalid')),
    expires_at      INTEGER NOT NULL,
    failed_attempts INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (code, pc_id)
  ) STRICT`,
];
