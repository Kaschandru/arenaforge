import {
  Box, Typography, Table, TableBody, TableCell, TableContainer, TableHead,
  TableRow, Paper, IconButton, Chip, Stack, Button, Skeleton,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import { useQuery } from '@tanstack/react-query';
import { httpClient } from '@/shared/services/httpClient';

interface Tournament {
  id: string;
  name: string;
  status: string;
  bracket_type: string;
  max_players: number;
  start_at: string;
}

export function AdminTournamentList() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'tournaments'],
    queryFn: () => httpClient.get<{ items: Tournament[]; total: number }>('/api/v1/tournaments'),
  });

  const tournaments = data?.items ?? [];

  const statusColor = (s: string) => {
    switch (s) {
      case 'active': return 'success';
      case 'pending': return 'warning';
      case 'completed': return 'info';
      default: return 'default';
    }
  };

  return (
    <Box>
      <Stack direction="row" alignItems="center" justifyContent="space-between" mb={3}>
        <Typography variant="h5" fontWeight={700}>Tournaments</Typography>
        <Button variant="contained" startIcon={<AddIcon />} size="small">
          New Tournament
        </Button>
      </Stack>

      <TableContainer component={Paper} variant="outlined">
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Status</TableCell>
              <TableCell>Bracket Type</TableCell>
              <TableCell>Max Players</TableCell>
              <TableCell>Start At</TableCell>
              <TableCell align="right">Actions</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {isLoading ? (
              Array.from({ length: 3 }).map((_, i) => (
                <TableRow key={i}>
                  {Array.from({ length: 6 }).map((_, j) => (
                    <TableCell key={j}><Skeleton /></TableCell>
                  ))}
                </TableRow>
              ))
            ) : tournaments.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} align="center">
                  <Typography color="text.secondary" py={4}>
                    No tournaments found.
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              tournaments.map((t) => (
                <TableRow key={t.id} hover>
                  <TableCell>
                    <Typography fontWeight={600}>{t.name}</Typography>
                  </TableCell>
                  <TableCell>
                    <Chip label={t.status} size="small" color={statusColor(t.status) as any} />
                  </TableCell>
                  <TableCell>{t.bracket_type}</TableCell>
                  <TableCell>{t.max_players}</TableCell>
                  <TableCell>
                    {new Date(t.start_at).toLocaleString()}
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
