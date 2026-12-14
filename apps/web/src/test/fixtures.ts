import type { GrammarTopic, VocabCard } from "@english-app/api-client";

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

export const grammarTopic: GrammarTopic = {
  slug: "present-simple",
  title: "Present simple",
  lessonMd:
    "# Present simple\n\nWith *he / she / it*, add **-s**.\n\n| | I | she |\n|---|---|---|\n| + | I **work**. | She **works**. |\n",
  questions: [
    {
      id: 11,
      kind: "mcq",
      prompt: "My brother ___ coffee every morning.",
      options: ["drink", "drinks", "drinking", "is drink"],
    },
    { id: 12, kind: "fill", prompt: "She ___ to school every day. (go)" },
  ],
};

/** The graded results the fake API returns, by question ID. */
export const grammarAnswers: Record<number, { answer: string; explanation: string }> = {
  11: { answer: "drinks", explanation: "*My brother* = *he*, nên động từ thêm **-s**." },
  12: { answer: "goes", explanation: "*Go* tận cùng là *-o* nên thêm *-es*." },
};
