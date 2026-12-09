// プロジェクトの公開とその削除のエラーの文（公開の設計の「公開する・反映する」と本体の「プロジェクトを削除する」）。
// error-messages.ts の表に入れる
export const publicationMessages: Record<string, { title: string; description: string }> = {
  PUBLICATION_INVALID_SCOPE: {
    title: "載せる範囲が正しくありません。",
    description: "「すべての動画」か「選んだ元の動画と、その派生だけ」を選び直してください。",
  },
  PUBLICATION_INVALID_VIEWER: {
    title: "見られる人が正しくありません。",
    description: "「リンクを知っている人」か「合言葉を知っている人」を選び直してください。",
  },
  PUBLICATION_INVALID_ROOT_VIDEO_IDS: {
    title: "載せる元の動画を選べませんでした。",
    description: "このプロジェクトの元の動画を1つ以上選び直してください。",
  },
  PUBLICATION_NOT_FOUND: {
    title: "公開の設定が見つかりませんでした。",
    description: "一覧を読み直してから、もう一度お試しください。",
  },
  YOUTUBE_NOT_CONNECTED: {
    title: "YouTube のアカウントがつながっていません。",
    description: "設定の YouTube でつないでから、もう一度公開してください。",
  },
  RELAY_FAILED: {
    title: "公開ページの情報を消せませんでした。",
    description: "取り次ぎ役につながるかを設定で確かめてから、もう一度お試しください。",
  },
};
