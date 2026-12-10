import { createFileRoute } from "@tanstack/react-router";
import { VideoScreen } from "../../../../../screens/video/video-screen";

export const Route = createFileRoute("/projects/$projectId/videos/$videoId/")({ component: VideoScreen });
