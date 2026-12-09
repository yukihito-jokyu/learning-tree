// 表 relay_public_maps（公開の情報）の読み書き。呼ぶのは store/publish.ts だけ
export type PublicMapRow = {
  slug: string;
  pc_id: string;
  revision: number;
  viewer: string;
  passphrase_json: string | null;
  map_json: string;
  updated_at: number;
};

export function findPublicMap(sql: SqlStorage, slug: string): PublicMapRow | undefined {
  const q = `
    SELECT
      slug,
      pc_id,
      revision,
      viewer,
      passphrase_json,
      map_json,
      updated_at
    FROM relay_public_maps
    WHERE slug = ?
  `;
  return sql.exec<PublicMapRow>(q, slug).toArray()[0];
}

// 1行を置き換える（設計書の更新の単位「1行を置き換える」）。revision の大小は store/publish.ts が先に比べる
export function insertPublicMap(sql: SqlStorage, row: PublicMapRow): void {
  const q = `
    INSERT INTO relay_public_maps (slug, pc_id, revision, viewer, passphrase_json, map_json, updated_at)
    VALUES (?, ?, ?, ?, ?, ?, ?)
    ON CONFLICT (slug) DO UPDATE SET
      pc_id = excluded.pc_id,
      revision = excluded.revision,
      viewer = excluded.viewer,
      passphrase_json = excluded.passphrase_json,
      map_json = excluded.map_json,
      updated_at = excluded.updated_at
  `;
  sql.exec(q, row.slug, row.pc_id, row.revision, row.viewer, row.passphrase_json, row.map_json, row.updated_at);
}

export function deletePublicMap(sql: SqlStorage, slug: string): void {
  const q = `
    DELETE FROM relay_public_maps
    WHERE slug = ?
  `;
  sql.exec(q, slug);
}
