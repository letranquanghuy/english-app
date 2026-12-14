import type { Rating, VocabCard } from "@english-app/api-client";
import { useMutation, useMutationState, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";

import { Flashcard } from "./Flashcard";
import { dueCardsQuery, reviewCard, reviewMutationKey } from "./queries";

type ReviewVariables = { card: VocabCard; rating: Rating };

// Learning steps are minutes apart (1m / 10m). If the next one is due within
// this window, wait for it on the page instead of saying "come back later".
const waitForNextDueMs = 60 * 60 * 1000;

/**
 * Works through the due cards from the API. Answers are sent in the
 * background; when the queue runs out the due list is fetched again, so
 * Learning cards (due again in minutes) come back in the same sitting.
 */
export function StudySession() {
  const queryClient = useQueryClient();
  const due = useQuery(dueCardsQuery);
  const [reviewedCount, setReviewedCount] = useState(0);
  // Card ID → next due time (ms), from this sitting's review responses.
  const nextDueById = useRef(new Map<number, number>());
  // When the queue is empty but a Learning card is due soon: when to refill.
  const [wake, setWake] = useState<{ at: number; minutes: number } | null>(null);

  const refill = async () => {
    await queryClient.invalidateQueries({ queryKey: dueCardsQuery.queryKey });
    if (queryClient.getQueryData(dueCardsQuery.queryKey)?.length === 0) {
      setWake(nextWake(nextDueById.current.values()));
    }
  };

  const review = useMutation({
    mutationKey: reviewMutationKey,
    mutationFn: ({ card, rating }: ReviewVariables) => reviewCard(card.id, rating),
    onMutate: () => setReviewedCount((n) => n + 1),
    onError: () => setReviewedCount((n) => n - 1),
    onSuccess: (updated) => {
      queryClient.setQueryData(dueCardsQuery.queryKey, (cards) =>
        cards?.filter((c) => c.id !== updated.id),
      );
      nextDueById.current.set(updated.id, new Date(updated.due).getTime());
    },
    onSettled: () => {
      // Refill once the last answer is saved and nothing is left to show.
      const last = queryClient.isMutating({ mutationKey: reviewMutationKey }) === 1;
      if (last && queryClient.getQueryData(dueCardsQuery.queryKey)?.length === 0) {
        return refill();
      }
    },
  });

  const onWake = useEffectEvent(() => {
    setWake(null);
    void refill();
  });
  useEffect(() => {
    if (!wake) return;
    const timer = setTimeout(onWake, wake.at - Date.now());
    return () => clearTimeout(timer);
  }, [wake]);

  // Answers still being saved: hide those cards so the next one shows at once.
  // If saving fails, the card is no longer pending and shows up again.
  const pendingIds = useMutationState({
    filters: { mutationKey: reviewMutationKey, status: "pending" },
    select: (m) => (m.state.variables as ReviewVariables).card.id,
  });
  const queue = due.data?.filter((c) => !pendingIds.includes(c.id)) ?? [];
  const card = queue[0];
  const done = due.isSuccess && !card && pendingIds.length === 0 && !due.isFetching;

  const total = reviewedCount + queue.length;

  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="space-y-3">
        <div className="flex items-baseline justify-between">
          <h1 className="text-base font-medium">Vocabulary</h1>
          {total > 0 && (
            <span className="text-sm text-muted-foreground tabular-nums">
              {reviewedCount} / {total}
            </span>
          )}
        </div>
        <Progress value={total > 0 ? (reviewedCount / total) * 100 : 0} aria-label="Progress" />
      </header>

      {review.isError && (
        <p role="alert" className="text-sm text-error">
          Couldn’t save your answer. Please try again.
        </p>
      )}

      {card ? (
        <Flashcard key={card.id} card={card} onRate={(rating) => review.mutate({ card, rating })} />
      ) : due.isError ? (
        <Message title="Couldn’t load your cards">
          <Button variant="outline" onClick={() => void due.refetch()}>
            Try again
          </Button>
        </Message>
      ) : done ? (
        <Message title="Done for now">
          <p className="text-muted-foreground">
            {wake
              ? `Some words are still being learned. The next one is back in about ${plural(wake.minutes, "minute")}.`
              : "Come back later for your next reviews and new words."}
          </p>
        </Message>
      ) : (
        <Message title="Loading…" />
      )}
    </div>
  );
}

function Message({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
      <h2 className="font-serif text-2xl">{title}</h2>
      {children}
    </div>
  );
}

/** The earliest due time within waitForNextDueMs from now, if any. */
function nextWake(dues: Iterable<number>): { at: number; minutes: number } | null {
  const now = Date.now();
  const soon = [...dues].filter((t) => t > now && t - now <= waitForNextDueMs);
  if (soon.length === 0) return null;
  const at = Math.min(...soon);
  return { at, minutes: Math.max(1, Math.ceil((at - now) / 60_000)) };
}

function plural(n: number, word: string): string {
  return `${n} ${word}${n === 1 ? "" : "s"}`;
}
