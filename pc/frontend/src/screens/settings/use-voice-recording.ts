import type { ChangeEvent, RefObject } from "react";
import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import type { ErrorText } from "../../error-messages";
import { codeMessage, errorCode, errorSeconds } from "../../error-messages";
import { useCheckRecordingMutation } from "../../queries/voice";
import { openMic, releaseStream, useMicCapture, useRecordingPlayer } from "./use-recording-devices";

// 受ける録音の拡張子と、大きさの上限（設計書の「録音を確かめる（VoiceService.CheckRecording）」）。
// 中核も同じ検査をするが、20MiB を超えるファイルを base64 にして送らないよう、先に確かめる
const recordingExts = ["webm", "mp4", "m4a", "wav", "mp3", "ogg", "aac"] as const;
// 20MiB
const maxRecordingBytes = 20_971_520;
// 受ける録音の長さの下限（秒）
const minRecordingSeconds = 5;
// 受ける録音の長さの上限（秒）
const maxRecordingSeconds = 30;
// 断った長さを示す桁（小数1桁）と、丸める前にそろえる桁（浮動小数の誤差で隣の数へ切り上げ・切り捨てないため）
const tenthsPerSecond = 10;
const tidyScale = 1_000_000;
// 1分の秒
const secondsPerMinute = 60;
// 時計の秒の桁
const secondDigits = 2;

// 録音の区画の状態。録音中は経過の秒、確かめている間はどの操作から来たか、確かめた後は長さと録音そのものを持つ
export type RecordingState =
  | { kind: "idle" }
  | { kind: "recording"; elapsed: number }
  | { kind: "checking"; source: "mic" | "file"; elapsed: number }
  | { kind: "ready"; seconds: number; audio: Blob; ext: string; source: "mic" | "file" }
  | { kind: "rejected"; text: ErrorText };

const micErrorText: ErrorText = {
  title: "マイクを使えませんでした。",
  description: "マイクを使う許可とつながりを確かめるか、「ファイルを選ぶ」で音声のファイルを選んでください。",
};

const checkFailedText: ErrorText = { title: "録音を確かめられませんでした。", description: "もう一度お試しください。" };

// 0:07 のように、分と2桁の秒にする
export function clockText(seconds: number): string {
  const whole = Math.floor(seconds);
  return `${Math.floor(whole / secondsPerMinute)}:${String(whole % secondsPerMinute).padStart(secondDigits, "0")}`;
}

// ファイルの名前の最後の . の後ろを、小文字の拡張子にする。無ければ空
function fileExt(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase();
}

// 送る前に分かる誤り。中核と同じコードの文にする
function precheck(audio: Blob, ext: string): ErrorText | null {
  if (!recordingExts.some((e) => e === ext)) {
    return codeMessage("VOICE_INVALID_EXT");
  }
  if (audio.size === 0 || audio.size > maxRecordingBytes) {
    return codeMessage("VOICE_INVALID_RECORDING");
  }
  return null;
}

// 断った長さを小数1桁の文にする。範囲の中の数に見えないよう、5秒に足りないものは切り捨て、30秒を超えるものは切り上げる
// （4.97 → 4.9、30.03 → 30.1）
function rejectedSecondsText(seconds: number): string {
  const tenths = Math.round(seconds * tidyScale) / (tidyScale / tenthsPerSecond);
  let rounded = Math.round(tenths);
  if (seconds < minRecordingSeconds) {
    rounded = Math.floor(tenths);
  } else if (seconds > maxRecordingSeconds) {
    rounded = Math.ceil(tenths);
  }
  return (rounded / tenthsPerSecond).toFixed(1);
}

// 確かめられなかったときの文。長さの誤りは測った長さを入れる（設計書の「録音を確かめる」）。声の登録で録音を断られたときも同じ文にする
export function rejectedText(error: unknown, source: "mic" | "file"): ErrorText {
  const code = errorCode(error);
  const seconds = errorSeconds(error);
  if (code === "VOICE_INVALID_RECORDING" && seconds !== undefined) {
    return {
      title: `録音が ${rejectedSecondsText(seconds)} 秒でした。`,
      description:
        source === "mic" && seconds < minRecordingSeconds
          ? "5 秒以上話してから止めてください。"
          : "5 秒以上 30 秒以下の録音にしてください。",
    };
  }
  if (code === undefined || code === "INTERNAL") {
    return checkFailedText;
  }
  return codeMessage(code);
}

// 録音のバイト列を base64 にする（Wails の結び付けた関数はバイト列を base64 の文字列で受ける）
export function toBase64(audio: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.addEventListener("load", () => {
      const url = typeof reader.result === "string" ? reader.result : "";
      resolve(url.slice(url.indexOf(",") + 1));
    });
    reader.addEventListener("error", () => {
      reject(reader.error ?? new Error("録音を読めませんでした"));
    });
    reader.readAsDataURL(audio);
  });
}

// 答えの後にフォーカスを移すボタンと、「ファイルを選ぶ」が開く欄
function useRecordingTargets() {
  return {
    recordButtonRef: useRef<HTMLButtonElement>(null),
    stopButtonRef: useRef<HTMLButtonElement>(null),
    playButtonRef: useRef<HTMLButtonElement>(null),
    retryButtonRef: useRef<HTMLButtonElement>(null),
    fileInputRef: useRef<HTMLInputElement>(null),
  };
}

