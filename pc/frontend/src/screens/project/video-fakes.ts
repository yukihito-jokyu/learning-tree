import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type {
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// プロジェクトの画面（動画を作るモーダル・再生した範囲・題を変えるモーダル・削除の確かめ・元に戻す・書き出すモーダル・手直し・枝の開き閉じ）のフックのテストで使う、手書きの差し替え。
// bindings の RequestService・VideoService・WatchedRangeService・CollapsedBranchService・AppSettingService・showToast・
// useNavigate の代わりに置き、呼ばれた順と出した知らせと移った先を残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った依頼（一覧の読み直しは残さない）
export const createdRequests: unknown[] = [];
// 出した知らせ（文と、付けた操作の名前）。操作は actions に残す
export const shownToasts: Array<{ message: string; action?: string }> = [];
export const toastActions: Array<() => void> = [];
// useNavigate で移った先
export const navigations: unknown[] = [];

// 依頼の答え。Error なら失敗として返す
let createAnswer: unknown = null;

export const fakeRequestService = {
  List: () => Promise.resolve(null),
  Create: (request: unknown) => {
    createdRequests.push(request);
    return createAnswer instanceof Error ? Promise.reject(createAnswer) : Promise.resolve(createAnswer);
  },
};

export function fakeShowToast({
  message,
  action,
}: {
  message: string;
  action?: { label: string; onClick: () => void };
}) {
  shownToasts.push(action === undefined ? { message } : { message, action: action.label });
  if (action !== undefined) {
    toastActions.push(action.onClick);
  }
}

export function fakeUseNavigate() {
  return (options: unknown) => {
    navigations.push(options);
    return Promise.resolve();
  };
}

export function answerCreate(value: unknown) {
  createAnswer = value;
}

// 中核へ送った題の変更（VideoService.Rename の要求）
export const renamedVideos: unknown[] = [];
// 題の変更の答え。Error なら失敗として返す
let renameAnswer: unknown = null;

// 中核へ送った削除の前の数えと削除（VideoService.PreviewDelete・Delete の名前と要求）
export const deleteCalls: Array<{ op: string; request: unknown }> = [];
// 数えと削除の答え。Error なら失敗として返す
let previewDeleteAnswer: unknown = null;
let deleteAnswer: unknown = null;

// 中核へ送った元に戻す（VideoService.Restore の要求）
export const restoredGroups: unknown[] = [];
// 元に戻すの答え。Error なら失敗として返す。Promise なら、それが決まるまで答えを待たせる
let restoreAnswer: unknown = null;
// 削除した動画の一覧（VideoService.ListDeleted）の答え。Error なら失敗として返す
let deletedListAnswer: unknown = null;
// 中核へ送った書き出し（VideoService.Export の要求）
export const exportedVideos: unknown[] = [];
// 書き出しの答え。Error なら失敗として返す
let exportAnswer: unknown = null;

// 中核へ送った手直しの読み取りと保存（VideoService.ListFixContent・Update の名前と要求）
export const fixCalls: Array<{ op: string; request: unknown }> = [];
// 手直しの中身の答え（読むたびに先頭から1つずつ使い、最後の1つは使い続ける）と保存の答え。Error なら失敗として返す
let fixContentAnswers: unknown[] = [];
let updateAnswer: unknown = null;

function settle(value: unknown) {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeVideoService = {
  List: () => Promise.resolve(null),
  Rename: (request: unknown) => {
    renamedVideos.push(request);
    return settle(renameAnswer);
  },
  PreviewDelete: (request: unknown) => {
    deleteCalls.push({ op: "PreviewDelete", request });
    return settle(previewDeleteAnswer);
  },
  Delete: (request: unknown) => {
    deleteCalls.push({ op: "Delete", request });
    return settle(deleteAnswer);
  },
  Restore: (request: unknown) => {
    restoredGroups.push(request);
    return restoreAnswer instanceof Promise ? restoreAnswer : settle(restoreAnswer);
  },
  ListDeleted: () => settle(deletedListAnswer),
  Export: (request: unknown) => {
    exportedVideos.push(request);
    return settle(exportAnswer);
  },
  ListFixContent: (request: unknown) => {
    fixCalls.push({ op: "ListFixContent", request });
    const answer = fixContentAnswers.length > 1 ? fixContentAnswers.shift() : fixContentAnswers[0];
    return settle(answer ?? null);
  },
  Update: (request: unknown) => {
    fixCalls.push({ op: "Update", request });
    return settle(updateAnswer);
  },
};

export function answerFixContent(...values: unknown[]) {
  fixContentAnswers = values;
}

export function answerUpdate(value: unknown) {
  updateAnswer = value;
}

export function answerRestore(value: unknown) {
  restoreAnswer = value;
}

export function answerDeletedList(value: unknown) {
  deletedListAnswer = value;
}

export function answerPreviewDelete(value: unknown) {
  previewDeleteAnswer = value;
}

export function answerDelete(value: unknown) {
  deleteAnswer = value;
}

export function answerRename(value: unknown) {
  renameAnswer = value;
}

export function answerExport(value: unknown) {
  exportAnswer = value;
}

// 中核へ送った再生した範囲（WatchedRangeService.Update の要求）
export const savedRanges: unknown[] = [];
// 再生した範囲の保存の答え。Error なら失敗として返す
let watchedAnswer: Error | null = null;

export const fakeWatchedRangeService = {
  Update: (request: unknown) => {
    savedRanges.push(request);
    return watchedAnswer === null ? Promise.resolve() : Promise.reject(watchedAnswer);
  },
};

export function answerWatched(value: Error | null) {
  watchedAnswer = value;
}

// 中核へ送った枝の開き閉じ（CollapsedBranchService の名前と要求）
export const branchCalls: Array<{ op: string; request: unknown }> = [];
// 開き閉じの答え。Error なら失敗として返す。pending なら答えを返さずに待たせ、release で返す
let branchAnswer: Error | null = null;
let branchRelease: (() => void) | null = null;
let branchPending = false;

function answerBranchCall(op: string, request: unknown): Promise<void> {
  branchCalls.push({ op, request });
  if (branchPending) {
    return new Promise((resolve) => {
      branchRelease = resolve;
    });
  }
  return branchAnswer === null ? Promise.resolve() : Promise.reject(branchAnswer);
}

export const fakeCollapsedBranchService = {
  Collapse: (request: unknown) => answerBranchCall("Collapse", request),
  Expand: (request: unknown) => answerBranchCall("Expand", request),
  CollapseAll: (request: unknown) => answerBranchCall("CollapseAll", request),
};

export function answerBranch(value: Error | null) {
  branchAnswer = value;
}

// 次の開き閉じの答えを release まで待たせる
export function holdBranch(): () => void {
  branchPending = true;
  return () => {
    branchPending = false;
    branchRelease?.();
  };
}

// 設定の一覧の答え（AppSettingService.List）。holdSettings で止めると、返した関数を呼ぶまで答えない
let settingsItems: Array<{ key: string; value: string }> = [];
let settingsGate: Promise<void> = Promise.resolve();
let settingsRelease: (() => void) | null = null;

export const fakeAppSettingService = {
  List: async () => {
    await settingsGate;
    return { items: settingsItems };
  },
};

export function answerSettings(items: Array<{ key: string; value: string }>) {
  settingsItems = items;
}

export function holdSettings(): () => void {
  settingsGate = new Promise<void>((resolve) => {
    settingsRelease = resolve;
  });
  return () => {
    settingsRelease?.();
  };
}

export function resetFakes() {
  settingsItems = [];
  settingsGate = Promise.resolve();
  settingsRelease = null;
  createdRequests.length = 0;
  shownToasts.length = 0;
  toastActions.length = 0;
  navigations.length = 0;
  createAnswer = null;
  savedRanges.length = 0;
  watchedAnswer = null;
  renamedVideos.length = 0;
  renameAnswer = null;
  deleteCalls.length = 0;
  previewDeleteAnswer = null;
  deleteAnswer = null;
  restoredGroups.length = 0;
  restoreAnswer = null;
  deletedListAnswer = null;
  exportedVideos.length = 0;
  exportAnswer = null;
  fixCalls.length = 0;
  fixContentAnswers = [];
  updateAnswer = null;
  branchCalls.length = 0;
  branchAnswer = null;
  branchRelease = null;
  branchPending = false;
}

// 中核が返す AppError の形（error.cause.code・currentState）
export function appError(code: string, currentState?: string): Error {
  return new Error(code, { cause: { code, currentState } });
}

export function project(fields: Partial<ProjectResponse> = {}): ProjectResponse {
  return {
    id: "p1",
    name: "Go の標準ライブラリ",
    description: "",
    defaultRootTemplateId: null,
    defaultDeriveTemplateId: null,
    revision: 1,
    createdAt: 0,
    openedAt: 0,
    ...fields,
  };
}

export function template(fields: Partial<TemplateResponse> & Pick<TemplateResponse, "id">): TemplateResponse {
  return {
    kind: "root",
    name: "3分の解説",
    description: "",
    lengthLabel: "3分",
    body: "",
    state: "saved",
    revision: 1,
    updatedAt: 0,
    isDefault: false,
    useCount: 0,
    ...fields,
  };
}

// フックを TanStack Query の中で動かす
export function queryWrapper(queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  return {
    queryClient,
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  };
}

// 再生の枠のフックのテストで使う、動画の HTML を読み込んだ iframe の差し替え。画面が中へ送ったものを sent に順に残し、
// receive で中のつなぎの台本（中核の motion-bridge.js）が送ったことにする
export function fakeVideoFrame(): { frame: HTMLIFrameElement; sent: unknown[]; receive: (data: unknown) => void } {
  const frame = document.createElement("iframe");
  document.body.append(frame);
  const win = frame.contentWindow;
  if (win === null) {
    throw new Error("iframe の window が無い");
  }
  const sent: unknown[] = [];
  Object.defineProperty(win, "postMessage", {
    value: (message: unknown) => {
      sent.push(message);
    },
  });
  const receive = (data: unknown) => {
    globalThis.dispatchEvent(new MessageEvent("message", { data, source: win }));
  };
  return { frame, sent, receive };
}
