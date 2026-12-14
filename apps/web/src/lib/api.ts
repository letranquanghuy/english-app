import { createApiClient, type ApiError } from "@english-app/api-client";

// The API is served from the same origin as the web app: Vite proxies /api in
// development and the web host proxies it in production (AGENTS.md §7.5).
// An absolute base URL also works where fetch rejects relative URLs (tests).
export const api = createApiClient({ baseUrl: window.location.origin });

/** A non-2xx response from the API. */
export class HttpError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(response: Response, body: unknown) {
    // Our API always sends { error: { code, message } }; a proxy in between
    // may send an empty or non-JSON body instead.
    const detail = (body as Partial<ApiError> | undefined)?.error;
    const valid = typeof detail?.message === "string" && typeof detail.code === "string";
    super(valid ? detail.message : `HTTP ${response.status}`);
    this.name = "HttpError";
    this.status = response.status;
    this.code = valid ? detail.code : "unknown";
  }
}

/** Returns the data of an API call, or throws HttpError for a non-2xx response. */
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (!result.response.ok) throw new HttpError(result.response, result.error);
  return result.data as T;
}

export function isUnauthenticated(error: unknown): boolean {
  return error instanceof HttpError && error.status === 401;
}
