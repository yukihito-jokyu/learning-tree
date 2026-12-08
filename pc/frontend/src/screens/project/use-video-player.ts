import { useCallback, useRef, useState, useSyncExternalStore } from "react";

// 再生の枠の状態。idle は動画を選んでいない、loading は動画の HTML を読み込んで再生の部品を待っている、
// ready は再生の部品がそろい位置が届く、failed は読み込めなかった（理由を再生の枠の場所に文字で示す。設計書の F010）
export type PlayerStatus = "idle" | "loading" | "ready" | "failed";

// 再生の枠の中から届いたこと。hello はつなぎの台本が動いた、ms と playing は再生している位置と再生中か
type FrameState = { hello: boolean; ready: boolean; failed: boolean; ms: number; playing: boolean };

// 選んだ動画と、その時刻（ミリ秒）。load は選び直すたびに増やし、前の読み込みから届いたものを捨てる
type Selection = { videoId: string; startMs: number; load: number };

// 再生の枠で開く動画。長さは作成中なら 0
export type PlayTarget = { id: string; durationMs: number };

// 再生の枠の中のことを、使う側（再生した範囲の記録）へ知らせる。onPosition は枠から位置が届いたとき、
// onLeave は枠を閉じるか、別の動画や時刻へ移る直前
export type VideoPlayerOptions = {
  onPosition?: (videoId: string, durationMs: number, ms: number, playing: boolean) => void;
  onLeave?: () => void;
};

// 読み込み終えてから、つなぎの台本が名乗るまで待つ長さ。名乗らなければ動画ではない（中核が 404 を返した）
const helloWaitMs = 1000;
// 名乗ってから、再生の部品がそろうまで待つ長さ。台本も10秒で諦めて motion:failed を送る
const readyWaitMs = 11_000;
const msPerSecond = 1000;
const secondsPerMinute = 60;
const secondsPad = 2;

function freshState(startMs: number): FrameState {
  return { hello: false, ready: false, failed: false, ms: startMs, playing: false };
}

function noop() {
  // 動画を選ぶ前は、知らせる相手がいない
}

function isPositionMessage(data: unknown): boolean {
  return typeof data === "object" && data !== null && "type" in data && data.type === "motion:position";
}

// 動画のファイルは中核が /videos/<動画の ID>/ で配る（adapter/wails の VideoFileHandler）
export function videoSrc(videoId: string): string {
  return `/videos/${videoId}/index.html`;
}

// ミリ秒を「分:秒」にする（3分5秒は 3:05）
export function formatPlayTime(ms: number): string {
  const seconds = Math.floor(ms / msPerSecond);
  return `${Math.floor(seconds / secondsPerMinute)}:${String(seconds % secondsPerMinute).padStart(secondsPad, "0")}`;
}

// motion:position の位置と再生中か。形が違うときと、位置が 0 以上の有限の数でないときは null
// （枠の中は作成の AI が書いた HTML なので、NaN・負の数・Infinity が届いても位置にしない）
function positionOf(data: object): { ms: number; playing: boolean } | null {
  if (
    "ms" in data &&
    typeof data.ms === "number" &&
    Number.isFinite(data.ms) &&
    data.ms >= 0 &&
    "playing" in data &&
    typeof data.playing === "boolean"
  ) {
    return { ms: data.ms, playing: data.playing };
  }
  return null;
}

// 再生の枠の中のつなぎの台本（中核の motion-bridge.js）が送るものを、届いた後の状態にする。知らないものは null
function nextState(state: FrameState, data: unknown): FrameState | null {
  if (typeof data !== "object" || data === null || !("type" in data)) {
    return null;
  }
  switch (data.type) {
    case "motion:hello": {
      return { ...state, hello: true };
    }
    case "motion:ready": {
      return { ...state, ready: true };
    }
    case "motion:failed": {
      return { ...state, failed: true };
    }
    case "motion:position": {
      const position = positionOf(data);
      return position === null ? null : { ...state, ...position };
    }
    default: {
      return null;
    }
  }
}

// 選んだ動画と枠から届いた状態から、再生の枠の状態を決める
function statusOf(selection: Selection | null, current: FrameState): PlayerStatus {
  if (selection === null) {
    return "idle";
  }
  if (current.failed) {
    return "failed";
  }
  return current.ready ? "ready" : "loading";
}

// 再生の枠の中のつなぎの台本へ送る。中は別のオリジン（sandbox）なので、送り先のオリジンは決められない。届く先は frame の window だけ
function postTo(frame: HTMLIFrameElement | null, message: object) {
  frame?.contentWindow?.postMessage(message, "*");
}

