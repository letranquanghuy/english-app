import { queryOptions } from "@tanstack/react-query";

import { api, unwrap } from "@/lib/api";

export const meQuery = queryOptions({
  queryKey: ["me"],
  queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/me", { signal })),
});

/** Deletes the session on the server and clears the session cookie. */
export async function signOut(): Promise<void> {
  unwrap(await api.POST("/api/v1/auth/logout"));
}
