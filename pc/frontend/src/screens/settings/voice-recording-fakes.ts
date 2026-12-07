import { resetRecorders } from "./media-recorder-fake";

// 声の画面の録音のフックのテストで使う、手書きの差し替え。bindings の VoiceService.CheckRecording と、ブラウザーの
// getUserMedia・MediaRecorder・Audio・URL.createObjectURL の代わりに置き、送った中身と鳴らした音とマイクの扱いを残す。
// テストのファイルが vi.mock と vi.stubGlobal でこれを読み込む

// 中核へ送った順の記録
export const sent: unknown[] = [];
// 録音を確かめた答え。Error なら失敗として返す。Promise なら、それが決まるまで待たせる
let checkAnswer: unknown = null;
// 声の登録（VoiceService.Add）と既定の保存（VoiceService.Save）へ送った順の記録
export const added: unknown[] = [];
export const saved: unknown[] = [];
// 声の登録の答えと、既定の保存の答え。扱いは確かめの答えと同じ
let addAnswer: unknown = null;
let saveAnswer: unknown = null;

async function settleAnswer(answer: unknown): Promise<unknown> {
  const value = await answer;
  if (value instanceof Error) {
    throw value;
  }
  return value;
}

export const fakeVoiceService = {
  CheckRecording: async (request: unknown) => {
    sent.push(request);
    const answer = await checkAnswer;
    if (answer instanceof Error) {
      throw answer;
    }
    return answer;
  },
  Add: (request: unknown) => {
    added.push(request);
    return settleAnswer(addAnswer);
  },
  Save: (request: unknown) => {
    saved.push(request);
    return settleAnswer(saveAnswer);
  },
  Page: () => Promise.resolve(null),
};

export function answerAdd(value: unknown) {
  addAnswer = value;
}

export function answerSave(value: unknown) {
  saveAnswer = value;
}

// 次の声の登録の答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
export function holdAdd(value: unknown): () => void {
  const handlers: { resolve?: (answer: unknown) => void } = {};
  addAnswer = new Promise((resolve) => {
    handlers.resolve = resolve;
  });
  return () => {
    handlers.resolve?.(value);
  };
}

export function answerCheck(value: unknown) {
  checkAnswer = value;
}

// 次の確かめの答えを、返す関数を呼ぶまで止めておく。value が Error なら失敗として返す
export function holdCheck(value: unknown): () => void {
  const handlers: { resolve?: (answer: unknown) => void } = {};
  checkAnswer = new Promise((resolve) => {
    handlers.resolve = resolve;
  });
  return () => {
    handlers.resolve?.(value);
  };
}

// マイクの流れ。1本の流れを持ち、止めたかを残す
export type FakeStream = {
  track: { stopped: boolean; stop: () => void };
  getTracks: () => Array<FakeStream["track"]>;
};

function newStream(): FakeStream {
  const track = {
    stopped: false,
    stop: () => {
      track.stopped = true;
    },
  };
  return { track, getTracks: () => [track] };
}

// getUserMedia が返した流れ。denyMic の後は、マイクを許されなかったとして断る
export const streams: FakeStream[] = [];
let micAllowed = true;

export function denyMic() {
  micAllowed = false;
}

export const fakeMediaDevices = {
  getUserMedia: (): Promise<FakeStream> => {
    if (!micAllowed) {
      return Promise.reject(new DOMException("denied", "NotAllowedError"));
    }
    const stream = newStream();
    streams.push(stream);
    return Promise.resolve(stream);
  },
};

// 鳴らした録音。Audio の代わりに置き、作った順に残す
export const audios: FakeAudio[] = [];

export class FakeAudio {
  readonly src: string;
  played = false;
  paused = false;

  constructor(src: string) {
    this.src = src;
    audios.push(this);
  }

  play(): Promise<void> {
    this.played = true;
    return Promise.resolve();
  }

  pause() {
    this.paused = true;
  }
}

// URL.createObjectURL の代わり。作った URL と放した URL を残す
export const revokedUrls: string[] = [];
let urlCount = 0;

export const fakeUrl = {
  createObjectURL: () => {
    urlCount += 1;
    return `blob:recording-${urlCount}`;
  },
  revokeObjectURL: (url: string) => {
    revokedUrls.push(url);
  },
};

export function resetRecordingFakes() {
  resetRecorders();
  sent.length = 0;
  streams.length = 0;
  audios.length = 0;
  revokedUrls.length = 0;
  urlCount = 0;
  checkAnswer = null;
  added.length = 0;
  saved.length = 0;
  addAnswer = null;
  saveAnswer = null;
  micAllowed = true;
}

// 中核が返す AppError の形（error.cause.code と、長さの誤りの seconds）
export function recordingError(code: string, seconds?: number, reason?: string): Error {
  return new Error(code, {
    cause: { code, ...(seconds === undefined ? {} : { seconds }), ...(reason === undefined ? {} : { reason }) },
  });
}
