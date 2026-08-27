/**
 * Base URL for the API backend
 * Falls back to localhost:8000 if not set in environment
 */
export const API_BASE_URL: string =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";
