import { createFileRoute } from "@tanstack/react-router";
import { ProjectCreateScreen } from "../../../screens/project-create/project-create-screen";

export const Route = createFileRoute("/projects/new/")({ component: ProjectCreateScreen });
