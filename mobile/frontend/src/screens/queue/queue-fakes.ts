import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";

// キューの画面のフックのテストで使う、手書きの差し替え。bindings の RequestService と showToast の代わりに置き、
// 中核へ送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った操作を「<操作> <依頼の ID>」の順で残す
export const sentOps: string[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 次の答え。Error なら失敗として返す
let answer: unknown = null;

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeRequestService = {
  List: () => Promise.resolve({ items: [] }),
  Cancel: ({ requestId }: { requestId: string }) => {
    sentOps.push(`cancel ${requestId}`);
    return settle(answer ?? { state: "canceled" });
  },
  Retry: ({ requestId }: { requestId: string }) => {
    sentOps.push(`retry ${requestId}`);
    return settle(answer ?? { queuePosition: 3 });
  },
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerNext(value: unknown) {
  answer = value;
}

export function resetQueueFakes() {
  sentOps.length = 0;
  shownToasts.length = 0;
  answer = null;
}

// 中核が返す AppError の形（error.cause.code）
export function appError(code: string): Error {
  return new Error(code, { cause: { code } });
}

// フックを TanStack Query の中で動かす
export function queryWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return function QueryWrapper({ children }: { children: ReactNode }) {
    return createElement(QueryClientProvider, { client: queryClient }, children);
  };
}
