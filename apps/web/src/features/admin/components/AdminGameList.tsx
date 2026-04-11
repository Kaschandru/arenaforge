import {
  Box, Typography, Table, TableBody, TableCell, TableContainer, TableHead,
  TableRow, Paper, IconButton, Chip, Stack, Button, Skeleton,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import { useQuery } from '@tanstack/react-query';
import { httpClient } from '@/shared/services/httpClient';

interface Game {
  id: string;
  title: string;
  status: string;
  genre: string[];
  created_at: string;
}

export function AdminGameList() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'games'],
    queryFn: () => httpClient.get<{ items: Game[]; total: number }>('/api/v1/games'),
  });

  const games = data?.items ?? [];

  return (
    <Box>
      <Stack direction="row" alignItems="center" justifyContent="space-between" mb={3}>
        <Typography variant="h5" fontWeight={700}>Games</Typography>
        <Button variant="contained" startIcon={<AddIcon />} size="small">
          New Game
        </Button>
      </Stack>

      <TableContainer component={Paper} variant="outlined">
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Title</TableCell>
              <TableCell>Status</TableCell>
              <TableCell>Genre</TableCell>
              <TableCell>Created</TableCell>
              <TableCell align="right">Actions</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {isLoading ? (
              Array.from({ length: 3 }).map((_, i) => (
                <TableRow key={i}>
                  {Array.from({ length: 5 }).map((_, j) => (
                    <TableCell key={j}><Skeleton /></TableCell>
                  ))}
                </TableRow>
              ))
            ) : games.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} align="center">
                  <Typography color="text.secondary" py={4}>
                    No games registered yet.
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              games.map((game) => (
                <TableRow key={game.id} hover>
                  <TableCell>
                    <Typography fontWeight={600}>{game.title}</Typography>
                  </TableCell>
                  <TableCell>
                    <Chip
                      label={game.status}
                      size="small"
                      color={game.status === 'active' ? 'success' : 'default'}
                    />
                  </TableCell>
                  <TableCell>
                    {(game.genre ?? []).map((g) => (
                      <Chip key={g} label={g} size="small" variant="outlined" sx={{ mr: 0.5 }} />
                    ))}
                  </TableCell>
                  <TableCell>
                    {new Date(game.created_at).toLocaleDateString()}
                  </TableCell>
                  <TableCell align="right">
                    <IconButton size="small" title="Edit">
                      <EditIcon fontSize="small" />
                    </IconButton>
                    <IconButton size="small" title="Delete" color="error">
                      <DeleteIcon fontSize="small" />
                    </IconButton>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </TableContainer>
    </Box>
  );
}
