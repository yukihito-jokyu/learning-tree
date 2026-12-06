import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { PlaceholderCheck } from "./template-fields";
import type { TemplateContent } from "./use-template-form";

export type TemplateStatusTone = "error" | "warning" | "ok";

export type EditorStatus = { tone: TemplateStatusTone; text: string };

// 下の操作の下に出す、保存できるか・保存したかの文。誤りを先に、次に下書きか保存していないこと、最後に保存した日時
export function editorStatus(
  template: TemplateResponse,
  content: TemplateContent,
  dirty: boolean,
  check: PlaceholderCheck,
): EditorStatus {
  if (check.missing.length > 0) {
    return {
      tone: "error",
      text: `「${check.missing.join("」「")}」が入っていません。右の「差し込める項目」から足してください。`,
    };
  }
  if (check.unknown.length > 0) {
    const names = check.unknown.map((name) => `{${name}}`).join("、");
    return { tone: "error", text: `${names} は差し込めない項目です。名前を確かめるか、右から差し込み直してください。` };
  }
  if (content.name.trim() === "") {
    return { tone: "error", text: "名前を入れてください。" };
  }
  if (template.state === "draft") {
    return { tone: "warning", text: "下書きです。保存すると、作るときの選択肢に出ます。" };
  }
  if (dirty) {
    return { tone: "warning", text: "保存していない変更があります。" };
  }
  return { tone: "ok", text: `${formatDate(template.updatedAt)} ${formatTime(template.updatedAt)}に保存しました` };
}
