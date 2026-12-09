import { useCallback, useRef, useState, useSyncExternalStore } from "react";

// 再生の枠の状態。idle は動画を選んでいない、loading は動画の HTML を読み込んで再生の部品を待っている、
// ready は再生の部品がそろい位置が届く、failed は読み込めなかった（理由を再生の枠の場所に文字で示す。設計書の F010）
export type PlayerStatus = "idle" | "loading" | "ready" | "failed";

// 再生の枠の中から届いたこと。load はどの読み込みの枠から届いたか、hello はつなぎの台本が動いた、
// ms と playing は再生している位置と再生中か
type FrameState = { load: number; hello: boolean; ready: boolean; failed: boolean; ms: number; playing: boolean };

// 開いている動画と、読み込んだときの時刻（ミリ秒）。load は読み込むたびに増やし、前の読み込みの枠から届いたものを捨てる
type Selection = { video: PlayTarget; startMs: number; load: number };

// 再生の枠で開く動画。長さは作成中なら 0。contentRevision は内容の版で、動画の中身を変えると上がる。
// embedUrl は、今の内容の版が YouTube に限定公開で上がっていれば中核が 127.0.0.1 で配る埋め込みのページの住所で、無ければ null
export type PlayTarget = { id: string; durationMs: number; contentRevision: number; embedUrl: string | null };

