import { useEffect, useState } from 'react';
import { Alert, Snackbar } from '@mui/material';

interface ApiError {
  message: string;
  detail?: string;
  request_id?: string;
}

/**
 * GlobalErrorToast listens for the custom 'api:error' event dispatched by
 * the httpClient interceptor and shows a MUI Snackbar.
 *
 * Mount once inside AppShell or App.
 */
export const GlobalErrorToast = () => {
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    const handler = (e: Event) => {
      const err = (e as CustomEvent<ApiError>).detail;
      setError(err);
    };
    window.addEventListener('api:error', handler);
    return () => window.removeEventListener('api:error', handler);
  }, []);

  return (
    <Snackbar
      open={error !== null}
      autoHideDuration={5000}
      onClose={() => setError(null)}
      anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
    >
      <Alert severity="error" onClose={() => setError(null)} sx={{ width: '100%' }}>
        {error?.message}
        {error?.detail && ` — ${error.detail}`}
        {error?.request_id && (
          <span style={{ opacity: 0.5, fontSize: 10, marginLeft: 8 }}>
            [{error.request_id}]
          </span>
        )}
      </Alert>
    </Snackbar>
  );
};
