import { createFileRoute } from "@tanstack/react-router";
import { ProjectEditScreen } from "../../../../screens/project-edit/project-edit-screen";

export const Route = createFileRoute("/projects/$projectId/edit/")({ component: ProjectEditScreen });
