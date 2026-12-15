import { readFileSync } from "node:fs";

import type {
  DictationItem,
  DictationNext,
  GrammarTopicSummary,
  VocabCard,
} from "@english-app/api-client";
import { expect, test, type Page } from "@playwright/test";

type SeedWord = {
  lemma: string;
  pos: string;
  ipa: string;
  meaning_vi: string;
  example_en: string;
  example_vi: string;
};

const sample = JSON.parse(
  readFileSync(new URL("../../../content/vocab/sample.json", import.meta.url), "utf8"),
) as { words: SeedWord[] };

const cards: VocabCard[] = sample.words
  .filter((w) => ["have", "with", "from"].includes(w.lemma))
  .map((w, i) => ({
    id: i + 1,
    state: "new",
    due: new Date().toISOString(),
    reps: 0,
    lapses: 0,
    word: {
      lemma: w.lemma,
      pos: w.pos,
      ipa: w.ipa,
      meaningVi: w.meaning_vi,
      exampleEn: w.example_en,
      exampleVi: w.example_vi,
    },
  }));

type SeedQuestion = {
  key: string;
  kind: "mcq" | "fill";
  prompt: string;
  options?: string[];
  answer: string;
  alternatives?: string[];
  explanation: string;
};
type SeedTopic = { slug: string; title: string; lesson_md: string; questions: SeedQuestion[] };

const grammarTopics = ["parts-of-speech", "present-simple", "past-simple"].map(
  (slug) =>
    JSON.parse(
      readFileSync(new URL(`../../../content/grammar/${slug}.json`, import.meta.url), "utf8"),
    ) as SeedTopic,
);
const presentSimple = grammarTopics[1];
// Question IDs: position in present-simple + 1.
const questionById = (id: number) => presentSimple.questions[id - 1];

const topicSummaries: GrammarTopicSummary[] = grammarTopics.map((t, i) => ({
  slug: t.slug,
  title: t.title,
  questionCount: t.questions.length,
  answeredCount: i === 0 ? 8 : i === 1 ? 3 : 0,
  correctCount: i === 0 ? 7 : i === 1 ? 2 : 0,
  accuracy: i === 0 ? 7 / 8 : i === 1 ? 2 / 3 : null,
}));

const dictationItems = (
  JSON.parse(
    readFileSync(new URL("../../../content/dictation/sample.json", import.meta.url), "utf8"),
  ) as { items: { level: number; text: string }[] }
).items.map((it, i): DictationItem => ({ id: i + 1, level: it.level, text: it.text }));

// The server's grading rule (dictation.Words), for the mock.
const dictationWords = (s: string) =>
  s
    .toLowerCase()
    .replace(/[’‘ʼ]/g, "'")
    .split(/[^\p{L}\p{N}']+/u)
    .map((w) => w.replace(/^'+|'+$/g, ""))
    .filter(Boolean)
    .join(" ");

/**
 * Mocks the API. /vocab/due returns the cards not reviewed yet;
 * /dictation/next the first sentence (of the level) not typed right yet.
 */
async function mockApi(page: Page, signedIn: boolean) {
  const reviewed = new Set<number>();
  const dictated = new Set<number>();
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (!signedIn) {
      return route.fulfill({
        status: 401,
        json: { error: { code: "unauthenticated", message: "Sign in required." } },
      });
    }
    if (path === "/api/v1/me") {
      return route.fulfill({
        json: { id: 1, email: "learner@example.com", name: "Learner", avatarUrl: "" },
      });
    }
    if (path === "/api/v1/grammar/topics") {
      return route.fulfill({ json: { topics: topicSummaries } });
    }
    if (path === "/api/v1/grammar/topics/present-simple") {
      return route.fulfill({
        json: {
          slug: presentSimple.slug,
          title: presentSimple.title,
          lessonMd: presentSimple.lesson_md,
          questions: presentSimple.questions.map((q, i) => ({
            id: i + 1,
            kind: q.kind,
            prompt: q.prompt,
            ...(q.kind === "mcq" && { options: q.options }),
          })),
        },
      });
    }
    const questionId = Number(path.match(/\/grammar\/questions\/(\d+)\/answer$/)?.[1]);
    if (questionId) {
      const q = questionById(questionId);
      const { answer } = route.request().postDataJSON() as { answer: string };
      const norm = (s: string) => s.trim().toLowerCase().replaceAll("’", "'");
      const correct = [q.answer, ...(q.alternatives ?? [])].some((a) => norm(a) === norm(answer));
      return route.fulfill({
        json: { correct, correctAnswer: q.answer, explanation: q.explanation },
      });
    }
    if (path === "/api/v1/dictation/next") {
      const level = Number(new URL(route.request().url()).searchParams.get("level"));
      const left = dictationItems.filter(
        (it) => !dictated.has(it.id) && (!level || it.level === level),
      );
      const json: DictationNext = {
        item: left[0] ?? null,
        levels: [1, 2, 3].map((l) => {
          const ofLevel = dictationItems.filter((it) => it.level === l);
          return {
            level: l,
            itemCount: ofLevel.length,
            correctCount: ofLevel.filter((it) => dictated.has(it.id)).length,
          };
        }),
      };
      return route.fulfill({ json });
    }
    const itemId = Number(path.match(/\/dictation\/items\/(\d+)\/answer$/)?.[1]);
    if (itemId) {
      const item = dictationItems[itemId - 1];
      const { answer } = route.request().postDataJSON() as { answer: string };
      const correct = dictationWords(answer) === dictationWords(item.text);
      if (correct) dictated.add(itemId);
      return route.fulfill({ json: { correct, text: item.text } });
    }
    if (path === "/api/v1/vocab/due") {
      return route.fulfill({ json: { cards: cards.filter((c) => !reviewed.has(c.id)) } });
    }
    const id = Number(path.match(/\/vocab\/cards\/(\d+)\/review$/)?.[1]);
    reviewed.add(id);
    // Good on a new card: next learning step in 10 minutes.
    const due = new Date(Date.now() + 10 * 60 * 1000).toISOString();
    return route.fulfill({ json: { ...cards[id - 1], state: "learning", reps: 1, due } });
  });
}

