import { createFileRoute } from "@tanstack/react-router";
import { VoiceScreen } from "../../../screens/settings/voice-screen";

export const Route = createFileRoute("/settings/voice/")({ component: VoiceScreen });
