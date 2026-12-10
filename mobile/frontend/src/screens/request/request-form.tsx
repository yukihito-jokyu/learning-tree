import type { UseQueryResult } from "@tanstack/react-query";
import type {
  ProjectResponse,
  TemplateListResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { RequestBanner } from "./request-banner";
import { AgentSelect, KindChoice, ProjectSelect } from "./request-choices";
import type { RequestKind } from "./request-fields";
import { RequestSend } from "./request-send";
import { RequestSent } from "./request-sent";
import { DeriveFields, RootFields } from "./request-text-fields";
import { TemplateChoices } from "./template-choices";
import { useRequestForm } from "./use-request-form";

type RequestFormProps = {
  kind: RequestKind;
  projects: readonly ProjectResponse[];
  project: ProjectResponse;
  // 派生の切り出し元（切り出せる動画だけ）。選んでいなければ undefined
  parent: VideoResponse | undefined;
  // 住所で渡された派生の動画を読んでいる
  parentLoading: boolean;
  templates: UseQueryResult<TemplateListResponse | null>;
  onKindChange: (kind: RequestKind) => void;
  onProjectChange: (projectId: string) => void;
};

// 頼む画面のフォーム。元の動画（題・解説する内容）と派生（動画・用語・時刻）を切り替え、テンプレートと作成の AI を選んで
// 「PCに送る」。送った後は「PCに送りました」を示す（ui.md の「スマホアプリ 頼む」、デザインの PhoneRequest2.dc.html）。
// 作成キューを読めたら、送るボタンの上に「PCにつながっています」の枠を置く
export function RequestForm({
  kind,
  projects,
  project,
  parent,
  parentLoading,
  templates,
  onKindChange,
  onProjectChange,
}: RequestFormProps) {
  const choices = templates.data?.items ?? [];
  const form = useRequestForm({ kind, project, parent, templates: choices });

  if (form.sent !== undefined) {
    return (
      <RequestSent
        title={form.sent.title}
        duplicate={form.sent.duplicate}
        requestId={form.sent.requestId}
        onAgain={form.again}
      />
    );
  }

  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.submit();
      }}
    >
      <RequestBanner banner={form.errors.banner} focusRef={form.refOf("banner")} />
      <KindChoice value={kind} onValueChange={onKindChange} />
      <ProjectSelect projects={projects} value={project.id} onValueChange={onProjectChange} />
      {kind === "root" ? (
        <RootFields form={form} />
      ) : (
        <DeriveFields form={form} project={project} parent={parent} parentLoading={parentLoading} />
      )}
      <TemplateChoices
        templates={templates}
        value={form.templateId}
        onValueChange={form.changeTemplateId}
        error={form.errors.template}
        focusRef={form.refOf("template")}
      />
      <AgentSelect
        value={form.agent}
        onValueChange={form.changeAgent}
        error={form.errors.agent}
        focusRef={form.refOf("agent")}
      />
      <RequestSend pending={form.pending} disabled={choices.length === 0} />
    </form>
  );
}
