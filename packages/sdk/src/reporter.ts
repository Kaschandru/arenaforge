import { ReporterConfig, ScorePayload } from './types';

export class ArenaForgeReporter {
  private config: ReporterConfig;

  constructor(config: ReporterConfig) {
    this.config = config;
  }

  async submitScore(payload: ScorePayload): Promise<void> {
    const res = await fetch(
      `${this.config.apiUrl}/tournaments/${payload.matchId}/matches/${payload.matchId}/score`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${this.config.token}`,
          'X-Tenant-ID': this.config.tenantId,
        },
        body: JSON.stringify(payload),
      }
    );

    if (!res.ok) {
      throw new Error(`Failed to submit score: ${res.status}`);
    }
  }
}
