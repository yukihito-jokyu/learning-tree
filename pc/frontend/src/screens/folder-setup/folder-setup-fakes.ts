import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";

// 作業フォルダを選ぶ画面のフックのテストで使う、手書きの差し替え。bindings の AppSettingService・@wailsio/runtime の Dialogs・showToast の
// 代わりに置き、呼ばれた順と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核と OS の窓へ送った順の記録（設定の一覧の読み直しは残さない）
export const calls: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 保存の答え。Error なら失敗として返す
let updateAnswer: unknown = null;
// 窓で選ぶフォルダの列。"" は閉じた（macOS の形）、Error は窓の失敗
const picks: unknown[] = [];

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeAppSettingService = {
  List: () => Promise.resolve(null),
  Update: (request: unknown) => {
    calls.push({ op: "Update", request });
    return settle(updateAnswer);
  },
};

export const fakeDialogs = {
  OpenFile: () => {
    calls.push({ op: "OpenFile" });
    return settle(picks.shift() ?? "");
  },
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerUpdate(value: unknown) {
  updateAnswer = value;
}

export function answerPicks(...values: unknown[]) {
  picks.push(...values);
}

export function resetFakes() {
  calls.length = 0;
  shownToasts.length = 0;
  picks.length = 0;
  updateAnswer = null;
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
