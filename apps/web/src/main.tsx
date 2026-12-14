import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { HttpError, isUnauthenticated } from "@/lib/api";

import "./index.css";
import { routeTree } from "./routeTree.gen";

// The session expired or was revoked mid-use: start over at sign-in.
const onError = (error: unknown) => {
  if (isUnauthenticated(error)) {
    queryClient.clear();
    void router.navigate({ to: "/sign-in" });
  }
};

const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError }),
  mutationCache: new MutationCache({ onError }),
  defaultOptions: {
    queries: {
      // Retrying a 4xx gives the same answer; retry only network/5xx errors.
      retry: (failures, error) =>
        !(error instanceof HttpError && error.status < 500) && failures < 3,
    },
  },
});

const router = createRouter({
  routeTree,
  context: { queryClient },
  // Let TanStack Query decide when data is stale.
  defaultPreloadStaleTime: 0,
  Wrap: ({ children }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  ),
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
);
