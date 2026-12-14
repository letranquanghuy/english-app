import { describe, expect, it, vi } from "vitest";

import { api, HttpError, unwrap } from "./api";

async function getMe(response: Response) {
  vi.mocked(fetch).mockResolvedValue(response);
  return unwrap(await api.GET("/api/v1/me"));
}

describe("unwrap", () => {
  it("returns the data of a 2xx response", async () => {
    const user = { id: 1, email: "a@example.com", name: "A", avatarUrl: "" };
    await expect(getMe(Response.json(user))).resolves.toEqual(user);
  });

  it("throws the API's error code and message", async () => {
    const body = { error: { code: "unauthenticated", message: "Sign in required." } };
    const error = await getMe(Response.json(body, { status: 401 })).catch((e: unknown) => e);

    expect(error).toBeInstanceOf(HttpError);
    expect(error).toMatchObject({
      status: 401,
      code: "unauthenticated",
      message: "Sign in required.",
    });
  });

  it.each([
    ["an empty body", new Response(null, { status: 502, headers: { "Content-Length": "0" } })],
    ["a non-JSON body", new Response("Bad Gateway", { status: 502 })],
  ])("throws HttpError for %s (e.g. from a proxy)", async (_, response) => {
    const error = await getMe(response).catch((e: unknown) => e);

    expect(error).toBeInstanceOf(HttpError);
    expect(error).toMatchObject({ status: 502, code: "unknown", message: "HTTP 502" });
  });
});
