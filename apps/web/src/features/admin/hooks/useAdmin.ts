import { useQuery } from '@tanstack/react-query';
import { adminApi } from '../services/adminApi';

export function useAdminGames() {
  return useQuery({
    queryKey: ['admin', 'games'],
    queryFn: adminApi.getGames,
  });
}

export function useAdminTournaments() {
  return useQuery({
    queryKey: ['admin', 'tournaments'],
    queryFn: adminApi.getTournaments,
  });
}

export function useAdminJams() {
  return useQuery({
    queryKey: ['admin', 'jams'],
    queryFn: adminApi.getJams,
  });
}

export function useAdminPlayers() {
  return useQuery({
    queryKey: ['admin', 'players'],
    queryFn: adminApi.getPlayers,
  });
}
