import axios, { AxiosInstance, AxiosRequestConfig } from "axios";
import { getCurrentGateway } from "./gateway";
import { getAuthToken } from "./auth";
import { ApiResponse, Method } from "@nagare-app/dtos";
import { ApiError } from "@/errors/api";

let instancePromise: Promise<AxiosInstance> | null = null;

export async function getAxiosInstance() {
  if (!instancePromise) {
    instancePromise = (async () => {
      const token = await getAuthToken();
      const gatewayUrl = await getCurrentGateway();

      return axios.create({
        baseURL: gatewayUrl,
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
    })();
  }

  return instancePromise;
}

function isApiResponse<T>(data: unknown): data is ApiResponse<T> {
  return (
    typeof data === "object" &&
    data !== null &&
    typeof (data as { is_success?: unknown }).is_success === "boolean"
  );
}

function errorMessageOf(data: unknown, fallback: string): string {
  if (isApiResponse(data) && data.error) {
    const message = (data.error as { message?: unknown }).message;
    if (typeof message === "string" && message.trim().length > 0) {
      return message;
    }
  }
  return fallback;
}

export async function request<Req, Res>(
  method: Method,
  url: string,
  body?: Req,
  config?: AxiosRequestConfig<Req>,
): Promise<ApiResponse<Res>> {
  let data: unknown;

  try {
    const ins = await getAxiosInstance();
    const res = await ins.request<ApiResponse<Res>, any, Req>({
      ...config,
      method,
      url,
      data: body,
    });
    data = res.data;
  } catch (err) {
    throw toApiError(err);
  }

  if (!isApiResponse<Res>(data)) {
    throw new ApiError("Invalid response from server", "invalid_response");
  }

  if (!data.is_success) {
    throw new ApiError(errorMessageOf(data, "Request failed"), "business");
  }

  return data;
}

export function get<Res>(
  url: string,
  config?: AxiosRequestConfig,
): Promise<ApiResponse<Res>> {
  return request<unknown, Res>("GET", url, undefined, config);
}

export function post<Req, Res>(
  url: string,
  body: Req,
  config?: AxiosRequestConfig<Req>,
): Promise<ApiResponse<Res>> {
  return request<Req, Res>("POST", url, body, config);
}

export function put<Req, Res>(
  url: string,
  body: Req,
  config?: AxiosRequestConfig<Req>,
): Promise<ApiResponse<Res>> {
  return request<Req, Res>("PUT", url, body, config);
}

export function patch<Req, Res>(
  url: string,
  body: Req,
  config?: AxiosRequestConfig<Req>,
): Promise<ApiResponse<Res>> {
  return request<Req, Res>("PATCH", url, body, config);
}

export function del<Res>(
  url: string,
  config?: AxiosRequestConfig,
): Promise<ApiResponse<Res>> {
  return request<unknown, Res>("DELETE", url, undefined, config);
}

function toApiError(err: unknown): ApiError {
  if (err instanceof ApiError) return err;

  if (axios.isCancel(err)) {
    return new ApiError(
      "The request has been cancelled.",
      "cancelled",
      undefined,
      err,
    );
  }

  if (axios.isAxiosError(err)) {
    if (err.response) {
      const { status, data } = err.response;
      return new ApiError(
        errorMessageOf(data, `Server error (${status})`),
        "http",
        status,
        err,
      );
    }
    if (err.code === "ECONNABORTED" || err.code === "ETIMEDOUT") {
      return new ApiError("Request timed out", "timeout", undefined, err);
    }
    return new ApiError(
      "Unable to connect to the server",
      "network",
      undefined,
      err,
    );
  }

  return new ApiError(
    err instanceof Error ? err.message : "Unknown error",
    "unknown",
    undefined,
    err,
  );
}
