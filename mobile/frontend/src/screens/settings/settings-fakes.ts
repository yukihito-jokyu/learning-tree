import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";

// 設定の画面のフックのテストで使う、手書きの差し替え。bindings の DeviceService と showToast の代わりに置き、
// 中核へ送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核の Pair へ送った中身の順
export const pairRequests: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];
// 中核の Unpair を呼んだ回数
export const unpairCalls = { count: 0 };

// Pair の答え。Error なら失敗として返す
let pairAnswer: unknown = { paired: true };
// Unpair の答え。Error なら失敗として返す
let unpairAnswer: unknown = { pcUnpaired: true };
// 中核の UpdateNotify へ送った中身の順
export const notifyRequests: unknown[] = [];
// GetNotify と UpdateNotify の答え。Error なら失敗として返す
let notifyAnswer: unknown = { enabled: true, state: "on", reason: "" };
let updateNotifyAnswer: unknown = { enabled: false, state: "off", reason: "disabled" };

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeDeviceService = {
  Pair: (request: unknown) => {
    pairRequests.push(request);
    return settle(pairAnswer);
  },
  Unpair: () => {
    unpairCalls.count += 1;
    return settle(unpairAnswer);
  },
  GetNotify: () => settle(notifyAnswer),
  UpdateNotify: (request: unknown) => {
    notifyRequests.push(request);
    return settle(updateNotifyAnswer);
  },
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerPair(value: unknown) {
  pairAnswer = value;
}

export function answerUnpair(value: unknown) {
  unpairAnswer = value;
}

export function answerNotify(value: unknown) {
  notifyAnswer = value;
}

export function answerUpdateNotify(value: unknown) {
  updateNotifyAnswer = value;
}

export function resetFakes() {
  notifyRequests.length = 0;
  notifyAnswer = { enabled: true, state: "on", reason: "" };
  updateNotifyAnswer = { enabled: false, state: "off", reason: "disabled" };
  pairRequests.length = 0;
  shownToasts.length = 0;
  unpairCalls.count = 0;
  pairAnswer = { paired: true };
  unpairAnswer = { pcUnpaired: true };
}

// 中核が返す AppError の形（error.cause.code）
export function appError(code: string): Error {
  return new Error(code, { cause: { code } });
}

// フックを TanStack Query の中で動かす
export function queryWrapper(queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  return {
    queryClient,
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  };
}
