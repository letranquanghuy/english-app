import { createFileRoute, redirect } from "@tanstack/react-router";

// Vocabulary is the only module so far.
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    throw redirect({ to: "/vocab" });
  },
});
