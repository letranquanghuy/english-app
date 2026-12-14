import type { GrammarAnswerResult, GrammarQuestion } from "@english-app/api-client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Check, X } from "lucide-react";
import { useState } from "react";

import { Markdown } from "@/components/Markdown";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Progress } from "@/components/ui/progress";
import { cn } from "@/lib/utils";

import { answerQuestion, topicsQuery } from "./queries";

type Answered = { question: GrammarQuestion; answer: string; result: GrammarAnswerResult };

type QuizProps = {
  title: string;
  /** In the order to ask them, options already shuffled. */
  questions: GrammarQuestion[];
  onRestart: () => void;
  onShowLesson: () => void;
};

/**
 * Asks the questions one at a time. Each answer is graded by the API, which
 * only then sends the correct answer and its explanation. Ends with a summary.
 */
export function Quiz({ title, questions, onRestart, onShowLesson }: QuizProps) {
  const queryClient = useQueryClient();
  const [index, setIndex] = useState(0);
  const [answered, setAnswered] = useState<Answered[]>([]);

  const submit = useMutation({
    mutationFn: ({ question, answer }: { question: GrammarQuestion; answer: string }) =>
      answerQuestion(question.id, answer),
    onSuccess: (result, { question, answer }) => {
      setAnswered((prev) => [...prev, { question, answer, result }]);
      // The topic list shows accuracy: refetch it next time it is shown.
      void queryClient.invalidateQueries({ queryKey: topicsQuery.queryKey });
    },
  });

  if (index === questions.length) {
    return (
      <Summary
        title={title}
        answered={answered}
        onRestart={onRestart}
        onShowLesson={onShowLesson}
      />
    );
  }

  const question = questions[index];
  const current = answered[index];

  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="space-y-3">
        <div className="flex items-baseline justify-between gap-4">
          <h1 className="truncate text-base font-medium">{title}</h1>
          <span className="text-sm text-muted-foreground tabular-nums">
            {index + 1} / {questions.length}
          </span>
        </div>
        <Progress value={(answered.length / questions.length) * 100} aria-label="Progress" />
      </header>

      <QuestionCard
        key={question.id}
        question={question}
        answered={current}
        pending={submit.isPending}
        onSubmit={(answer) => submit.mutate({ question, answer })}
      />

      {submit.isError && (
        <p role="alert" className="text-sm text-error">
          Couldn’t check your answer. Please try again.
        </p>
      )}

      {current && (
        <Button size="lg" autoFocus onClick={() => setIndex((i) => i + 1)}>
          {index + 1 < questions.length ? "Next" : "See results"}
        </Button>
      )}
    </div>
  );
}

type QuestionCardProps = {
  question: GrammarQuestion;
  answered?: Answered;
  pending: boolean;
  onSubmit: (answer: string) => void;
};

function QuestionCard({ question, answered, pending, onSubmit }: QuestionCardProps) {
  const [value, setValue] = useState("");
  const locked = pending || answered !== undefined;
  const canCheck = !locked && value.trim() !== "";

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (canCheck) onSubmit(value);
      }}
    >
      <p id={`prompt-${question.id}`} className="font-serif text-xl leading-relaxed">
        {question.prompt}
      </p>

      {question.kind === "mcq" ? (
        <div
          role="radiogroup"
          aria-labelledby={`prompt-${question.id}`}
          className="grid grid-cols-1 gap-2"
        >
          {question.options?.map((option) => (
            <Option
              key={option}
              option={option}
              selected={value === option}
              answered={answered}
              disabled={locked}
              onSelect={() => setValue(option)}
            />
          ))}
        </div>
      ) : (
        <Input
          aria-labelledby={`prompt-${question.id}`}
          placeholder="Type your answer"
          autoComplete="off"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          maxLength={200}
          value={value}
          readOnly={locked}
          onChange={(e) => setValue(e.target.value)}
          className={cn(answered && (answered.result.correct ? "border-success" : "border-error"))}
        />
      )}

      {answered ? (
        <Feedback result={answered.result} />
      ) : (
        <Button type="submit" size="lg" disabled={!canCheck}>
          {pending ? "Checking…" : "Check"}
        </Button>
      )}
    </form>
  );
}

type OptionProps = {
  option: string;
  selected: boolean;
  answered?: Answered;
  disabled: boolean;
  onSelect: () => void;
};

function Option({ option, selected, answered, disabled, onSelect }: OptionProps) {
  // After answering: the right option in green; the chosen one in red if wrong.
  const isAnswer = answered?.result.correctAnswer === option;
  const wrongPick = answered !== undefined && selected && !isAnswer;
  return (
    <button
      type="button"
      role="radio"
      aria-checked={selected}
      disabled={disabled}
      onClick={onSelect}
      className={cn(
        "flex min-h-11 items-center justify-between gap-3 rounded-xl border bg-surface px-4 py-2.5 text-left text-base transition-colors duration-150 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 enabled:hover:bg-muted",
        selected && !answered && "border-primary bg-muted",
        isAnswer && "border-success text-success",
        wrongPick && "border-error text-error",
      )}
    >
      {option}
      {isAnswer && <Check className="size-5 shrink-0" aria-label="Correct answer" />}
      {wrongPick && <X className="size-5 shrink-0" aria-label="Your answer" />}
    </button>
  );
}

function Feedback({ result }: { result: GrammarAnswerResult }) {
  return (
    <section role="status" className="space-y-3 rounded-xl border bg-surface p-4">
      <p
        className={cn(
          "flex items-center gap-2 font-medium",
          result.correct ? "text-success" : "text-error",
        )}
      >
        {result.correct ? (
          <Check className="size-5" aria-hidden />
        ) : (
          <X className="size-5" aria-hidden />
        )}
        {result.correct ? "Correct" : "Not quite"}
      </p>
      {!result.correct && (
        <p>
          Answer: <strong className="font-semibold">{result.correctAnswer}</strong>
        </p>
      )}
      <Markdown className="text-muted-foreground">{result.explanation}</Markdown>
    </section>
  );
}

type SummaryProps = {
  title: string;
  answered: Answered[];
  onRestart: () => void;
  onShowLesson: () => void;
};

function Summary({ title, answered, onRestart, onShowLesson }: SummaryProps) {
  const correct = answered.filter((a) => a.result.correct).length;
  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="space-y-2">
        <p className="text-sm text-muted-foreground">{title}</p>
        <h1 className="font-serif text-3xl">
          {correct} of {answered.length} correct
        </h1>
      </header>

      <ol className="divide-y rounded-xl border bg-surface">
        {answered.map(({ question, answer, result }) => (
          <li key={question.id} className="flex gap-3 p-4">
            {result.correct ? (
              <Check className="mt-1 size-5 shrink-0 text-success" aria-label="Correct" />
            ) : (
              <X className="mt-1 size-5 shrink-0 text-error" aria-label="Wrong" />
            )}
            <div className="min-w-0 space-y-1">
              <p className="font-serif">{question.prompt}</p>
              <p className="text-sm text-muted-foreground">
                {result.correct ? answer : `${answer} → ${result.correctAnswer}`}
              </p>
            </div>
          </li>
        ))}
      </ol>

      <div className="grid gap-2">
        <Button size="lg" onClick={onRestart}>
          Try again
        </Button>
        <div className="grid grid-cols-2 gap-2">
          <Button size="lg" variant="outline" onClick={onShowLesson}>
            Lesson
          </Button>
          <Button size="lg" variant="outline" asChild>
            <Link to="/grammar">All topics</Link>
          </Button>
        </div>
      </div>
    </div>
  );
}
