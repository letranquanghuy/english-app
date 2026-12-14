import type { GrammarTopicSummary } from "@english-app/api-client";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";

import { Button } from "@/components/ui/button";

import { topicsQuery } from "./queries";

/** Grammar topics in lesson order, with the user's accuracy on each. */
export function TopicList() {
  const topics = useQuery(topicsQuery);

  return (
    <div className="flex flex-1 flex-col gap-6">
      <h1 className="text-base font-medium">Grammar</h1>
      {topics.isError ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
          <h2 className="font-serif text-2xl">Couldn’t load the topics</h2>
          <Button variant="outline" onClick={() => void topics.refetch()}>
            Try again
          </Button>
        </div>
      ) : topics.data ? (
        <ul className="space-y-3">
          {topics.data.map((topic) => (
            <li key={topic.slug}>
              <TopicRow topic={topic} />
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-muted-foreground">Loading…</p>
      )}
    </div>
  );
}

function TopicRow({ topic }: { topic: GrammarTopicSummary }) {
  const { accuracy, answeredCount, questionCount } = topic;
  return (
    <Link
      to="/grammar/$slug"
      params={{ slug: topic.slug }}
      className="flex items-center gap-4 rounded-xl border bg-surface p-4 transition-colors duration-150 outline-none hover:bg-muted focus-visible:ring-[3px] focus-visible:ring-ring/50"
    >
      <div className="min-w-0 flex-1 space-y-1">
        <h2 className="font-medium">{topic.title}</h2>
        <p className="text-sm text-muted-foreground">
          {accuracy === null
            ? `${questionCount} questions · not started`
            : `${answeredCount} of ${questionCount} answered`}
        </p>
      </div>
      {accuracy !== null && (
        <span className="text-lg font-medium tabular-nums">
          {Math.round(accuracy * 100)}%<span className="sr-only"> correct</span>
        </span>
      )}
      <ChevronRight className="size-5 text-muted-foreground" aria-hidden />
    </Link>
  );
}
