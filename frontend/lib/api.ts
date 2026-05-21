const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

interface RequestOptions extends RequestInit {
  params?: Record<string, string>;
}

export interface ApiError {
  error: string;
  code: string;
  status: number;
}

// Token Storage Helpers
export const getAccessToken = (): string | null => {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("sttar_access_token");
};

export const setAccessToken = (token: string) => {
  if (typeof window !== "undefined") {
    localStorage.setItem("sttar_access_token", token);
  }
};

export const getRefreshToken = (): string | null => {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("sttar_refresh_token");
};

export const setRefreshToken = (token: string) => {
  if (typeof window !== "undefined") {
    localStorage.setItem("sttar_refresh_token", token);
  }
};

export const getUserData = (): any | null => {
  if (typeof window === "undefined") return null;
  const user = localStorage.getItem("sttar_user");
  return user ? JSON.parse(user) : null;
};

export const setUserData = (user: any) => {
  if (typeof window !== "undefined") {
    localStorage.setItem("sttar_user", JSON.stringify(user));
  }
};

export const clearAuth = () => {
  if (typeof window !== "undefined") {
    localStorage.removeItem("sttar_access_token");
    localStorage.removeItem("sttar_refresh_token");
    localStorage.removeItem("sttar_user");
  }
};

let isRefreshing = false;
let refreshSubscribers: ((token: string) => void)[] = [];

const onRefreshed = (token: string) => {
  refreshSubscribers.map((callback) => callback(token));
  refreshSubscribers = [];
};

const addRefreshSubscriber = (callback: (token: string) => void) => {
  refreshSubscribers.push(callback);
};

// Global Fetch Wrapper
export async function apiRequest<T>(endpoint: string, options: RequestOptions = {}): Promise<T> {
  const url = new URL(`${API_URL}${endpoint}`);
  
  if (options.params) {
    Object.keys(options.params).forEach((key) =>
      url.searchParams.append(key, options.params![key])
    );
  }

  const headers = new Headers(options.headers || {});
  if (!headers.has("Content-Type") && !(options.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }

  const token = getAccessToken();
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const config: RequestInit = {
    ...options,
    headers,
  };

  const response = await fetch(url.toString(), config);

  if (response.ok) {
    if (response.status === 204) {
      return {} as T;
    }
    return response.json() as Promise<T>;
  }

  // Handle Token Expiry and automatic refresh
  if (response.status === 401 && getRefreshToken()) {
    const errorData = await response.json().catch(() => ({}));
    if (errorData.code === "INVALID_TOKEN" || errorData.code === "UNAUTHORIZED") {
      if (!isRefreshing) {
        isRefreshing = true;
        try {
          const newTokens = await refreshAuthTokens();
          isRefreshing = false;
          onRefreshed(newTokens.access_token);
        } catch (refreshErr) {
          isRefreshing = false;
          clearAuth();
          if (typeof window !== "undefined") {
            window.location.href = "/auth/login?expired=true";
          }
          throw {
            error: "Session expired",
            code: "SESSION_EXPIRED",
            status: 401,
          } as ApiError;
        }
      }

      // Return a promise that resolves once the token is refreshed and the request retried
      return new Promise<T>((resolve, reject) => {
        addRefreshSubscriber(async (newToken) => {
          try {
            headers.set("Authorization", `Bearer ${newToken}`);
            const retryResp = await fetch(url.toString(), { ...options, headers });
            if (retryResp.ok) {
              resolve(retryResp.json());
            } else {
              const err = await retryResp.json().catch(() => ({}));
              reject({
                error: err.error || "Retry failed",
                code: err.code || "RETRY_FAILED",
                status: retryResp.status,
              } as ApiError);
            }
          } catch (err: any) {
            reject({
              error: err.message || "Network error",
              code: "NETWORK_ERROR",
              status: 500,
            } as ApiError);
          }
        });
      });
    }
  }

  // Parse error message
  const errBody = await response.json().catch(() => ({}));
  throw {
    error: errBody.error || "An unexpected error occurred",
    code: errBody.code || "UNKNOWN_ERROR",
    status: response.status,
  } as ApiError;
}

// Background Token Refresher
async function refreshAuthTokens(): Promise<{ access_token: string; refresh_token: string }> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    throw new Error("No refresh token available");
  }

  const response = await fetch(`${API_URL}/auth/refresh`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ refresh_token: refreshToken }),
  });

  if (!response.ok) {
    throw new Error("Refresh failed");
  }

  const data = await response.json();
  setAccessToken(data.tokens.access_token);
  setRefreshToken(data.tokens.refresh_token);
  return data.tokens;
}
