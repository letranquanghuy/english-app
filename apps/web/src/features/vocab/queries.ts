import type { Rating, VocabCard } from "@english-app/api-client";
import { queryOptions } from "@tanstack/react-query";

import { api, unwrap } from "@/lib/api";

export const dueCardsQuery = queryOptions({
  queryKey: ["vocab", "due"],
  queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/vocab/due", { signal })).cards,
});

export const reviewMutationKey = ["vocab", "review"];

export async function reviewCard(id: number, rating: Rating): Promise<VocabCard> {
  return unwrap(
    await api.POST("/api/v1/vocab/cards/{id}/review", {
      params: { path: { id } },
      body: { rating },
    }),
  );
}