const shot = (page: Page, name: string) =>
  page.screenshot({
    path: `screenshots/${name}-${test.info().project.name}.png`,
    animations: "disabled", // finish the progress bar transition
  });

async function answerGood(page: Page) {
  await page.getByRole("button", { name: "Tap to show meaning" }).click();
  await page.getByRole("button", { name: "Good" }).click();
}

test("sign-in", async ({ page }) => {
  await mockApi(page, false);
  await page.goto("/");
  await expect(page).toHaveURL(/\/sign-in$/);
  await expect(page.getByRole("link", { name: "Sign in with Google" })).toHaveAttribute(
    "href",
    "/api/v1/auth/google/login",
  );
  await shot(page, "1-sign-in");
});

test("flashcards", async ({ page }) => {
  await mockApi(page, true);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: cards[0].word.lemma })).toBeVisible();
  await answerGood(page);

  await expect(page.getByText("1 / 3")).toBeVisible();
  await shot(page, "2-card");

  await page.getByRole("button", { name: "Tap to show meaning" }).click();
  await expect(page.getByText(cards[1].word.exampleEn)).toBeVisible();
  await shot(page, "3-revealed");

  await page.getByRole("button", { name: "Good" }).click();
  await answerGood(page);
  await expect(page.getByRole("heading", { name: "Done for now" })).toBeVisible();
  await expect(page.getByText(/back in about 10 minutes/)).toBeVisible();
  await shot(page, "4-done");
});

test("grammar", async ({ page }) => {
  await mockApi(page, true);
  await page.goto("/grammar");
  await expect(page.getByRole("link", { name: /Present simple/ })).toBeVisible();
  await shot(page, "5-grammar-topics");

  await page.getByRole("link", { name: /Present simple/ }).click();
  await expect(page.getByRole("heading", { name: /Present simple/, level: 1 })).toBeVisible();
  await shot(page, "6-lesson");
  await page.getByRole("button", { name: /^Practice/ }).scrollIntoViewIfNeeded();
  await shot(page, "7-lesson-end");

  await page.getByRole("button", { name: /^Practice/ }).click();
  // Question 1 (fill): wrong.
  await page.getByRole("textbox").fill("go");
  await page.getByRole("button", { name: "Check" }).click();
  await expect(page.getByRole("status")).toContainText("Not quite");
  await shot(page, "8-fill-wrong");
  await page.getByRole("button", { name: "Next" }).click();

  // Question 2 (mcq): pick, then right.
  await page.getByRole("radio", { name: "drinks" }).click();
  await shot(page, "9-mcq-selected");
  await page.getByRole("button", { name: "Check" }).click();
  await expect(page.getByRole("status")).toContainText("Correct");
  await shot(page, "10-mcq-correct");

  // The rest: the right answer, except question 4.
  for (let id = 3; id <= presentSimple.questions.length; id++) {
    await page.getByRole("button", { name: "Next" }).click();
    const q = questionById(id);
    const answer = id === 4 ? q.options!.find((o) => o !== q.answer)! : q.answer;
    if (q.kind === "mcq") await page.getByRole("radio", { name: answer, exact: true }).click();
    else await page.getByRole("textbox").fill(answer);
    await page.getByRole("button", { name: "Check" }).click();
    await expect(page.getByRole("status")).toBeVisible();
  }
  await page.getByRole("button", { name: "See results" }).click();
  await expect(page.getByRole("heading", { name: "6 of 8 correct" })).toBeVisible();
  await shot(page, "11-summary");
});

test("dictation", async ({ page }) => {
  await mockApi(page, true);
  await page.goto("/dictation");
  await expect(page.getByRole("button", { name: "Play the sentence" })).toBeVisible();
  await shot(page, "12-dictation");

  // Level 2, first sentence: "My father goes to work by train."
  await page.getByRole("radio", { name: /Level 2/ }).click();
  await page.getByRole("radio", { name: "0.75×" }).click();
  // A wrong word (go), an extra word (the) and a missing one (by).
  await page.getByRole("textbox").fill("My father go to the work train");
  await page.getByRole("button", { name: "Check" }).click();
  await expect(page.getByRole("status")).toContainText("Not quite");
  await shot(page, "13-dictation-diff");

  await page.getByRole("button", { name: "Next" }).click();
  await page.getByRole("textbox").fill("my father goes to work by train");
  await page.getByRole("button", { name: "Check" }).click();
  await expect(page.getByRole("status")).toContainText("Correct");
  await shot(page, "14-dictation-correct");
});

test("account", async ({ page }) => {
  await mockApi(page, true);
  await page.goto("/account");
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await shot(page, "15-account");
});
