// 設定のつないだスマホの一覧のフックのテストで使う、手書きの差し替え。bindings の DeviceService と showToast の代わりに置き、
// 中核へ送った順と出した知らせを残す。テストのファイルが vi.mock でこれを読み込む

// 中核へ送った順の記録（一覧の読み直しは残さない）
export const deviceCalls: unknown[] = [];
// 出した知らせの文
export const deviceToasts: string[] = [];

// 外す答えと名前を変える答え。Error なら失敗として返す
let unpairAnswer: unknown = null;
let renameAnswer: unknown = null;

function settle(value: unknown): Promise<unknown> {
  return value instanceof Error ? Promise.reject(value) : Promise.resolve(value);
}

export const fakeDeviceService = {
  List: () => Promise.resolve({ items: [] }),
  Unpair: (request: unknown) => {
    deviceCalls.push({ op: "Unpair", request });
    return settle(unpairAnswer);
  },
  Rename: (request: unknown) => {
    deviceCalls.push({ op: "Rename", request });
    return settle(renameAnswer);
  },
};

export function fakeDeviceToast({ message }: { message: string }) {
  deviceToasts.push(message);
}

export function answerUnpair(value: unknown) {
  unpairAnswer = value;
}

export function answerRename(value: unknown) {
  renameAnswer = value;
}

export function resetDeviceFakes() {
  deviceCalls.length = 0;
  deviceToasts.length = 0;
  unpairAnswer = null;
  renameAnswer = null;
}
