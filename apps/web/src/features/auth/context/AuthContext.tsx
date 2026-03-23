import { createContext, ReactNode, useCallback, useEffect, useState } from 'react';
import { authApi, tokenStorage } from '../services/authApi';
import type { AuthState, AuthUser, LoginCredentials } from '../types/auth';

interface AuthContextValue extends AuthState {
  login: (credentials: LoginCredentials) => Promise<void>;
  loginWithSSO: () => Promise<void>;
  logout: () => Promise<void>;
}

export const AuthContext = createContext<AuthContextValue | null>(null);

/**
 * AuthProvider manages authentication state for the whole app.
 *
 * Supports two flows — controlled by the VITE_AUTH_PROVIDER env var:
 *   "jwt"  (default) → forms login   — POST /auth/login → JWT
 *   "oidc"           → SSO redirect  → IdP → /auth/sso/callback → JWT
 *
 * The backend decides which provider is active.  The frontend reads
 * VITE_AUTH_PROVIDER only to choose which UI to show (login form vs SSO button).
 * Token validation always happens server-side.
 */
export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [state, setState] = useState<AuthState>({
    user:            tokenStorage.getUser<AuthUser>(),
    token:           tokenStorage.getToken(),
    isAuthenticated: !!tokenStorage.getToken(),
    isLoading:       false,
  });

  // Listen for the 'auth:expired' event emitted by the httpClient interceptor
  useEffect(() => {
    const handleExpired = () => {
      tokenStorage.clear();
      setState({ user: null, token: null, isAuthenticated: false, isLoading: false });
    };
    window.addEventListener('auth:expired', handleExpired);
    return () => window.removeEventListener('auth:expired', handleExpired);
  }, []);

  // Handle the SSO callback: the server redirects back with ?token=... in the URL
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const ssoToken = params.get('token');
    if (ssoToken) {
      // Decode user info from the token payload (or fetch /auth/me)
      // For simplicity we store the raw token; a real app decodes the JWT payload.
      tokenStorage.save(ssoToken, {});
      setState((s) => ({ ...s, token: ssoToken, isAuthenticated: true }));
      // Clean token from URL
      window.history.replaceState({}, '', window.location.pathname);
    }
  }, []);

  const login = useCallback(async (credentials: LoginCredentials) => {
    setState((s) => ({ ...s, isLoading: true }));
    try {
      const resp = await authApi.login(credentials);
      tokenStorage.save(resp.token, resp.user);
      setState({ user: resp.user, token: resp.token, isAuthenticated: true, isLoading: false });
    } catch (err) {
      setState((s) => ({ ...s, isLoading: false }));
      throw err;
    }
  }, []);

  const loginWithSSO = useCallback(async () => {
    const { url } = await authApi.getSSORedirectUrl();
    window.location.href = url;
  }, []);

  const logout = useCallback(async () => {
    try {
      await authApi.logout();
    } finally {
      tokenStorage.clear();
      setState({ user: null, token: null, isAuthenticated: false, isLoading: false });
    }
  }, []);

  return (
    <AuthContext.Provider value={{ ...state, login, loginWithSSO, logout }}>
      {children}
    </AuthContext.Provider>
  );
};
