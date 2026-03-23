import { Grid, Typography, CircularProgress, Alert } from '@mui/material';
import { useNavigate } from 'react-router-dom';
import { useTournaments } from '../hooks/useTournaments';
import { TournamentCard } from './TournamentCard';

export const TournamentList = () => {
  const navigate = useNavigate();
  const { data, isLoading, error } = useTournaments();

  if (isLoading) return <CircularProgress />;
  if (error) return <Alert severity="error">Failed to load tournaments.</Alert>;

  return (
    <>
      <Typography variant="h4" gutterBottom fontWeight={700}>
        Tournaments
      </Typography>
      <Grid container spacing={2}>
        {(data?.items ?? []).map((t) => (
          <Grid item xs={12} sm={6} md={4} key={t.id}>
            <TournamentCard
              tournament={t}
              onView={(id) => navigate(`/tournaments/${id}`)}
            />
          </Grid>
        ))}
        {data?.items?.length === 0 && (
          <Grid item xs={12}>
            <Typography color="text.secondary">No tournaments found.</Typography>
          </Grid>
        )}
      </Grid>
    </>
  );
};
