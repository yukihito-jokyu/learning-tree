import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 作成キューの画面のフックのテストで使う、手書きの差し替え。bindings の RequestService と showToast の代わりに置き、
// 送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った並べ替えの中身の記録
export const reorderCalls: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 次の並べ替えの答え。Error なら失敗として返す。Promise なら、それが決まるまで待たせる
let reorderAnswer: unknown = null;

export const fakeRequestService = {
  Reorder: (request: unknown): Promise<unknown> => {
    reorderCalls.push(request);
    if (reorderAnswer instanceof Error) {
      return Promise.reject(reorderAnswer);
    }
    return Promise.resolve(reorderAnswer);
  },
  List: (): Promise<unknown> => Promise.resolve({ items: [] }),
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerReorder(value: unknown) {
  reorderAnswer = value;
}

export function resetFakes() {
  reorderCalls.length = 0;
  shownToasts.length = 0;
  reorderAnswer = null;
}

// 中核が返す AppError の形（error.cause.code・currentState）
export function appError(code: string, currentState?: string): Error {
  return new Error(code, { cause: { code, ...(currentState === undefined ? {} : { currentState }) } });
}

export function queuedRequest(fields: Partial<RequestResponse> & Pick<RequestResponse, "id">): RequestResponse {
  return {
    kind: "root_create",
    state: "waiting",
    title: "",
    queuePosition: 1,
    revision: 0,
    origin: "pc",
    agent: "claude_code",
    instruction: "指示文",
    errorSummary: null,
    createdAt: 0,
    ...fields,
  };
}

// フックを TanStack Query の中で動かす
export function queryWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return {
    queryClient,
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  };
}
