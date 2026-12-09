import { createFileRoute } from "@tanstack/react-router";
import { requestVideosSearch } from "../../screens/request/request-search";
import { RequestVideosScreen } from "../../screens/request/request-videos-screen";

export const Route = createFileRoute("/request/videos")({
  validateSearch: requestVideosSearch,
  component: RequestVideosScreen,
});
