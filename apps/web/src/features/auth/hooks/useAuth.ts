import { useContext } from 'react';
import { AuthContext } from '../context/AuthContext';

/**
 * Returns the current auth state and actions.
 * Must be called inside <AuthProvider>.
 */
export const useAuth = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>');
  return ctx;
};

/**
 * Returns true if the current user has ALL of the given roles.
 */
export const useRequireRole = (...roles: string[]): boolean => {
  const { user } = useAuth();
  if (!user) return false;
  return roles.every((r) => user.roles.includes(r));
};
