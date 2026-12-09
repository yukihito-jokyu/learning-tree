// YouTube のアカウントをつなぐときのエラーの文（設計書の「YouTubeのアカウントをつなぐ」）。error-messages.ts の表に入れる
export const youTubeMessages: Record<string, { title: string; description: string }> = {
  CLIENT_MISSING: {
    title: "この OAuth クライアントは使えません。",
    description: "Google Cloud でデスクトップアプリの種類の OAuth クライアントを作り、その JSON を選んでください。",
  },
  YOUTUBE_CANCELED: {
    title: "許可を待つ時間が過ぎました。",
    description: "もう一度「つなぐ」を押し、ブラウザーで許可してください。",
  },
  YOUTUBE_DENIED: {
    title: "YouTube の操作を許可されませんでした。",
    description: "もう一度「つなぐ」を押し、ブラウザーで許可してください。",
  },
  YOUTUBE_SCOPE_MISSING: {
    title: "YouTube の操作の許可が足りません。",
    description: "もう一度「つなぐ」を押し、ブラウザーで2つの許可をどちらも選んでください。",
  },
  YOUTUBE_NO_CHANNEL: {
    title: "このアカウントには YouTube のチャンネルがありません。",
    description: "YouTube でチャンネルを作ってから、もう一度つないでください。",
  },
  YOUTUBE_ACCOUNT_INVALID_REFRESH_TOKEN: {
    title: "YouTube から受け取った許可を使えませんでした。",
    description: "もう一度「つなぐ」を押し、ブラウザーで許可してください。",
  },
  YOUTUBE_ACCOUNT_INVALID_CHANNEL_ID: {
    title: "YouTube から受け取ったチャンネルを使えませんでした。",
    description: "もう一度「つなぐ」を押し、ブラウザーで許可してください。",
  },
  YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE: {
    title: "YouTube から受け取ったチャンネルを使えませんでした。",
    description:
      "チャンネルの名前が空でないか、100文字を超えていないかを YouTube で確かめて、もう一度つないでください。",
  },
  YOUTUBE_ACCOUNT_NOT_FOUND: {
    title: "YouTube のアカウントがつながっていません。",
    description: "「つなぐ」を押してつないでください。",
  },
  YOUTUBE_FAILED: {
    title: "YouTube につなげませんでした。",
    description: "インターネットにつながっているかを確かめて、もう一度お試しください。",
  },
};
