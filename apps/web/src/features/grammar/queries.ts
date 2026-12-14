import type { GrammarAnswerResult } from "@english-app/api-client";
import { queryOptions } from "@tanstack/react-query";

import { api, unwrap } from "@/lib/api";

export const topicsQuery = queryOptions({
  queryKey: ["grammar", "topics"],
  queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/grammar/topics", { signal })).topics,
});

export const topicQuery = (slug: string) =>
  queryOptions({
    queryKey: ["grammar", "topic", slug],
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET("/api/v1/grammar/topics/{slug}", { params: { path: { slug } }, signal }),
      ),
  });

export async function answerQuestion(id: number, answer: string): Promise<GrammarAnswerResult> {
  return unwrap(
    await api.POST("/api/v1/grammar/questions/{id}/answer", {
      params: { path: { id } },
      body: { answer },
    }),
  );
}
