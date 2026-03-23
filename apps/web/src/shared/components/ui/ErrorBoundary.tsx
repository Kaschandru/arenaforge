import { Component, ErrorInfo, ReactNode } from 'react';
import { Box, Button, Typography, Alert } from '@mui/material';

interface Props {
  children: ReactNode;
  fallback?: ReactNode;
}

interface State {
  error: Error | null;
}

/**
 * ErrorBoundary catches unhandled React render errors.
 * Wrap page-level or feature-level subtrees to prevent full-app crashes.
 *
 * Usage:
 *   <ErrorBoundary>
 *     <TournamentList />
 *   </ErrorBoundary>
 */
export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    // In production swap this for a real error tracker (Sentry, Datadog RUM, etc.)
    console.error('[ErrorBoundary]', error, info.componentStack);
  }

  private reset = () => this.setState({ error: null });

  render() {
    if (this.state.error) {
      if (this.props.fallback) return this.props.fallback;

      return (
        <Box sx={{ p: 4, maxWidth: 600, mx: 'auto', mt: 8 }}>
          <Alert severity="error" sx={{ mb: 2 }}>
            <Typography variant="subtitle1" fontWeight={600}>
              Something went wrong
            </Typography>
            <Typography variant="body2" sx={{ mt: 0.5 }}>
              {this.state.error.message}
            </Typography>
          </Alert>
          <Button variant="outlined" onClick={this.reset}>
            Try again
          </Button>
        </Box>
      );
    }

    return this.props.children;
  }
}
