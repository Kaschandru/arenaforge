import { Box, CircularProgress, Typography } from '@mui/material';

export function GamePlayerLoading() {
  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100%',
        minHeight: 400,
        gap: 2,
        bgcolor: 'background.default',
      }}
    >
      <CircularProgress size={48} />
      <Typography variant="body1" color="text.secondary">
        Loading game...
      </Typography>
    </Box>
  );
}
