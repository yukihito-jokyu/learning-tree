import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { useCreateRequestMutation } from "../../queries/request";
import { templateListQueryOptions } from "../../queries/template";
import { VideoCreateForm } from "./video-create-form";

type VideoCreateDialogProps = {
  project: ProjectResponse;
  // 「やめる」・「閉じる」・Esc と、頼んだ後に呼ぶ
  onClose: () => void;
};

// 動画を作るモーダル（デザインの BandMapD.dc.html の「新しい動画を作る」。ui.md の「動画を作る・ここから切り出す」）。
// テンプレートと設定を読み込んでから欄を出す。初めの選択を読み込んだ値で決めるため。
// 頼むと作成キューに入れたことを Toast で示し（ui.md）、Toast の「キューを見る」で作成キューの画面へ移れる
export function VideoCreateDialog({ project, onClose }: VideoCreateDialogProps) {
  const templates = useQuery(templateListQueryOptions());
  const settings = useQuery(appSettingListQueryOptions());
  const mutation = useCreateRequestMutation();
  const navigate = useNavigate();

  const content = () => {
    if (templates.isError || settings.isError) {
      return (
        <Banner
          kind="destructive"
          title="テンプレートか設定を読み込めませんでした。"
          description="閉じて、開き直してください。"
        />
      );
    }
    if (templates.isPending || settings.isPending) {
      return <p className="text-body text-muted-foreground">読み込んでいます</p>;
    }
    return (
      <VideoCreateForm
        project={project}
        templates={templates.data}
        settings={settings.data}
        error={mutation.error}
        pending={mutation.isPending}
        onSubmit={(values) => {
          mutation.mutate(
            { kind: "root", projectId: project.id, ...values },
            {
              onSuccess: () => {
                showToast({
                  message: `「${values.title.trim()}」を作成キューに入れました`,
                  action: {
                    label: "キューを見る",
                    onClick: () => {
                      void navigate({ to: "/queue" });
                    },
                  },
                });
                onClose();
              },
            },
          );
        }}
        onInvalid={mutation.reset}
        onCancel={onClose}
      />
    );
  };

  return (
    <FormDialog
      open
      title="新しい動画を作る"
      description="このプロジェクトに、元になる動画を1本加えます。派生は、できた動画の帯から切り出せます。"
      closeButton
      closeDisabled={mutation.isPending}
      onClose={onClose}
      className="max-w-150"
    >
      {content()}
    </FormDialog>
  );
}
