import type { Rating, VocabCard } from "@english-app/api-client";
import { Volume2 } from "lucide-react";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { canSpeak, speak } from "@/lib/speech";
import { cn } from "@/lib/utils";

const ratings: { rating: Rating; label: string; className?: string }[] = [
  { rating: 1, label: "Again", className: "text-error" },
  { rating: 2, label: "Hard" },
  { rating: 3, label: "Good" },
  { rating: 4, label: "Easy" },
];

type FlashcardProps = {
  card: VocabCard;
  onRate: (rating: Rating) => void;
};

/**
 * One card: the word, its IPA and a speak button; tap to reveal the meaning
 * and example, then rate how well you remembered it. Render it with
 * key={card.id} so the next card starts hidden again.
 */
export function Flashcard({ card, onRate }: FlashcardProps) {
  const [revealed, setRevealed] = useState(false);
  const { word } = card;

  return (
    <div className="flex flex-1 flex-col gap-4">
      <article className="flex flex-1 flex-col gap-6 rounded-xl border bg-surface p-6">
        <header className="flex items-start justify-between gap-4">
          <div className="min-w-0 space-y-1">
            <p className="text-sm text-muted-foreground">{word.pos}</p>
            <h2 className="text-4xl font-semibold tracking-tight break-words">{word.lemma}</h2>
            <p className="text-lg text-muted-foreground">{word.ipa}</p>
          </div>
          {canSpeak() && (
            <Button
              variant="ghost"
              size="icon-lg"
              aria-label={`Pronounce “${word.lemma}”`}
              onClick={() => speak(word.lemma)}
            >
              <Volume2 className="size-6" />
            </Button>
          )}
        </header>

        {revealed ? (
          <section className="space-y-4 border-t pt-6">
            <p className="text-xl font-medium">{word.meaningVi}</p>
            <div className="space-y-2 font-serif">
              <p className="text-lg leading-relaxed">{word.exampleEn}</p>
              <p className="leading-relaxed text-muted-foreground">{word.exampleVi}</p>
            </div>
          </section>
        ) : (
          <button
            type="button"
            onClick={() => setRevealed(true)}
            className="flex flex-1 items-center justify-center rounded-xl border border-dashed text-muted-foreground transition-colors duration-150 outline-none hover:bg-muted focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >
            Tap to show meaning
          </button>
        )}
      </article>

      {revealed && (
        <div
          className="grid grid-cols-4 gap-2"
          role="group"
          aria-label="How well did you remember it?"
        >
          {ratings.map(({ rating, label, className }) => (
            <Button
              key={rating}
              size="lg"
              variant={rating === 3 ? "default" : "outline"}
              className={cn("px-0", className)}
              onClick={() => onRate(rating)}
            >
              {label}
            </Button>
          ))}
        </div>
      )}
    </div>
  );
}
