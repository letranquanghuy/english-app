import { createFileRoute } from "@tanstack/react-router";

import { DictationSession } from "@/features/dictation/DictationSession";

export const Route = createFileRoute("/_authed/dictation")({
  component: DictationSession,
});
