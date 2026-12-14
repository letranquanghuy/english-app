import type { GrammarTopicSummary } from "@english-app/api-client";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { renderApp } from "@/test/renderApp";

const topics: GrammarTopicSummary[] = [
  {
    slug: "parts-of-speech",
    title: "Parts of speech",
    questionCount: 8,
    answeredCount: 4,
    correctCount: 3,
    accuracy: 0.75,
  },
  {
    slug: "present-simple",
    title: "Present simple",
    questionCount: 8,
    answeredCount: 0,
    correctCount: 0,
    accuracy: null,
  },
];

/** Fakes the API for a signed-in user; returns the requests it received. */
function fakeApi() {
  const requests: string[] = [];
  vi.mocked(fetch).mockImplementation(async (input) => {
    const req = input as Request;
    const path = new URL(req.url).pathname;
    requests.push(`${req.method} ${path}`);
    switch (path) {
      case "/api/v1/me":
        return Response.json({ id: 1, email: "a@example.com", name: "A", avatarUrl: "" });
      case "/api/v1/grammar/topics":
        return Response.json({ topics });
      case "/api/v1/vocab/due":
        return Response.json({ cards: [] });
      case "/api/v1/auth/logout":
        return new Response(null, { status: 204 });
    }
    return Response.json({ error: { code: "not_found", message: path } }, { status: 404 });
  });
  return { requests };
}

describe("signed-in pages", () => {
  it("list the grammar topics with the user's accuracy", async () => {
    fakeApi();
    renderApp("/grammar");

    const started = await screen.findByRole("link", { name: /Parts of speech/ });
    expect(started).toHaveAttribute("href", "/grammar/parts-of-speech");
    expect(started).toHaveTextContent("4 of 8 answered");
    expect(started).toHaveTextContent("75% correct");
    const notStarted = screen.getByRole("link", { name: /Present simple/ });
    expect(notStarted).toHaveTextContent("8 questions · not started");
    expect(notStarted).not.toHaveTextContent("%");
  });

  it("switch modules with the tab bar", async () => {
    fakeApi();
    const { router } = renderApp("/grammar");
    const nav = await screen.findByRole("navigation", { name: "Main" });

    await userEvent.click(within(nav).getByRole("link", { name: "Vocabulary" }));

    expect(await screen.findByRole("heading", { name: "Vocabulary" })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe("/vocab");
  });

  it("have no sign-out button in the tab bar", async () => {
    fakeApi();
    renderApp("/grammar");
    const nav = await screen.findByRole("navigation", { name: "Main" });

    expect(
      within(nav)
        .getAllByRole("link")
        .map((l) => l.textContent),
    ).toEqual(["Vocabulary", "Grammar", "Dictation", "Account"]);
    expect(within(nav).queryByRole("button")).not.toBeInTheDocument();
  });

  it("show the account, then sign out and go to the sign-in page", async () => {
    const { requests } = fakeApi();
    const { router } = renderApp("/grammar");
    const nav = await screen.findByRole("navigation", { name: "Main" });

    await userEvent.click(within(nav).getByRole("link", { name: "Account" }));
    expect(await screen.findByRole("heading", { name: "Account" })).toBeInTheDocument();
    expect(screen.getByText("a@example.com")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Sign out" }));

    expect(await screen.findByRole("link", { name: "Sign in with Google" })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe("/sign-in");
    expect(requests).toContain("POST /api/v1/auth/logout");
  });
});
