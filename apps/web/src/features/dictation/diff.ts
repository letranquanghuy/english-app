import { diffArrays } from "diff";

/**
 * One piece of a word diff, in sentence order: words typed right, a run of
 * wrong words (what was typed and what it should be), words left out, or
 * words that should not be there.
 */
export type Segment =
  | { kind: "same"; text: string }
  | { kind: "wrong"; typed: string; expected: string }
  | { kind: "missing"; expected: string }
  | { kind: "extra"; typed: string };

const apostrophes = /[’‘ʼ]/g;
// Same rule as the server's grading (dictation.Words): anything but letters,
// digits and apostrophes separates words; apostrophes at a word's edges are
// quotes, not part of it.
const separators = /[^\p{L}\p{N}'’‘ʼ]+/u;
const edgeQuotes = /^['’‘ʼ]+|['’‘ʼ]+$/g;

/** The words of s as written (punctuation dropped). */
export function words(s: string): string[] {
  return s
    .split(separators)
    .map((w) => w.replace(edgeQuotes, ""))
    .filter((w) => w !== "");
}

/** How a word is compared: case and apostrophe style don't matter. */
function key(word: string): string {
  return word.toLowerCase().replace(apostrophes, "'");
}

/**
 * Word-level diff of what was typed against the sentence. A run of removed
 * words next to a run of added ones is one "wrong" segment.
 */
export function diffWords(expected: string, typed: string): Segment[] {
  const changes = diffArrays(words(expected), words(typed), {
    comparator: (a, b) => key(a) === key(b),
  });
  const segments: Segment[] = [];
  for (let i = 0; i < changes.length; i++) {
    const change = changes[i];
    const text = change.value.join(" ");
    const next = changes[i + 1] as (typeof changes)[number] | undefined;
    if ((change.removed && next?.added) || (change.added && next?.removed)) {
      const nextText = next.value.join(" ");
      segments.push(
        change.removed
          ? { kind: "wrong", typed: nextText, expected: text }
          : { kind: "wrong", typed: text, expected: nextText },
      );
      i++;
    } else if (change.removed) {
      segments.push({ kind: "missing", expected: text });
    } else if (change.added) {
      segments.push({ kind: "extra", typed: text });
    } else {
      // Common words come from the typed text: show what the user wrote.
      segments.push({ kind: "same", text });
    }
  }
  return segments;
}
