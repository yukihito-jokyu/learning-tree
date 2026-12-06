import { useState } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { TemplateEditor } from "./template-editor";
import { TemplateKindEmpty } from "./template-kind-empty";
import { TemplateLeaveDialog } from "./template-leave-dialog";
import { TemplateList } from "./template-list";
import { pickTemplate } from "./templates-search";
import { useTemplateEditSave } from "./use-template-edit-save";
import type { TemplateEdits } from "./use-template-edits";

type TemplateWorkspaceProps = {
  templates: readonly TemplateResponse[];
  // 保存していない変更。作るモーダルも見るので TemplatesScreen で持つ
  edits: TemplateEdits;
  // 種類のテンプレートが無いときの「テンプレートを作る」で呼ぶ。作るモーダルを開く
  onCreate: () => void;
};

// テンプレートの画面の3つの区画（一覧・編集・差し込める項目）。選んでいるテンプレートと種類は住所に持つ
export function TemplateWorkspace({ templates, edits, onCreate }: TemplateWorkspaceProps) {
  const search = useSearch({ from: "/templates/" });
  const navigate = useNavigate({ from: "/templates/" });
  // 誤りの表示（Banner）は欄を作り直しても残るよう、保存は欄の外で持つ
  const editor = useTemplateEditSave();
  const { kind, list, selected } = pickTemplate(templates, search);
  // 選んでいるテンプレートが変わったら（一覧で選び直す・種類を変える・作る・複製する）、前のテンプレートの保存の誤りを消す
  const [shownId, setShownId] = useState(selected?.id);
  if (shownId !== selected?.id) {
    setShownId(selected?.id);
    editor.clearError();
  }

  const select = (templateId: string) => {
    void navigate({ search: { templateId } });
  };

  return (
    <div className="flex flex-wrap items-start gap-6">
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
        />
      )}
      <TemplateLeaveDialog editedNames={edits.editedNames} />
    </div>
  );
}
