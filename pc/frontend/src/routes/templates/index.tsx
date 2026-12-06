import { createFileRoute } from "@tanstack/react-router";
import { TemplatesScreen } from "../../screens/templates/templates-screen";
import { parseTemplatesSearch } from "../../screens/templates/templates-search";

export const Route = createFileRoute("/templates/")({
  component: TemplatesScreen,
  validateSearch: parseTemplatesSearch,
});
