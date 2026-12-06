import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type {
  ProjectResponse,
  VoicePageResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// プロジェクトの画面のフックのテストで使う、手書きの差し替え。bindings の ProjectService・VoiceService・showToast・useNavigate の代わりに置き、
// 呼ばれた順と出した知らせと移った先を残す。テストのファイルが vi.mock でこれを読み込む

type Op = "List" | "Create" | "Update" | "PreviewDelete" | "Delete";

export type ServiceCall = { op: Op; request: unknown };

// 中核へ送った順の記録。一覧の読み直し（List）は残さない
export const serviceCalls: ServiceCall[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];
// useNavigate で移った先
export const navigations: unknown[] = [];

// op ごとの答え。Error なら失敗として返す。決めていない op は null を返す
const answers = new Map<Op, unknown>();

function call(op: Op, request?: unknown): Promise<unknown> {
  if (op !== "List") {
    serviceCalls.push({ op, request });
  }
  const value = answers.get(op) ?? null;
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeProjectService = {
  List: () => call("List"),
  Create: (request: unknown) => call("Create", request),
  Update: (request: unknown) => call("Update", request),
  PreviewDelete: (request: unknown) => call("PreviewDelete", request),
  Delete: (request: unknown) => call("Delete", request),
};

// 声の画面の値の答え（VoiceService.Page）。Error なら失敗として返す。Promise なら、それが決まるまで答えを止める
let voicePageAnswer: unknown = null;

export const fakeVoiceService = {
  Page: () => (voicePageAnswer instanceof Error ? Promise.reject(voicePageAnswer) : Promise.resolve(voicePageAnswer)),
};

// heldAnswer は、テストが resolve を呼ぶまで決まらない答え。answer か answerVoicePage に promise を渡し、送っている間の場面を作る
export function heldAnswer(): { promise: Promise<unknown>; resolve: (value: unknown) => void } {
  const resolvers: Array<(value: unknown) => void> = [];
  const promise = new Promise<unknown>((resolve) => {
    resolvers.push(resolve);
  });
  return {
    promise,
    resolve: (value) => {
      for (const resolve of resolvers) {
        resolve(value);
      }
    },
  };
}

export function answerVoicePage(value: unknown) {
  voicePageAnswer = value;
}

// 声の画面の値の見本。既定の声は VOICEVOX の話者3。overrides で一部を差し替える
export function voicePage(overrides: Partial<VoicePageResponse> = {}): VoicePageResponse {
  return {
    spec: { os: "darwin", arch: "arm64", cpu: "Apple M4", memoryGiB: 32, gpu: "", vramGiB: 0 },
    recommended: {
      engine: "voxcpm2",
      clone: true,
      reason: "Apple M4・メモリ 32GB。おすすめのエンジンは VoxCPM2 です。",
    },
    selection: { engine: "voicevox", voice: "", speaker: 3, voicevoxUrl: "http://127.0.0.1:50021" },
    engines: [
      { engine: "voxcpm2", label: "VoxCPM2", installed: true, model: true, listening: false },
      { engine: "omnivoice", label: "OmniVoice", installed: true, model: false, listening: false },
    ],
    voices: [{ name: "my-voice", seconds: 10, createdAt: 0, transcript: "こんにちは" }],
    voicevoxVersion: "0.25.0",
    voicevoxSpeakers: [
      { id: 3, name: "ずんだもん", style: "ノーマル", credit: "VOICEVOX:ずんだもん", nonCommercial: false },
      { id: 8, name: "春日部つむぎ", style: "ノーマル", credit: "VOICEVOX:春日部つむぎ", nonCommercial: false },
    ],
    error: "",
    ...overrides,
  };
}

export function fakeShowToast({ message }: { message: string }) {
  shownToasts.push(message);
}

export function fakeUseNavigate() {
  return (options: unknown) => {
    navigations.push(options);
    return Promise.resolve();
  };
}

export function answer(op: Op, value: unknown) {
  answers.set(op, value);
}

export function resetFakes() {
  serviceCalls.length = 0;
  shownToasts.length = 0;
  navigations.length = 0;
  answers.clear();
  voicePageAnswer = null;
}

// 中核が返す AppError の形（error.cause.code）
export function appError(code: string): Error {
  return new Error(code, { cause: { code } });
}

export function project(fields: Partial<ProjectResponse> & Pick<ProjectResponse, "id">): ProjectResponse {
  return {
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

// フックを TanStack Query の中で動かす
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
