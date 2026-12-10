import { queryOptions } from "@tanstack/react-query";
import { requestPub } from "../pub-client";
import { mapResponseSchema } from "../schemas/map";

export const mapKeys = {
  all: ["map"] as const,
  detail: (slug: string, passphrase: string) => [...mapKeys.all, "detail", slug, passphrase] as const,
};

// マップの情報を取る（設計書「マップの情報を取る」）。合言葉は本文で送り、空なら送らない（入力検査）。最初は合言葉なしで送り、
// 誰でも見られるプロジェクトはそのまま見られ、合言葉の要るものは PASSPHRASE_REQUIRED が返る。
// 間違えた合言葉を窓を戻しただけで送り直して回数を使わないよう、自動では読み直さない（人が決めた（2026-12-10、PR #267 の質問で答えた））
export function mapQueryOptions(slug: string, passphrase: string) {
  return queryOptions({
    queryKey: mapKeys.detail(slug, passphrase),
    queryFn: () =>
      requestPub(`maps/${encodeURIComponent(slug)}`, mapResponseSchema, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(passphrase === "" ? {} : { passphrase }),
      }),
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
}
