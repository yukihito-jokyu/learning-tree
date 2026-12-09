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
};
