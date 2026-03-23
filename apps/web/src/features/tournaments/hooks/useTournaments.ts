import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { tournamentApi } from '../services/tournamentApi';
import { CreateTournamentInput } from '../types/tournament';
import { PaginationParams } from '@/shared/types/api';

const QUERY_KEY = ['tournaments'];

export const useTournaments = (params?: PaginationParams) => {
  return useQuery({
    queryKey: [...QUERY_KEY, params],
    queryFn: () => tournamentApi.list(params),
  });
};

export const useTournament = (id: string) => {
  return useQuery({
    queryKey: [...QUERY_KEY, id],
    queryFn: () => tournamentApi.getById(id),
    enabled: !!id,
  });
};

export const useCreateTournament = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateTournamentInput) => tournamentApi.create(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEY });
    },
  });
};
