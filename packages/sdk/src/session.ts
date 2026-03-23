import { ReporterConfig } from './types';
import { ArenaForgeReporter } from './reporter';

export class ArenaForgeSession {
  private reporter: ArenaForgeReporter;
  private matchId: string;
  private playerId: string;

  constructor(config: ReporterConfig, matchId: string, playerId: string) {
    this.reporter = new ArenaForgeReporter(config);
    this.matchId = matchId;
    this.playerId = playerId;
  }

  async reportScore(score: number, metadata?: Record<string, unknown>): Promise<void> {
    await this.reporter.submitScore({
      matchId: this.matchId,
      playerId: this.playerId,
      score,
      metadata,
    });
  }
}
