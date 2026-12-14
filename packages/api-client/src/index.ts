// Typed client for the English Foundation API. Types are generated from
// api/openapi.yaml into schema.gen.ts (`pnpm generate`); never edit them by hand.
import createClient, { type ClientOptions } from "openapi-fetch";

import type { components, paths } from "./schema.gen.ts";

export type { components, paths };

export type User = components["schemas"]["User"];
export type VocabCard = components["schemas"]["VocabCard"];
export type Word = components["schemas"]["Word"];
export type GrammarTopicSummary = components["schemas"]["GrammarTopicSummary"];
export type GrammarTopic = components["schemas"]["GrammarTopic"];
export type GrammarQuestion = components["schemas"]["GrammarQuestion"];
export type GrammarAnswerResult = components["schemas"]["GrammarAnswerResult"];
export type DictationNext = components["schemas"]["DictationNext"];
export type DictationItem = components["schemas"]["DictationItem"];
export type DictationLevel = components["schemas"]["DictationLevel"];
export type DictationAnswerResult = components["schemas"]["DictationAnswerResult"];
export type ApiError = components["schemas"]["Error"];

/** 1 Again, 2 Hard, 3 Good, 4 Easy. */
export type Rating = 1 | 2 | 3 | 4;

export function createApiClient(options?: ClientOptions) {
  return createClient<paths>(options);
}

export type ApiClient = ReturnType<typeof createApiClient>;
