import { createFileRoute } from "@tanstack/react-router";
import { ProjectScreen } from "../../../screens/project/project-screen";

export const Route = createFileRoute("/projects/$projectId/")({ component: ProjectScreen });
