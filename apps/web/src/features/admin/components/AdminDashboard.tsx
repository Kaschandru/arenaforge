import { Box, Card, CardContent, Grid, Typography, Chip, Stack } from '@mui/material';
import SportsEsportsIcon from '@mui/icons-material/SportsEsports';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import PeopleIcon from '@mui/icons-material/People';
import ExtensionIcon from '@mui/icons-material/Extension';

interface MetricCardProps {
  label: string;
  value: string | number;
  icon: React.ReactNode;
  color?: string;
}

function MetricCard({ label, value, icon, color = 'primary.main' }: MetricCardProps) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <CardContent>
        <Stack direction="row" alignItems="center" spacing={2}>
          <Box
            sx={{
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              width: 48, height: 48, borderRadius: 2, bgcolor: `${color}20`, color,
            }}
          >
            {icon}
          </Box>
          <Box>
            <Typography variant="h4" fontWeight={700}>{value}</Typography>
            <Typography variant="body2" color="text.secondary">{label}</Typography>
          </Box>
        </Stack>
      </CardContent>
    </Card>
  );
}

export function AdminDashboard() {
  return (
    <Box>
      <Stack direction="row" alignItems="center" justifyContent="space-between" mb={3}>
        <Typography variant="h5" fontWeight={700}>Dashboard</Typography>
        <Chip label="Dev mode" color="warning" size="small" />
      </Stack>

      <Grid container spacing={3} mb={4}>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Active Games"
            value="—"
            icon={<SportsEsportsIcon />}
            color="#6366f1"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Active Tournaments"
            value="—"
            icon={<EmojiEventsIcon />}
            color="#f59e0b"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Registered Players"
            value="—"
            icon={<PeopleIcon />}
            color="#10b981"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Active Jams"
            value="—"
            icon={<ExtensionIcon />}
            color="#ec4899"
          />
        </Grid>
      </Grid>

      <Card variant="outlined">
        <CardContent>
          <Typography variant="h6" fontWeight={600} mb={2}>
            Getting Started
          </Typography>
          <Stack spacing={1}>
            {[
              '1. Register a game — go to Games → New Game',
              '2. Upload a WebGL build zip (must contain index.html)',
              '3. Create a tournament and link it to your game',
              '4. Share the tournament link with players',
            ].map((step) => (
              <Typography key={step} variant="body2" color="text.secondary">
                {step}
              </Typography>
            ))}
          </Stack>
        </CardContent>
      </Card>
    </Box>
  );
}
