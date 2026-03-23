import { useState } from 'react';
import {
  Box, Button, Divider, TextField, Typography, Alert, CircularProgress, Link,
} from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';

const AUTH_PROVIDER = import.meta.env.VITE_AUTH_PROVIDER ?? 'jwt';

/**
 * LoginForm renders either:
 *   - A username/password form (VITE_AUTH_PROVIDER=jwt, default)
 *   - An SSO redirect button  (VITE_AUTH_PROVIDER=oidc)
 *   - Both, when VITE_AUTH_SHOW_FORMS=true alongside OIDC
 */
export const LoginForm = () => {
  const { login, loginWithSSO, isLoading } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      await login({ email, password });
    } catch (err: unknown) {
      const msg = (err as { message?: string })?.message ?? 'Login failed';
      setError(msg);
    }
  };

  const showForms = AUTH_PROVIDER === 'jwt' || import.meta.env.VITE_AUTH_SHOW_FORMS === 'true';
  const showSSO   = AUTH_PROVIDER === 'oidc';

  return (
    <Box sx={{ maxWidth: 400, mx: 'auto', mt: 10, p: 4, border: 1, borderColor: 'divider', borderRadius: 2 }}>
      <Typography variant="h5" fontWeight={700} mb={3}>
        ArenaForge
      </Typography>

      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}

      {showForms && (
        <Box component="form" onSubmit={handleSubmit} noValidate>
          <TextField
            label="Email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            fullWidth
            required
            sx={{ mb: 2 }}
            autoFocus
          />
          <TextField
            label="Password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            fullWidth
            required
            sx={{ mb: 3 }}
          />
          <Button
            type="submit"
            variant="contained"
            fullWidth
            disabled={isLoading}
            startIcon={isLoading ? <CircularProgress size={16} /> : null}
          >
            {isLoading ? 'Signing in…' : 'Sign in'}
          </Button>
        </Box>
      )}

      {showForms && showSSO && (
        <Divider sx={{ my: 3 }}>or</Divider>
      )}

      {showSSO && (
        <Button
          variant="outlined"
          fullWidth
          onClick={loginWithSSO}
          disabled={isLoading}
        >
          Continue with SSO
        </Button>
      )}

      {showForms && (
        <Typography variant="body2" textAlign="center" mt={2}>
          Don&apos;t have an account?{' '}
          <Link component={RouterLink} to="/register">
            Create one
          </Link>
        </Typography>
      )}
    </Box>
  );
};
