import { httpClient } from '@/shared/services/httpClient';
import type { LoginCredentials, LoginResponse, RegisterCredentials } from '../types/auth';

const AUTH_TOKEN_KEY = 'af_auth_token';
const AUTH_USER_KEY  = 'af_auth_user';

export const authApi = {
  /** Forms login — sends credentials, stores token on success. */
  login: (credentials: LoginCredentials) =>
    httpClient.post<LoginResponse>('/auth/login', credentials),

  /** Register a new account. */
  register: (credentials: RegisterCredentials) =>
    httpClient.post<LoginResponse>('/auth/register', credentials),

  /** Refresh an expiring JWT. */
  refresh: (refreshToken: string) =>
    httpClient.post<LoginResponse>('/auth/refresh', { refreshToken }),

  /** Invalidate the session server-side. */
  logout: () => httpClient.post<void>('/auth/logout'),

  /** Kick off SSO redirect — the server returns the IdP URL. */
  getSSORedirectUrl: () =>
    httpClient.get<{ url: string }>('/auth/sso/redirect'),
};

// ── Token storage helpers ─────────────────────────────────────────────────────

export const tokenStorage = {
  save: (token: string, user: object) => {
    localStorage.setItem(AUTH_TOKEN_KEY, token);
    localStorage.setItem(AUTH_USER_KEY, JSON.stringify(user));
  },
  getToken: (): string | null => localStorage.getItem(AUTH_TOKEN_KEY),
  getUser: <T>(): T | null => {
    const raw = localStorage.getItem(AUTH_USER_KEY);
    return raw ? (JSON.parse(raw) as T) : null;
  },
  clear: () => {
    localStorage.removeItem(AUTH_TOKEN_KEY);
    localStorage.removeItem(AUTH_USER_KEY);
  },
};
