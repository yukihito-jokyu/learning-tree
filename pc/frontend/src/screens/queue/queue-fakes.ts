import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type {
  AgentConnectionResponse,
  RequestLogResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 作成キューの画面のフックのテストで使う、手書きの差し替え。bindings の RequestService・AgentConnectionService・
// RequestLogService と showToast の代わりに置き、送った中身と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った並べ替えの中身の記録
export const reorderCalls: unknown[] = [];
// 中核へ送った指示文の直しの中身の記録
export const updateCalls: unknown[] = [];
// 中核へ送った作成の AI の変更の中身の記録
export const switchAgentCalls: unknown[] = [];
// 中核へ送った取り消しの中身の記録
export const cancelCalls: unknown[] = [];
// 中核へ送ったもう一度試すの中身の記録
export const retryCalls: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 次の並べ替えの答え。Error なら失敗として返す。Promise なら、それが決まるまで待たせる
let reorderAnswer: unknown = null;
// 次の指示文の直しの答え。Error なら失敗として返す
let updateAnswer: unknown = null;
// 次の作成の AI の変更の答え。Error なら失敗として返す
let switchAgentAnswer: unknown = null;
// 次の取り消しの答え。Error なら失敗として返す
let cancelAnswer: unknown = null;
// 次のもう一度試すの答え。Error なら失敗として返す。Promise なら、それが決まるまで待たせる
let retryAnswer: unknown = null;
// 一覧の答え。並べ替えか指示文の直しを送った後は listAfterReorder に替える（中核の側で状態が変わった場面）
let listItems: readonly RequestResponse[] = [];
let listAfterReorder: readonly RequestResponse[] | null = null;

export const fakeRequestService = {
  Reorder: (request: unknown): Promise<unknown> => {
    reorderCalls.push(request);
    if (listAfterReorder !== null) {
      listItems = listAfterReorder;
    }
    if (reorderAnswer instanceof Error) {
      return Promise.reject(reorderAnswer);
    }
    return Promise.resolve(reorderAnswer);
  },
  Update: (request: unknown): Promise<unknown> => {
    updateCalls.push(request);
    if (listAfterReorder !== null) {
      listItems = listAfterReorder;
    }
    if (updateAnswer instanceof Error) {
      return Promise.reject(updateAnswer);
    }
    return Promise.resolve(updateAnswer);
  },
  SwitchAgent: (request: unknown): Promise<unknown> => {
    switchAgentCalls.push(request);
    if (listAfterReorder !== null) {
      listItems = listAfterReorder;
    }
    if (switchAgentAnswer instanceof Error) {
      return Promise.reject(switchAgentAnswer);
    }
    return Promise.resolve(switchAgentAnswer);
  },
  Cancel: (request: unknown): Promise<unknown> => {
    cancelCalls.push(request);
    if (listAfterReorder !== null) {
      listItems = listAfterReorder;
    }
    if (cancelAnswer instanceof Error) {
      return Promise.reject(cancelAnswer);
    }
    return Promise.resolve(cancelAnswer);
  },
  Retry: (request: unknown): Promise<unknown> => {
    retryCalls.push(request);
    if (listAfterReorder !== null) {
      listItems = listAfterReorder;
    }
    if (retryAnswer instanceof Error) {
      return Promise.reject(retryAnswer);
    }
    return Promise.resolve(retryAnswer);
  },
  List: (): Promise<unknown> => Promise.resolve({ items: listItems }),
};

// 作成の AI のつながりの答え
let connectionItems: readonly AgentConnectionResponse[] = [];
// ログの答えと、ログを読んだ依頼の ID の記録
let logItems: readonly RequestLogResponse[] = [];
export const logCalls: string[] = [];

// bindings の AgentConnectionService の代わり。作成の AI とのつながりの一覧を返す
export const fakeAgentConnectionService = {
  List: (): Promise<unknown> => Promise.resolve({ items: connectionItems }),
};

export const fakeRequestLogService = {
  List: ({ requestId }: { requestId: string }): Promise<unknown> => {
    logCalls.push(requestId);
    return Promise.resolve({ items: logItems });
  },
};

export function answerConnections(items: readonly AgentConnectionResponse[]) {
  connectionItems = items;
}

export function answerLogs(items: readonly RequestLogResponse[]) {
  logItems = items;
}

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function answerReorder(value: unknown) {
  reorderAnswer = value;
}

export function answerUpdate(value: unknown) {
  updateAnswer = value;
}

export function answerSwitchAgent(value: unknown) {
  switchAgentAnswer = value;
}

export function answerCancel(value: unknown) {
  cancelAnswer = value;
}

export function answerRetry(value: unknown) {
  retryAnswer = value;
}

// 次の指示文の直しの答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
export function holdUpdate(value: unknown): () => void {
  const handlers: { resolve?: (answer: unknown) => void; reject?: (error: unknown) => void } = {};
  updateAnswer = new Promise((resolve, reject) => {
    handlers.resolve = resolve;
    handlers.reject = reject;
  });
  return () => {
    if (value instanceof Error) {
      handlers.reject?.(value);
    } else {
      handlers.resolve?.(value);
    }
  };
}

// 次の作成の AI の変更の答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
export function holdSwitchAgent(value: unknown): () => void {
  const handlers: { resolve?: (answer: unknown) => void; reject?: (error: unknown) => void } = {};
  switchAgentAnswer = new Promise((resolve, reject) => {
    handlers.resolve = resolve;
    handlers.reject = reject;
  });
  return () => {
    if (value instanceof Error) {
      handlers.reject?.(value);
    } else {
      handlers.resolve?.(value);
    }
  };
}

// 一覧の答えを決める。after を渡すと、並べ替え・指示文の直し・AI の変更・取り消し・もう一度試すを送った後の読み直しからは after を返す
export function answerList(items: readonly RequestResponse[], after: readonly RequestResponse[] | null = null) {
  listItems = items;
  listAfterReorder = after;
}

export function resetFakes() {
  reorderCalls.length = 0;
  updateCalls.length = 0;
  switchAgentCalls.length = 0;
  switchAgentAnswer = null;
  cancelCalls.length = 0;
  cancelAnswer = null;
  retryCalls.length = 0;
  retryAnswer = null;
  connectionItems = [];
  shownToasts.length = 0;
  reorderAnswer = null;
  updateAnswer = null;
  listItems = [];
  listAfterReorder = null;
  logItems = [];
  logCalls.length = 0;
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
    model: null,
    instruction: "指示文",
    errorSummary: null,
    createdAt: 0,
    stage: null,
    startedAt: null,
    lastLine: null,
    resetAt: null,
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
