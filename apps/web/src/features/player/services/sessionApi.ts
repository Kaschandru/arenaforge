import { httpClient } from '@/shared/services/httpClient';
import { SessionConfig } from '../types/session';

export const sessionApi = {
  createSession: async (tournamentId: string, matchId: string) => {
    const result = await httpClient.post<{ session: SessionConfig }>(
      `/tournaments/${tournamentId}/matches/${matchId}/session`
    );
    return result.session;
  },

  submitScore: async (matchId: string, tournamentId: string, score: number, metadata?: Record<string, unknown>) => {
    return httpClient.post<unknown>(`/tournaments/${tournamentId}/matches/${matchId}/score`, {
      score,
      metadata,
    });
  },

  getBuildUrl: async (gameId: string, buildId: string) => {
    const result = await httpClient.get<{ url: string }>(`/games/${gameId}/builds/${buildId}/url`);
    return result.url;
  },
};
