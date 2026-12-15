import { useMutation, useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { LogOut } from "lucide-react";

import { Button } from "@/components/ui/button";
import { meQuery, signOut } from "@/features/auth/queries";

/** The signed-in user, and signing out. */
export function AccountPage() {
  // Loaded by the _authed layout before this page renders.
  const { data: user } = useSuspenseQuery(meQuery);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation({
    mutationFn: signOut,
    onSuccess: async () => {
      queryClient.clear();
      await navigate({ to: "/sign-in" });
    },
  });

  return (
    <div className="flex flex-1 flex-col gap-6">
      <h1 className="text-base font-medium">Account</h1>
      <section className="flex items-center gap-4 rounded-xl border bg-surface p-4">
        {user.avatarUrl ? (
          <img
            src={user.avatarUrl}
            alt=""
            referrerPolicy="no-referrer"
            className="size-12 shrink-0 rounded-full"
          />
        ) : (
          <span
            aria-hidden
            className="flex size-12 shrink-0 items-center justify-center rounded-full bg-muted text-lg font-medium"
          >
            {user.name.charAt(0).toUpperCase()}
          </span>
        )}
        <div className="min-w-0">
          <p className="truncate font-medium">{user.name}</p>
          <p className="truncate text-sm text-muted-foreground">{user.email}</p>
        </div>
      </section>
      <Button
        variant="outline"
        size="lg"
        disabled={logout.isPending}
        onClick={() => logout.mutate()}
      >
        <LogOut aria-hidden />
        Sign out
      </Button>
      {logout.isError && (
        <p role="alert" className="text-sm text-error">
          Couldn’t sign out. Please try again.
        </p>
      )}
    </div>
  );
}
