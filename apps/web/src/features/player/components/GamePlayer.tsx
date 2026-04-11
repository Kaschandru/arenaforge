import { Box } from '@mui/material';
import { useCallback } from 'react';
import { useGameSession } from '../hooks/useGameSession';
import { GamePlayerLoading } from './GamePlayerLoading';
import { GamePlayerOverlay } from './GamePlayerOverlay';

interface GamePlayerProps {
  gameId: string;
  buildUrl: string;
  tournamentId?: string;
  matchId?: string;
  onScoreSubmit?: (score: number, meta?: Record<string, unknown>) => void;
  onSessionEnd?: (reason: string) => void;
}

export function GamePlayer({ gameId, buildUrl, tournamentId, matchId, onScoreSubmit, onSessionEnd }: GamePlayerProps) {
  const handleScoreSubmit = useCallback((score: number, meta?: Record<string, unknown>) => {
    onScoreSubmit?.(score, meta);
  }, [onScoreSubmit]);

  const { session, iframeRef, pause, resume, terminate } = useGameSession({
    gameId,
    buildUrl,
    tournamentId,
    matchId,
    onScoreSubmit: handleScoreSubmit,
    onSessionEnd,
  });

  return (
    <Box sx={{ position: 'relative', width: '100%', height: '100%', minHeight: 400 }}>
      <GamePlayerOverlay
        session={session}
        onPause={pause}
        onResume={resume}
        onTerminate={() => terminate('user_stopped')}
      />

      {session.status === 'loading' && <GamePlayerLoading />}

      <Box
        component="iframe"
        ref={iframeRef}
        src={buildUrl}
        sandbox="allow-scripts allow-same-origin"
        allow="gamepad; xr-spatial-tracking"
        sx={{
          width: '100%',
          height: '100%',
          minHeight: 400,
          border: 'none',
          display: session.status === 'loading' ? 'none' : 'block',
        }}
      />
    </Box>
  );
}
