import { useState } from 'react';
import {
  Box, Typography, Card, CardContent, Stack, TextField, Button,
  Divider, Table, TableBody, TableCell, TableContainer, TableHead,
  TableRow, Paper, IconButton, Chip,
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import AddIcon from '@mui/icons-material/Add';

export function AdminSettings() {
  const [branding, setBranding] = useState({
    logoUrl: '',
    primaryColor: '#6366f1',
    secondaryColor: '#f59e0b',
  });

  const [apiKeys] = useState<{ id: string; name: string; prefix: string; created_at: string }[]>([]);

  return (
    <Box>
      <Typography variant="h5" fontWeight={700} mb={3}>Settings</Typography>

      <Stack spacing={3}>
        {/* Branding */}
        <Card variant="outlined">
          <CardContent>
            <Typography variant="h6" fontWeight={600} mb={2}>Branding</Typography>
            <Stack spacing={2} maxWidth={500}>
              <TextField
                label="Logo URL"
                value={branding.logoUrl}
                onChange={(e) => setBranding({ ...branding, logoUrl: e.target.value })}
                size="small"
                fullWidth
                placeholder="https://example.com/logo.png"
              />
              <Stack direction="row" spacing={2}>
                <TextField
                  label="Primary Color"
                  value={branding.primaryColor}
                  onChange={(e) => setBranding({ ...branding, primaryColor: e.target.value })}
                  size="small"
                  type="color"
                  sx={{ width: 200 }}
                />
                <TextField
                  label="Secondary Color"
                  value={branding.secondaryColor}
                  onChange={(e) => setBranding({ ...branding, secondaryColor: e.target.value })}
                  size="small"
                  type="color"
                  sx={{ width: 200 }}
                />
              </Stack>
              <Box>
                <Button variant="contained" size="small">Save Branding</Button>
              </Box>
            </Stack>
          </CardContent>
        </Card>

        {/* API Keys */}
        <Card variant="outlined">
          <CardContent>
            <Stack direction="row" alignItems="center" justifyContent="space-between" mb={2}>
              <Typography variant="h6" fontWeight={600}>API Keys</Typography>
              <Button variant="outlined" startIcon={<AddIcon />} size="small">
                Create Key
              </Button>
            </Stack>
            <Divider sx={{ mb: 2 }} />
            <TableContainer component={Paper} variant="outlined">
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Name</TableCell>
                    <TableCell>Key Prefix</TableCell>
                    <TableCell>Created</TableCell>
                    <TableCell align="right">Actions</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {apiKeys.length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={4} align="center">
                        <Typography color="text.secondary" py={2}>
                          No API keys created yet.
                        </Typography>
                      </TableCell>
                    </TableRow>
                  ) : (
                    apiKeys.map((key) => (
                      <TableRow key={key.id}>
                        <TableCell>{key.name}</TableCell>
                        <TableCell>
                          <Chip label={`${key.prefix}...`} size="small" variant="outlined" />
                        </TableCell>
                        <TableCell>{new Date(key.created_at).toLocaleDateString()}</TableCell>
                        <TableCell align="right">
                          <IconButton size="small" title="Copy">
                            <ContentCopyIcon fontSize="small" />
                          </IconButton>
                          <IconButton size="small" title="Revoke" color="error">
                            <DeleteIcon fontSize="small" />
                          </IconButton>
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          </CardContent>
        </Card>
      </Stack>
    </Box>
  );
}
