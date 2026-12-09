// 中核から届いた device_paired（PC の記録に新しくスマホを加えた知らせ。人が決めた（2026-12-09、PR #254 の質問で答えた））。
// 最後に届いたスマホに、届いた順の番号を付けて持つ。「スマホをつなぐ」の窓は、開いた後に届いたかを番号で見分ける。
// React の外の値なので useSyncExternalStore で読む（useEffect を使わない）
export type PairedDevice = { deviceId: string; name: string; seq: number };

let last: PairedDevice | undefined;
const listeners = new Set<() => void>();

export function addPairedDevice(deviceId: string, name: string): void {
  if (deviceId === "" || name === "") {
    return;
  }
  last = { deviceId, name, seq: (last?.seq ?? 0) + 1 };
  for (const listener of listeners) {
    listener();
  }
}

export function subscribePairedDevices(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function getPairedDevice(): PairedDevice | undefined {
  return last;
}

// 今までに届いた数。窓を開いたときに覚え、それより後に届いたものだけを、その窓でつながったスマホとする
export function pairedDeviceSeq(): number {
  return last?.seq ?? 0;
}
