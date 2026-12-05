import { createFileRoute } from "@tanstack/react-router";
import { QueueScreen } from "../../screens/queue/queue-screen";

export const Route = createFileRoute("/queue/")({ component: QueueScreen });
