/**
 * httpClient — the single HTTP abstraction for the ArenaForge frontend.
 *
 * Features:
 *  - Attaches Bearer token + X-Tenant-ID + X-Request-ID on every request
 *  - Transparent JWT refresh on 401 (one retry)
 *  - Dispatches 'auth:expired' when refresh also fails
 *  - Dispatches 'api:error' with the structured APIError payload for GlobalErrorToast
 *  - Typed response bodies via generics — no `any`
 *
 * All feature services import `httpClient` from here.
 * Do NOT import axios directly in feature files.
 */
import axios, {
  AxiosInstance,
  AxiosRequestConfig,
  AxiosResponse,
  InternalAxiosRequestConfig,
} from 'axios';

// ── Storage keys — must match authApi.ts ─────────────────────────────────────
const TOKEN_KEY        = 'af_auth_token';
const REFRESH_TOKEN_KEY = 'af_auth_refresh_token';
const TENANT_ID_KEY    = 'af_tenant_id';

// ── API error shape — mirrors apierror.APIError in Go ────────────────────────
export interface ApiError {
  message: string;
  detail?: string;
  request_id?: string;
}

// ── Public interface ──────────────────────────────────────────────────────────
export interface HttpClient {
  get<T>(url: string, config?: AxiosRequestConfig): Promise<T>;
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T>;
  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T>;
  patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T>;
  delete<T>(url: string, config?: AxiosRequestConfig): Promise<T>;
}

// ── Factory ───────────────────────────────────────────────────────────────────
const createHttpClient = (): HttpClient => {
  const instance: AxiosInstance = axios.create({
    baseURL: import.meta.env.VITE_API_URL ?? '/api/v1',
    timeout: 15_000,
    headers: { 'Content-Type': 'application/json' },
  });

  // ── Request interceptor ───────────────────────────────────────────────────
  instance.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token    = localStorage.getItem(TOKEN_KEY);
    const tenantId = localStorage.getItem(TENANT_ID_KEY)
                  ?? import.meta.env.VITE_TENANT_ID;

    if (token)    config.headers.Authorization = `Bearer ${token}`;
    if (tenantId) config.headers['X-Tenant-ID'] = tenantId;

    // Assign a unique request ID so the backend X-Request-ID can be correlated
    config.headers['X-Request-ID'] = crypto.randomUUID();

    return config;
  });

  // ── Response interceptor ──────────────────────────────────────────────────
  let isRefreshing = false;
  let refreshQueue: Array<(token: string) => void> = [];

  const processQueue = (token: string) => {
    refreshQueue.forEach((resolve) => resolve(token));
    refreshQueue = [];
  };

  const dispatchApiError = (err: ApiError) =>
    window.dispatchEvent(new CustomEvent<ApiError>('api:error', { detail: err }));

  instance.interceptors.response.use(
    (response: AxiosResponse) => response.data,

    async (error) => {
      const originalRequest = error.config as InternalAxiosRequestConfig & { _retry?: boolean };
      const status: number  = error.response?.status;
      const apiErr: ApiError = error.response?.data ?? { message: error.message };

      // ── 401: try token refresh once ───────────────────────────────────────
      if (status === 401 && !originalRequest._retry) {
        const refreshToken = localStorage.getItem(REFRESH_TOKEN_KEY);

        if (!refreshToken) {
          window.dispatchEvent(new CustomEvent('auth:expired'));
          return Promise.reject(apiErr);
        }

        if (isRefreshing) {
          // Queue subsequent 401s until the refresh resolves
          return new Promise<string>((resolve) => {
            refreshQueue.push(resolve);
          }).then((newToken) => {
            originalRequest.headers.Authorization = `Bearer ${newToken}`;
            return instance(originalRequest);
          });
        }

        originalRequest._retry = true;
        isRefreshing = true;

        try {
          const resp = await axios.post<{ token: string }>(
            `${import.meta.env.VITE_API_URL ?? '/api/v1'}/auth/refresh`,
            { refreshToken },
          );
          const newToken = resp.data.token;
          localStorage.setItem(TOKEN_KEY, newToken);
          processQueue(newToken);
          originalRequest.headers.Authorization = `Bearer ${newToken}`;
          return instance(originalRequest);
        } catch {
          window.dispatchEvent(new CustomEvent('auth:expired'));
          return Promise.reject(apiErr);
        } finally {
          isRefreshing = false;
        }
      }

      // ── 5xx: show toast for unexpected server errors ───────────────────────
      if (status >= 500) {
        dispatchApiError(apiErr);
      }

      return Promise.reject(apiErr);
    },
  );

  return {
    get:    <T>(url: string, config?: AxiosRequestConfig) => instance.get<T, T>(url, config),
    post:   <T>(url: string, data?: unknown, config?: AxiosRequestConfig) => instance.post<T, T>(url, data, config),
    put:    <T>(url: string, data?: unknown, config?: AxiosRequestConfig) => instance.put<T, T>(url, data, config),
    patch:  <T>(url: string, data?: unknown, config?: AxiosRequestConfig) => instance.patch<T, T>(url, data, config),
    delete: <T>(url: string, config?: AxiosRequestConfig) => instance.delete<T, T>(url, config),
  };
};

export const httpClient = createHttpClient();
