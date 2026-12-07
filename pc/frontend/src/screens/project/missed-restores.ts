// プロジェクトの画面を離れている間に、削除の知らせの「元に戻す」で断られた誤り。プロジェクトごとに最後の1つを持つ。
// 次にそのプロジェクトへ入った画面（1回の訪れ）が Banner に出したら、その訪れのものにし、後の訪れには出さない。
// React の外の値なので useSyncExternalStore で読む（useEffect を使わない。notices.ts と同じ形）
type MissedRestore = {
  error: Error;
  // Banner に出した訪れ。まだ出していなければ undefined
  shownIn: symbol | undefined;
};

const missed = new Map<string, MissedRestore>();
const listeners = new Set<() => void>();

function emit(): void {
  for (const listener of listeners) {
    listener();
  }
}

export function recordMissedRestore(projectId: string, error: Error): void {
  missed.set(projectId, { error, shownIn: undefined });
  emit();
}

// そのプロジェクトで新しく元に戻すを始めたら、前の誤りは出さない
export function forgetMissedRestore(projectId: string): void {
  if (missed.delete(projectId)) {
    emit();
  }
}

// Banner に出したことを残す。同じ訪れで何度呼んでもよい（StrictMode の ref の付け直しでも変わらない）
export function markMissedRestoreShown(projectId: string, visit: symbol): void {
  const entry = missed.get(projectId);
  if (entry !== undefined && entry.shownIn === undefined) {
    entry.shownIn = visit;
  }
}

export function subscribeMissedRestores(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

// その訪れに出す誤り。まだ出していないか、この訪れで出したものだけを返す
export function getMissedRestore(projectId: string, visit: symbol): Error | null {
  const entry = missed.get(projectId);
  if (entry === undefined || (entry.shownIn !== undefined && entry.shownIn !== visit)) {
    return null;
  }
  return entry.error;
}
