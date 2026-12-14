import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { diffWords, words } from "./diff";
import { DiffView } from "./DiffView";

describe("words", () => {
  it("drops punctuation and quotes but keeps apostrophes inside words", () => {
    expect(words("“Don’t say ‘no’,” she said... It's well-known!")).toEqual([
      "Don’t",
      "say",
      "no",
      "she",
      "said",
      "It's",
      "well",
      "known",
    ]);
    expect(words("  ?! ")).toEqual([]);
  });
});

describe("diffWords", () => {
  const sentence = "It's very cold today.";

  it("finds nothing wrong when only case, punctuation and apostrophes differ", () => {
    expect(diffWords(sentence, "it’s VERY cold today")).toEqual([
      { kind: "same", text: "it’s VERY cold today" },
    ]);
  });

  it("marks a wrong word with what it should be", () => {
    expect(diffWords(sentence, "It's very old today.")).toEqual([
      { kind: "same", text: "It's very" },
      { kind: "wrong", typed: "old", expected: "cold" },
      { kind: "same", text: "today" },
    ]);
  });

  it("marks missing words", () => {
    expect(diffWords(sentence, "It's cold")).toEqual([
      { kind: "same", text: "It's" },
      { kind: "missing", expected: "very" },
      { kind: "same", text: "cold" },
      { kind: "missing", expected: "today" },
    ]);
  });

  it("marks extra words", () => {
    expect(diffWords(sentence, "Yes, it's very very cold today")).toEqual([
      { kind: "extra", typed: "Yes" },
      { kind: "same", text: "it's very" },
      { kind: "extra", typed: "very" },
      { kind: "same", text: "cold today" },
    ]);
  });

  it("treats a dropped apostrophe as a wrong word, as the server does", () => {
    expect(diffWords(sentence, "Its very cold today")).toEqual([
      { kind: "wrong", typed: "Its", expected: "It's" },
      { kind: "same", text: "very cold today" },
    ]);
  });

  it("shows everything as missing for an empty answer", () => {
    expect(diffWords(sentence, "")).toEqual([
      { kind: "missing", expected: "It's very cold today" },
    ]);
  });
});

describe("DiffView", () => {
  it("highlights wrong, missing and extra words", () => {
    const { container } = render(
      <DiffView expected="I have a black cat." typed="I has a cat cat" />,
    );
    const answer = screen.getByLabelText("Your answer, compared");

    // Screen readers get the kind of each mistake as text.
    expect(answer).toHaveTextContent(
      "I wrong: has should be: have a missing: black cat extra: cat",
    );

    const wrong = container.querySelector('[data-kind="wrong"]');
    expect(wrong?.querySelector("del")).toHaveTextContent("has");
    expect(wrong?.querySelector("del")).toHaveClass("text-error", "line-through");
    expect(wrong?.querySelector("ins")).toHaveTextContent("have");
    expect(wrong?.querySelector("ins")).toHaveClass("text-success");

    const missing = container.querySelector('[data-kind="missing"]');
    expect(missing?.tagName).toBe("INS");
    expect(missing).toHaveTextContent("black");
    expect(missing).toHaveClass("text-success", "border-dashed");

    const extra = container.querySelectorAll('[data-kind="extra"]');
    expect(extra).toHaveLength(1);
    expect(extra[0].tagName).toBe("DEL");
    expect(extra[0]).toHaveTextContent("cat");
    expect(extra[0]).toHaveClass("text-error", "line-through");
  });

  it("highlights nothing when the words match", () => {
    const { container } = render(<DiffView expected="I have a cat." typed="i have a CAT" />);

    expect(screen.getByLabelText("Your answer, compared")).toHaveTextContent(/^i have a CAT$/);
    expect(container.querySelectorAll("[data-kind]")).toHaveLength(0);
  });
});
