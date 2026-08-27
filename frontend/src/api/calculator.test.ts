import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, calculate } from "./calculator";

function mockFetchOnce(body: unknown, status = 200) {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue({
      ok: status >= 200 && status < 300,
      status,
      json: async () => body,
    }),
  );
}

describe("calculate", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("returns the parsed result on a successful response", async () => {
    mockFetchOnce({ result: 8 });

    const response = await calculate({ operation: "add", a: 5, b: 3 });

    expect(response).toEqual({ result: 8 });
  });

  it("sends the request body and correct method/headers", async () => {
    mockFetchOnce({ result: 8 });

    await calculate({ operation: "add", a: 5, b: 3 });

    expect(fetch).toHaveBeenCalledWith(
      expect.stringContaining("/api/calculate"),
      expect.objectContaining({
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ operation: "add", a: 5, b: 3 }),
      }),
    );
  });

  it("throws ApiError with the backend's message on a non-2xx response", async () => {
    mockFetchOnce({ error: "division by zero" }, 400);

    await expect(
      calculate({ operation: "divide", a: 5, b: 0 }),
    ).rejects.toMatchObject({
      name: "ApiError",
      message: "division by zero",
      status: 400,
    });
  });

  it("throws ApiError instances specifically, so callers can distinguish error types", async () => {
    mockFetchOnce({ error: "division by zero" }, 400);

    await expect(
      calculate({ operation: "divide", a: 5, b: 0 }),
    ).rejects.toBeInstanceOf(ApiError);
  });

  it("throws a plain Error when the network request fails entirely", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockRejectedValue(new TypeError("Failed to fetch")),
    );

    await expect(calculate({ operation: "add", a: 1, b: 1 })).rejects.toThrow(
      /could not connect to the calculator service/i,
    );
  });

  it("propagates AbortError as-is, without wrapping it in the generic network error", async () => {
    const abortError = new DOMException(
      "The operation was aborted",
      "AbortError",
    );
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(abortError));

    await expect(calculate({ operation: "add", a: 1, b: 1 })).rejects.toBe(
      abortError,
    );
  });

  it("falls back to a generic message when an error response body isn't valid JSON", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
        json: async () => {
          throw new SyntaxError("Unexpected end of JSON input");
        },
      }),
    );

    await expect(
      calculate({ operation: "add", a: 1, b: 1 }),
    ).rejects.toMatchObject({
      name: "ApiError",
      message: "Request failed with status 500",
      status: 500,
    });
  });
});
