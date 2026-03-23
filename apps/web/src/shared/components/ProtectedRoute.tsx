import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from '@/features/auth/hooks/useAuth';

interface ProtectedRouteProps {
  /** If provided, user must have at least one of these roles. */
  roles?: string[];
  /** Where to redirect when not authenticated (default: /login). */
  redirectTo?: string;
}

/**
 * Wraps routes that require authentication.
 * If not authenticated → redirect to /login.
 * If roles are specified and the user lacks all of them → redirect to /.
 */
export function ProtectedRoute({ roles, redirectTo = '/login' }: ProtectedRouteProps) {
  const { isAuthenticated, user } = useAuth();

  if (!isAuthenticated) {
    return <Navigate to={redirectTo} replace />;
  }

  if (roles && roles.length > 0) {
    const hasRole = roles.some((r) => user?.roles?.includes(r));
    if (!hasRole) {
      return <Navigate to="/" replace />;
    }
  }

  return <Outlet />;
}
