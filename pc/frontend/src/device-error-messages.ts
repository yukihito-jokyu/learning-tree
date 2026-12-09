// つないだスマホの名前を変える・外すときのエラーの文（設計書の「スマホを外す・名前を変える（PCから）」）。error-messages.ts の表に入れる。
// ID の誤りは画面が一覧の ID を送るので起きないが、起きたら無いスマホと同じ文にする
export const deviceMessages: Record<string, { title: string; description: string }> = {
  DEVICE_INVALID_NAME: {
    title: "名前が正しくありません。",
    description: "前後の空白を除いて、1文字以上40文字以下で入れてください。",
  },
  DEVICE_NOT_FOUND: { title: "スマホが見つかりませんでした。", description: "一覧を開き直してください。" },
  DEVICE_INVALID_DEVICE_ID: { title: "スマホが見つかりませんでした。", description: "一覧を開き直してください。" },
};
