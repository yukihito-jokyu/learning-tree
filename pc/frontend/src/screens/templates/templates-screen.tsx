import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { templateListQueryOptions } from "../../queries/template";
import { TemplateCreateDialog } from "./template-create-dialog";
import { TemplatesHeader } from "./templates-header";
import { RefetchErrorBanner, TemplatesLoadError, TemplatesLoading } from "./templates-load-error";
import { pickTemplate } from "./templates-search";
import { TemplateWorkspace } from "./template-workspace";
import { useTemplateEdits } from "./use-template-edits";

// テンプレートの画面。左に種類の切り替えと一覧、中に選んだテンプレートの編集、右に差し込める項目を出す。
// 「テンプレートを作る」は、今出している種類を選んだ作るモーダルを開く（デザインの TemplateCreate.dc.html）。
// 保存していない変更は、作るモーダルが名前を入れる下書きを選ぶときにも見るので、ここで持つ
export function TemplatesScreen() {
  const { data, error, isPending, refetch } = useQuery(templateListQueryOptions());
  const search = useSearch({ from: "/templates/" });
  const navigate = useNavigate({ from: "/templates/" });
  const templates = data ?? [];
  const edits = useTemplateEdits(templates);
  const [creating, setCreating] = useState(false);
  const openCreate = () => {
    setCreating(true);
  };
  const closeCreate = () => {
    setCreating(false);
  };

  const body = () => {
    if (isPending) {
      return <TemplatesLoading />;
    }
    // 読み直しに失敗しても、読めた一覧があれば区画を残す（保存していない変更を消さない）
    if (data === undefined) {
      return <TemplatesLoadError error={error} onRetry={() => void refetch()} />;
    }
    return (
      <>
        {error !== null && <RefetchErrorBanner error={error} onRetry={() => void refetch()} />}
        <TemplateWorkspace templates={data} edits={edits} onCreate={openCreate} />
      </>
    );
  };

  return (
    <div className="flex max-w-300 flex-col gap-6 p-8">
      <TemplatesHeader onCreate={openCreate} />
      {body()}
      {creating && (
        <TemplateCreateDialog
          initialKind={pickTemplate(templates, search).kind}
          templates={templates}
          editedNames={edits.editedNames}
          onCreated={(templateId, kind) => {
            closeCreate();
            // 種類も住所に持ち、選んだテンプレートが無くなっても、その種類の一覧から選び直す
            void navigate({ search: { templateId, kind } });
          }}
          onClose={closeCreate}
        />
      )}
    </div>
  );
}
