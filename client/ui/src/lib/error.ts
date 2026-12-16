import { WebsocketApiError } from "@/errors/api";

/**
 * Extract a readable message string from an unknown error value.
 */
export function getErrorMessage(
  error: unknown,
  fallback = "Unknown error",
): string {
  if (typeof error === "string") {
    const trimmed = error.trim();
    return trimmed.length > 0 ? trimmed : fallback;
  }

  if (error instanceof WebsocketApiError) {
    const cause = String(error.apiError?.cause ?? "").trim();
    if (cause.length > 0) return cause;
  }

  if (error instanceof Error) {
    const trimmed = error.message.trim();
    return trimmed.length > 0 ? trimmed : fallback;
  }

  if (typeof error === "object" && error !== null) {
    const record = error as Record<string, unknown>;
    for (const key of ["message", "error", "cause"] as const) {
      const value = record[key];
      if (typeof value === "string" && value.trim().length > 0) {
        return value.trim();
      }
    }
  }

  return fallback;
}
