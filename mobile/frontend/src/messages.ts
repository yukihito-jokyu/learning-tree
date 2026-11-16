// 取り次ぎ役と Go の失敗の理由（code）を、画面に出す文にする（IF031・IF033・IF034）。
const MESSAGES: Record<string, string> = {
  CODE_INVALID: "コードが違うか期限が切れています。PC で作り直してください。",
  DEVICE_LIMIT: "つなげるスマホは 5 台までです。PC で使わないスマホを外してください。",
  INVALID_INPUT: "6 けたの数字を入れてください。",
  RATE_LIMITED: "試しが多すぎます。しばらく待ってから試してください。",
  UNAUTHORIZED: "このスマホは外されています。もう一度つないでください。",
  PC_OFFLINE: "PC が動いていないか、つながっていません。",
  RESULT_UNKNOWN: "PC の答えが届きませんでした。結果を確かめてから送り直してください。",
  NETWORK: "取り次ぎ役につながりません。電波を確かめてください。",
  STORAGE: "この端末に鍵を保存できませんでした。",
};

export const say = (code: string) => MESSAGES[code] ?? `うまくいきませんでした（${code}）`;
