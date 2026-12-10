// 公開ページの住所の問い合わせ（人が決めた（2026-12-10、PR #267 の質問で答えた））。v は再生する動画の ID、t はその動画の中の始める時刻（ミリ秒）。
// 住所に置くので、ブラウザの戻るで前に見ていた動画に戻れる。合言葉は住所に入れない
export type ViewerSearch = { v?: string; t?: number };

export function parseViewerSearch(search: Record<string, unknown>): ViewerSearch {
  const { v, t } = search;
  return {
    ...(typeof v === "string" ? { v } : {}),
    ...(typeof t === "number" && Number.isInteger(t) && t >= 0 ? { t } : {}),
  };
}