// videos はマップの今の動画。開いている動画の内容の版が上がったら読み込み直す。
// 再生の枠の中のことを、使う側（再生した範囲の記録）へ知らせる。onPosition は枠から位置が届いたとき、
// onLeave は枠を閉じるか、別の動画や時刻へ移るか、読み込み直す直前
export type VideoPlayerOptions = {
  videos?: readonly PlayTarget[];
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

function freshState(load: number, startMs: number): FrameState {
  return { load, hello: false, ready: false, failed: false, ms: startMs, playing: false };
}

// 枠から届いた状態のうち、load の読み込みのもの。前の読み込みの枠のものなら、まだ何も届いていない
function stateOf(state: FrameState, load: number, startMs: number): FrameState {
  return state.load === load ? state : freshState(load, startMs);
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

// 開いている動画の今の値。マップから消えたら開いたときの値。何も開いていなければ undefined
function openedOf(selection: Selection | null, videos: readonly PlayTarget[]): PlayTarget | undefined {
  if (selection === null) {
    return undefined;
  }
  return videos.find((video) => video.id === selection.video.id) ?? selection.video;
}

// 開いている動画の内容の版が上がったときに読み込み直す選択。今の位置 ms から読み込む。手直しで長さが今の位置より短くなったら、
// 新しい長さの終わりから読み込む（動画に無い時刻を示さない）。読み込み直さないなら null
function reloadOf(selection: Selection | null, opened: PlayTarget | undefined, ms: number): Selection | null {
  if (selection === null || opened === undefined || opened.contentRevision <= selection.video.contentRevision) {
    return null;
  }
  return { video: opened, startMs: Math.min(ms, opened.durationMs), load: selection.load + 1 };
}

// 動画の HTML の枠の sandbox。台本だけを許し、別のオリジン（null）にする
const htmlSandbox = "allow-scripts";
// YouTube の埋め込みの枠の sandbox。埋め込みのページは中核が 127.0.0.1 で配る、画面とは別のオリジンなので、YouTube が要る
// allow-same-origin を付けても画面には触れない。全画面と、YouTube で開くための別の窓だけを足し、画面全体の移動は許さない
// （人が決めた（2026-12-09、PR #246 の質問で答えた）。macOS の WKWebView で動くかは確かめていない）
const embedSandbox = "allow-scripts allow-same-origin allow-presentation allow-popups";

// 開いている動画の ID と、iframe の key と住所と sandbox と、YouTube の埋め込みか。key は読み込むたびに変え、iframe を
// 作り直させる。住所は開いたときの値で決める（上げ終えて embedUrl が変わっても、読み込み直すまでは同じ枠のままにする）
function frameOf(selection: Selection | null) {
  if (selection === null) {
    return { videoId: undefined, frameKey: undefined, src: undefined, sandbox: htmlSandbox, embedded: false };
  }
  const { embedUrl } = selection.video;
  return {
    videoId: selection.video.id,
    frameKey: `${selection.video.id}-${selection.load}`,
    src: embedUrl ?? videoSrc(selection.video.id),
    sandbox: embedUrl === null ? htmlSandbox : embedSandbox,
    embedded: embedUrl !== null,
  };
}

// 何も開いていないときの読み込みの番号と時刻
const unselected = { load: 0, startMs: 0 };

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
// 中を直に読まず postMessage でやり取りする。開いている動画の中身が変わったら（手直しの保存や、中身を変える依頼が
// 終わって内容の版が上がったら）、今の位置から読み込み直す。部品は frameRef と onLoad を iframe に渡し、返す値を見せるだけにする
export function useVideoPlayer({ videos = [], onPosition, onLeave }: VideoPlayerOptions) {
  const [selection, setSelection] = useState<Selection | null>(null);
  const frame = useRef<HTMLIFrameElement | null>(null);
  const state = useRef<FrameState>(freshState(0, 0));
  const changed = useRef<() => void>(noop);
  // 枠から届いた位置を、どの動画のものとして知らせるかに使う
  const opened = openedOf(selection, videos);
  const { load, startMs } = selection ?? unselected;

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

  // 待ちの時間が過ぎたとき、until が満たされていなければ読み込めなかったと示す。次の読み込みの枠から届いていれば何もしない。
  // まだ届いていなければ、この読み込みの印で書くので、今の枠の状態は変えない
  const giveUp = (until: (current: FrameState) => boolean) => () => {
    if (state.current.load > load) {
      return;
    }
    const current = stateOf(state.current, load, startMs);
    if (!until(current)) {
      update({ ...current, failed: true });
    }
  };

  // 読み込み終えたら、つなぎの台本が名乗るのと、再生の部品がそろうのを待つ。どちらも来なければ読み込めなかったと示す
  const onLoad = () => {
    if (selection === null) {
      return;
    }
    setTimeout(
      giveUp((current) => current.hello),
      helloWaitMs,
    );
    setTimeout(
      giveUp((current) => current.ready),
      readyWaitMs,
    );
  };

  const togglePlay = () => {
    postTo(frame.current, { type: "motion:toggle" });
  };

  // 再生の枠から届くものは外の仕組みなので、window の message の購読にする。届いた状態は変わったときだけ入れ替え、
  // getSnapshot は同じものを返す。届いたものは今の読み込みの印で書く
  const subscribe = useCallback(
    (onChange: () => void) => {
      changed.current = onChange;
      const receive = (event: MessageEvent) => {
        if (event.source === null || event.source !== frame.current?.contentWindow) {
          return;
        }
        const before = stateOf(state.current, load, startMs);
        const next = nextState(before, event.data);
        if (next === null) {
          return;
        }
        if (next.hello && !before.hello) {
          postTo(frame.current, { type: "motion:start", startMs });
        }
        state.current = next;
        onChange();
        if (opened !== undefined && isPositionMessage(event.data)) {
          onPosition?.(opened.id, opened.durationMs, next.ms, next.playing);
        }
      };
      globalThis.addEventListener("message", receive);
      return () => {
        globalThis.removeEventListener("message", receive);
        changed.current = noop;
      };
    },
    [load, startMs, opened, onPosition],
  );
  const current = stateOf(
    useSyncExternalStore(subscribe, () => state.current),
    load,
    startMs,
  );

  // 開いている動画の内容の版が上がったら、今の位置から読み込み直す（ui.md の「ツリー」の更新通知）。版を入れたマップは
  // map_changed と手直しの保存の答えで読み直すので、中身を変える依頼の種類によらず効く。前の枠は key が変わって外れ、
  // それまでに見た範囲は frameRef が送らせる。描画の中で前の描画の値と比べて直す（React の「props が変わったら state を直す」）
  const reloaded = reloadOf(selection, opened, current.ms);
  if (reloaded !== null) {
    setSelection(reloaded);
  }

  // 動画をその時刻から再生する。開いている動画なら読み込み直さずに時刻へ移す。
  // 移る前に、それまでに見た範囲を送らせる（見ていなければ送るものは無い）
  const play = (video: PlayTarget, at = 0) => {
    onLeave?.();
    if (selection?.video.id === video.id && current.ready) {
      postTo(frame.current, { type: "motion:start", startMs: at });
      return;
    }
    setSelection((previous) => ({ video, startMs: at, load: (previous?.load ?? 0) + 1 }));
  };

  return {
    ...frameOf(selection),
    status: statusOf(selection, current),
    positionMs: current.ms,
    playing: current.playing,
    frameRef,
    onLoad,
    play,
    togglePlay,
  };
}

export type VideoPlayer = ReturnType<typeof useVideoPlayer>;
