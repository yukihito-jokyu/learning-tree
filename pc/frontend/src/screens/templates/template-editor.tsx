import { Banner } from "@learning-tree/ui/components/banner";
import { PlaceholderPanel } from "./placeholder-panel";
import { TemplateActions } from "./template-actions";
import { TemplateContentFields } from "./template-content-fields";
import { TemplateStatus } from "./template-status";
import { useTemplateForm } from "./use-template-form";
import type { TemplateFormOptions } from "./use-template-form";

const statusId = "template-status";

// 中と右の区画。選んだテンプレートの欄と下の操作と、差し込める項目（判断は useTemplateForm）。「下書きを保存する」は
// 下書きのときだけ出す。欄の変更は写しに入らないので、保存していない変更がある間は「複製する」を押せなくし、
// 保存してから複製できることを近くに出す。「削除する」は確かめを開く（確かめは欄の外の useTemplateDelete が持つ）
export function TemplateEditor({ onDelete, ...props }: TemplateFormOptions & { onDelete: () => void }) {
  const form = useTemplateForm(props);

  return (
    <>
      <section
        aria-label="テンプレートを編集"
        className="flex min-w-0 grow-999 basis-115 flex-col gap-5 rounded-lg border border-border bg-card p-6"
      >
        {/* REVISION_CONFLICT は読み直して欄を作り直した後も出し続ける（誤りは画面の側で持つ） */}
        {form.banner === null ? null : (
          <Banner kind="destructive" title={form.banner.title} description={form.banner.description} />
        )}
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            form.submit();
          }}
          className="flex flex-col gap-5"
        >
          <TemplateContentFields form={form} />
          <TemplateActions
            dirty={props.dirty}
            isDraft={form.isDraft}
            canSave={form.canSave}
            pending={form.pending}
            duplicating={form.duplicating}
            statusId={statusId}
            onDuplicate={form.duplicate}
            onDelete={onDelete}
            onDiscard={form.discard}
            onSaveDraft={form.saveDraft}
          />
          <TemplateStatus id={statusId} {...form.status} />
        </form>
      </section>
      <PlaceholderPanel
        kind={props.kind}
        lengthLabel={props.content.lengthLabel}
        used={form.placeholderCheck.used}
        onInsert={form.insert}
      />
    </>
  );
}
