export type TournamentStatus = 'draft' | 'open' | 'in_progress' | 'completed' | 'cancelled';
export type BracketType = 'single_elimination' | 'double_elimination' | 'round_robin' | 'swiss';

export interface Tournament {
  id: string;
  tenantId: string;
  gameId: string;
  name: string;
  description: string;
  status: TournamentStatus;
  bracketType: BracketType;
  maxPlayers: number;
  entryFee: number;
  prizePool: number;
  startAt: string;
  endAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateTournamentInput {
  gameId: string;
  name: string;
  description: string;
  bracketType: BracketType;
  maxPlayers: number;
  entryFee: number;
  startAt: string;
}
