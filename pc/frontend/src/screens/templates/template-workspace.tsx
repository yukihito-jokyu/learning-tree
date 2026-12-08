import { useNavigate, useSearch } from "@tanstack/react-router";
import { TemplateDeleteDialog } from "./template-delete-dialog";
import { TemplateEditor } from "./template-editor";
import { TemplateKindEmpty } from "./template-kind-empty";
import { TemplateLeaveDialog } from "./template-leave-dialog";
import { TemplateList } from "./template-list";
import { pickTemplate } from "./templates-search";
import { useTemplateDelete } from "./use-template-delete";
import { useTemplateEditSave } from "./use-template-edit-save";
import type { TemplateEdits } from "./use-template-edits";

type TemplateWorkspaceProps = {
  // テンプレートの一覧（pickTemplate が選ぶ元）
  templates: Parameters<typeof pickTemplate>[0];
  // 保存していない変更。作るモーダルも見るので TemplatesScreen で持つ
  edits: TemplateEdits;
  // 種類のテンプレートが無いときの「テンプレートを作る」で呼ぶ。作るモーダルを開く
  onCreate: () => void;
};

// テンプレートの画面の3つの区画（一覧・編集・差し込める項目）。選んでいるテンプレートと種類は住所に持つ。
// 削除できたら、保存していない変更を捨て、同じ種類の一覧の最初の1つを選ぶ（無ければ空の区画）
export function TemplateWorkspace({ templates, edits, onCreate }: TemplateWorkspaceProps) {
  const search = useSearch({ from: "/templates/" });
  const navigate = useNavigate({ from: "/templates/" });
  const { kind, list, selected } = pickTemplate(templates, search);
  // 誤りの表示（Banner）は欄を作り直しても残るよう、保存は欄の外で持つ。選び直したら前のテンプレートの誤りを消す
  const editor = useTemplateEditSave(selected?.id);
  const { rootRef, openDelete, deleting } = useTemplateDelete({
    templates,
    kind,
    onDeleted: (deleted) => {
      edits.discard(deleted.id);
      editor.clearError();
      void navigate({ search: { kind } });
    },
  });

  // 行を選ぶ・複製した写しを選ぶ。写しは元と同じ種類なので、どちらも今の種類を住所に持つ。
  // 選んだテンプレートが無くなっても（TEMPLATE_NOT_FOUND の後の読み直しなど）、見ていた種類の一覧から選び直すため
  const select = (templateId: string) => {
    void navigate({ search: { templateId, kind } });
  };

  return (
    <div ref={rootRef} className="flex flex-wrap items-start gap-6">
      <TemplateList
        kind={kind}
        templates={list}
        selectedId={selected?.id}
        editedNames={edits.editedNames}
        onKindChange={(next) => {
          void navigate({ search: { kind: next } });
        }}
        onSelect={select}
      />
      {selected === undefined ? (
        <TemplateKindEmpty kind={kind} onCreate={onCreate} />
      ) : (
        <TemplateEditor
          // 選び直したら、欄の誤りと書く位置を作り直す
          key={selected.id}
          template={selected}
          kind={kind}
          content={edits.contentOf(selected)}
          dirty={edits.editedNames.has(selected.id)}
          editor={editor}
          onChange={(content) => {
            edits.change(selected.id, content);
          }}
          onDiscard={() => {
            edits.discard(selected.id);
          }}
          onDuplicated={select}
          onDelete={() => {
            // 確かめの題とトーストは、一覧の行と同じく保存していない変更があれば直している名前で呼ぶ
            openDelete(selected, edits.editedNames.get(selected.id) ?? selected.name);
          }}
        />
      )}
      {deleting === null ? null : (
        // 欄（TemplateEditor）と同じ親に並ぶので、欄のキー（テンプレートの ID）と重ならないキーにする
        <TemplateDeleteDialog key={`delete-${deleting.template.id}`} deleting={deleting} />
      )}
      <TemplateLeaveDialog editedNames={edits.editedNames} />
    </div>
  );
}
