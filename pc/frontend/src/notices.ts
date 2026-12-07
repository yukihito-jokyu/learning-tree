// 中核から届いた知らせ（設計書の「中核から画面への知らせ」の notice）。読み直す表示が無い、学習者に読ませる文だけの知らせ。
// 届いた文を閉じるまで持つ。同じ文は1つにまとめる。React の外の値なので useSyncExternalStore で読む（useEffect を使わない）
let notices: readonly string[] = [];
const listeners = new Set<() => void>();

function emit(): void {
  for (const listener of listeners) {
    listener();
  }
}

export function addNotice(message: string): void {
  if (message === "" || notices.includes(message)) {
    return;
  }
  notices = [...notices, message];
  emit();
}

export function dismissNotice(message: string): void {
  notices = notices.filter((notice) => notice !== message);
  emit();
}

export function subscribeNotices(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function getNotices(): readonly string[] {
  return notices;
}
