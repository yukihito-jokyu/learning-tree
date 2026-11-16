// 鍵の確かめ。鍵そのものは持たず、SHA-256 を時間の差が出ない比べ方で比べる（IF029）。
export async function sha256Hex(s: string): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

export async function keyMatches(presented: string | null, expectedHex: string): Promise<boolean> {
  if (!presented || !expectedHex) return false;
  const a = new TextEncoder().encode(await sha256Hex(presented));
  const b = new TextEncoder().encode(expectedHex.toLowerCase());
  if (a.byteLength !== b.byteLength) return false;
  return crypto.subtle.timingSafeEqual(a, b);
}

export function bearer(req: Request): string | null {
  const h = req.headers.get("Authorization");
  return h?.startsWith("Bearer ") ? h.slice(7) : null;
}
