import { useCallback, useRef } from "react";

// 声の画面の録音で使う、ブラウザーの標準の仕組み（getUserMedia・MediaRecorder・Audio）の扱い。判断は use-voice-recording.ts にある

// 録音を自動で止めるまでの時間。設計書は30秒で止めるとするが、止める合図から録音が閉じるまでの間に伸びた分で
// 中核の測る長さが30秒を超えて断られないよう、少し前で止める
const autoStopMs = 29_800;
// 経過の時間を進める間隔と、示す上限（秒）
const tickMs = 1000;
const limitSeconds = 30;

// MediaRecorder が録った形（MIME の種類）から、中核に渡す拡張子への対応
const mimeExts: Record<string, string> = {
  "audio/webm": "webm",
  "video/webm": "webm",
  "audio/mp4": "mp4",
  "video/mp4": "mp4",
  "audio/x-m4a": "m4a",
  "audio/ogg": "ogg",
  "audio/wav": "wav",
  "audio/x-wav": "wav",
  "audio/mpeg": "mp3",
  "audio/aac": "aac",
};

// MediaRecorder の形（"audio/webm;codecs=opus" など）から拡張子を決める。分からなければ空
export function mimeExt(mime: string): string {
  return mimeExts[mime.split(";")[0]?.trim().toLowerCase() ?? ""] ?? "";
}

// 録音中の道具。止めるときと画面を閉じるときに片付ける
type Capture = {
  recorder: MediaRecorder;
  stream: MediaStream;
  // 経過の時間を進める間隔と、自動で止める時計
  interval: ReturnType<typeof setInterval>;
  timeout: ReturnType<typeof setTimeout>;
  // 録り始めてからの秒（30まで）
  elapsed: () => number;
};

type CaptureHandlers = {
  onTick: (elapsed: number) => void;
  onAutoStop: () => void;
  onStopped: (audio: Blob, ext: string, elapsed: number) => void;
};

// マイクの流れを MediaRecorder で録り始め、1秒ごとに経過を知らせ、時間が来たら止めるよう頼む
function openCapture(stream: MediaStream, { onTick, onAutoStop, onStopped }: CaptureHandlers): Capture {
  const recorder = new MediaRecorder(stream);
  const chunks: Blob[] = [];
  const startedAt = Date.now();
  const elapsed = () => Math.min(limitSeconds, Math.floor((Date.now() - startedAt) / tickMs));
  recorder.addEventListener("dataavailable", (event) => {
    chunks.push(event.data);
  });
  recorder.addEventListener("stop", () => {
    onStopped(new Blob(chunks, { type: recorder.mimeType }), mimeExt(recorder.mimeType), elapsed());
  });
  recorder.start();
  return {
    recorder,
    stream,
    elapsed,
    interval: globalThis.setInterval(() => {
      onTick(elapsed());
    }, tickMs),
    timeout: globalThis.setTimeout(onAutoStop, autoStopMs),
  };
}

export function releaseStream(stream: MediaStream) {
  for (const track of stream.getTracks()) {
    track.stop();
  }
}

// 時計を止め、マイクを放す
function releaseCapture(current: Capture) {
  globalThis.clearInterval(current.interval);
  globalThis.clearTimeout(current.timeout);
  releaseStream(current.stream);
}

// マイクの流れを求める。許されないか、マイクが無ければ null
export async function openMic(): Promise<MediaStream | null> {
  try {
    return await navigator.mediaDevices.getUserMedia({ audio: true });
  } catch {
    return null;
  }
}

// マイクで録る。録り始めた録音を持ち、止める・画面を閉じるときに片付ける
export function useMicCapture() {
  const capture = useRef<Capture | null>(null);
  const begin = (stream: MediaStream, handlers: CaptureHandlers) => {
    const current = openCapture(stream, {
      ...handlers,
      onStopped: (audio, ext, elapsed) => {
        releaseCapture(current);
        capture.current = null;
        handlers.onStopped(audio, ext, elapsed);
      },
    });
    capture.current = current;
  };
  // 録っていれば時計を止めて録音を閉じ、止めたときの経過の秒を返す。録っていなければ null
  const stop = (): number | null => {
    const current = capture.current;
    if (current === null || current.recorder.state === "inactive") {
      return null;
    }
    globalThis.clearInterval(current.interval);
    globalThis.clearTimeout(current.timeout);
    current.recorder.stop();
    return current.elapsed();
  };
  // 画面を閉じるとき。録音の知らせを待たずにマイクを放す
  const dispose = useCallback(() => {
    const current = capture.current;
    capture.current = null;
    if (current !== null) {
      releaseCapture(current);
      if (current.recorder.state !== "inactive") {
        current.recorder.stop();
      }
    }
  }, []);
  return { begin, stop, dispose };
}

// 確かめた録音を鳴らす。次の録音を鳴らすときと、止めるときに前の音を止めて URL を放す
export function useRecordingPlayer() {
  const playing = useRef<{ audio: HTMLAudioElement; url: string } | null>(null);
  const stop = useCallback(() => {
    if (playing.current !== null) {
      playing.current.audio.pause();
      URL.revokeObjectURL(playing.current.url);
      playing.current = null;
    }
  }, []);
  const play = (recording: Blob) => {
    stop();
    const url = URL.createObjectURL(recording);
    const audio = new Audio(url);
    playing.current = { audio, url };
    void audio.play();
  };
  return { play, stop };
}
