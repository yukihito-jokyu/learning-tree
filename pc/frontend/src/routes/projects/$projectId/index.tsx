import { createFileRoute } from "@tanstack/react-router";
import { recordProjectOpened } from "../../../queries/project";
import { ProjectScreen } from "../../../screens/project/project-screen";

// プロジェクトの画面へ移るたびに、開いたことを記録する。待たずに画面を出す
export const Route = createFileRoute("/projects/$projectId/")({
  component: ProjectScreen,
  loader: ({ params }) => {
    void recordProjectOpened(params.projectId);
  },
});
