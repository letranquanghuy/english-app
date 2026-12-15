import type { DictationItem, DictationLevel } from "@english-app/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Volume2, X } from "lucide-react";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { canSpeak, speak } from "@/lib/speech";
import { cn } from "@/lib/utils";

import { DiffView } from "./DiffView";
import { answerDictation, nextDictationQuery } from "./queries";

const rates = [
  { rate: 0.75, label: "0.75×" },
  { rate: 1, label: "1×" },
];

// A pill in a segmented control (levels, speed).
const pill =
  "rounded-lg px-3 py-1.5 text-sm font-medium text-muted-foreground transition-colors duration-150 outline-none hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-checked:bg-surface aria-checked:text-foreground aria-checked:shadow-[0_0_0_1px_var(--border)]";

/**
 * Dictation: listen to a sentence (Web Speech API), type it, and see a word
 * diff against the sentence. The API picks sentences the user has never got
 * right, lowest level first, unless a level is chosen.
 */
export function DictationSession() {
  const queryClient = useQueryClient();
  // undefined: let the API pick the lowest level with sentences left.
  const [level, setLevel] = useState<number>();
  const [rate, setRate] = useState(1);
  // Bumped on Next, so the same sentence (the only one left) starts afresh.
  const [round, setRound] = useState(0);
  const next = useQuery(nextDictationQuery(level));

  const goNext = async () => {
    await queryClient.invalidateQueries({ queryKey: ["dictation"] });
    setRound((r) => r + 1);
  };

  const shownLevel = level ?? next.data?.item?.level;

  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="space-y-4">
        <h1 className="text-base font-medium">Dictation</h1>
        {next.data && next.data.levels.length > 0 && (
          <LevelPicker levels={next.data.levels} value={shownLevel} onChange={setLevel} />
        )}
      </header>

      {!canSpeak() ? (
        <Message title="Your browser can’t read sentences aloud">
          Try a recent version of Chrome, Safari or Edge.
        </Message>
      ) : next.isError ? (
        <Message title="Couldn’t load a sentence">
          <Button variant="outline" onClick={() => void next.refetch()}>
            Try again
          </Button>
        </Message>
      ) : !next.data ? (
        <p className="text-muted-foreground">Loading…</p>
      ) : next.data.item ? (
        <Exercise
          key={`${next.data.item.id}-${round}`}
          item={next.data.item}
          rate={rate}
          onRateChange={setRate}
          loadingNext={next.isFetching}
          onNext={() => void goNext()}
        />
      ) : (
        <Message title={level ? `Level ${level} done` : "All done"}>
          {level
            ? "You’ve written every sentence at this level correctly. Pick another level."
            : "You’ve written every sentence correctly."}
        </Message>
      )}
    </div>
  );
}

type LevelPickerProps = {
  levels: DictationLevel[];
  value?: number;
  onChange: (level: number) => void;
};

function LevelPicker({ levels, value, onChange }: LevelPickerProps) {
  return (
    <div
      role="radiogroup"
      aria-label="Level"
      className="grid gap-1 rounded-xl bg-muted p-1"
      style={{ gridTemplateColumns: `repeat(${levels.length}, minmax(0, 1fr))` }}
    >
      {levels.map((l) => (
        <button
          key={l.level}
          type="button"
          role="radio"
          aria-checked={l.level === value}
          onClick={() => onChange(l.level)}
          className={cn(pill, "flex flex-col items-center gap-0.5 py-2")}
        >
          Level {l.level}
          <span className="text-xs font-normal text-muted-foreground tabular-nums">
            {l.correctCount} / {l.itemCount}
          </span>
        </button>
      ))}
    </div>
  );
}

type ExerciseProps = {
  item: DictationItem;
  rate: number;
  onRateChange: (rate: number) => void;
  loadingNext: boolean;
  onNext: () => void;
};

/** One sentence: play it, type it, check it. Render with a key per sentence. */
function Exercise({ item, rate, onRateChange, loadingNext, onNext }: ExerciseProps) {
  const [answer, setAnswer] = useState("");
  const submit = useMutation({
    mutationFn: (typed: string) => answerDictation(item.id, typed),
  });
  const result = submit.data;
  const locked = submit.isPending || result !== undefined;
  const canCheck = !locked && answer.trim() !== "";

  return (
    <div className="flex flex-1 flex-col gap-6">
      <section className="flex items-center gap-4 rounded-xl border bg-surface p-4">
        <Button
          size="icon-lg"
          className="size-14 rounded-full"
          aria-label="Play the sentence"
          onClick={() => speak(item.text, rate)}
        >
          <Volume2 className="size-6" />
        </Button>
        <div className="min-w-0 flex-1 space-y-2">
          <p className="text-sm text-muted-foreground">Listen as often as you need.</p>
          <div
            role="radiogroup"
            aria-label="Speed"
            className="flex w-fit gap-1 rounded-xl bg-muted p-1"
          >
            {rates.map((r) => (
              <button
                key={r.rate}
                type="button"
                role="radio"
                aria-checked={r.rate === rate}
                onClick={() => onRateChange(r.rate)}
                className={pill}
              >
                {r.label}
              </button>
            ))}
          </div>
        </div>
      </section>

      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (canCheck) submit.mutate(answer);
        }}
      >
        <Textarea
          aria-label="What you heard"
          placeholder="Type what you hear"
          autoComplete="off"
          autoCapitalize="sentences"
          autoCorrect="off"
          spellCheck={false}
          maxLength={500}
          rows={3}
          value={answer}
          readOnly={locked}
          onChange={(e) => setAnswer(e.target.value)}
          onKeyDown={(e) => {
            // Enter checks (a sentence needs no new lines); Shift+Enter is a new line.
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
          className={cn(result && (result.correct ? "border-success" : "border-error"))}
        />
        {!result && (
          <Button type="submit" size="lg" disabled={!canCheck}>
            {submit.isPending ? "Checking…" : "Check"}
          </Button>
        )}
      </form>

      {submit.isError && (
        <p role="alert" className="text-sm text-error">
          Couldn’t check your answer. Please try again.
        </p>
      )}

      {result && (
        <>
          <section role="status" className="space-y-4 rounded-xl border bg-surface p-4">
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
            <div className="space-y-1">
              <h2 className="text-sm text-muted-foreground">Sentence</h2>
              <p className="font-serif text-lg leading-relaxed">{result.text}</p>
            </div>
            {!result.correct && (
              <div className="space-y-1 border-t pt-4">
                <h2 className="text-sm text-muted-foreground">Your answer</h2>
                <DiffView expected={result.text} typed={answer} />
              </div>
            )}
          </section>
          <Button size="lg" autoFocus disabled={loadingNext} onClick={onNext}>
            Next
          </Button>
        </>
      )}
    </div>
  );
}

function Message({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
      <h2 className="font-serif text-2xl">{title}</h2>
      <div className="text-muted-foreground">{children}</div>
    </div>
  );
}