// 再生の枠の判断（設計書の「動画を再生し再生した範囲を記録する」）。動画を選ぶとその時刻から再生し、
// 再生中は中のつなぎの台本が0.5秒ごとに送る位置を受ける。再生の枠は sandbox で別のオリジンにしてあるので、
// 中を直に読まず postMessage でやり取りする。部品は frameRef と onLoad を iframe に渡し、返す値を見せるだけにする
export function useVideoPlayer({ onPosition, onLeave }: VideoPlayerOptions) {
  const [selection, setSelection] = useState<Selection | null>(null);
  // 開いている動画。枠から届いた位置を、どの動画のものとして知らせるかに使う。選んだときに入れる
  const target = useRef<PlayTarget | null>(null);
  const frame = useRef<HTMLIFrameElement | null>(null);
  const state = useRef<FrameState>(freshState(0));
  const changed = useRef<() => void>(noop);
  const loads = useRef(0);

  // 枠が外れた（閉じた・読み込めなかった・別の動画で作り直した）ら、それまでに見た範囲を送らせる
  const frameRef = useCallback(
    (element: HTMLIFrameElement | null) => {
      frame.current = element;
      if (element === null) {
        onLeave?.();
      }
    },
    [onLeave],
  );

  const update = (next: FrameState) => {
    state.current = next;
    changed.current();
  };

  // 動画をその時刻から再生する。開いている動画なら読み込み直さずに時刻へ移す。
  // 移る前に、それまでに見た範囲を送らせる（見ていなければ送るものは無い）
  const play = (video: PlayTarget, startMs = 0) => {
    onLeave?.();
    target.current = video;
    if (selection?.videoId === video.id && state.current.ready) {
      postTo(frame.current, { type: "motion:start", startMs });
      return;
    }
    loads.current += 1;
    state.current = freshState(startMs);
    setSelection({ videoId: video.id, startMs, load: loads.current });
  };

  // 読み込み終えたら、つなぎの台本が名乗るのと、再生の部品がそろうのを待つ。どちらも来なければ読み込めなかったと示す
  const onLoad = () => {
    if (selection === null) {
      return;
    }
    const { load } = selection;
    const giveUp = (until: (current: FrameState) => boolean) => () => {
      if (load === loads.current && !until(state.current)) {
        update({ ...state.current, failed: true });
      }
    };
    setTimeout(
      giveUp((current) => current.hello),
      helloWaitMs,
    );
    setTimeout(
      giveUp((current) => current.ready),
      readyWaitMs,
    );
  };

  // 開いている動画が videoId なら、今の位置から読み込み直す（手直しを保存した後。ui.md の「手直し（PCアプリ）」の更新通知）。
  // ほかの動画を開いているか、何も開いていなければ何もしない
  const reload = (videoId: string) => {
    if (selection?.videoId !== videoId) {
      return;
    }
    onLeave?.();
    loads.current += 1;
    const startMs = state.current.ms;
    state.current = freshState(startMs);
    setSelection({ videoId, startMs, load: loads.current });
  };

  const togglePlay = () => {
    postTo(frame.current, { type: "motion:toggle" });
  };

  // 再生の枠から届くものは外の仕組みなので、window の message の購読にする。届いた状態は変わったときだけ入れ替え、
  // getSnapshot は同じものを返す
  const startMs = selection?.startMs ?? 0;
  const subscribe = useCallback(
    (onChange: () => void) => {
      changed.current = onChange;
      const receive = (event: MessageEvent) => {
        if (event.source === null || event.source !== frame.current?.contentWindow) {
          return;
        }
        const next = nextState(state.current, event.data);
        if (next === null) {
          return;
        }
        if (next.hello && !state.current.hello) {
          postTo(frame.current, { type: "motion:start", startMs });
        }
        state.current = next;
        onChange();
        if (target.current !== null && isPositionMessage(event.data)) {
          onPosition?.(target.current.id, target.current.durationMs, next.ms, next.playing);
        }
      };
      globalThis.addEventListener("message", receive);
      return () => {
        globalThis.removeEventListener("message", receive);
        changed.current = noop;
      };
    },
    [startMs, onPosition],
  );
  const current = useSyncExternalStore(subscribe, () => state.current);

  return {
    videoId: selection?.videoId,
    // 選び直すたびに iframe を作り直す key
    frameKey: selection === null ? undefined : `${selection.videoId}-${selection.load}`,
    src: selection === null ? undefined : videoSrc(selection.videoId),
    status: statusOf(selection, current),
    positionMs: current.ms,
    playing: current.playing,
    frameRef,
    onLoad,
    play,
    reload,
    togglePlay,
  };
}

export type VideoPlayer = ReturnType<typeof useVideoPlayer>;
