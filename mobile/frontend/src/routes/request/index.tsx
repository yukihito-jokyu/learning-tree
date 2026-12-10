import { createFileRoute } from "@tanstack/react-router";
import { RequestScreen } from "../../screens/request/request-screen";
import { requestSearch } from "../../screens/request/request-search";

export const Route = createFileRoute("/request/")({ validateSearch: requestSearch, component: RequestScreen });
