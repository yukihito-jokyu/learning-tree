import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import type { ReactNode } from "react";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 設定の画面と設定 › 声の画面のフックのテストで使う、手書きの差し替え。bindings の AppSettingService・VoiceService・YouTubeAccountService・
// @wailsio/runtime の Dialogs・showToast・Audio の代わりに置き、呼ばれた順と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核と OS の窓へ送った順の記録（設定の一覧の読み直しは残さない）
export const calls: unknown[] = [];
// 出した知らせの文
export const shownToasts: string[] = [];

// 設定の一覧の答え（AppSettingService.List）
let listAnswer: unknown = null;
// 保存の答え（設定の Update と声の Save で共通）。Error なら失敗として返す
let updateAnswer: unknown = null;
// 声の画面の値の答え（VoiceService.Page）
let voicePageAnswer: unknown = null;
// 試しに読んだ答え（VoiceService.Try）。Error なら失敗として返す
let tryAnswer: unknown = null;
// YouTube のアカウントをつなぐ答え（YouTubeAccountService.Connect）と外す答え（Disconnect）。Error なら失敗として返す
let connectAnswer: unknown = null;
let disconnectAnswer: unknown = null;
// holdConnect で止めた答えを返す関数。テストの後で止めたままにしないよう resetFakes で返す
let connectRelease: ((value: unknown) => void) | null = null;
// 窓で選ぶフォルダの列。"" は閉じた（macOS の形）、Error は窓の失敗
const picks: unknown[] = [];

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeAppSettingService = {
  List: () => Promise.resolve(listAnswer),
  Update: (request: unknown) => {
    calls.push({ op: "Update", request });
    return settle(updateAnswer);
  },
};

export const fakeVoiceService = {
  Page: () => Promise.resolve(voicePageAnswer),
  Save: (request: unknown) => {
    calls.push({ op: "Save", request });
    return settle(updateAnswer);
  },
  Try: (request: unknown) => {
    calls.push({ op: "Try", request });
    return settle(tryAnswer);
  },
};

// YouTubeAccountService の代わり。SaveClient は保存の答え（answerUpdate）を返す。
// Connect は Wails の呼び出しと同じく cancel を持ち、取り消すと送った順に CancelConnect を残して失敗で返す
export const fakeYouTubeAccountService = {
  SaveClient: (request: unknown) => {
    calls.push({ op: "SaveClient", request });
    return settle(updateAnswer);
  },
  Connect: () => {
    calls.push({ op: "Connect" });
    const handlers: { reject?: (error: unknown) => void } = {};
    const canceled = new Promise((_resolve, reject) => {
      handlers.reject = reject;
    });
    return Object.assign(Promise.race([settle(connectAnswer), canceled]), {
      cancel: () => {
        calls.push({ op: "CancelConnect" });
        handlers.reject?.(new Error("call cancelled"));
      },
    });
  },
  Disconnect: () => {
    calls.push({ op: "Disconnect" });
    return settle(disconnectAnswer);
  },
};

export function answerConnect(value: unknown) {
  connectAnswer = value;
}

// つなぐ答えを返さずに止めておく（中核がブラウザーの許可を待ち続けている形）
export function holdConnect() {
  connectAnswer = new Promise((resolve) => {
    connectRelease = resolve;
  });
}

export function answerDisconnect(value: unknown) {
  disconnectAnswer = value;
}

// 鳴らした WAV。Audio の代わりに置き、作った順に残す
export const audios: FakeAudio[] = [];
// true なら play を断る（WebView が操作の無い再生を断ったときの形）
let refusePlay = false;

export class FakeAudio {
  readonly src: string;
  paused = false;

  constructor(src: string) {
    this.src = src;
    audios.push(this);
  }

  play(): Promise<void> {
    return refusePlay ? Promise.reject(new DOMException("play() was refused", "NotAllowedError")) : Promise.resolve();
  }

  pause() {
    this.paused = true;
  }
}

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

export function refusePlays(value: boolean) {
  refusePlay = value;
}

export function answerTry(value: unknown) {
  tryAnswer = value;
}

// 次の試しの読み上げの答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
export function holdTry(value: unknown): () => void {
  const handlers: { resolve?: (answer: unknown) => void; reject?: (error: unknown) => void } = {};
  tryAnswer = new Promise((resolve, reject) => {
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

export function answerVoicePage(value: unknown) {
  voicePageAnswer = value;
}

// 次の保存の答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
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

export function answerPicks(...values: unknown[]) {
  picks.push(...values);
}

// 設定の一覧に返す値を決める
export function answerSettings(items: Array<{ key: string; value: string }>) {
  listAnswer = { items };
}

export function resetFakes() {
  listAnswer = null;
  calls.length = 0;
  shownToasts.length = 0;
  audios.length = 0;
  refusePlay = false;
  picks.length = 0;
  updateAnswer = null;
  voicePageAnswer = null;
  tryAnswer = null;
  connectRelease?.(null);
  connectRelease = null;
  connectAnswer = null;
  disconnectAnswer = null;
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

export const url = "http://127.0.0.1:50021";
// 2026年11月8日 10:00（日本の時刻）を UTC のミリ秒で
const createdAt = Date.parse("2026-11-08T01:00:00Z");
// VOICEVOX の話者の ID。今の話者・ほかの話者・VOICEVOX に無い話者
export const currentSpeaker = 3;
export const otherSpeaker = 8;
export const missingSpeaker = 99;

// 声の画面の値の見本。overrides で一部を差し替える
export function voicePage(overrides: Partial<VoicePageResponse> = {}): VoicePageResponse {
  return {
    spec: { os: "darwin", arch: "arm64", cpu: "Apple M4", memoryGiB: 32, gpu: "", vramGiB: 0 },
    recommended: {
      engine: "voxcpm2",
      clone: true,
      reason: "Apple M4・メモリ 32GB。おすすめのエンジンは VoxCPM2 です。",
    },
    selection: { engine: "omnivoice", voice: "my-voice", speaker: currentSpeaker, voicevoxUrl: url },
    engines: [
      { engine: "voxcpm2", label: "VoxCPM2", installed: true, model: true, listening: false },
      { engine: "omnivoice", label: "OmniVoice", installed: true, model: false, listening: false },
      { engine: "voicevox", label: "VOICEVOX ENGINE", installed: false, model: false, listening: true },
    ],
    voices: [
      { name: "my-voice", seconds: 10.08, createdAt, transcript: "今日は新しいプロジェクトの進め方について" },
      { name: "calm", seconds: 9.9, createdAt: 0, transcript: "みなさん、こんにちは" },
    ],
    voicevoxVersion: "0.25.0",
    voicevoxSpeakers: [
      {
        id: currentSpeaker,
        name: "ずんだもん",
        style: "ノーマル",
        credit: "VOICEVOX:ずんだもん",
        nonCommercial: false,
      },
      {
        id: otherSpeaker,
        name: "春日部つむぎ",
        style: "ノーマル",
        credit: "VOICEVOX:春日部つむぎ",
        nonCommercial: false,
      },
    ],
    error: "",
    ...overrides,
  };
}
