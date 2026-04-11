import { Box, Chip, IconButton, Stack, Typography } from '@mui/material';
import PauseIcon from '@mui/icons-material/Pause';
import PlayArrowIcon from '@mui/icons-material/PlayArrow';
import StopIcon from '@mui/icons-material/Stop';
import { GameSession } from '../types/session';

interface GamePlayerOverlayProps {
  session: GameSession;
  onPause: () => void;
  onResume: () => void;
  onTerminate: () => void;
}

export function GamePlayerOverlay({ session, onPause, onResume, onTerminate }: GamePlayerOverlayProps) {
  const statusColor = {
    loading: 'default' as const,
    ready: 'info' as const,
    playing: 'success' as const,
    completed: 'primary' as const,
    error: 'error' as const,
  };

  return (
    <Box
      sx={{
        position: 'absolute',
        top: 0,
        left: 0,
        right: 0,
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        px: 2,
        py: 1,
        bgcolor: 'rgba(0,0,0,0.6)',
        color: 'white',
        zIndex: 10,
      }}
    >
      <Stack direction="row" spacing={1} alignItems="center">
        <Chip label={session.status} color={statusColor[session.status]} size="small" />
        {session.score !== undefined && (
          <Typography variant="body2">Score: {session.score}</Typography>
        )}
      </Stack>

      {session.status === 'playing' && (
        <Stack direction="row" spacing={0.5}>
          <IconButton size="small" onClick={onPause} sx={{ color: 'white' }}>
            <PauseIcon />
          </IconButton>
          <IconButton size="small" onClick={onResume} sx={{ color: 'white' }}>
            <PlayArrowIcon />
          </IconButton>
          <IconButton size="small" onClick={() => onTerminate()} sx={{ color: 'white' }}>
            <StopIcon />
          </IconButton>
        </Stack>
      )}
    </Box>
  );
}
