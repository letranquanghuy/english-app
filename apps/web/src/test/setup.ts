import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

// The API client keeps the global fetch it sees when it is created, so stub it
// before any test imports the app. Tests set responses with vi.mocked(fetch).
vi.stubGlobal("fetch", vi.fn());
// jsdom does not implement scrolling.
vi.stubGlobal("scrollTo", vi.fn());

afterEach(() => {
  cleanup();
  vi.mocked(fetch).mockReset();
});
