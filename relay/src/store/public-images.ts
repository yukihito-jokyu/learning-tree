// 表 relay_public_images（公開ページの画像）の読み書き。呼ぶのは store/publish.ts だけ
export type PublicImageRow = {
  slug: string;
  image_hash: string;
  content_type: string;
  bytes: ArrayBuffer;
  created_at: number;
};

// slug に置いた画像のハッシュの一覧（マップが指す画像が置いてあるかと、指さなくなった画像を消すのに使う）
export function listPublicImage(sql: SqlStorage, slug: string): string[] {
  const q = `
    SELECT image_hash
    FROM relay_public_images
    WHERE slug = ?
    ORDER BY image_hash
  `;
  return sql
    .exec<{ image_hash: string }>(q, slug)
    .toArray()
    .map((row) => row.image_hash);
}

// 同じ主キーなら何もしない（設計書の更新の単位）
export function insertPublicImage(sql: SqlStorage, row: PublicImageRow): void {
  const q = `
    INSERT INTO relay_public_images (slug, image_hash, content_type, bytes, created_at)
    VALUES (?, ?, ?, ?, ?)
    ON CONFLICT (slug, image_hash) DO NOTHING
  `;
  sql.exec(q, row.slug, row.image_hash, row.content_type, row.bytes, row.created_at);
}

// 1枚を消す（PUT の後に、新しいマップが指さない画像を消す）。imageHash が無ければ slug の画像を全て消す（公開の情報を消すとき）
export function deletePublicImage(sql: SqlStorage, slug: string, imageHash?: string): void {
  if (imageHash === undefined) {
    const q = `
      DELETE FROM relay_public_images
      WHERE slug = ?
    `;
    sql.exec(q, slug);
    return;
  }
  const q = `
    DELETE FROM relay_public_images
    WHERE slug = ? AND image_hash = ?
  `;
  sql.exec(q, slug, imageHash);
}

// 1枚の本体を取る（公開ページの画像を取る）。無ければ undefined
export function findPublicImage(sql: SqlStorage, slug: string, imageHash: string): ArrayBuffer | undefined {
  const q = `
    SELECT bytes
    FROM relay_public_images
    WHERE slug = ? AND image_hash = ?
  `;
  return sql.exec<{ bytes: ArrayBuffer }>(q, slug, imageHash).toArray()[0]?.bytes;
}
