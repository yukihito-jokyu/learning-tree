// 窓口の答えの見出し（IF041）。公開ページの静的ファイルの見出しは web/public/public/_headers に置く。
export function withSecurity(res: Response, opts: { cache?: string } = {}): Response {
  const out = new Response(res.body, res);
  const h = out.headers;
  h.set("Strict-Transport-Security", "max-age=31536000");
  h.set("X-Content-Type-Options", "nosniff");
  h.set("Referrer-Policy", "strict-origin-when-cross-origin");
  h.set("X-Robots-Tag", "noindex, nofollow"); // 窓口の答えを検索に載せない（IF035・IF036・IF039）
  if (opts.cache) h.set("Cache-Control", opts.cache);
  return out;
}

export function json(status: number, body: unknown): Response {
  return withSecurity(
    new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json; charset=utf-8" } }),
    { cache: "no-store" },
  );
}
