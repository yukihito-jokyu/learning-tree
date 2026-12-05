import { createFileRoute } from "@tanstack/react-router";
import { PublishScreen } from "../../screens/publish/publish-screen";

export const Route = createFileRoute("/publish/")({ component: PublishScreen });
