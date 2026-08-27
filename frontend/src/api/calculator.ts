import { API_BASE_URL } from "../config/env";
import type {
  ApiErrorResponse,
  CalculateRequest,
  CalculateResponse,
} from "../types/calculator";

/**
 * Throw when the backend responds with a non-2xx status.
 * Importantly, this is distinct from a network/parsing error,
 * which are handled by the fetch implementation. Helps
 * differentiate between network issues and API errors.
 */
export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

/**
 * Calls POST /api/calculate.
 * @param request - operation and operands
 * @param signal An optional abort signal to cancel the request. If provided, the request can be cancelled, e.g. component unmounts or user changes input before calculation completes.
 * @throws {ApiError} If the backend responds with a non-2xx status.
 * @throws {Error} If the request fails due to network issues or parsing errors.
 * @returns The calculation response.
 */
export async function calculate(
  request: CalculateRequest,
  signal?: AbortSignal,
): Promise<CalculateResponse> {
  let response: Response;

  // Make the POST request
  try {
    response = await fetch(`${API_BASE_URL}/api/calculate`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(request),
      signal,
    });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      throw error;
    }
    throw new Error("Could not connect to the calculator service.");
  }

  // Check for non-2xx status
  if (!response.ok) {
    const body = (await safeJson(response)) as ApiErrorResponse | null;
    throw new ApiError(
      body?.error ?? `Request failed with status ${response.status}`,
      response.status,
    );
  }

  return (await response.json()) as CalculateResponse;
}

/**
 * Safely parses JSON from a response, returning null if parsing fails.
 * @param response The response to parse.
 * @returns The parsed JSON or null if parsing fails.
 */
async function safeJson(response: Response): Promise<unknown | null> {
  try {
    return await response.json();
  } catch {
    return null;
  }
}
