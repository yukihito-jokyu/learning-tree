import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import { resetRequestDraft } from "./request-draft";
import type { CreateRequestRequest } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// 頼む画面のフックのテストで使う、手書きの差し替え。bindings の RequestService の代わりに置き、中核へ送った中身を残す。
// テストのファイルが vi.mock でこれを読み込む

// 中核の Create へ送った中身の順
export const createRequests: CreateRequestRequest[] = [];

// Create の答えの順。Error なら失敗として返す。尽きたら最後の答えを繰り返す
let answers: unknown[] = [];
const created = { requestId: "r1", videoId: "v1", duplicate: false };

export const fakeRequestService = {
  Create: (request: CreateRequestRequest) => {
    createRequests.push(request);
    const answer = answers.length > 1 ? answers.shift() : (answers[0] ?? created);
    return answer instanceof Error ? Promise.reject(answer) : Promise.resolve(answer);
  },
};

export function answerCreate(...values: unknown[]) {
  answers = values;
}

export function resetFakes() {
  resetRequestDraft();
  createRequests.length = 0;
  answers = [];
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
