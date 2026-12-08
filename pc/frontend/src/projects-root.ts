import { Dialogs } from "@wailsio/runtime";

// 作業フォルダの設定の名前（app_settings の key）
export const projectsRootKey = "projects_root";

// Wails v3 の Windows の取り消し（ErrorCancelled）の文。中核はエラーを
// "Invalid dialog call: Dialog.OpenFile failed, error getting selection: cancelled by user" の文だけで返し、型や符号は付けない
const dialogCancelledSuffix = "cancelled by user";

export function isDialogCancelled(error: unknown): boolean {
  return error instanceof Error && error.message.endsWith(dialogCancelledSuffix);
}

// pickProjectsRoot は OS のフォルダを選ぶ窓を開き、選んだフォルダの絶対パスを返す。窓を閉じただけなら null を返す
export async function pickProjectsRoot(): Promise<string | null> {
  try {
    const picked = await Dialogs.OpenFile({
      Title: "作業フォルダを選ぶ",
      ButtonText: "選ぶ",
      CanChooseDirectories: true,
      CanChooseFiles: false,
      CanCreateDirectories: true,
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
