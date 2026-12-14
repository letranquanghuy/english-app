import { createFileRoute } from "@tanstack/react-router";

import { TopicPage } from "@/features/grammar/TopicPage";

export const Route = createFileRoute("/_authed/grammar/$slug")({
  component: function GrammarTopicRoute() {
    const { slug } = Route.useParams();
    // key: a new topic starts at its lesson, not mid-quiz.
    return <TopicPage key={slug} slug={slug} />;
  },
});
