import { useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { templateListQueryOptions } from "../../queries/template";
import { TemplateEditForm } from "./template-edit-form";
import { TemplateNotFound } from "./template-not-found";
import { useTemplateEditSave } from "./use-template-edit-save";

// テンプレートを直す画面。一覧の読み取り（op=templates）からこの ID の行を探し、その中身で欄を作って、その版を送る。
// 保存の答えで一覧を読み直す。REVISION_CONFLICT のときは読み直した新しい内容で欄を作り直す
export function TemplateEditScreen() {
  const { templateId } = useParams({ from: "/templates/$templateId/edit/" });
  const { data, error, isPending, refetch } = useQuery(templateListQueryOptions());
  // 欄を作り直しても誤りの表示（Banner）が残るよう、保存は欄の外で持つ
  const editor = useTemplateEditSave();

  const template = data?.find((item) => item.id === templateId);

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-6">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-40 w-full" />
        </div>
      );
    }
    if (error !== null) {
      const text = errorMessage(error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      );
    }
    if (template === undefined) {
      return <TemplateNotFound />;
    }
    // 版か状態が変わったら（別の画面で直されて読み直したら）、新しい内容で欄を作り直す
    return (
      <TemplateEditForm
        key={`${template.id}:${template.revision}:${template.state}`}
        template={template}
        editor={editor}
      />
    );
  };

  return (
    <div className="flex max-w-3xl flex-col gap-6 p-8">
      <div className="flex items-baseline gap-3">
        <h1 className="text-title">テンプレートを直す</h1>
        {template?.state === "draft" ? <span className="text-caption text-muted-foreground">下書き</span> : null}
      </div>
      {body()}
    </div>
  );
}
