import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";

import { meQuery } from "@/features/auth/queries";
import { isUnauthenticated } from "@/lib/api";

// Layout for pages that need a signed-in user: sends everyone else to /sign-in.
export const Route = createFileRoute("/_authed")({
  beforeLoad: async ({ context }) => {
    try {
      return { user: await context.queryClient.ensureQueryData(meQuery) };
    } catch (error) {
      if (isUnauthenticated(error)) throw redirect({ to: "/sign-in" });
      throw error;
    }
  },
  component: Outlet,
});
