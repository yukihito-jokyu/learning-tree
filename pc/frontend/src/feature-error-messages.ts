import { deviceMessages } from "./device-error-messages";
import { pairingCodeMessages } from "./pairing-code-error-messages";
import { publicationMessages } from "./publication-error-messages";
import { youTubeMessages } from "./youtube-error-messages";

// 機能ごとのファイルに分けたエラーの文を1つにまとめ、error-messages.ts の表に入れる（表のファイルを行数の上限の中に収めるため）
export const featureMessages: Record<string, { title: string; description: string }> = {
  ...publicationMessages,
  ...youTubeMessages,
  ...pairingCodeMessages,
  ...deviceMessages,
};
