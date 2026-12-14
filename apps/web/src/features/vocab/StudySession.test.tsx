import type { VocabCard } from "@english-app/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { vocabCard } from "@/test/fixtures";

import { StudySession } from "./StudySession";

const inOneDay = () => new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString();

/**
 * Fakes the vocab API. Each GET /vocab/due answers with the next list in
 * `dueLists` (then []); each review answers with the card due at `nextDue()`.
 */
function fakeApi(dueLists: VocabCard[][], nextDue = inOneDay, reviewStatus = 200) {
  const reviews: { id: number; rating: number }[] = [];
  vi.mocked(fetch).mockImplementation(async (input) => {
    const req = input as Request;
    const path = new URL(req.url).pathname;
    if (req.method === "GET" && path === "/api/v1/vocab/due") {
      return Response.json({ cards: dueLists.shift() ?? [] });
    }
    const id = Number(path.match(/^\/api\/v1\/vocab\/cards\/(\d+)\/review$/)?.[1]);
    if (req.method === "POST" && id) {
      if (reviewStatus !== 200) {
        return Response.json({ error: { code: "internal", message: "boom" } }, { status: 500 });
      }
      const { rating } = (await req.json()) as { rating: number };
      reviews.push({ id, rating });
      return Response.json({ ...vocabCard(id, "x"), state: "learning", due: nextDue() });
    }
    return Response.json({ error: { code: "not_found", message: path } }, { status: 404 });
  });
  return { reviews };
}

function renderSession() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <StudySession />
    </QueryClientProvider>,
  );
}

async function answer(lemma: string, rating: "Again" | "Hard" | "Good" | "Easy") {
  await screen.findByRole("heading", { name: lemma });
  await userEvent.click(screen.getByRole("button", { name: "Tap to show meaning" }));
  await userEvent.click(screen.getByRole("button", { name: rating }));
}

describe("StudySession", () => {
  it("works through the due cards, refetching so learning cards come back", async () => {
    const time = vocabCard(1, "time");
    const { reviews } = fakeApi([[time, vocabCard(2, "year")], [{ ...time, state: "learning" }]]);
    renderSession();

    await answer("time", "Again");
    expect(await screen.findByText("1 / 2")).toBeInTheDocument();

    // The queue is now empty: the next fetch brings "time" back.
    await answer("year", "Good");
    expect(await screen.findByRole("heading", { name: "time" })).toBeInTheDocument();
    expect(screen.getByText("2 / 3")).toBeInTheDocument();

    await answer("time", "Easy");
    expect(await screen.findByRole("heading", { name: "Done for now" })).toBeInTheDocument();
    expect(screen.getByText(/Come back later/)).toBeInTheDocument();
    expect(reviews).toEqual([
      { id: 1, rating: 1 },
      { id: 2, rating: 3 },
      { id: 1, rating: 4 },
    ]);
  });

  it("waits on the page for a learning card that is due soon", async () => {
    const time = vocabCard(1, "time");
    // Due again 50 ms after the review; the fetch after that returns it.
    fakeApi([[time], [], [time]], () => new Date(Date.now() + 50).toISOString());
    renderSession();

    await answer("time", "Again");
    expect(await screen.findByRole("heading", { name: "Done for now" })).toBeInTheDocument();
    expect(screen.getByText(/back in about 1 minute/)).toBeInTheDocument();

    expect(await screen.findByRole("heading", { name: "time" })).toBeInTheDocument();
  });

  it("keeps the card when the answer cannot be saved", async () => {
    fakeApi([[vocabCard(1, "time")]], inOneDay, 500);
    renderSession();

    await answer("time", "Good");

    expect(await screen.findByRole("alert")).toHaveTextContent("Couldn’t save your answer");
    expect(screen.getByRole("heading", { name: "time" })).toBeInTheDocument();
    expect(screen.getByText("0 / 1")).toBeInTheDocument();
  });
});
