import { createFileRoute } from "@tanstack/react-router";

import { Button } from "@/components/ui/button";

export const Route = createFileRoute("/sign-in")({
  component: SignInPage,
});

function SignInPage() {
  return (
    <div className="flex flex-1 flex-col justify-center gap-10 px-2">
      <div className="space-y-3">
        <h1 className="font-serif text-4xl">English Foundation</h1>
        <p className="text-lg text-muted-foreground">
          Learn the most useful English words first, a few minutes a day.
        </p>
      </div>
      <Button asChild size="lg">
        {/* A full page load: the API redirects the browser to Google. */}
        <a href="/api/v1/auth/google/login">Sign in with Google</a>
      </Button>
    </div>
  );
}
