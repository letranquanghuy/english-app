import type { DictationAnswerResult } from "@english-app/api-client";
import { queryOptions } from "@tanstack/react-query";

import { api, unwrap } from "@/lib/api";

/** The next sentence (of `level`, or the lowest level with one left). */
export const nextDictationQuery = (level?: number) =>
  queryOptions({
    queryKey: ["dictation", "next", level ?? "any"],
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/v1/dictation/next", { params: { query: { level } }, signal })),
  });

export async function answerDictation(id: number, answer: string): Promise<DictationAnswerResult> {
  return unwrap(
    await api.POST("/api/v1/dictation/items/{id}/answer", {
      params: { path: { id } },
      body: { answer },
    }),
  );
}
