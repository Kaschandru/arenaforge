import { httpClient } from '@/shared/services/httpClient';
import { DashboardMetrics } from '../types/dashboard';
import { AdminGame, AdminTournament, AdminJam, AdminPlayer } from '../types/admin';

interface PaginatedResponse<T> {
  items: T[];
  total: number;
}

export const adminApi = {
  getDashboardMetrics: async (): Promise<DashboardMetrics> => {
    // Aggregate from existing endpoints
    const [games, tournaments, jams] = await Promise.allSettled([
      httpClient.get<PaginatedResponse<unknown>>('/api/v1/games?limit=1'),
      httpClient.get<PaginatedResponse<unknown>>('/api/v1/tournaments?limit=1'),
      httpClient.get<PaginatedResponse<unknown>>('/api/v1/jams?limit=1'),
    ]);

    return {
      activeGames: games.status === 'fulfilled' ? (games.value.total ?? 0) : 0,
      activeTournaments: tournaments.status === 'fulfilled' ? (tournaments.value.total ?? 0) : 0,
      totalPlayers: 0,
      revenueThisMonth: 0,
      activeJams: jams.status === 'fulfilled' ? (jams.value.total ?? 0) : 0,
      recentActivity: [],
    };
  },

  getGames: async (): Promise<AdminGame[]> => {
    const res = await httpClient.get<PaginatedResponse<AdminGame>>('/api/v1/games');
    return res.items ?? [];
  },

  getTournaments: async (): Promise<AdminTournament[]> => {
    const res = await httpClient.get<PaginatedResponse<AdminTournament>>('/api/v1/tournaments');
    return res.items ?? [];
  },

  getJams: async (): Promise<AdminJam[]> => {
    const res = await httpClient.get<PaginatedResponse<AdminJam>>('/api/v1/jams');
    return res.items ?? [];
  },

  getPlayers: async (): Promise<AdminPlayer[]> => {
    const res = await httpClient.get<PaginatedResponse<AdminPlayer>>('/api/v1/players');
    return res.items ?? [];
  },
};
