import type { AppSettingResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { AutoAdvanceQueueField } from "./auto-advance-queue-field";
import { DefaultAgentField } from "./default-agent-field";
import { ProjectsRootField } from "./projects-root-field";

type AgentSettingFieldsProps = {
  settings: readonly AppSettingResponse[];
  projectsRoot: string;
};

// 作成の AI の区画の、接続の下に置くアプリの設定の欄。既定の AI、作業フォルダ、キューを自動で進めるの順に並べる
// （作業フォルダとキューを自動で進めるの並びはデザインの Settings.dc.html。既定の AI はデザインに無いので、接続と既定のモデルの次に置く）
export function AgentSettingFields({ settings, projectsRoot }: AgentSettingFieldsProps) {
  return (
    <>
      <DefaultAgentField settings={settings} />
      <ProjectsRootField projectsRoot={projectsRoot} />
      <AutoAdvanceQueueField settings={settings} />
    </>
  );
}
