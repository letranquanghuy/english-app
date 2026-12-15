import type { DictationItem, DictationNext } from "@english-app/api-client";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { renderApp } from "@/test/renderApp";

const items: DictationItem[] = [
  { id: 1, level: 1, text: "I have a cat." },
  { id: 2, level: 1, text: "She is my sister." },
  { id: 3, level: 2, text: "My father goes to work by train." },
];

/**
 * Fakes the API for a signed-in user. /dictation/next returns the first
 * sentence (of the level) not answered right yet; answers are graded by
 * comparing lowercase words.
 */
function fakeApi() {
  const right = new Set<number>();
  const requests: string[] = [];
  vi.mocked(fetch).mockImplementation(async (input) => {
    const req = input as Request;
    const url = new URL(req.url);
    requests.push(`${req.method} ${url.pathname}${url.search}`);
    if (url.pathname === "/api/v1/me") {
      return Response.json({ id: 1, email: "a@example.com", name: "A", avatarUrl: "" });
    }
    if (url.pathname === "/api/v1/dictation/next") {
      const level = Number(url.searchParams.get("level")) || undefined;
      const left = items.filter((it) => !right.has(it.id) && (!level || it.level === level));
      const body: DictationNext = {
        item: left[0] ?? null,
        levels: [1, 2].map((l) => ({
          level: l,
          itemCount: items.filter((it) => it.level === l).length,
          correctCount: items.filter((it) => it.level === l && right.has(it.id)).length,
        })),
      };
      return Response.json(body);
    }
    const id = Number(/\/dictation\/items\/(\d+)\/answer$/.exec(url.pathname)?.[1]);
    const item = items.find((it) => it.id === id);
    if (item) {
      const { answer } = (await req.json()) as { answer: string };
      const norm = (s: string) =>
        s
          .toLowerCase()
          .replace(/[^a-z' ]/g, "")
          .trim();
      const correct = norm(answer) === norm(item.text);
      if (correct) right.add(id);
      return Response.json({ correct, text: item.text });
    }
    return Response.json({ error: { code: "not_found", message: url.pathname } }, { status: 404 });
  });
  return { requests };
}

describe("DictationSession", () => {
  const speak = vi.fn();
  beforeEach(() => {
    // jsdom has no Web Speech API.
    Object.assign(window, {
      speechSynthesis: { speak, cancel: vi.fn() },
      SpeechSynthesisUtterance: class {
        lang = "";
        rate = 1;
        text: string;
        constructor(text: string) {
          this.text = text;
        }
      },
    });
  });
  afterEach(() => {
    speak.mockReset();
    Reflect.deleteProperty(window, "speechSynthesis");
    Reflect.deleteProperty(window, "SpeechSynthesisUtterance");
  });

  it("plays the sentence without showing it, at the chosen speed", async () => {
    fakeApi();
    renderApp("/dictation");
    const play = await screen.findByRole("button", { name: "Play the sentence" });
    expect(screen.queryByText("I have a cat.")).not.toBeInTheDocument();

    await userEvent.click(play);
    await userEvent.click(screen.getByRole("radio", { name: "0.75×" }));
    await userEvent.click(play);

    expect(speak).toHaveBeenNthCalledWith(
      1,
      expect.objectContaining({ text: "I have a cat.", lang: "en-US", rate: 1 }),
    );
    expect(speak).toHaveBeenNthCalledWith(2, expect.objectContaining({ rate: 0.75 }));
    expect(screen.getByRole("radio", { name: "0.75×" })).toBeChecked();
  });

  it("shows the sentence and a word diff after a wrong answer, then moves on", async () => {
    const { requests } = fakeApi();
    renderApp("/dictation");
    const input = await screen.findByRole("textbox", { name: "What you heard" });

    await userEvent.type(input, "I has a cat{Enter}");

    const status = await screen.findByRole("status");
    expect(status).toHaveTextContent("Not quite");
    expect(status).toHaveTextContent("I have a cat.");
    expect(within(status).getByLabelText("Your answer, compared")).toHaveTextContent(
      "I wrong: has should be: have a cat",
    );
    expect(requests).toContain("POST /api/v1/dictation/items/1/answer");
    expect(input).toHaveAttribute("readonly");

    // Still not right: the fake API serves the same sentence again, afresh.
    await userEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(await screen.findByRole("button", { name: "Check" })).toBeDisabled();
    const again = screen.getByRole("textbox", { name: "What you heard" });
    expect(again).toHaveValue("");

    await userEvent.type(again, "i have a cat");
    await userEvent.click(screen.getByRole("button", { name: "Check" }));
    expect(await screen.findByRole("status")).toHaveTextContent("Correct");
    expect(screen.queryByLabelText("Your answer, compared")).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Next" }));
    await userEvent.click(await screen.findByRole("button", { name: "Play the sentence" }));
    expect(speak).toHaveBeenLastCalledWith(expect.objectContaining({ text: "She is my sister." }));
    expect(screen.getByRole("radio", { name: /Level 1/ })).toHaveTextContent("1 / 2");
  });

  it("asks the API for the chosen level, and says when a level is done", async () => {
    const { requests } = fakeApi();
    renderApp("/dictation");
    expect(await screen.findByRole("radio", { name: /Level 1/ })).toBeChecked();

    await userEvent.click(screen.getByRole("radio", { name: /Level 2/ }));
    expect(screen.getByRole("radio", { name: /Level 2/ })).toBeChecked();
    expect(requests).toContain("GET /api/v1/dictation/next?level=2");

    await userEvent.type(
      await screen.findByRole("textbox", { name: "What you heard" }),
      "My father goes to work by train{Enter}",
    );
    expect(await screen.findByRole("status")).toHaveTextContent("Correct");
    await userEvent.click(screen.getByRole("button", { name: "Next" }));

    expect(await screen.findByRole("heading", { name: "Level 2 done" })).toBeInTheDocument();
  });

  it("explains when the browser cannot speak", async () => {
    Reflect.deleteProperty(window, "speechSynthesis");
    fakeApi();
    renderApp("/dictation");

    expect(
      await screen.findByRole("heading", { name: "Your browser can’t read sentences aloud" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });
});
