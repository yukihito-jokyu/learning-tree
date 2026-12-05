import { createFileRoute } from "@tanstack/react-router";
import { StartupErrorScreen } from "../screens/startup-error/startup-error-screen";

type StartupErrorSearch = { reason: string };

export const Route = createFileRoute("/startup-error")({
  validateSearch: (search: Record<string, unknown>): StartupErrorSearch => ({
    reason: typeof search.reason === "string" ? search.reason : "",
  }),
  component: StartupErrorScreen,
});
