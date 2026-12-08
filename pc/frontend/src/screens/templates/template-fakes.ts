import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// テンプレートの画面のフックのテストで使う、手書きの差し替え。bindings の TemplateService と showToast の代わりに置き、
// 呼ばれた順と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

type Op = "Create" | "Update" | "UpdateDraft" | "Duplicate" | "Delete";

export type ServiceCall = { op: Op; request: unknown };

// 中核へ送った順の記録
export const serviceCalls: ServiceCall[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// op ごとの答え。Error なら失敗として返す。決めていない op は null を返す
const answers = new Map<Op, unknown>();

function call(op: Op, request: unknown): Promise<unknown> {
  serviceCalls.push({ op, request });
  const value = answers.get(op) ?? null;
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeTemplateService = {
  Create: (request: unknown) => call("Create", request),
  Update: (request: unknown) => call("Update", request),
  UpdateDraft: (request: unknown) => call("UpdateDraft", request),
  Duplicate: (request: unknown) => call("Duplicate", request),
  Delete: (request: unknown) => call("Delete", request),
};

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answer(op: Op, value: unknown) {
  answers.set(op, value);
}

export function resetFakes() {
  serviceCalls.length = 0;
  shownToasts.length = 0;
  answers.clear();
}

// 中核が返す AppError の形（error.cause.code・names）
export function appError(code: string, names?: string[]): Error {
  return new Error(code, { cause: { code, ...(names === undefined ? {} : { names }) } });
}

export function template(fields: Partial<TemplateResponse> & Pick<TemplateResponse, "id">): TemplateResponse {
  return {
    kind: "root",
    name: "",
    description: "",
    lengthLabel: "",
    body: "",
    state: "draft",
    revision: 1,
    updatedAt: 0,
    isDefault: false,
    useCount: 0,
    ...fields,
  };
}

// フックを TanStack Query の中で動かす。queryClient はテストが一覧を置くのに使う
export function queryWrapper(queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  return {
    queryClient,
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  };
}

// フォーカスが移った時点の欄の誤りの印。移った後に付いた印では、スクリーンリーダーが誤りの文を読まない
export type FocusMark = { label: string | null; invalid: string | null; description: string | null };

// これから移るフォーカスごとに、移った時点の欄の aria-invalid と、aria-describedby が指す文を残す
export function recordFocus(): FocusMark[] {
  const marks: FocusMark[] = [];
  document.addEventListener("focusin", (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) {
      return;
    }
    const describedBy = target.getAttribute("aria-describedby");
    marks.push({
      label: target.getAttribute("aria-label"),
      invalid: target.getAttribute("aria-invalid"),
      description: describedBy === null ? null : (document.querySelector(`[id="${describedBy}"]`)?.textContent ?? null),
    });
  });
  return marks;
}
