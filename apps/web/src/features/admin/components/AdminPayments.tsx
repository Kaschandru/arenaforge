import { Box, Typography, Card, CardContent, Stack } from '@mui/material';

export function AdminPayments() {
  return (
    <Box>
      <Typography variant="h5" fontWeight={700} mb={3}>Payments</Typography>

      <Card variant="outlined">
        <CardContent>
          <Stack spacing={1}>
            <Typography variant="body1" color="text.secondary">
              Payment management is not yet configured.
            </Typography>
            <Typography variant="body2" color="text.secondary">
              Connect a payment provider (Stripe, etc.) in Settings to enable revenue tracking,
              subscription management, and payout reporting.
            </Typography>
          </Stack>
        </CardContent>
      </Card>
    </Box>
  );
}