// 区画の状態と、フォーカスを移す先。mounted は区画が画面にある間だけ true
function useRecordingView(mounted: RefObject<boolean>) {
  const [state, setState] = useState<RecordingState>({ kind: "idle" });
  const targets = useRecordingTargets();
  // 描き終えてから、次に押すボタンへフォーカスを移す。押したボタンが描き替えで消えても body に落とさない
  const show = (next: RecordingState, focus: RefObject<HTMLButtonElement | null>) => {
    if (!mounted.current) {
      return;
    }
    flushSync(() => {
      setState(next);
    });
    focus.current?.focus();
  };
  return { state, setState, show, targets };
}

// 声の画面の「録音から声を作る」の録音の判断。「録音する」はマイクで録り（30秒で自動で止める）、「ファイルを選ぶ」は音声のファイルを受け、
// どちらも中核の「録音を確かめる（VoiceService.CheckRecording）」で WAV にした長さを確かめる。確かめている間は押したボタンを残し
// （押しても何もしない）、フォーカスを body に落とさない。録り始めたら「止める」へ、確かめたら「聞く」へ、断られたら「録り直す」へ、録り直すなら「録音する」へ移す。
// 画面を閉じたら録音を止め、確かめた答えは捨てる（設計書の「録音を確かめる」の切断後の扱い）
export function useVoiceRecording() {
  const mutation = useCheckRecordingMutation();
  const mic = useMicCapture();
  const { dispose } = mic;
  const { play, stop: stopPlayer } = useRecordingPlayer();
  // マイクの許可を待っている間か、録っている間か、確かめている間。重ねて始めない
  const busy = useRef(false);
  // 区画が画面にある間だけ true。閉じた後に届いた答えは捨てる
  const mounted = useRef(false);
  const { state, setState, show, targets } = useRecordingView(mounted);
  const {
    recordButtonRef: recordButton,
    stopButtonRef: stopButton,
    playButtonRef: playButton,
    retryButtonRef: retryButton,
    fileInputRef: fileInput,
  } = targets;

  // 答えを示し、次に押すボタンへフォーカスを移す
  const settle = (next: RecordingState, focus: RefObject<HTMLButtonElement | null>) => {
    busy.current = false;
    show(next, focus);
  };

  const check = async (audio: Blob, ext: string, source: "mic" | "file", elapsed: number) => {
    const early = precheck(audio, ext);
    if (early !== null) {
      settle({ kind: "rejected", text: early }, retryButton);
      return;
    }
    setState({ kind: "checking", source, elapsed });
    try {
      const recording = await toBase64(audio);
      const res = await mutation.mutateAsync({ recording, ext });
      settle({ kind: "ready", seconds: res.seconds, audio, ext, source }, playButton);
    } catch (error) {
      settle({ kind: "rejected", text: rejectedText(error, source) }, retryButton);
    }
  };

  // 経過の時間を止めて確かめている間に移し、止めた後の録音は recorder の stop の知らせで確かめに回す
  const stop = () => {
    const elapsed = mic.stop();
    if (elapsed !== null) {
      setState({ kind: "checking", source: "mic", elapsed });
    }
  };

  const start = async () => {
    if (busy.current) {
      return;
    }
    busy.current = true;
    const stream = await openMic();
    if (stream === null) {
      settle({ kind: "rejected", text: micErrorText }, retryButton);
      return;
    }
    if (!mounted.current) {
      releaseStream(stream);
      busy.current = false;
      return;
    }
    mic.begin(stream, {
      onTick: (elapsed) => {
        setState({ kind: "recording", elapsed });
      },
      onAutoStop: stop,
      onStopped: (audio, ext, elapsed) => {
        if (mounted.current) {
          void check(audio, ext, "mic", elapsed);
        }
      },
    });
    // 押した「録音する」は描き替えで消えるので、「止める」へフォーカスを移す
    show({ kind: "recording", elapsed: 0 }, stopButton);
  };

  // 区画に付ける。画面を閉じて外れたら、録音を止めてマイクを放し、鳴らしている録音を止める（React 19 の ref のコールバックの後片付け）
  const sectionRef = useCallback(
    (_element: HTMLElement | null) => {
      mounted.current = true;
      return () => {
        mounted.current = false;
        dispose();
        stopPlayer();
      };
    },
    [dispose, stopPlayer],
  );

  return {
    state,
    // 「録音する」。マイクの許可を求め、録り始める
    startRecording: () => {
      void start();
    },
    // 「止める」。確かめている間は何もしない
    stopRecording: stop,
    // 「ファイルを選ぶ」。隠したファイルの欄を開く
    pickFile: () => {
      if (!busy.current) {
        fileInput.current?.click();
      }
    },
    // ファイルの欄で選ばれたら確かめる。同じファイルを選び直せるよう、欄は空に戻す
    fileChosen: (event: ChangeEvent<HTMLInputElement>) => {
      const input = event.currentTarget;
      const file = input.files?.[0];
      input.value = "";
      if (file === undefined || busy.current) {
        return;
      }
      busy.current = true;
      void check(file, fileExt(file.name), "file", 0);
    },
    // 「聞く」。確かめた録音を鳴らす
    play: () => {
      if (state.kind === "ready") {
        play(state.audio);
      }
    },
    // 声の登録の確認の文を、録音と同じ鳴らし方で鳴らす（区画を閉じたら止める）
    playSample: play,
    // 「録り直す」。録音を捨てて初めに戻し、「録音する」へ移す
    reset: () => {
      stopPlayer();
      busy.current = false;
      show({ kind: "idle" }, recordButton);
    },
    sectionRef,
    ...targets,
  };
}
