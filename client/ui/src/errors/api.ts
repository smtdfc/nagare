export type ApiErrorKind =
  | "business"
  | "http"
  | "network"
  | "timeout"
  | "cancelled"
  | "invalid_response"
  | "unknown";

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly kind: ApiErrorKind,
    public readonly status?: number,
    public readonly cause?: unknown,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export class WebsocketApiError<D extends { cause: string }> extends Error {
  constructor(public apiError: D) {
    super(`${apiError.cause}`);
  }
}
