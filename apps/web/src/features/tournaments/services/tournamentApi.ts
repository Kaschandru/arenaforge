import { httpClient } from '@/shared/services/httpClient';
import { Tournament, CreateTournamentInput } from '../types/tournament';
import { PaginatedResponse, PaginationParams } from '@/shared/types/api';

export const tournamentApi = {
  list: (params?: PaginationParams) =>
    httpClient.get<PaginatedResponse<Tournament>>('/tournaments', { params }),

  getById: (id: string) =>
    httpClient.get<Tournament>(`/tournaments/${id}`),

  create: (input: CreateTournamentInput) =>
    httpClient.post<Tournament>('/tournaments', input),

  update: (id: string, input: Partial<CreateTournamentInput>) =>
    httpClient.put<Tournament>(`/tournaments/${id}`, input),

  delete: (id: string) =>
    httpClient.delete<void>(`/tournaments/${id}`),
};
