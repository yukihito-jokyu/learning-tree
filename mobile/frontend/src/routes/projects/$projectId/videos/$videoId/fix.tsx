import { createFileRoute } from "@tanstack/react-router";
import { VideoFixScreen } from "../../../../../screens/video/video-fix-screen";

export const Route = createFileRoute("/projects/$projectId/videos/$videoId/fix")({ component: VideoFixScreen });
