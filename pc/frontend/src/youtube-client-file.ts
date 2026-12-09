import { Dialogs } from "@wailsio/runtime";
import { isDialogCancelled } from "./projects-root";

// pickYouTubeClientFile は OS のファイルを選ぶ窓を開き、選んだ OAuth クライアントの JSON の絶対パスを返す。窓を閉じただけなら null を返す
export async function pickYouTubeClientFile(): Promise<string | null> {
  try {
    const picked = await Dialogs.OpenFile({
      Title: "OAuth クライアントの JSON を選ぶ",
      ButtonText: "選ぶ",
      CanChooseDirectories: false,
      CanChooseFiles: true,
      Filters: [{ DisplayName: "JSON", Pattern: "*.json" }],
    });
    // macOS は窓を閉じると空の文字を返す
    return picked === "" ? null : picked;
  } catch (error) {
    // Windows は窓を閉じると取り消しのエラーで返す。macOS の空の文字と同じく扱う
    if (isDialogCancelled(error)) {
      return null;
    }
    throw error;
  }
}
