// キューの画面の住所の検索の値（/queue?requestId=…）。選んだ依頼の下から出る枠を開く。無ければ一覧だけを示す
export type QueueSearch = { requestId?: string };

export function queueSearch(search: Record<string, unknown>): QueueSearch {
  return { requestId: typeof search.requestId === "string" && search.requestId !== "" ? search.requestId : undefined };
}
