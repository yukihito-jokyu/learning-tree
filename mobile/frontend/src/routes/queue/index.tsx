import { createFileRoute } from "@tanstack/react-router";
import { QueueScreen } from "../../screens/queue/queue-screen";
import { queueSearch } from "../../screens/queue/queue-search";

export const Route = createFileRoute("/queue/")({ validateSearch: queueSearch, component: QueueScreen });
