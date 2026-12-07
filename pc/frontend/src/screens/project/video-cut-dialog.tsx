import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { appSettingListQueryOptions } from "../../queries/app-setting";
import { templateListQueryOptions } from "../../queries/template";
import { useVideoCut } from "./use-video-cut";
import type { VideoCutClose } from "./use-video-cut";
import type { CutSource } from "./use-video-cut-form";
import { VideoCutForm } from "./video-cut-form";

type VideoCutDialogProps = VideoCutClose & {
  project: ProjectResponse;
  // 切り出し元の動画
  parent: CutSource & { id: string };
  // 時刻の欄の初めの値（開いたときに再生していた位置。ミリ秒）
  startMs: number;
};

// ここから切り出すモーダル（デザインの BandMapD.dc.html の「ここから切り出す」。ui.md の「動画を作る・ここから切り出す」）。
// テンプレートと設定と作成の AI とのつながりを読み込んでから欄を出す。初めの選択を読み込んだ値で決めるため。
// 頼んだ後の判断は use-video-cut.ts
export function VideoCutDialog({ project, parent, startMs, onClose, onParentChanged }: VideoCutDialogProps) {
  const templates = useQuery(templateListQueryOptions());
  const settings = useQuery(appSettingListQueryOptions());
  // モデルの選択肢に使う。読めなければ一覧が空のときと同じに扱う（指定しないと設定の既定だけを出す）
  const connections = useQuery(agentConnectionListQueryOptions());
  const { error, pending, submit, clearError } = useVideoCut(
    { projectId: project.id, videoId: parent.id, durationMs: parent.durationMs },
    { onClose, onParentChanged },
  );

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
    if (templates.isPending || settings.isPending || connections.isPending) {
      return <p className="text-body text-muted-foreground">読み込んでいます</p>;
    }
    return (
      <VideoCutForm
        project={project}
        parent={parent}
        startMs={startMs}
        templates={templates.data}
        settings={settings.data}
        connections={connections.data ?? []}
        error={error}
        pending={pending}
        onSubmit={submit}
        onInvalid={clearError}
        onCancel={onClose}
      />
    );
  };

  return (
    <FormDialog
      open
      title="ここから切り出す"
      description={`「${parent.title}」の気になった用語を、短い派生の動画にします。題は作成のAIが付けます。`}
      closeButton
      closeDisabled={pending}
      onClose={onClose}
      className="max-w-150"
    >
      {content()}
    </FormDialog>
  );
}
