import { createFileRoute, redirect } from "@tanstack/react-router";

// Vocabulary is the first module; the tab bar leads to the others.
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    throw redirect({ to: "/vocab" });
  },
});
