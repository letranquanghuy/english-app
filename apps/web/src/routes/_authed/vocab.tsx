import { createFileRoute } from "@tanstack/react-router";

import { StudySession } from "@/features/vocab/StudySession";

export const Route = createFileRoute("/_authed/vocab")({
  component: StudySession,
});
