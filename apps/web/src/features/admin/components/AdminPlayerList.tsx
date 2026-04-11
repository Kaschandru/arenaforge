import {
  Box, Typography, Table, TableBody, TableCell, TableContainer, TableHead,
  TableRow, Paper, IconButton, Chip, Stack, Skeleton,
} from '@mui/material';
import ManageAccountsIcon from '@mui/icons-material/ManageAccounts';
import { useQuery } from '@tanstack/react-query';
import { httpClient } from '@/shared/services/httpClient';

interface Player {
  id: string;
  username: string;
  email: string;
  roles: string[];
  created_at: string;
}

export function AdminPlayerList() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'players'],
    queryFn: () => httpClient.get<{ items: Player[]; total: number }>('/api/v1/players'),
  });

  const players = data?.items ?? [];

  return (
    <Box>
      <Stack direction="row" alignItems="center" justifyContent="space-between" mb={3}>
        <Typography variant="h5" fontWeight={700}>Players</Typography>
      </Stack>

      <TableContainer component={Paper} variant="outlined">
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Username</TableCell>
              <TableCell>Email</TableCell>
              <TableCell>Roles</TableCell>
              <TableCell>Joined</TableCell>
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
            ) : players.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} align="center">
                  <Typography color="text.secondary" py={4}>
                    No players found.
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              players.map((player) => (
                <TableRow key={player.id} hover>
                  <TableCell>
                    <Typography fontWeight={600}>{player.username}</Typography>
                  </TableCell>
                  <TableCell>{player.email}</TableCell>
                  <TableCell>
                    {(player.roles ?? []).map((role) => (
                      <Chip
                        key={role}
                        label={role}
                        size="small"
                        color={role === 'admin' ? 'error' : 'default'}
                        variant="outlined"
                        sx={{ mr: 0.5 }}
                      />
                    ))}
                  </TableCell>
                  <TableCell>
                    {new Date(player.created_at).toLocaleDateString()}
                  </TableCell>
                  <TableCell align="right">
                    <IconButton size="small" title="Manage Roles">
                      <ManageAccountsIcon fontSize="small" />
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
