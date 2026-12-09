import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type {
  PublicationResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// Web公開の画面のフックのテストで使う、手書きの差し替え。bindings の PublicationService・VideoService と showToast の代わりに
// 置き、送った中身と出した知らせを順に残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った公開する・反映する
export const publishedRequests: unknown[] = [];
// 中核へ送った公開をやめる
export const unpublishedRequests: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];
// プロジェクトの動画の一覧の答え
export const listedVideos: VideoResponse[] = [];

// 外のブラウザーで開いた住所
export const openedUrls: string[] = [];

export const fakeBrowser = {
  OpenURL: (url: string) => {
    openedUrls.push(url);
    return Promise.resolve();
  },
};

// 公開する・反映するの答え。Error なら失敗として返す
let publishAnswer: unknown = null;

export function answerPublish(value: unknown) {
  publishAnswer = value;
}

// 公開をやめるの答え。Error なら失敗として返す
let unpublishAnswer: unknown = null;

export function answerUnpublish(value: unknown) {
  unpublishAnswer = value;
}

export const fakePublicationService = {
  List: () => Promise.resolve([]),
  Publish: (request: unknown) => {
    publishedRequests.push(request);
    return publishAnswer instanceof Error ? Promise.reject(publishAnswer) : Promise.resolve(publishAnswer);
  },
  Unpublish: (request: unknown) => {
    unpublishedRequests.push(request);
    return unpublishAnswer instanceof Error ? Promise.reject(unpublishAnswer) : Promise.resolve(unpublishAnswer);
  },
};

export const fakeVideoService = {
  List: () => Promise.resolve({ items: listedVideos }),
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function resetFakes() {
  publishedRequests.length = 0;
  unpublishedRequests.length = 0;
  unpublishAnswer = { runId: "r2" };
  shownToasts.length = 0;
  listedVideos.length = 0;
  openedUrls.length = 0;
  publishAnswer = { runId: "r1", requestCount: 1, passphrase: null };
}

export function appError(code: string, currentState?: string): Error {
  return new Error(code, { cause: { code, currentState } });
}

export function video(fields: Partial<VideoResponse>): VideoResponse {
  return {
    id: "v1",
    parentVideoId: null,
    cutTimeMs: null,
    term: null,
    title: "第1回",
    state: "ready",
    durationMs: 1000,
    needsCutCheck: false,
    watched: null,
    failed: false,
    revision: 1,
    collapsed: false,
    startImage: null,
    cutImage: null,
    contentRevision: 1,
    embedUrl: null,
    ...fields,
  };
}

export function publication(fields: Partial<PublicationResponse> = {}): PublicationResponse {
  return {
    projectId: "p1",
    projectName: "Go",
    state: "unpublished",
    scope: "all",
    rootVideoIDs: null,
    viewer: "link",
    hasPassphrase: false,
    pageUrl: "",
    lastReflectedAt: null,
    pendingCount: 0,
    stopStalled: false,
    ...fields,
  };
}

export function queryWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return {
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  };
}
