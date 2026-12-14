import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { vocabCard } from "@/test/fixtures";

import { Flashcard } from "./Flashcard";

describe("Flashcard", () => {
  afterEach(() => {
    Reflect.deleteProperty(window, "speechSynthesis");
    Reflect.deleteProperty(window, "SpeechSynthesisUtterance");
  });

  it("shows the word and IPA, and hides the meaning until tapped", async () => {
    render(<Flashcard card={vocabCard(1, "time")} onRate={vi.fn()} />);

    expect(screen.getByRole("heading", { name: "time" })).toBeInTheDocument();
    expect(screen.getByText("/taɪm/")).toBeInTheDocument();
    expect(screen.queryByText("thời gian")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Good" })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Tap to show meaning" }));

    expect(screen.getByText("thời gian")).toBeInTheDocument();
    expect(screen.getByText("What time is it?")).toBeInTheDocument();
    expect(screen.getByText("Mấy giờ rồi?")).toBeInTheDocument();
  });

  it.each([
    ["Again", 1],
    ["Hard", 2],
    ["Good", 3],
    ["Easy", 4],
  ])("rates %s as %i", async (label, rating) => {
    const onRate = vi.fn();
    render(<Flashcard card={vocabCard(1, "time")} onRate={onRate} />);

    await userEvent.click(screen.getByRole("button", { name: "Tap to show meaning" }));
    await userEvent.click(screen.getByRole("button", { name: label }));

    expect(onRate).toHaveBeenCalledExactlyOnceWith(rating);
  });

  it("pronounces the word with the Web Speech API", async () => {
    const speak = vi.fn();
    // jsdom has no Web Speech API.
    Object.assign(window, {
      speechSynthesis: { speak, cancel: vi.fn() },
      SpeechSynthesisUtterance: class {
        lang = "";
        text: string;
        constructor(text: string) {
          this.text = text;
        }
      },
    });
    render(<Flashcard card={vocabCard(1, "time")} onRate={vi.fn()} />);

    await userEvent.click(screen.getByRole("button", { name: "Pronounce “time”" }));

    expect(speak).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ text: "time", lang: "en-US" }),
    );
  });

  it("hides the speak button when the browser cannot speak", () => {
    render(<Flashcard card={vocabCard(1, "time")} onRate={vi.fn()} />);

    expect(screen.queryByRole("button", { name: /Pronounce/ })).not.toBeInTheDocument();
  });
});
