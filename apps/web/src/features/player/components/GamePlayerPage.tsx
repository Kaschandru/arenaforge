import { useParams } from 'react-router-dom';
import { Box, Typography, CircularProgress, Stack } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import { httpClient } from '@/shared/services/httpClient';
import { GamePlayer } from './GamePlayer';

interface GameDetail {
  id: string;
  title: string;
  active_build_url?: string;
}

export default function GamePlayerPage() {
  const { gameId } = useParams<{ gameId: string }>();

  const { data: game, isLoading, error } = useQuery({
    queryKey: ['game', gameId],
    queryFn: () => httpClient.get<GameDetail>(`/games/${gameId}`),
    enabled: !!gameId,
  });

  if (isLoading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '80vh' }}>
        <CircularProgress />
      </Box>
    );
  }

  if (error || !game) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '80vh' }}>
        <Stack alignItems="center" spacing={1}>
          <Typography variant="h6">Game not found</Typography>
          <Typography color="text.secondary">
            The game you are looking for does not exist or has been removed.
          </Typography>
        </Stack>
      </Box>
    );
  }

  if (!game.active_build_url) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '80vh' }}>
        <Stack alignItems="center" spacing={1}>
          <Typography variant="h6">{game.title}</Typography>
          <Typography color="text.secondary">
            No playable build has been uploaded for this game yet.
          </Typography>
        </Stack>
      </Box>
    );
  }

  return (
    <Box sx={{ height: '100vh', width: '100%' }}>
      <GamePlayer
        gameId={game.id}
        buildUrl={game.active_build_url}
      />
    </Box>
  );
}
