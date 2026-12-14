import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { grammarAnswers, grammarTopic } from "@/test/fixtures";

import { TopicPage } from "./TopicPage";

/** Fakes the grammar API; returns the answers it received, in order. */
function fakeApi({ answerStatus = 200 } = {}) {
  const answers: { id: number; answer: string }[] = [];
  vi.mocked(fetch).mockImplementation(async (input) => {
    const req = input as Request;
    const path = new URL(req.url).pathname;
    if (req.method === "GET" && path === "/api/v1/grammar/topics/present-simple") {
      return Response.json(grammarTopic);
    }
    const id = Number(path.match(/^\/api\/v1\/grammar\/questions\/(\d+)\/answer$/)?.[1]);
    if (req.method === "POST" && id in grammarAnswers) {
      if (answerStatus !== 200) {
        return Response.json({ error: { code: "internal", message: "boom" } }, { status: 500 });
      }
      const { answer } = (await req.json()) as { answer: string };
      answers.push({ id, answer });
      const { answer: correctAnswer, explanation } = grammarAnswers[id];
      const correct = answer.trim().toLowerCase() === correctAnswer;
      return Response.json({ correct, correctAnswer, explanation });
    }
    return Response.json({ error: { code: "not_found", message: path } }, { status: 404 });
  });
  return { answers };
}

/** Renders the page inside a router, since it links to other pages. */
function renderPage(slug = "present-simple") {
  const rootRoute = createRootRoute();
  const page = createRoute({
    getParentRoute: () => rootRoute,
    path: "/grammar/$slug",
    component: () => <TopicPage slug={slug} />,
  });
  const list = createRoute({ getParentRoute: () => rootRoute, path: "/grammar" });
  const router = createRouter({
    routeTree: rootRoute.addChildren([page, list]),
    history: createMemoryHistory({ initialEntries: [`/grammar/${slug}`] }),
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

const optionNames = () => screen.getAllByRole("radio").map((r) => r.textContent);

async function startQuiz() {
  await userEvent.click(await screen.findByRole("button", { name: "Practice: 2 questions" }));
}

describe("TopicPage", () => {
  afterEach(() => vi.restoreAllMocks());

  it("shows the lesson as Markdown before the quiz", async () => {
    fakeApi();
    renderPage();

    expect(await screen.findByRole("heading", { name: "Present simple" })).toBeInTheDocument();
    expect(screen.getByText("-s", { selector: "strong" })).toBeInTheDocument();
    expect(screen.getByRole("table")).toBeInTheDocument();
    expect(screen.queryByRole("radio")).not.toBeInTheDocument();
  });

  it("asks one question at a time, shows the graded answer, then a summary", async () => {
    const { answers } = fakeApi();
    renderPage();
    await startQuiz();

    // Question 1: multiple choice, answered wrong.
    expect(screen.getByText("1 / 2")).toBeInTheDocument();
    expect(screen.getByText("My brother ___ coffee every morning.")).toBeInTheDocument();
    expect(screen.queryByText(/She ___ to school/)).not.toBeInTheDocument();
    const check = screen.getByRole("button", { name: "Check" });
    expect(check).toBeDisabled();
    await userEvent.click(screen.getByRole("radio", { name: "drink" }));
    expect(screen.getByRole("radio", { name: "drink" })).toHaveAttribute("aria-checked", "true");
    await userEvent.click(check);

    const wrong = await screen.findByRole("status");
    expect(wrong).toHaveTextContent("Not quite");
    expect(wrong).toHaveTextContent("Answer: drinks");
    // The explanation is Markdown.
    expect(within(wrong).getByText("-s", { selector: "strong" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /drinks/ })).toContainElement(
      screen.getByLabelText("Correct answer"),
    );
    // Answered: the options are locked.
    for (const radio of screen.getAllByRole("radio")) expect(radio).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Next" }));

    // Question 2: fill in the blank, answered right (Enter submits).
    expect(screen.getByText("2 / 2")).toBeInTheDocument();
    await userEvent.type(
      screen.getByRole("textbox", { name: /She ___ to school/ }),
      " Goes {Enter}",
    );
    const right = await screen.findByRole("status");
    expect(right).toHaveTextContent("Correct");
    expect(right).not.toHaveTextContent("Answer:");

    await userEvent.click(screen.getByRole("button", { name: "See results" }));

    expect(screen.getByRole("heading", { name: "1 of 2 correct" })).toBeInTheDocument();
    expect(screen.getByText("drink → drinks")).toBeInTheDocument();
    expect(answers).toEqual([
      { id: 11, answer: "drink" },
      { id: 12, answer: " Goes " },
    ]);

    // Try again starts over at question 1.
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(screen.getByText("1 / 2")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Check" })).toBeDisabled();
  });

  it("shuffles the options every time the quiz starts", async () => {
    fakeApi();
    // Math.random() = 0 makes Fisher–Yates rotate the list left by one.
    vi.spyOn(Math, "random").mockReturnValue(0);
    renderPage();
    await startQuiz();

    expect(optionNames()).toEqual(["drinks", "drinking", "is drink", "drink"]);

    // Back to the lesson, then start again: shuffled afresh.
    vi.spyOn(Math, "random").mockReturnValue(0.99);
    await userEvent.click(screen.getByRole("radio", { name: "drinks" }));
    await userEvent.click(screen.getByRole("button", { name: "Check" }));
    await userEvent.click(await screen.findByRole("button", { name: "Next" }));
    await userEvent.type(screen.getByRole("textbox"), "goes{Enter}");
    await userEvent.click(await screen.findByRole("button", { name: "See results" }));
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));

    expect(optionNames()).toEqual(["drink", "drinks", "drinking", "is drink"]);
  });

  it("keeps the question when the answer cannot be checked", async () => {
    fakeApi({ answerStatus: 500 });
    renderPage();
    await startQuiz();

    await userEvent.click(screen.getByRole("radio", { name: "drinks" }));
    await userEvent.click(screen.getByRole("button", { name: "Check" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("Couldn’t check your answer");
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Check" })).toBeEnabled();
  });

  it("says when the topic does not exist", async () => {
    fakeApi();
    renderPage("no-such-topic");

    expect(await screen.findByRole("heading", { name: "Topic not found" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "All topics" })).toHaveAttribute("href", "/grammar");
  });
});
