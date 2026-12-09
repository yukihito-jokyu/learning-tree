// つなぎ込みのコードを作るときのエラーの文（設計書の「つなぎ込みのコードを作る」と、設定の画面の保存結果）。error-messages.ts の表に入れる
export const pairingCodeMessages: Record<string, { title: string; description: string }> = {
  RELAY_OFFLINE: {
    title: "取り次ぎ役とつながっていないので、コードを作れません。",
    description: "取り次ぎ役とつながってから、もう一度お試しください。",
  },
  DEVICE_LIMIT: {
    title: "つなげるスマホは5台までです。",
    description: "使っていないスマホを外してから、コードを作ってください。",
  },
  RESULT_UNKNOWN: {
    title: "取り次ぎ役からコードが届きませんでした。",
    description: "「コードを作り直す」を押してください。",
  },
  // 取り次ぎ役が issue_code の形を誤りとした（PC と取り次ぎ役の版の食い違い）。取り次ぎ役が返すことと、この文は
  // 人が決めた（2026-12-09、PR #251 の質問で答えた）
  INVALID_INPUT: {
    title: "このアプリの版では、取り次ぎ役がコードを作れません。",
    description: "配備の命令を実行し直して、取り次ぎ役をこのアプリの版に合わせてください。",
  },
};
