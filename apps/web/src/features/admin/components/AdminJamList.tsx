import {
  Box, Typography, Table, TableBody, TableCell, TableContainer, TableHead,
  TableRow, Paper, IconButton, Chip, Stack, Button, Skeleton,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import { useQuery } from '@tanstack/react-query';
import { httpClient } from '@/shared/services/httpClient';

interface Jam {
  id: string;
  name: string;
  theme: string;
  status: string;
  start_at: string;
  end_at: string;
}

export function AdminJamList() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'jams'],
    queryFn: () => httpClient.get<{ items: Jam[]; total: number }>('/api/v1/jams'),
  });

  const jams = data?.items ?? [];

  const statusColor = (s: string) => {
    switch (s) {
      case 'active': return 'success';
      case 'upcoming': return 'warning';
      case 'ended': return 'info';
      default: return 'default';
    }
  };

  return (
    <Box>
      <Stack direction="row" alignItems="center" justifyContent="space-between" mb={3}>
        <Typography variant="h5" fontWeight={700}>Game Jams</Typography>
        <Button variant="contained" startIcon={<AddIcon />} size="small">
          New Jam
        </Button>
      </Stack>

      <TableContainer component={Paper} variant="outlined">
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Theme</TableCell>
              <TableCell>Status</TableCell>
              <TableCell>Start</TableCell>
              <TableCell>End</TableCell>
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
            ) : jams.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} align="center">
                  <Typography color="text.secondary" py={4}>
                    No game jams found.
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              jams.map((jam) => (
                <TableRow key={jam.id} hover>
                  <TableCell>
                    <Typography fontWeight={600}>{jam.name}</Typography>
                  </TableCell>
                  <TableCell>{jam.theme}</TableCell>
                  <TableCell>
                    <Chip label={jam.status} size="small" color={statusColor(jam.status) as any} />
                  </TableCell>
                  <TableCell>{new Date(jam.start_at).toLocaleDateString()}</TableCell>
                  <TableCell>{new Date(jam.end_at).toLocaleDateString()}</TableCell>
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
