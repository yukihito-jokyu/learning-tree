// 1秒ごとに進む今の時刻（UTC のミリ秒）。作成中の経過時間を数え直すのに使う（PC の画面の clock.ts と同じ）。
// React の外の値なので useSyncExternalStore で読む（useEffect を使わない）。読む部品が無いあいだは時計を止める
const tickMs = 1000;
let now = Date.now();
const listeners = new Set<() => void>();
let timer: ReturnType<typeof setInterval> | undefined;

function tick(): void {
  now = Date.now();
  for (const listener of listeners) {
    listener();
  }
}

export function subscribeClock(listener: () => void): () => void {
  listeners.add(listener);
  if (timer === undefined) {
    now = Date.now();
    timer = setInterval(tick, tickMs);
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0 && timer !== undefined) {
      clearInterval(timer);
      timer = undefined;
    }
  };
}

export function getClock(): number {
  return now;
}

// 時計を読まないときの購読。何もしない
export function subscribeNothing(): () => void {
  return () => {
    // 外すものが無い
  };
}
