import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import type { EditorStatus, TemplateStatusTone } from "./editor-status";

const toneClass: Record<TemplateStatusTone, string> = {
  error: "flex items-center gap-1 text-caption text-destructive",
  warning: "text-caption font-bold text-warning",
  ok: "text-caption text-muted-foreground",
};

type TemplateStatusProps = EditorStatus & { id: string };

// 状態の文。誤りは色だけでなく印でも示す
export function TemplateStatus({ id, tone, text }: TemplateStatusProps) {
  return (
    <p id={id} className={toneClass[tone]}>
      {tone === "error" ? <CircleAlertIcon className="size-4 shrink-0" /> : null}
      {text}
    </p>
  );
}
