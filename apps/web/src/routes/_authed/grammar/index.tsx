import { createFileRoute } from "@tanstack/react-router";

import { TopicList } from "@/features/grammar/TopicList";

export const Route = createFileRoute("/_authed/grammar/")({
  component: TopicList,
});
