import { createFileRoute } from "@tanstack/react-router";
import { TemplateCreateScreen } from "../../../screens/template-create/template-create-screen";

export const Route = createFileRoute("/templates/new/")({ component: TemplateCreateScreen });
