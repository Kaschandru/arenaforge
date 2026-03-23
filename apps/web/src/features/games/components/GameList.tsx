import { Box, Typography } from '@mui/material';

export function GameList() {
  return (
    <Box>
      <Typography variant="h5" fontWeight={700} mb={3}>Games</Typography>
      <Typography color="text.secondary">No games registered yet.</Typography>
    </Box>
  );
}
