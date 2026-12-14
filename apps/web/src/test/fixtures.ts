import type { VocabCard } from "@english-app/api-client";

export function vocabCard(
  id: number,
  lemma: string,
  overrides: Partial<VocabCard> = {},
): VocabCard {
  return {
    id,
    state: "new",
    due: "2026-12-14T00:00:00Z",
    reps: 0,
    lapses: 0,
    word: {
      lemma,
      pos: "noun",
      ipa: "/taɪm/",
      meaningVi: "thời gian",
      exampleEn: `What ${lemma} is it?`,
      exampleVi: "Mấy giờ rồi?",
    },
    ...overrides,
  };
}
