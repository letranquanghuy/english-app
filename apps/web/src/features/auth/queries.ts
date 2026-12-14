import { queryOptions } from "@tanstack/react-query";

import { api, unwrap } from "@/lib/api";

export const meQuery = queryOptions({
  queryKey: ["me"],
  queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/me", { signal })),
});
