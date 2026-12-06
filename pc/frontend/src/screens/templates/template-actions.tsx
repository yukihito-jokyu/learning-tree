import { Button } from "@learning-tree/ui/components/button";

// 画面に欄は1組だけなので、決まった ID で結び付ける
const duplicateNoteId = "template-duplicate-note";

type TemplateActionsProps = {
  dirty: boolean;
  isDraft: boolean;
  canSave: boolean;
  pending: boolean;
  duplicating: boolean;
  // 「保存する」の押せない理由の文の ID
  statusId: string;
  onDuplicate: () => void;
  // 削除の確かめを開く
  onDelete: () => void;
  onDiscard: () => void;
  onSaveDraft: () => void;
};

// 編集の区画の下の操作。左に削除と複製、右に変更の取り消し・下書きの保存・保存。「保存する」はフォームの送信で押す
export function TemplateActions({
  dirty,
  isDraft,
  canSave,
  pending,
  duplicating,
  statusId,
  onDuplicate,
  onDelete,
  onDiscard,
  onSaveDraft,
}: TemplateActionsProps) {
  return (
    <div className="flex flex-wrap items-center gap-3 border-t border-border pt-4">
      {/* デザインのとおり、控えめのボタンを取り消しの色の文で出す。保存していない変更があっても消せる（変更も一緒に捨てる） */}
      <Button variant="outline" className="text-destructive" disabled={pending || duplicating} onClick={onDelete}>
        削除する
      </Button>
      <Button
        variant="outline"
        pending={duplicating}
        disabled={pending || dirty}
        aria-describedby={dirty ? duplicateNoteId : undefined}
        onClick={onDuplicate}
      >
        複製する
      </Button>
      {dirty ? (
        <span id={duplicateNoteId} className="text-caption text-muted-foreground">
          保存してから複製できます
        </span>
      ) : null}
      <span className="flex-1" />
      {dirty ? (
        <Button variant="outline" disabled={pending} onClick={onDiscard}>
          変更を取り消す
        </Button>
      ) : null}
      {isDraft ? (
        <Button variant="outline" disabled={pending || duplicating} onClick={onSaveDraft}>
          下書きを保存する
        </Button>
      ) : null}
      <Button type="submit" pending={pending} disabled={duplicating || !canSave} aria-describedby={statusId}>
        保存する
      </Button>
    </div>
  );
}
