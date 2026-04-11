import { Box, Card, CardContent, Grid, Typography, Chip, Stack, Skeleton } from '@mui/material';
import SportsEsportsIcon from '@mui/icons-material/SportsEsports';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import PeopleIcon from '@mui/icons-material/People';
import ExtensionIcon from '@mui/icons-material/Extension';
import AttachMoneyIcon from '@mui/icons-material/AttachMoney';
import { useAdminDashboard } from '../hooks/useAdminDashboard';

interface MetricCardProps {
  label: string;
  value: string | number;
  icon: React.ReactNode;
  color?: string;
  loading?: boolean;
}

function MetricCard({ label, value, icon, color = 'primary.main', loading }: MetricCardProps) {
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
            {loading ? (
              <Skeleton width={60} height={40} />
            ) : (
              <Typography variant="h4" fontWeight={700}>{value}</Typography>
            )}
            <Typography variant="body2" color="text.secondary">{label}</Typography>
          </Box>
        </Stack>
      </CardContent>
    </Card>
  );
}

export function AdminDashboard() {
  const { data: metrics, isLoading } = useAdminDashboard();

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
            value={metrics?.activeGames ?? 0}
            icon={<SportsEsportsIcon />}
            color="#6366f1"
            loading={isLoading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Active Tournaments"
            value={metrics?.activeTournaments ?? 0}
            icon={<EmojiEventsIcon />}
            color="#f59e0b"
            loading={isLoading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Total Players"
            value={metrics?.totalPlayers ?? 0}
            icon={<PeopleIcon />}
            color="#10b981"
            loading={isLoading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Revenue This Month"
            value={metrics?.revenueThisMonth ? `$${metrics.revenueThisMonth}` : '$0'}
            icon={<AttachMoneyIcon />}
            color="#3b82f6"
            loading={isLoading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            label="Active Jams"
            value={metrics?.activeJams ?? 0}
            icon={<ExtensionIcon />}
            color="#ec4899"
            loading={isLoading}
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
