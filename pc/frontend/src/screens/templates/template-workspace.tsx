import { useNavigate, useSearch } from "@tanstack/react-router";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { TemplateEditor } from "./template-editor";
import { isTemplateKind, templateKinds } from "./template-fields";
import type { TemplateKind } from "./template-fields";
import { TemplateKindEmpty } from "./template-kind-empty";
import { TemplateLeaveDialog } from "./template-leave-dialog";
import { TemplateList } from "./template-list";
import { useTemplateDelete } from "./use-template-delete";
import { useTemplateEditSave } from "./use-template-edit-save";
import { useTemplateEdits } from "./use-template-edits";

type TemplateWorkspaceProps = {
  templates: readonly TemplateResponse[];
};

// 住所の検索の部分から、出す種類と選ぶテンプレートを決める。テンプレートを選んでいればその種類、無ければ種類の最初の1つ
function pick(
  templates: readonly TemplateResponse[],
  templateId: string | undefined,
  kindChoice: TemplateKind | undefined,
) {
  const picked = templates.find((t) => t.id === templateId);
  const kind: TemplateKind = picked !== undefined && isTemplateKind(picked.kind) ? picked.kind : (kindChoice ?? "root");
  const list = templates.filter((t) => t.kind === kind);
  return { kind, list, selected: picked?.kind === kind ? picked : list[0] };
}

// テンプレートの画面の3つの区画（一覧・編集・差し込める項目）。選んでいるテンプレートと種類は住所に持つ。
// 削除できたら、保存していない変更を捨て、同じ種類の一覧の最初の1つを選ぶ（無ければ空の区画）
export function TemplateWorkspace({ templates }: TemplateWorkspaceProps) {
  const search = useSearch({ from: "/templates/" });
  const navigate = useNavigate({ from: "/templates/" });
  const edits = useTemplateEdits(templates);
  // 誤りの表示（Banner）は欄を作り直しても残るよう、保存は欄の外で持つ
  const editor = useTemplateEditSave();
  const { kind, list, selected } = pick(templates, search.templateId, search.kind);
  const { rootRef, openDelete, deleteDialog } = useTemplateDelete(templates, (deleted) => {
    edits.discard(deleted.id);
    editor.clearError();
    void navigate({ search: { kind } });
  });

  const select = (templateId: string) => {
    editor.clearError();
    void navigate({ search: { templateId } });
  };

  return (
    <div ref={rootRef} className="flex flex-wrap items-start gap-6">
      <TemplateList
        kind={kind}
        templates={list}
        selectedId={selected?.id}
        editedNames={edits.editedNames}
        onKindChange={(next) => {
          editor.clearError();
          void navigate({ search: { kind: next } });
        }}
        onSelect={select}
      />
      {selected === undefined ? (
        <TemplateKindEmpty kindLabel={templateKinds.find((k) => k.value === kind)?.label ?? ""} />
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
      {deleteDialog}
      <TemplateLeaveDialog editedNames={edits.editedNames} />
    </div>
  );
}
