import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type { VideoFixContentResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// 手直しの画面のフックのテストで使う、手書きの差し替え。bindings の VideoService・RequestService と showToast の代わりに置き、
// 中核へ送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った操作の名前と中身
export const fixCalls: Array<{ op: string; request: unknown }> = [];
// 出した知らせの文と、「キューを見る」を付けたか
export const shownToasts: Array<{ message: string; action?: string }> = [];

// 読む手直しの中身（ListFixContent が返すもの）。テストが入れ替える
export const fixContent: { current: VideoFixContentResponse } = {
  current: { contentRevision: 2, scenes: [] },
};

// 送る操作ごとの次の答え。Error なら失敗として返す。無ければ成功の既定の答え
const answers: unknown[] = [];

function settle(value: unknown): Promise<unknown> {
  if (value instanceof Promise) {
    return value;
  }
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

// 次に送る操作を、answer を呼ぶまで待たせる（答えを待っている間の操作を確かめる）
export function answerLater(): (value: unknown) => void {
  const resolvers: Array<(value: unknown) => void> = [];
  answers.push(
    new Promise((resolve) => {
      resolvers.push(resolve);
    }),
  );
  return (value) => {
    resolvers[0]?.(value);
  };
}

function sent(op: string, request: unknown, fallback: unknown): Promise<unknown> {
  fixCalls.push({ op, request });
  return settle(answers.length > 0 ? answers.shift() : fallback);
}

export const fakeVideoService = {
  List: (request: unknown) => {
    fixCalls.push({ op: "List", request });
    return Promise.resolve({ items: [] });
  },
  ListFixContent: (request: unknown) => {
    fixCalls.push({ op: "ListFixContent", request });
    return Promise.resolve(structuredClone(fixContent.current));
  },
  Update: (request: unknown) => sent("Update", request, { contentRevision: 3, requestId: null }),
};

export const fakeRequestService = {
  List: () => {
    fixCalls.push({ op: "ListQueue", request: null });
    return Promise.resolve({ items: [] });
  },
  Create: (request: unknown) => sent("Create", request, { requestId: "rq", videoId: "v1", duplicate: false }),
};

export function fakeShowToast({ message, action }: { message: string; action?: { label: string } }) {
  shownToasts.push(action === undefined ? { message } : { message, action: action.label });
}

// 次に送る操作の答えを、順に置く
export function answerNext(...values: unknown[]) {
  answers.push(...values);
}

// 送った操作だけ（読み取りを除く）
export function sentCalls(op: string): unknown[] {
  return fixCalls.filter((call) => call.op === op).map((call) => call.request);
}

// 送った操作の client_request_id を、送った順に
export function sentIds(op: string): string[] {
  return sentCalls(op).flatMap((request) =>
    typeof request === "object" &&
    request !== null &&
    "clientRequestId" in request &&
    typeof request.clientRequestId === "string"
      ? [request.clientRequestId]
      : [],
  );
}

export function resetFixFakes() {
  fixCalls.length = 0;
  shownToasts.length = 0;
  answers.length = 0;
  fixContent.current = {
    contentRevision: 2,
    scenes: [
      {
        sceneId: "intro",
        texts: [
          { elementId: "0:aa", kind: "text", value: "はじめに" },
          { elementId: "1:cc", kind: "code", value: "x := 1" },
        ],
        narrations: [{ elementId: "0:bb", kind: "narration", value: "最初の文です。" }],
      },
      { sceneId: "body", texts: [{ elementId: "0:dd", kind: "text", value: "本文" }], narrations: [] },
    ],
  };
}

// 中核が返す AppError の形（error.cause.code と、STATE_CONFLICT の currentState）
export function appError(code: string, currentState?: string): Error {
  return new Error(code, { cause: currentState === undefined ? { code } : { code, currentState } });
}

// フックを TanStack Query の中で動かす
export function queryWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return function QueryWrapper({ children }: { children: ReactNode }) {
    return createElement(QueryClientProvider, { client: queryClient }, children);
  };
}
