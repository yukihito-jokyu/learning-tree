import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// キューの画面のフックのテストで使う、手書きの差し替え。bindings の RequestService と showToast の代わりに置き、
// 中核へ送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った操作を「<操作> <依頼の ID>」の順で残す
export const sentOps: string[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 作成キューの依頼（List が返すもの）。テストが入れ替える
export const queueItems: RequestResponse[] = [];

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

// 次の答え。Error なら失敗として返す
let answer: unknown = null;
// 答えを待たせるときの、答えを返す関数（answerLater で置く）
let later: ((value: unknown) => void) | null = null;
// 送った依頼を、答える前に作成キューから外すか（PC で完了・取り消し済みになっていて、読み直すと一覧から消える形）
let goneOnSend = false;

function sent(op: string, requestId: string, value: unknown): Promise<unknown> {
  sentOps.push(`${op} ${requestId}`);
  if (goneOnSend) {
    queueItems.splice(
      queueItems.findIndex((item) => item.id === requestId),
      1,
    );
  }
  if (later === null) {
    return settle(answer ?? value);
  }
  return new Promise((resolve) => {
    later = resolve;
  }).then(() => settle(answer ?? value));
}

export const fakeRequestService = {
  List: () => Promise.resolve({ items: [...queueItems] }),
  Cancel: ({ requestId }: { requestId: string }) => sent("cancel", requestId, { state: "canceled" }),
  Retry: ({ requestId }: { requestId: string }) => sent("retry", requestId, { queuePosition: 3 }),
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerNext(value: unknown, { gone = false }: { gone?: boolean } = {}) {
  answer = value;
  goneOnSend = gone;
}

// 次の答えを、返す関数を呼ぶまで待たせる（送っている間の操作を試す）
export function answerLater(): () => void {
  later = () => {
    // sent が待つ関数に置き換える
  };
  return () => {
    later?.(null);
  };
}

export function resetQueueFakes() {
  later = null;
  sentOps.length = 0;
  shownToasts.length = 0;
  queueItems.length = 0;
  answer = null;
  goneOnSend = false;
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
