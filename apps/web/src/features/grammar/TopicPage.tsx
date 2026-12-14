import type { GrammarQuestion } from "@english-app/api-client";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ChevronLeft } from "lucide-react";
import { useState } from "react";

import { Markdown } from "@/components/Markdown";
import { Button } from "@/components/ui/button";
import { HttpError } from "@/lib/api";
import { shuffled } from "@/lib/utils";

import { topicQuery } from "./queries";
import { Quiz } from "./Quiz";

/** A topic: its lesson, then a quiz on its questions. */
export function TopicPage({ slug }: { slug: string }) {
  const topic = useQuery(topicQuery(slug));
  // The quiz being taken (options shuffled), or null while reading the lesson.
  const [quiz, setQuiz] = useState<{ run: number; questions: GrammarQuestion[] } | null>(null);

  if (topic.isError) {
    const notFound = topic.error instanceof HttpError && topic.error.status === 404;
    return (
      <Centered title={notFound ? "Topic not found" : "Couldn’t load the topic"}>
        {notFound ? (
          <Button variant="outline" asChild>
            <Link to="/grammar">All topics</Link>
          </Button>
        ) : (
          <Button variant="outline" onClick={() => void topic.refetch()}>
            Try again
          </Button>
        )}
      </Centered>
    );
  }
  if (!topic.data) return <Centered title="Loading…" />;

  const { title, lessonMd, questions } = topic.data;

  // Options are shuffled again on every run, so their position is no hint.
  const start = () => {
    setQuiz((prev) => ({ run: (prev?.run ?? 0) + 1, questions: questions.map(shuffleOptions) }));
    window.scrollTo({ top: 0 });
  };

  if (quiz) {
    return (
      <Quiz
        key={quiz.run}
        title={title}
        questions={quiz.questions}
        onRestart={start}
        onShowLesson={() => setQuiz(null)}
      />
    );
  }

  return (
    <div className="flex flex-1 flex-col gap-6">
      <Link
        to="/grammar"
        className="-ml-1 flex w-fit items-center gap-1 text-sm text-muted-foreground transition-colors duration-150 hover:text-foreground"
      >
        <ChevronLeft className="size-4" aria-hidden />
        Grammar
      </Link>
      <Markdown>{lessonMd}</Markdown>
      {questions.length > 0 ? (
        <Button size="lg" className="mt-2" onClick={start}>
          Practice: {questions.length} questions
        </Button>
      ) : (
        <p className="text-muted-foreground">No exercises for this topic yet.</p>
      )}
    </div>
  );
}

function shuffleOptions(q: GrammarQuestion): GrammarQuestion {
  return q.options ? { ...q, options: shuffled(q.options) } : q;
}

function Centered({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
      <h1 className="font-serif text-2xl">{title}</h1>
      {children}
    </div>
  );
}
