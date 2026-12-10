import type { RequestKind } from "./request-fields";

// 頼む画面の住所の検索の値（/request?kind=derive&projectId=…&videoId=…）。動画の画面の「派生を頼む」と、動画を選ぶ画面から
// 選んだものを渡す。無いものは、元の動画・一覧の先頭のプロジェクト・動画を選んでいない、にする
export type RequestSearch = { kind?: RequestKind; projectId?: string; videoId?: string };

function text(value: unknown): string | undefined {
  return typeof value === "string" && value !== "" ? value : undefined;
}

export function requestSearch(search: Record<string, unknown>): RequestSearch {
  return {
    kind: search.kind === "derive" ? "derive" : undefined,
    projectId: text(search.projectId),
    videoId: text(search.videoId),
  };
}

// 派生を頼む動画を選ぶ画面の住所の検索の値（/request/videos?projectId=…）
export type RequestVideosSearch = { projectId: string };

export function requestVideosSearch(search: Record<string, unknown>): RequestVideosSearch {
  return { projectId: text(search.projectId) ?? "" };
}
