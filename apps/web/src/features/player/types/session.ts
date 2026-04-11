export interface SessionConfig {
  id: string;
  tournamentId: string;
  matchId: string;
  playerId: string;
  config: Record<string, unknown>;
}

export type GameMessageType = 'AF_READY' | 'AF_SCORE_SUBMIT' | 'AF_SCORE_UPDATE' | 'AF_SESSION_END' | 'AF_ERROR';

export interface GameMessage {
  type: GameMessageType;
  score?: number;
  meta?: Record<string, unknown>;
  reason?: 'completed' | 'quit';
  message?: string;
}

export type PlatformMessageType = 'AF_SESSION_START' | 'AF_SESSION_PAUSE' | 'AF_SESSION_RESUME' | 'AF_SESSION_TERMINATE';

export interface PlatformMessage {
  type: PlatformMessageType;
  sessionId?: string;
  config?: Record<string, unknown>;
  reason?: string;
}

export interface GameSession {
  id: string;
  gameId: string;
  buildUrl: string;
  tournamentId?: string;
  matchId?: string;
  status: 'loading' | 'ready' | 'playing' | 'completed' | 'error';
  score?: number;
  startedAt?: Date;
  endedAt?: Date;
}
