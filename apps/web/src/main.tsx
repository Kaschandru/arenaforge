import React from 'react';
import ReactDOM from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ThemeProvider, CssBaseline } from '@mui/material';

import { defaultTheme } from '@/theme';
import App from '@/app/App';
import { AuthProvider } from '@/features/auth';
import { ErrorBoundary } from '@/shared/components/ui/ErrorBoundary';
import { GlobalErrorToast } from '@/shared/components/ui/GlobalErrorToast';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5, // 5 min
      retry: (failureCount, error) => {
        // Never retry 401/403/404 — only transient server errors
        const status = (error as { status?: number })?.status;
        if (status === 401 || status === 403 || status === 404) return false;
        return failureCount < 2;
      },
    },
    mutations: {
      onError: (error) => {
        // Surface mutation errors that the component didn't handle locally
        window.dispatchEvent(
          new CustomEvent('api:error', { detail: error }),
        );
      },
    },
  },
});

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    {/* ErrorBoundary at root — catches render crashes outside individual features */}
    <ErrorBoundary>
      <QueryClientProvider client={queryClient}>
        <ThemeProvider theme={defaultTheme}>
          <CssBaseline />
          {/* AuthProvider makes useAuth() available everywhere */}
          <AuthProvider>
            <App />
            {/* GlobalErrorToast listens for api:error events from httpClient */}
            <GlobalErrorToast />
          </AuthProvider>
        </ThemeProvider>
      </QueryClientProvider>
    </ErrorBoundary>
  </React.StrictMode>,
);
