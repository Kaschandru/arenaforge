import { Card, CardContent, CardActions, Typography, Chip, Button, Box } from '@mui/material';
import { Tournament } from '../types/tournament';

interface TournamentCardProps {
  tournament: Tournament;
  onView: (id: string) => void;
  onJoin?: (id: string) => void;
}

const statusColorMap: Record<string, 'default' | 'primary' | 'success' | 'warning' | 'error'> = {
  draft: 'default',
  open: 'primary',
  in_progress: 'warning',
  completed: 'success',
  cancelled: 'error',
};

export const TournamentCard = ({ tournament, onView, onJoin }: TournamentCardProps) => {
  return (
    <Card sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <CardContent sx={{ flexGrow: 1 }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
          <Typography variant="h6" component="h3" noWrap>
            {tournament.name}
          </Typography>
          <Chip
            label={tournament.status.replace('_', ' ')}
            color={statusColorMap[tournament.status]}
            size="small"
          />
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {tournament.description}
        </Typography>
        <Box sx={{ display: 'flex', gap: 2, flexWrap: 'wrap' }}>
          <Typography variant="caption">Max: {tournament.maxPlayers} players</Typography>
          {tournament.entryFee > 0 && (
            <Typography variant="caption">
              Entry: ₹{(tournament.entryFee / 100).toFixed(0)}
            </Typography>
          )}
          {tournament.prizePool > 0 && (
            <Typography variant="caption" color="success.main">
              Prize: ₹{(tournament.prizePool / 100).toFixed(0)}
            </Typography>
          )}
        </Box>
      </CardContent>
      <CardActions sx={{ px: 2, pb: 2 }}>
        <Button size="small" onClick={() => onView(tournament.id)}>
          View
        </Button>
        {tournament.status === 'open' && onJoin && (
          <Button size="small" variant="contained" onClick={() => onJoin(tournament.id)}>
            Join
          </Button>
        )}
      </CardActions>
    </Card>
  );
};
