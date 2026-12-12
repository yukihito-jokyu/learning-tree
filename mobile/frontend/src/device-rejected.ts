import { useSyncExternalStore } from "react";

// 取り次ぎ役にこのスマホの鍵を断られた（UNAUTHORIZED）か。断られると中核は鍵を消し、設定の「PC」の区画はつなぐフォームに
// 替わるので、そのときに理由の帯を出すために覚える。つなぎ直したら消す。持つのはアプリを開いているあいだだけで、閉じると消える
// （人が決めた（2026-12-12、#318 の質問で答えた））
let rejected = false;
const listeners = new Set<() => void>();

function setRejected(value: boolean): void {
  if (rejected === value) {
    return;
  }
  rejected = value;
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getRejected(): boolean {
  return rejected;
}

// 鍵を断られたことを覚える
export function markDeviceRejected(): void {
  setRejected(true);
}

// つなぎ直したので忘れる（テストの後片付けにも使う）
export function clearDeviceRejected(): void {
  setRejected(false);
}

export function useDeviceRejected(): boolean {
  return useSyncExternalStore(subscribe, getRejected);
}
