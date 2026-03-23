export interface ReporterConfig {
  apiUrl: string;
  tenantId: string;
  gameId: string;
  token: string;
}

export interface ScorePayload {
  matchId: string;
  playerId: string;
  score: number;
  metadata?: Record<string, unknown>;
}
