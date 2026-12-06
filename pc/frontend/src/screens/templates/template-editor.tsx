import { Banner } from "@learning-tree/ui/components/banner";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { PlaceholderPanel } from "./placeholder-panel";
import { TemplateActions } from "./template-actions";
import { TemplateContentFields } from "./template-content-fields";
import type { TemplateKind } from "./template-fields";
import { editorStatus } from "./editor-status";
import { TemplateStatus } from "./template-status";
import type { TemplateEditSave } from "./use-template-edit-save";
import { useTemplateForm } from "./use-template-form";
import type { TemplateContent } from "./use-template-form";

const statusId = "template-status";

type TemplateEditorProps = {
  template: TemplateResponse;
  kind: TemplateKind;
  // 今の欄の値（保存していない変更があればそれ）
  content: TemplateContent;
  dirty: boolean;
  editor: TemplateEditSave;
  onChange: (content: TemplateContent) => void;
  // 保存していない変更を捨てて、保存してある中身に戻す
  onDiscard: () => void;
  onDuplicated: (templateId: string) => void;
  // 削除の確かめを開く
  onDelete: () => void;
};

// 中と右の区画。選んだテンプレートの欄と下の操作と、差し込める項目。「保存する」は検査して保存済みにする。必ず入れる項目が
// そろわない・差し込めない名前がある・名前が空・直すことが無いときは押せない。「下書きを保存する」は下書きのときだけ出し、
// 検査なしで保存する（設計書の op=save_draft は draft だけ）。「複製する」は保存してある中身を写した下書きを作って写しを選ぶ。
// 欄の変更は写しに入らないので、保存していない変更がある間は押せなくし、保存してから複製できることを近くに出す
export function TemplateEditor({
  template,
  kind,
  content,
  dirty,
  editor,
  onChange,
  onDiscard,
  onDuplicated,
  onDelete,
}: TemplateEditorProps) {
  const { save, duplicate, errors, clearError, pending, duplicating } = editor;
  const form = useTemplateForm({ kind, content, onChange, errors, clearError, autoFocus: false });
  const status = editorStatus(template, content, dirty, form.placeholderCheck);
  const isDraft = template.state === "draft";
  const canSave = (dirty || isDraft) && status.tone !== "error";

  const run = async (asDraft: boolean) => {
    if (!form.check()) {
      return;
    }
    const outcome = await save({ templateId: template.id, ...content, expectedRevision: template.revision }, asDraft);
    // 保存したら保存した中身（一覧に写した答えの版と中身）に、版が合わなければ読み直した新しい内容に、欄を作り直す
    if (outcome !== "failed") {
      onDiscard();
    }
  };

  const runDuplicate = async () => {
    const id = await duplicate(template.id);
    if (id !== null) {
      onDuplicated(id);
    }
  };

  return (
    <>
      <section
        aria-label="テンプレートを編集"
        className="flex min-w-0 grow-999 basis-115 flex-col gap-5 rounded-lg border border-border bg-card p-6"
      >
        {/* REVISION_CONFLICT は読み直して欄を作り直した後も出し続ける（誤りは画面の側で持つ） */}
        {errors.banner === null ? null : (
          <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
        )}
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            if (canSave) {
              void run(false);
            }
          }}
          className="flex flex-col gap-5"
        >
          <TemplateContentFields form={form} />
          <TemplateActions
            dirty={dirty}
            isDraft={isDraft}
            canSave={canSave}
            pending={pending}
            duplicating={duplicating}
            statusId={statusId}
            onDuplicate={() => {
              void runDuplicate();
            }}
            onDelete={onDelete}
            onDiscard={() => {
              clearError();
              onDiscard();
            }}
            onSaveDraft={() => {
              void run(true);
            }}
          />
          <TemplateStatus id={statusId} {...status} />
        </form>
      </section>
      <PlaceholderPanel
        kind={kind}
        lengthLabel={content.lengthLabel}
        used={form.placeholderCheck.used}
        onInsert={form.insert}
      />
    </>
  );
}
