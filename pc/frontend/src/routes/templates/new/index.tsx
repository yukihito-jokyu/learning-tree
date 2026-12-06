import { createFileRoute } from "@tanstack/react-router";
import { TemplateCreateScreen } from "../../../screens/templates/template-create-screen";

export const Route = createFileRoute("/templates/new/")({ component: TemplateCreateScreen });
