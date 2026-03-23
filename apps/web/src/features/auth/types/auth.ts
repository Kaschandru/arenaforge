export type AuthProvider = 'jwt' | 'oidc';

export interface AuthUser {
  playerId: string;
  tenantId: string;
  email: string;
  roles: string[];
  provider: AuthProvider;
}

export interface LoginCredentials {
  email: string;
  password: string;
}

export interface RegisterCredentials {
  email: string;
  password: string;
  displayName: string;
}

export interface LoginResponse {
  token: string;
  refreshToken?: string;
  user: AuthUser;
  expiresAt: number; // Unix timestamp (seconds)
}

export interface AuthState {
  user: AuthUser | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}
