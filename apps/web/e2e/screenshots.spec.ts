import { readFileSync } from "node:fs";

import type { VocabCard } from "@english-app/api-client";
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

/** Mocks the API. /vocab/due returns the cards not reviewed yet. */
async function mockApi(page: Page, signedIn: boolean) {
  const reviewed = new Set<number>();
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
