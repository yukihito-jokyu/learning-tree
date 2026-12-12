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
  // 公開の情報（設計書 publish/data.md の relay_public_maps）
  `CREATE TABLE relay_public_maps (
    slug            TEXT    NOT NULL PRIMARY KEY CHECK (length(slug) = 12),
    pc_id           TEXT    NOT NULL,
    revision        INTEGER NOT NULL,
    viewer          TEXT    NOT NULL CHECK (viewer IN ('link', 'passphrase')),
    passphrase_json TEXT,
    map_json        TEXT    NOT NULL,
    updated_at      INTEGER NOT NULL
  ) STRICT`,
  // 公開ページの画像（設計書 publish/data.md の relay_public_images）。画像は公開の情報より先に置くので、
  // slug は relay_public_maps への参照の制約にしない（初めての公開では、まだ公開の情報の行が無い）
  `CREATE TABLE relay_public_images (
    slug         TEXT    NOT NULL,
    image_hash   TEXT    NOT NULL CHECK (length(image_hash) = 64),
    content_type TEXT    NOT NULL CHECK (content_type = 'image/jpeg'),
    bytes        BLOB    NOT NULL CHECK (length(bytes) BETWEEN 1 AND 204800),
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (slug, image_hash)
  ) STRICT`,
  // つないだスマホ（設計書 data.md の relay_devices。版4）。token_hash はスマホの鍵の SHA-256 の小文字16進
  `CREATE TABLE relay_devices (
    device_id              TEXT    NOT NULL PRIMARY KEY,
    pc_id                  TEXT    NOT NULL,
    token_hash             TEXT    NOT NULL UNIQUE,
    name                   TEXT    NOT NULL,
    state                  TEXT    NOT NULL DEFAULT 'paired' CHECK (state IN ('paired', 'revoked')),
    push_subscription_json TEXT,
    notify_done            INTEGER NOT NULL DEFAULT 1 CHECK (notify_done IN (0, 1)),
    notify_failed          INTEGER NOT NULL DEFAULT 1 CHECK (notify_failed IN (0, 1)),
    paired_at              INTEGER NOT NULL
  ) STRICT`,
  // 公開ページの合言葉の間違い（設計書 publish/data.md の relay_passphrase_attempts）。client_key は見る人の住所の SHA-256 の
  // 小文字16進で、住所そのものは置かない。slug は参照の制約にせず、公開をやめると store/publish.ts が消し、照合の結果を書くときは
  // 同じトランザクションで公開の情報を読み直して、無ければ書かない（人が決めた（2026-12-10、PR #267 の質問で答えた））
  `CREATE TABLE relay_passphrase_attempts (
    slug         TEXT    NOT NULL CHECK (length(slug) = 12),
    client_key   TEXT    NOT NULL CHECK (length(client_key) = 64),
    failed_count INTEGER NOT NULL DEFAULT 0 CHECK (failed_count BETWEEN 0 AND 5),
    locked_until INTEGER,
    updated_at   INTEGER NOT NULL,
    PRIMARY KEY (slug, client_key)
  ) STRICT`,
  // 送った知らせの記録（設計書 data.md の relay_sent_notifications。版6）。outcome は PC へ返した notify_result の JSON
  // （sent か skipped）。failed は記録しない。加えるたびに7日より古い行を消す
  `CREATE TABLE relay_sent_notifications (
    id      TEXT    NOT NULL PRIMARY KEY,
    outcome TEXT    NOT NULL,
    at      INTEGER NOT NULL
  ) STRICT`,
];

// 表を作る（設計書 data.md の移行手順）。版は表 meta の k='schema' に持ち、足りない版だけを順に1つのトランザクションで当てる。
// 前のコードに戻して版が並びより新しいときは、何もしない。作れなければ例外のまま起動を止め、要求を断る
export function migrate(storage: DurableObjectStorage): void {
  storage.transactionSync(() => {
    storage.sql.exec("CREATE TABLE IF NOT EXISTS meta (k TEXT NOT NULL PRIMARY KEY, v INTEGER NOT NULL) STRICT");
    const [row] = storage.sql.exec<{ v: number }>("SELECT v FROM meta WHERE k = 'schema'").toArray();
    const current = row?.v ?? 0;
    if (current >= migrations.length) {
      return;
    }
    for (const statement of migrations.slice(current)) {
      storage.sql.exec(statement);
    }
    storage.sql.exec(
      "INSERT INTO meta (k, v) VALUES ('schema', ?) ON CONFLICT (k) DO UPDATE SET v = excluded.v",
      migrations.length,
    );
  });
}
