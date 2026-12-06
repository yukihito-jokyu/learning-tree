import { createFileRoute } from "@tanstack/react-router";
import { TemplateEditScreen } from "../../../../screens/template-create/template-edit-screen";

export const Route = createFileRoute("/templates/$templateId/edit/")({ component: TemplateEditScreen });
