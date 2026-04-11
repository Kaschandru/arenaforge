import { useMutation } from '@tanstack/react-query';
import { sessionApi } from '../services/sessionApi';

export function useScoreSubmission(tournamentId: string, matchId: string) {
  return useMutation({
    mutationFn: ({ score, metadata }: { score: number; metadata?: Record<string, unknown> }) =>
      sessionApi.submitScore(matchId, tournamentId, score, metadata),
  });
}
