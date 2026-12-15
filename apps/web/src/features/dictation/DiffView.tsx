import { Fragment } from "react";

import { cn } from "@/lib/utils";

import { diffWords, type Segment } from "./diff";

// Typed words that are wrong or extra: struck through in error red. The right
// words (instead of a wrong one, or left out) in success green; left-out
// words also get a dashed box, as a gap that was not filled.
const typedWrong = "text-error line-through decoration-2";
const shouldBe = "font-semibold text-success no-underline";
const missing = "rounded-md border border-dashed border-success px-1";

/**
 * What the user typed, word by word against the sentence: right words plain,
 * wrong, missing and extra words highlighted. Punctuation and case are
 * ignored, as in grading.
 */
export function DiffView({ expected, typed }: { expected: string; typed: string }) {
  const segments = diffWords(expected, typed);
  return (
    <div className="space-y-3">
      <p className="font-serif text-lg leading-loose" aria-label="Your answer, compared">
        {segments.map((s, i) => (
          <Fragment key={i}>
            {i > 0 && " "}
            <SegmentView segment={s} />
          </Fragment>
        ))}
      </p>
      <Legend />
    </div>
  );
}

function SegmentView({ segment: s }: { segment: Segment }) {
  switch (s.kind) {
    case "same":
      return <span>{s.text}</span>;
    case "wrong":
      return (
        <span data-kind="wrong">
          <del className={typedWrong}>
            <span className="sr-only">wrong: </span>
            {s.typed}
          </del>{" "}
          <ins className={shouldBe}>
            <span className="sr-only">should be: </span>
            {s.expected}
          </ins>
        </span>
      );
    case "missing":
      return (
        <ins data-kind="missing" className={cn(shouldBe, missing)}>
          <span className="sr-only">missing: </span>
          {s.expected}
        </ins>
      );
    case "extra":
      return (
        <del data-kind="extra" className={typedWrong}>
          <span className="sr-only">extra: </span>
          {s.typed}
        </del>
      );
  }
}

function Legend() {
  return (
    <ul
      aria-hidden
      className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground [&_li]:flex [&_li]:items-baseline [&_li]:gap-1.5"
    >
      <li>
        <span className={typedWrong}>abc</span>
        <span className={shouldBe}>xyz</span>
        wrong
      </li>
      <li>
        <span className={cn(shouldBe, missing)}>xyz</span>
        missing
      </li>
      <li>
        <span className={typedWrong}>abc</span>
        extra
      </li>
    </ul>
  );
}
